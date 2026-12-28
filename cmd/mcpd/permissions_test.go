package main

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/nucleusv/linux-mcp-daemon/internal/cache"
	"github.com/nucleusv/linux-mcp-daemon/internal/config"
	"github.com/nucleusv/linux-mcp-daemon/internal/netpolicy"
	"github.com/nucleusv/linux-mcp-daemon/internal/rpc"
	"golang.org/x/sync/singleflight"
)

const permissionRecorderEnv = "MCPD_PERMISSION_TEST_RECORDER"

type workerRecord struct {
	Tool string         `json:"tool"`
	UID  int            `json:"uid"`
	Args map[string]any `json:"args"`
}

// The real spawner re-execs the test binary. Record the prepared request and
// effective UID at that boundary without dispatching any tool.
func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == "worker" {
		if os.Getenv(permissionRecorderEnv) != "1" {
			os.Exit(2)
		}
		record := workerRecord{Tool: os.Args[2], UID: os.Geteuid()}
		if err := json.NewDecoder(io.LimitReader(os.Stdin, 1<<20)).Decode(&record.Args); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := json.NewEncoder(os.Stdout).Encode(record); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// A root go test binary usually lives under a private compiler directory that
// the unprivileged worker cannot traverse. Re-run only this test from a
// readable temporary copy when root, so both real credential transitions work.
func setupPermissionRecorder(t *testing.T) (username string, uid int) {
	t.Helper()
	if os.Geteuid() == 0 && os.Getenv(permissionRecorderEnv) != "1" {
		dir, err := os.MkdirTemp("/tmp", "mcpd-permissions-")
		if err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(dir)
		if err := os.Chmod(dir, 0755); err != nil {
			t.Fatal(err)
		}
		executable, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		program, err := os.ReadFile(executable)
		if err != nil {
			t.Fatal(err)
		}
		testBinary := filepath.Join(dir, "permission.test")
		if err := os.WriteFile(testBinary, program, 0755); err != nil {
			t.Fatal(err)
		}
		child := exec.Command(testBinary, "-test.run", "^"+t.Name()+"$", "-test.v")
		child.Env = append(os.Environ(), permissionRecorderEnv+"=1")
		out, err := child.CombinedOutput()
		t.Log(strings.TrimSpace(string(out)))
		if err != nil {
			t.Fatal(err)
		}
		return "", 0
	}
	u, err := user.Current()
	if os.Geteuid() == 0 {
		u, err = user.Lookup("nobody")
	}
	if err != nil {
		t.Skipf("no unprivileged local worker account: %v", err)
	}
	uid, err = strconv.Atoi(u.Uid)
	if err != nil || uid == 0 {
		t.Fatalf("invalid test account uid %q", u.Uid)
	}
	t.Setenv(permissionRecorderEnv, "1")
	return u.Username, uid
}

type permissionClass string

const (
	ordinary    permissionClass = "ordinary"
	pathGrant   permissionClass = "path"
	outputGrant permissionClass = "two paths"
	rootMount   permissionClass = "filesystem-wide"
	networkRule permissionClass = "outbound"
	sysctlRule  permissionClass = "sysctl"
	cronRule    permissionClass = "account"
	dockerRoot  permissionClass = "docker root"
	dockerScope permissionClass = "docker container"
	pruneScope  permissionClass = "docker prune"
	masterRead  permissionClass = "master read"
	masterGrant permissionClass = "master grant"
	hostCommand permissionClass = "host diagnostic command"
)

// Classify every public tool explicitly, independent of the policy code. This
// prevents adding a tool to the production policy maps from covering up a
// missing regression case or placing it under the wrong grant family.
var permissionTools = map[permissionClass][]string{
	ordinary: {
		"cpu/list", "cpu/load-average", "disks/health", "disks/list", "disks/mounts",
		"disks/partitions", "disks/performance", "disks/raid",
		"logs/dmesg", "logs/journal-control", "logs/logins",
		"lvm/lvs", "lvm/pvs", "lvm/vgs", "memory/usage",
		"network/arp", "network/connections", "network/firewall", "network/nslookup", "network/trace-path",
		"processes/delete", "processes/list", "processes/top", "services/list", "services/manage",
		"system/activity", "system/os-release", "system/packages", "timers/list", "users/list", "users/sessions",
	},
	pathGrant: {
		"disks/free", "disks/usage", "files/archive-read", "files/chmod", "files/chown",
		"files/create", "files/filetype", "files/find", "files/list", "files/read", "files/update",
	},
	outputGrant: {"files/archive-create", "files/archive-extract", "files/compress", "files/decompress"},
	rootMount:   {"files/deleted-open"},
	networkRule: {"network/certificate", "network/curl", "network/icmp-ping", "network/ping", "network/tcp-connect"},
	sysctlRule:  {"kernel/system-control"},
	cronRule:    {"cron/manage"},
	dockerRoot:  {"docker/containers", "docker/images", "docker/networks", "docker/volumes"},
	dockerScope: {"docker/exec", "docker/logs", "docker/manage"},
	pruneScope:  {"docker/prune"},
	masterRead:  {"auth/sudo-rules"},
	masterGrant: {"daemon/reload-config"},
	hostCommand: {"system/execute"},
}

func TestPermissionMatrix(t *testing.T) {
	account, uid := setupPermissionRecorder(t)
	if account == "" {
		return
	}
	base := &config.SudoConfig{}
	tools := map[string]config.ToolPrivilege{}
	full := &config.SudoConfig{Users: map[string]config.UserSudo{
		account: {Privileged: config.PrivilegedConfig{Tools: tools}},
	}}
	classification := map[string]permissionClass{}
	for class, names := range permissionTools {
		for _, name := range names {
			if _, exists := classification[name]; exists {
				t.Fatalf("duplicate classification for %s", name)
			}
			classification[name] = class
			grant := config.ToolPrivilege{Allowed: true}
			switch class {
			case pathGrant, outputGrant:
				grant.Paths = []string{"/mcp-fixture"}
			case rootMount:
				grant.Paths = []string{"/"}
			case networkRule:
				grant.Network = &netpolicy.Policy{Allow: []string{"192.0.2.0/24"}}
			case sysctlRule:
				grant.Sysctl = &config.SysctlPolicy{WriteKeys: []string{"vm.swappiness"}}
			case cronRule:
				grant.Users = map[string]config.CronRule{"root": {View: true}}
			case dockerScope:
				grant.Containers = []string{"fixture-*"}
			case pruneScope:
				grant.Prune = []string{"images"}
			case hostCommand:
				grant.Executables = map[string]config.ExecRule{"/usr/bin/id": {Args: []config.ExecSequence{{{Literal: "--user"}}}}}
			case masterRead:
				continue
			}
			tools[name] = grant
		}
	}
	plainHandler, fullHandler := permissionHandler(base), permissionHandler(full)
	for label, handler := range map[string]*rpc.RPCHandler{"full grants": fullHandler, "no grants": plainHandler} {
		t.Run(label, func(t *testing.T) {
			var response rpc.JSONRPCResponse
			handler.HandleToolsList(&rpc.Session{User: account}, &response)
			remaining := maps.Clone(classification)
			listed := response.Result.(map[string]any)["tools"].([]any)
			for _, raw := range listed {
				name := raw.(map[string]any)["name"].(string)
				if _, ok := remaining[name]; !ok {
					t.Errorf("unclassified or duplicate registered tool %s", name)
				}
				delete(remaining, name)
			}
			for name := range remaining {
				t.Errorf("stale matrix entry %s", name)
			}
			t.Logf("%d registered tools checked", len(listed))
		})
	}
	for name, class := range classification {
		t.Run(name, func(t *testing.T) {
			if class == hostCommand {
				args := map[string]any{"path": "/usr/bin/id", "args": []string{"--user"}}
				requireToolDenial(t, plainHandler, account, name, args, "not authorized")
				requireWorker(t, fullHandler, account, name, args, uid)
				args["args"] = []string{"--user "}
				requireToolDenial(t, fullHandler, account, name, args, "does not match")
				for _, path := range []string{"/usr/bin/systemctl", "/usr/sbin/reboot", "/usr/sbin/useradd", "/usr/sbin/usermod"} {
					args["path"] = path
					requireToolDenial(t, fullHandler, account, name, args, "not authorized")
				}
				args["path"], args["args"], args["privileged"] = "/usr/bin/id", []string{"--user"}, true
				requireToolDenial(t, plainHandler, account, name, args, "not authorized")
				if os.Geteuid() == 0 {
					requireWorker(t, fullHandler, account, name, args, 0)
				}
				return
			}
			if class == masterRead {
				read := permissionToolCall(t, fullHandler, account, name, map[string]any{"output_format": "json"})
				if read.IsError || !strings.Contains(read.Content[0].Text, "daemon/reload-config") {
					t.Fatal("caller could not read their fixture grant")
				}
				other := permissionToolCall(t, fullHandler, "different-fixture-account", name, map[string]any{"output_format": "json"})
				if other.IsError || other.Content[0].Text != "{}" {
					t.Fatal("the grant view exposed another account's rules")
				}
				return
			}
			if class == masterGrant {
				requireToolDenial(t, plainHandler, account, name, nil, "not authorized")
				result := permissionToolCall(t, fullHandler, account, name, nil)
				if result.IsError || result.Content[0].Text != "fixture config reloaded" {
					t.Fatalf("authorized reload did not reach callback: %+v", result)
				}
				return
			}

			args := permissionArguments(name, class)
			switch class {
			case dockerRoot, dockerScope, pruneScope:
				requireToolDenial(t, plainHandler, account, name, args, "not authorized")
			default:
				result := requireWorker(t, plainHandler, account, name, args, uid)
				if _, exists := result.Args["_no_follow"]; exists {
					t.Fatal("caller-provided _no_follow reached the worker")
				}
				if class == networkRule && result.Args["_network_policy"] != nil {
					t.Fatal("caller-provided network policy reached an unscoped worker")
				}
				if class == cronRule && (result.Args["_target_user"] != account || result.Args["_mode"] != "self") {
					t.Fatal("caller-provided crontab target reached the worker")
				}
			}

			rootArgs := maps.Clone(args)
			rootArgs["privileged"] = true
			if class == dockerRoot || class == dockerScope || class == pruneScope {
				rootArgs["privileged"] = false // Docker must force root even when the caller opts out.
			}
			if class == cronRule {
				rootArgs["user"] = "root"
			}
			if class == sysctlRule {
				rootArgs["value"] = "42"
			}
			denied := "not authorized"
			if class == ordinary || class == networkRule || class == sysctlRule {
				denied = "Permission denied"
			}
			if class == rootMount {
				denied = "paths grant covering /"
			}
			requireToolDenial(t, plainHandler, account, name, rootArgs, denied)

			if class == networkRule {
				withPolicy := requireWorker(t, fullHandler, account, name, args, uid)
				policy, ok := withPolicy.Args["_network_policy"].(map[string]any)
				if !ok || fmt.Sprint(policy["allow"]) != "[192.0.2.0/24]" {
					t.Fatal("worker did not receive configured network policy")
				}
			}
			if os.Geteuid() == 0 {
				elevated := requireWorker(t, fullHandler, account, name, rootArgs, 0)
				switch class {
				case pathGrant, outputGrant:
					if elevated.Args["_no_follow"] != true {
						t.Fatal("restricted grant did not enable no-follow processing")
					}
				case dockerRoot:
					if elevated.Args["privileged"] != true {
						t.Fatal("Docker call was not marked as privileged")
					}
				case dockerScope:
					if elevated.Args["privileged"] != true || fmt.Sprint(elevated.Args["_containers"]) != "[fixture-*]" {
						t.Fatal("container grant was not forwarded")
					}
				case pruneScope:
					if fmt.Sprint(elevated.Args["_prune"]) != "[images]" {
						t.Fatal("prune grant was not forwarded")
					}
				case cronRule:
					if elevated.Args["_target_user"] != "root" || elevated.Args["_mode"] != "other" {
						t.Fatal("cron view grant was not forwarded")
					}
				}
			} else {
				requireToolDenial(t, fullHandler, account, name, rootArgs, "cannot start a worker")
				t.Log("Grant reached the OS credential check. Successful elevation needs a root Linux runner")
			}
			switch class {
			case pathGrant:
				rootArgs["path"] = "/mcp-fixture-sibling/secret"
				requireToolDenial(t, fullHandler, account, name, rootArgs, "not authorized")
			case outputGrant:
				rootArgs["destination"] = "/mcp-fixture/../outside/file"
				requireToolDenial(t, fullHandler, account, name, rootArgs, "not authorized")
			case sysctlRule:
				args["key"], args["value"] = "net.ipv4.ip_forward", "1"
				requireToolDenial(t, fullHandler, account, name, args, "sysctl.write_keys")
			case cronRule:
				rootArgs["content"] = "fixture only"
				requireToolDenial(t, fullHandler, account, name, rootArgs, "view only")
			}
		})
	}
}

func TestPermissionResourceGrants(t *testing.T) {
	account, _ := setupPermissionRecorder(t)
	if account == "" {
		return
	}
	const uri = "docker-container://fixture-example/status"
	for _, tc := range []struct {
		name, uri, denied   string
		toolGrant, uriGrant bool
	}{
		{name: "no grants", uri: uri, denied: "needs a"},
		{name: "tool grant only", uri: uri, toolGrant: true, denied: "needs a"},
		{name: "resource grant only", uri: uri, uriGrant: true, denied: "also needs"},
		{name: "both grants", uri: uri, toolGrant: true, uriGrant: true},
		{name: "resource outside the scheme scope", uri: "docker-container://other-example/status", toolGrant: true, uriGrant: true, denied: "needs a"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			grant := config.PrivilegedConfig{}
			if tc.toolGrant {
				grant.Tools = map[string]config.ToolPrivilege{"docker/inspect": {Allowed: true, Containers: []string{"fixture-*"}}}
			}
			if tc.uriGrant {
				grant.Resources = map[string][]string{"docker-container://": {"fixture-"}}
			}
			h := permissionHandler(&config.SudoConfig{Users: map[string]config.UserSudo{account: {Privileged: grant}}})
			params, err := json.Marshal(map[string]string{"uri": tc.uri})
			if err != nil {
				t.Fatal(err)
			}
			var response rpc.JSONRPCResponse
			h.HandleResourcesRead(&rpc.Session{User: account}, rpc.JSONRPCRequest{Params: params}, &response)
			if tc.denied != "" || os.Geteuid() != 0 {
				reason := tc.denied
				if reason == "" {
					reason = "cannot start a worker"
					t.Log("Root-positive worker case needs a root Linux test runner")
				}
				if response.Error == nil || !strings.Contains(fmt.Sprint(response.Error), reason) {
					t.Fatalf("want denial containing %q, got %+v", reason, response)
				}
				return
			}
			if response.Error != nil {
				t.Fatal(response.Error)
			}
			contents := response.Result.(map[string]any)["contents"].([]any)
			var record workerRecord
			if err := json.Unmarshal([]byte(contents[0].(map[string]any)["text"].(string)), &record); err != nil ||
				record.Tool != "docker/inspect" || record.UID != 0 || fmt.Sprint(record.Args["_containers"]) != "[fixture-*]" {
				t.Fatalf("wrong worker or scope: %+v, %v", record, err)
			}
		})
	}
}

func permissionArguments(name string, class permissionClass) map[string]any {
	args := map[string]any{}
	switch class {
	case pathGrant:
		args["path"], args["_no_follow"] = "/mcp-fixture/example", false
	case outputGrant:
		if name == "files/archive-extract" {
			args["path"] = "/mcp-fixture/input"
		} else {
			args["source"] = "/mcp-fixture/input"
		}
		args["destination"] = "/mcp-fixture/output"
	case rootMount:
		args["mount"] = "/"
	case networkRule:
		args["host"], args["_network_policy"] = "192.0.2.10", map[string]any{}
	case sysctlRule:
		args["key"] = "vm.swappiness"
	case cronRule:
		args["_target_user"] = "root"
	case dockerScope:
		args["container"], args["_containers"] = "fixture-example", []string{"*"}
	case pruneScope:
		args["target"], args["_prune"] = "images", []string{"volumes"}
	}
	return args
}

func permissionHandler(cfg *config.SudoConfig) *rpc.RPCHandler {
	h := rpc.NewRPCHandler(cfg, 5, nil, &singleflight.Group{}, map[string]rpc.CacheEntry{}, &sync.RWMutex{}, cache.NewTTLCache())
	h.ReloadConfig = func(string) (string, error) { return "fixture config reloaded", nil }
	return h
}

func permissionToolCall(t *testing.T, h *rpc.RPCHandler, account, tool string, args map[string]any) rpc.ToolResult {
	t.Helper()
	if args == nil {
		args = map[string]any{}
	}
	raw, err := json.Marshal(map[string]any{"name": tool, "arguments": args})
	if err != nil {
		t.Fatal(err)
	}
	var response rpc.JSONRPCResponse
	h.HandleToolsCall(&rpc.Session{User: account}, rpc.JSONRPCRequest{Params: raw}, &response)
	result, ok := response.Result.(rpc.ToolResult)
	if !ok || len(result.Content) != 1 {
		t.Fatalf("%s returned unexpected response: %+v", tool, response)
	}
	return result
}

func requireToolDenial(t *testing.T, h *rpc.RPCHandler, account, tool string, args map[string]any, reason string) {
	t.Helper()
	result := permissionToolCall(t, h, account, tool, args)
	if !result.IsError || !strings.Contains(result.Content[0].Text, reason) {
		t.Fatalf("%s: want denial containing %q, got %+v", tool, reason, result)
	}
}

func requireWorker(t *testing.T, h *rpc.RPCHandler, account, tool string, args map[string]any, uid int) workerRecord {
	t.Helper()
	result := permissionToolCall(t, h, account, tool, args)
	var record workerRecord
	if result.IsError || json.Unmarshal([]byte(result.Content[0].Text), &record) != nil || record.Tool != tool || record.UID != uid {
		t.Fatalf("%s: want recorded worker UID %d, got %+v", tool, uid, result)
	}
	return record
}
