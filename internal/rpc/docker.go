package rpc

// The docker/* tool schemas and the one place their calls are prepared.
//
// They live apart from tools.go for two reasons: the schema list there is
// already long, and every docker tool shares one authorization shape that is
// unlike the rest of the daemon's - root always, a containers: allowlist for
// the tools naming a container, and a socket path the worker cannot read for
// itself (worker mode never loads daemon.yaml).

import (
	"encoding/json"
	"fmt"

	"github.com/nucleusv/linux-mcp-daemon/internal/config"
	"github.com/nucleusv/linux-mcp-daemon/internal/docker"
	"github.com/nucleusv/linux-mcp-daemon/internal/textmatch"
)

// dockerTools returns every docker tool schema. Every user sees all of them:
// a tool the user's grant does not allow is refused when called (see
// prepareDockerCall), with an error naming the missing grant, rather than
// being left out of the listing where a wrong call would look like a typo.
func dockerTools() []interface{} {

	var out []interface{}

	out = append(out, map[string]interface{}{
		"name":          "docker/containers",
		"tools_group":   "docker",
		"linuxctl_verb": "get",
		"description":   "List containers from the local Docker Engine with name, image, state, status and ports. Shows running containers by default. Set `all` to include stopped containers, `state` for a single state, `pattern` for a name glob or `limit` for the newest matches. The default is text. JSON gives an array with IDs, names, images, state, command, ports and labels, or `[]` when nothing matches. Requires `allowed: true` for this tool. The `containers:` allowlist applies to manage, logs and exec. Use `docker-container://<name>/status` to inspect one container.",
		"inputSchema": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"all":           map[string]interface{}{"type": "boolean", "description": "Include stopped containers (docker ps -a)"},
				"pattern":       map[string]interface{}{"type": "string", "description": "Only containers whose name matches this glob (e.g. 'web-*')"},
				"state":         map[string]interface{}{"type": "string", "enum": []string{"created", "restarting", "running", "removing", "paused", "exited", "dead"}, "description": "Only containers in this state (implies all)"},
				"limit":         map[string]interface{}{"type": "integer", "description": "Return at most this many containers (newest first)"},
				"output_format": map[string]interface{}{"type": "string", "description": "Use json for structured output (yaml, table and wide return the same JSON); default is text"},
			},
		},
	})

	out = append(out, map[string]interface{}{
		"name":          "docker/manage",
		"tools_group":   "docker",
		"linuxctl_verb": "container",
		"description":   "Start, stop, restart, kill, pause, unpause or remove one Docker container. Stop uses the Engine's default grace period. Remove requires a stopped container and leaves its volumes in place. Starting a running container or stopping a stopped container reports `unchanged`. Pass the name, full ID or ID prefix. Requires `allowed: true` and a matching `containers:` rule. The default response is text. JSON returns `container`, `id`, `action` and `result`.",
		"inputSchema": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"container":     map[string]interface{}{"type": "string", "description": "Container name, full ID or ID prefix"},
				"action":        map[string]interface{}{"type": "string", "enum": []string{"start", "stop", "restart", "kill", "pause", "unpause", "remove"}, "description": "Action to perform"},
				"output_format": map[string]interface{}{"type": "string", "description": "json returns container, id, action, result; default is text"},
			},
			"required": []string{"container", "action"},
		},
	})

	out = append(out, map[string]interface{}{
		"name":          "docker/logs",
		"tools_group":   "docker",
		"linuxctl_verb": "logs",
		"description":   "Read recent stdout and stderr from one Docker container. Both streams are included by default. The default tail is 100 lines. Use `since` and `until` with Unix seconds or RFC 3339 timestamps and `timestamps` to include Docker's timestamps. An oversized tail stops at 1 MiB without a truncation marker. Tail mode returns text by default, or a JSON object with `logs` when requested. For a literal search, pass `contains` without `lines`. Add `ignore_case` or adjust `max_matches` (default 20). Search returns JSON with matches, their streams and scan status. It scans up to 10,000 lines or 8 MiB. Requires `allowed: true` and a matching `containers:` rule.",
		"inputSchema": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"container":     map[string]interface{}{"type": "string", "description": "Container name, full ID or ID prefix"},
				"contains":      map[string]interface{}{"type": "string", "description": "Find a literal substring in the log message. Results include stream and scan limits."},
				"regex":         map[string]interface{}{"type": "string", "description": textmatch.RegexDescription},
				"ignore_case":   map[string]interface{}{"type": "boolean", "description": "Match without regard to case. Requires contains."},
				"max_matches":   map[string]interface{}{"type": "integer", "minimum": 1, "maximum": 100, "description": "Maximum number of recent matches (default 20). Requires contains."},
				"lines":         map[string]interface{}{"type": "integer", "description": "Tail this many lines (default 100). Omit when using contains."},
				"since":         map[string]interface{}{"type": "string", "description": "Only entries after this time: unix timestamp (e.g. 1759005000) or RFC3339"},
				"until":         map[string]interface{}{"type": "string", "description": "Only entries before this time: unix timestamp or RFC3339"},
				"timestamps":    map[string]interface{}{"type": "boolean", "description": "Prefix every line with Docker's own timestamp"},
				"stdout":        map[string]interface{}{"type": "boolean", "description": "Include stdout (default true)"},
				"stderr":        map[string]interface{}{"type": "boolean", "description": "Include stderr (default true)"},
				"output_format": map[string]interface{}{"type": "string", "description": "Default raw log text. Use json for a tail with container, id, lines and logs. Searching with contains always returns JSON."},
			},
			"required": []string{"container"},
		},
	})

	out = append(out, map[string]interface{}{
		"name":          "docker/exec",
		"tools_group":   "docker",
		"linuxctl_verb": "exec",
		"description":   "Run one command in a running Docker container. Pass `command` as an array of the program name and arguments. The command runs as the container's configured user unless `user` is set, and can change container state. `working_dir` sets the directory inside the container. The call needs `allowed: true` and a matching `containers:` rule. Returns stdout, stderr and exit code, with up to 1 MiB of output. Use `exit_code` to check command success and `running` in JSON to check whether it is still running. Default timeout is 30 seconds, capped at 300 and subject to the worker timeout. A command can keep running after the call times out. Omit secrets from command arguments because they appear in the response and the daemon audit log.",
		"inputSchema": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"container":     map[string]interface{}{"type": "string", "description": "Container name, full ID or ID prefix"},
				"command":       map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}, "description": "Program name and arguments as an array, for example [\"ls\", \"/app\"]. Arguments appear in the response and audit log."},
				"user":          map[string]interface{}{"type": "string", "description": "User name or uid[:gid] inside the container. Defaults to the container's configured user."},
				"working_dir":   map[string]interface{}{"type": "string", "description": "Working directory inside the container"},
				"timeout":       map[string]interface{}{"type": "integer", "description": "Seconds to wait (default 30, capped at 300). The worker timeout can end the call earlier, and the command can keep running."},
				"output_format": map[string]interface{}{"type": "string", "description": "json returns container, id, command, exit_code, running, stdout, stderr; default is text"},
			},
			"required": []string{"container", "command"},
		},
	})

	out = append(out, map[string]interface{}{
		"name":          "docker/images",
		"tools_group":   "docker",
		"linuxctl_verb": "images",
		"description":   "List images in the local Docker Engine with tags, ID, size and creation time. Set `all` to include intermediate images. `pattern` matches the repository or tag. The default is text. JSON gives an array with IDs, tags, digests, byte sizes, container counts and labels, or `[]` when nothing matches. Requires `allowed: true` for this tool. Use `docker-image://<ref>/inspect` for image details.",
		"inputSchema": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"all":           map[string]interface{}{"type": "boolean", "description": "Include intermediate and untagged images (docker images -a)"},
				"pattern":       map[string]interface{}{"type": "string", "description": "Only images whose tag or repository matches this glob (e.g. 'nginx*', '*/api:*')"},
				"output_format": map[string]interface{}{"type": "string", "description": "Use json for structured output (yaml, table and wide return the same JSON); default is text"},
			},
		},
	})

	out = append(out, map[string]interface{}{
		"name":          "docker/volumes",
		"tools_group":   "docker",
		"linuxctl_verb": "volumes",
		"description":   "List Docker volumes with their driver, mount point and the running or stopped containers that use each volume. Set `pattern` to a volume-name glob. The default is text. JSON gives an array with mount points, options, labels and `in_use_by`, or `[]` when nothing matches. Requires `allowed: true` for this tool. Use `docker-volume://<name>/inspect` for volume details.",
		"inputSchema": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"pattern":       map[string]interface{}{"type": "string", "description": "Only volumes whose name matches this glob"},
				"output_format": map[string]interface{}{"type": "string", "description": "Use json for structured output (yaml, table and wide return the same JSON); default is text"},
			},
		},
	})

	out = append(out, map[string]interface{}{
		"name":          "docker/networks",
		"tools_group":   "docker",
		"linuxctl_verb": "networks",
		"description":   "List Docker networks with driver, scope, subnets, gateways and attached containers with their addresses. Filter by a network name glob or exact `driver`. The default is text. JSON gives an array with network IDs, IPAM details, options and labels. Requires `allowed: true` for this tool. Use `docker-network://<name>/inspect` for one network or `network://interfaces` for host interfaces.",
		"inputSchema": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"pattern":       map[string]interface{}{"type": "string", "description": "Only networks whose name matches this glob (e.g. 'app-*')"},
				"driver":        map[string]interface{}{"type": "string", "description": "Only networks using this driver (bridge, host, none, overlay, macvlan, ...)"},
				"output_format": map[string]interface{}{"type": "string", "description": "Use json for structured output (yaml, table and wide return the same JSON); default is text"},
			},
		},
	})

	out = append(out, map[string]interface{}{
		"name":          "docker/prune",
		"tools_group":   "docker",
		"linuxctl_verb": "prune",
		"description":   "Permanently delete unused Docker objects of one category across the local Engine. Choose stopped `containers`, dangling `images`, unused anonymous `volumes`, unused `networks` or unused `build-cache`. Requires `allowed: true` and a `prune:` rule for the chosen target. Pruning can continue after the worker times out. Returns deleted objects and reclaimed space where the Engine reports it. JSON returns `target`, `deleted`, `count` and `space_reclaimed_bytes`. Use `docker/manage` with `remove` to remove one named stopped container.",
		"inputSchema": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"target": map[string]interface{}{
					"type":        "string",
					"enum":        docker.PruneTargets,
					"description": "The one kind to reclaim: containers (stopped), images (dangling), volumes (anonymous, unused), networks (unused) or build-cache",
				},
				"output_format": map[string]interface{}{"type": "string", "description": "json returns target, deleted, count, space_reclaimed_bytes; default is text"},
			},
			"required": []string{"target"},
		},
	})

	return out
}

// prepareDockerCall authorizes a docker tool call and rewrites its arguments
// for the worker. It returns the arguments to spawn with.
//
// Three things happen here, all of them the daemon's business and none of them
// the caller's:
//
//   - the grant is checked. Without it the spawn would fail anyway, but with a
//     message about `privileged: true` that says nothing about Docker.
//   - `privileged: true` is forced, in the arguments as well as for the spawn,
//     so the audit line records what actually ran.
//   - `_docker_socket`, `_containers` and `_prune` are delete-then-set, so a
//     caller can never supply any of them. The socket comes from daemon.yaml,
//     which worker mode never reads; the two allowlists are the whole
//     authorization boundary for the tools that name a container and for
//     docker/prune, which names none.
func prepareDockerCall(sudoCfg *config.SudoConfig, user, tool string, args json.RawMessage) (json.RawMessage, error) {
	if !sudoCfg.CanRunAsRoot(user, tool) {
		return args, fmt.Errorf("user %s is not authorized to run %s: the Docker socket is root-owned, so every docker/* tool needs `allowed: true` in its grant in mcp-sudo.yaml (and, for the tools naming one container, a `containers:` list)", user, tool)
	}

	var argMap map[string]interface{}
	if err := json.Unmarshal(args, &argMap); err != nil || argMap == nil {
		argMap = map[string]interface{}{}
	}
	delete(argMap, "_docker_socket")
	delete(argMap, "_containers")
	delete(argMap, "_prune")
	argMap["privileged"] = true
	if docker.SocketPath != "" {
		argMap["_docker_socket"] = docker.SocketPath
	}
	if config.ContainerTools[tool] {
		// Empty (a grant without containers:) refuses everything in the worker,
		// before it dials the socket - see docker.Authorize.
		argMap["_containers"] = sudoCfg.GetAllowedContainers(user, tool)
	}
	if tool == config.PruneTool {
		argMap["_prune"] = sudoCfg.GetAllowedPruneTargets(user, tool)
	}
	b, err := json.Marshal(argMap)
	if err != nil {
		return args, err
	}
	return b, nil
}
