package rpc

import (
	"encoding/json"
	"fmt"
	"strings"
	"syscall"
	"time"

	"github.com/nucleusv/linux-mcp-daemon/internal/resources/os/release"
	"github.com/nucleusv/linux-mcp-daemon/internal/resources/system/hostname"
	"github.com/nucleusv/linux-mcp-daemon/internal/resources/system/locale"
	"github.com/nucleusv/linux-mcp-daemon/internal/resources/system/timezone"
	"github.com/nucleusv/linux-mcp-daemon/internal/resources/templates/disks"
	dockertemplates "github.com/nucleusv/linux-mcp-daemon/internal/resources/templates/docker"
	"github.com/nucleusv/linux-mcp-daemon/internal/resources/templates/file"
	"github.com/nucleusv/linux-mcp-daemon/internal/resources/templates/process"
	"github.com/nucleusv/linux-mcp-daemon/internal/resources/templates/service"
	"github.com/nucleusv/linux-mcp-daemon/internal/worker"
)

func charsToString(ca []int8) string {
	s := make([]byte, len(ca))
	var i int
	for ; i < len(ca); i++ {
		if ca[i] == 0 {
			break
		}
		s[i] = uint8(ca[i])
	}
	return string(s[:i])
}

func (h *RPCHandler) HandleResourcesList(resp *JSONRPCResponse) {
	// Enumerate static resources and wildcard templates
	resp.Result = map[string]interface{}{
		"resources": []interface{}{
			map[string]interface{}{
				"uri":           "os://uname",
				"name":          "OS Uname",
				"group":         "system",
				"linuxctl_verb": "uname",
				"description":   "Returns the daemon's system name, node name, kernel release and build version, and machine architecture as text. Use os://release for the Linux distribution version.",
				"mimeType":      "text/plain",
			},
			map[string]interface{}{
				"uri":           "os://release",
				"name":          "OS Release",
				"group":         "system",
				"linuxctl_verb": "release",
				"description":   "Returns the contents of /etc/os-release as text, including the Linux distribution name and version when present. Use os://uname for the running kernel.",
				"mimeType":      "text/plain",
			},
			map[string]interface{}{
				"uri":           "system://hostname",
				"name":          "System Hostname",
				"group":         "system",
				"linuxctl_verb": "hostname",
				"description":   "Returns the daemon's current system hostname as text. Use network://interfaces to see the addresses assigned to its network interfaces.",
				"mimeType":      "text/plain",
			},
			map[string]interface{}{
				"uri":  "system://pressure",
				"name": "System Pressure", "group": "system", "linuxctl_verb": "pressure", "description": "Reads Linux pressure stall information for CPU, memory, and I/O from the worker's /proc/pressure. JSON reports some and full stall percentages over 10, 60, and 300 seconds and accumulated stall time in microseconds. Missing kernel data is reported as unavailable.", "mimeType": "application/json",
			},
			map[string]interface{}{
				"uri":           "system://reboot-required",
				"name":          "System Reboot Required",
				"group":         "system",
				"linuxctl_verb": "reboot-required",
				"description":   "Checks the worker's filesystem for the distribution's reboot marker. JSON reports required, clear, or unknown, plus contributing packages when listed. A clear result requires a recognized marker provider.",
				"mimeType":      "application/json",
			},
			map[string]interface{}{
				"uri":           "system://time-sync",
				"name":          "Time Synchronization",
				"group":         "system",
				"linuxctl_verb": "time-sync",
				"description":   "Reports the current clock synchronization state, selected source, and available measurements from chrony or systemd-timesyncd. Chrony can report the remaining clock correction and age of the last measurement. Reading this JSON status leaves the polling schedule and clock settings alone.",
				"mimeType":      "application/json",
			},
			map[string]interface{}{
				"uri":           "security://audit/status",
				"name":          "Linux Audit Status",
				"group":         "security",
				"linuxctl_verb": "audit-status",
				"description":   "Reads the Linux kernel audit status through auditctl -s. Returns the enabled state, backlog, backlog limit, lost records, and daemon PID when available. Requires an explicit resource grant and auditctl on the inspected system. Use security://audit/rules to read active rules.",
				"mimeType":      "application/json",
			},
			map[string]interface{}{
				"uri":           "security://audit/rules",
				"name":          "Linux Audit Rules",
				"group":         "security",
				"linuxctl_verb": "audit-rules",
				"description":   "Reads the active Linux kernel audit rules through auditctl -l and preserves their order. An empty ruleset returns an empty rules array. An unavailable interface or denied read returns an error. Requires an explicit resource grant and auditctl on the inspected system.",
				"mimeType":      "application/json",
			},
			map[string]interface{}{
				"uri":           "security://modules",
				"name":          "Security Modules",
				"group":         "security",
				"linuxctl_verb": "modules",
				"description":   "Reports Linux security modules visible to the worker, AppArmor profile names and modes when readable, and the SELinux enforcement mode. JSON distinguishes denied or unavailable data from disabled modules. A resource grant can allow an elevated read.",
				"mimeType":      "application/json",
			},
			map[string]interface{}{
				"uri":           "system://timezone",
				"name":          "System Timezone",
				"group":         "system",
				"linuxctl_verb": "timezone",
				"description":   "Returns the daemon's time zone name and abbreviation, current UTC offset, and local time as text. Use system://time-sync to check clock synchronization.",
				"mimeType":      "text/plain",
			},
			map[string]interface{}{
				"uri":           "system://locale",
				"name":          "System Locale",
				"group":         "system",
				"linuxctl_verb": "locale",
				"description":   "Returns LANG and LC_* settings from the daemon's locale configuration, with its environment as a fallback. Use this resource to see which locale the daemon can observe.",
				"mimeType":      "text/plain",
			},
			map[string]interface{}{
				"uri":           "network://interfaces",
				"name":          "Network Interfaces",
				"group":         "network",
				"linuxctl_verb": "interfaces",
				"description":   "Lists interfaces, assigned addresses, link flags, MTU, and available receive/transmit counters in the worker's network namespace. Use network://interfaces/{name} for one interface.",
				"mimeType":      "application/json",
			},
			map[string]interface{}{
				"uri":           "network://routes",
				"name":          "Network Routes",
				"group":         "network",
				"linuxctl_verb": "routes",
				"description":   "Lists IPv4 routes visible to the worker from /proc/net/route. JSON includes the destination prefix, gateway, interface, and metric. Use network/tcp-connect to test whether an application port accepts connections.",
				"mimeType":      "application/json",
			},
			map[string]interface{}{
				"uri":           "devices://usb",
				"name":          "USB Devices",
				"group":         "devices",
				"linuxctl_verb": "usb",
				"description":   "Lists USB devices visible through sysfs, with vendor and product information and bus addresses when available. Returns JSON and requires a resource grant for elevated access.",
				"mimeType":      "application/json",
			},
			map[string]interface{}{
				"uri":           "devices://pci",
				"name":          "PCI Devices",
				"group":         "devices",
				"linuxctl_verb": "pci",
				"description":   "Lists PCI devices visible through sysfs by slot address, vendor ID, device ID, and class. Returns JSON and requires a resource grant for elevated access.",
				"mimeType":      "application/json",
			},
			map[string]interface{}{
				"uri":           "devices://dmi",
				"name":          "DMI Hardware Info",
				"group":         "devices",
				"linuxctl_verb": "dmi",
				"description":   "Reads DMI identity data from sysfs, including the system vendor, product, board, and BIOS information. Returns JSON and requires a resource grant for elevated access.",
				"mimeType":      "application/json",
			},
			map[string]interface{}{
				"uri":           "kernel://modules",
				"name":          "Kernel Modules",
				"group":         "kernel",
				"linuxctl_verb": "modules",
				"description":   "Lists loaded Linux kernel modules from /proc/modules, including sizes and dependencies. Returns JSON and requires a resource grant for elevated access.",
				"mimeType":      "application/json",
			},
		},
	}
}

func (h *RPCHandler) HandleResourcesTemplatesList(resp *JSONRPCResponse) {
	resp.Result = map[string]interface{}{
		"resourceTemplates": []interface{}{
			map[string]interface{}{
				"uriTemplate": "file:///{path}",
				"name":        "File Reader",
				"group":       "files",
				"description": "Reads a file by absolute path. The default and /content return up to 10 KiB of content. Use /stat for JSON metadata or /type for MIME type. The caller's file permissions apply unless an elevated resource grant covers the path.",
				"mimeType":    "text/plain",
			},
			map[string]interface{}{
				"uriTemplate": "devices://{type}",
				"name":        "Hardware Devices",
				"group":       "devices",
				"description": "Reads hardware data visible through sysfs. Set type to usb for USB devices, pci for PCI devices, or dmi for system, board, and BIOS identity. Each concrete resource requires an elevated resource grant and returns JSON.",
				"mimeType":    "application/json",
			},
			map[string]interface{}{
				"uriTemplate":   "network://interfaces/{name}",
				"name":          "Network Interface Detail",
				"group":         "network",
				"linuxctl_verb": "interfaces",
				"description":   "Returns JSON for one interface by exact name, such as eth0. Includes assigned addresses, link flags, MTU, and available receive/transmit counters in the worker's network namespace.",
				"mimeType":      "application/json",
			},
			map[string]interface{}{
				"uriTemplate":   "service://{name}/status",
				"name":          "Service Status",
				"group":         "system",
				"linuxctl_verb": "services",
				"description":   "Reads systemd status for one service by name, such as nginx.service. JSON includes load_state, active_state, and sub_state. Use logs/journal-control for its logs and services/manage to change its state.",
				"mimeType":      "application/json",
			},
			map[string]interface{}{
				"uriTemplate": "disks://{name}/stats",
				"name":        "Disk I/O Statistics",
				"group":       "disks",
				"description": "Returns cumulative I/O counters for one block device, such as vda, from /proc/diskstats. Use disks/performance with count and interval_seconds to measure throughput or latency over an interval.",
				"mimeType":    "application/json",
			},
			map[string]interface{}{
				"uriTemplate":   "crontab://{user}/{view}",
				"name":          "User Crontab",
				"group":         "crontabs",
				"linuxctl_verb": "crontab",
				"description":   "Reads one account's crontab. Use text for the raw crontab, which can contain sensitive commands or values. Use info for existence, line and job counts, size, and the sha256 value accepted by cron/manage as if_match. Reading another account requires a matching cron/manage view grant. Use timers/list for systemd timers.",
				"mimeType":      "text/plain",
			},
			map[string]interface{}{
				"uriTemplate":   "docker-container://{name}/{view}",
				"name":          "Docker Container Introspection",
				"group":         "docker",
				"linuxctl_verb": "container",
				"description":   "Reads one Docker container. Use status for a summary, inspect for full configuration that may contain secrets, stats for one resource usage sample, or top for running processes. Requires both the Docker container resource grant and docker/inspect permission covering the container.",
				"mimeType":      "application/json",
			},
			map[string]interface{}{
				"uriTemplate":   "docker-image://{name}/inspect",
				"name":          "Docker Image Inspect",
				"group":         "docker",
				"linuxctl_verb": "image",
				"description":   "Reads Docker's image metadata, including entrypoint, labels, layer references, and environment. Use an image ID or a reference such as nginx:alpine. The response may contain sensitive configuration. Requires both the Docker image resource grant and docker/inspect permission.",
				"mimeType":      "application/json",
			},
			map[string]interface{}{
				"uriTemplate":   "docker-volume://{name}/inspect",
				"name":          "Docker Volume Inspect",
				"group":         "docker",
				"linuxctl_verb": "volume",
				"description":   "Reads the named Docker volume's driver, mount point, options, and labels. Driver options can contain sensitive configuration. Requires both the Docker volume resource grant and docker/inspect permission. Use docker/volumes to list volumes.",
				"mimeType":      "application/json",
			},
			map[string]interface{}{
				"uriTemplate": "docker-network://{name}/inspect",
				"name":        "Docker Network Inspect",
				"group":       "docker",
				// The keyword is resolved inside the docker group, so the plain
				// noun is unambiguous here even though the URI scheme cannot be:
				// `linuxctl get docker network backend`.
				"linuxctl_verb": "network",
				"description":   "Reads the named Docker network's driver, scope, subnet and gateway configuration, and attached containers and addresses when available. Requires both the Docker network resource grant and docker/inspect permission. Use docker/networks to list available networks.",
				"mimeType":      "application/json",
			},
			map[string]interface{}{
				"uriTemplate": "process://{pid}/{target}",
				"name":        "Process Introspection",
				"group":       "processes",
				"description": "Reads /proc data for one PID. Use status for status text. The cmdline, environ, limits, and open_files views put JSON in the text payload. Arguments and environment values may contain secrets. For environment names or a single value, use the dedicated templates. Access follows process permissions and any matching resource grant.",
				"mimeType":    "application/json",
			},
			map[string]interface{}{
				"uriTemplate":   "process://{pid}/fd-usage",
				"name":          "Process File Descriptor Usage",
				"group":         "processes",
				"linuxctl_verb": "fd-usage",
				"description":   "Counts open file descriptors for one PID and reports its soft and hard NOFILE limits in JSON. Use process://{pid}/open_files to see the descriptors. Access follows process permissions and any matching resource grant.",
				"mimeType":      "application/json",
			},
			map[string]interface{}{
				"uriTemplate":   "process://{pid}/env-names",
				"name":          "Process Environment Names",
				"group":         "processes",
				"linuxctl_verb": "env-names",
				"description":   "Lists variable names from one process's initial environment, without values. Returns a JSON array. Access follows process permissions and any matching resource grant.",
				"mimeType":      "application/json",
			},
			map[string]interface{}{
				"uriTemplate":   "process://{pid}/env/{name}",
				"name":          "Process Environment Variable",
				"group":         "processes",
				"linuxctl_verb": "env",
				"description":   "Reads one exact variable name from a process's initial environment. JSON reports present and includes value when found. URI-encode special characters in the name. Values can contain secrets. Access follows process permissions and any matching resource grant.",
				"mimeType":      "application/json",
			},
		},
	}
}

func (h *RPCHandler) HandleResourcesRead(session *Session, req JSONRPCRequest, resp *JSONRPCResponse) {
	// One snapshot per request: a concurrent reload can't change the rules
	// between the authorization check and the call it authorizes.
	sudoCfg := h.Sudo()
	var params struct {
		URI string `json:"uri"`
	}
	if err := json.Unmarshal(req.Params, &params); err == nil {
		var content string
		var readErr error
		mimeType := "text/plain"

		// Pre-authorization check for strictly privileged resources
		if (params.URI == "security://audit/status" || params.URI == "security://audit/rules") &&
			!sudoCfg.CanReadResourceAsRoot(session.User, params.URI, "*") {
			resp.Error = map[string]interface{}{"code": -32603, "message": fmt.Sprintf("reading %s requires an explicit resources grant in mcp-sudo.yaml", params.URI)}
			return
		}
		if strings.HasPrefix(params.URI, "devices://") || strings.HasPrefix(params.URI, "kernel://") {
			if !sudoCfg.CanReadResourceAsRoot(session.User, params.URI, "*") {
				resp.Error = map[string]interface{}{"code": -32603, "message": fmt.Sprintf("resource %s is strictly accessible only in privileged mode", params.URI)}

				return
			}
		}

		// 1. Check cache first!
		if cachedContent, cachedMimeType, hit := h.ResourceCache.Get(params.URI); hit {
			resp.Result = map[string]interface{}{
				"contents": []interface{}{
					map[string]interface{}{
						"uri":      params.URI,
						"mimeType": cachedMimeType,
						"text":     cachedContent,
					},
				},
			}

			return
		}

		switch {
		case params.URI == "os://uname":
			var uts syscall.Utsname
			if err := syscall.Uname(&uts); err != nil {
				readErr = fmt.Errorf("syscall.Uname failed: %v", err)
			} else {
				content = fmt.Sprintf("Sysname: %s\nNodename: %s\nRelease: %s\nVersion: %s\nMachine: %s",
					charsToString(uts.Sysname[:]),
					charsToString(uts.Nodename[:]),
					charsToString(uts.Release[:]),
					charsToString(uts.Version[:]),
					charsToString(uts.Machine[:]),
				)
			}
		case params.URI == "os://release":
			content, mimeType, readErr = release.Read()
		case params.URI == "system://hostname":
			content, mimeType, readErr = hostname.Read()
		case params.URI == "security://audit/status":
			content, readErr = worker.SpawnWorker(session.User, "read_audit_status", []byte("{}"), true, sudoCfg, 30)
			mimeType = "application/json"
		case params.URI == "security://audit/rules":
			content, readErr = worker.SpawnWorker(session.User, "read_audit_rules", []byte("{}"), true, sudoCfg, 30)
			mimeType = "application/json"
		case params.URI == "security://modules":
			privileged := sudoCfg.CanReadResourceAsRoot(session.User, params.URI, "*")
			content, readErr = worker.SpawnWorker(session.User, "read_lsm", []byte("{}"), privileged, sudoCfg, 30)
			mimeType = "application/json"
		case params.URI == "system://time-sync":
			content, readErr = worker.SpawnWorker(session.User, "read_time_sync", []byte("{}"), false, sudoCfg, 30)
			mimeType = "application/json"
		case params.URI == "system://reboot-required":
			content, readErr = worker.SpawnWorker(session.User, "read_reboot", []byte("{}"), false, sudoCfg, 30)
			mimeType = "application/json"
		case params.URI == "system://pressure":
			content, readErr = worker.SpawnWorker(session.User, "read_pressure", []byte("{}"), false, sudoCfg, 30)
			mimeType = "application/json"
		case params.URI == "system://timezone":
			content, mimeType, readErr = timezone.Read()
		case params.URI == "system://locale":
			content, mimeType, readErr = locale.Read()
		case strings.HasPrefix(params.URI, "network://interfaces"):
			targetName := strings.TrimPrefix(params.URI, "network://interfaces")
			targetName = strings.TrimPrefix(targetName, "/")
			// Read in an unprivileged worker, never in this (root) master
			// process - the master must not touch /proc or /sys itself.
			argsJSON, _ := json.Marshal(map[string]string{"name": targetName})
			content, readErr = worker.SpawnWorker(session.User, "read_interfaces", argsJSON, false, sudoCfg, 30)
			mimeType = "application/json"
		case strings.HasPrefix(params.URI, "file://"):
			content, mimeType, readErr = file.Handle(params.URI, session.User, sudoCfg)
		case strings.HasPrefix(params.URI, "service://") && strings.HasSuffix(params.URI, "/status"):
			content, mimeType, readErr = service.Handle(params.URI, session.User, sudoCfg)
		case strings.HasPrefix(params.URI, "crontab://"):
			content, mimeType, readErr = h.readCrontabResource(session, sudoCfg, params.URI)
		case strings.HasPrefix(params.URI, "docker-container://"),
			strings.HasPrefix(params.URI, "docker-image://"),
			strings.HasPrefix(params.URI, "docker-volume://"),
			// Prefixed, and listed after network://interfaces above, so the
			// host's networking keeps the bare scheme - see the docker
			// templates package for why the asymmetry is deliberate.
			strings.HasPrefix(params.URI, "docker-network://"):
			content, mimeType, readErr = dockertemplates.Handle(params.URI, session.User, sudoCfg)
		case strings.HasPrefix(params.URI, "process://"):
			content, mimeType, readErr = process.Handle(params.URI, session.User, sudoCfg)
		case params.URI == "devices://usb":
			isPrivileged := sudoCfg.CanReadResourceAsRoot(session.User, params.URI, "*")
			if !isPrivileged {
				readErr = fmt.Errorf("resource %s is strictly accessible only in privileged mode", params.URI)
			} else {
				content, readErr = worker.SpawnWorker(session.User, "read_usb", []byte("{}"), isPrivileged, sudoCfg, 30)
				mimeType = "application/json"
			}
		case params.URI == "devices://pci":
			isPrivileged := sudoCfg.CanReadResourceAsRoot(session.User, params.URI, "*")
			if !isPrivileged {
				readErr = fmt.Errorf("resource %s is strictly accessible only in privileged mode", params.URI)
			} else {
				content, readErr = worker.SpawnWorker(session.User, "read_pci", []byte("{}"), isPrivileged, sudoCfg, 30)
				mimeType = "application/json"
			}
		case params.URI == "devices://dmi":
			isPrivileged := sudoCfg.CanReadResourceAsRoot(session.User, params.URI, "*")
			if !isPrivileged {
				readErr = fmt.Errorf("resource %s is strictly accessible only in privileged mode", params.URI)
			} else {
				content, readErr = worker.SpawnWorker(session.User, "read_dmi", []byte("{}"), isPrivileged, sudoCfg, 30)
				mimeType = "application/json"
			}
		case params.URI == "kernel://modules":
			isPrivileged := sudoCfg.CanReadResourceAsRoot(session.User, params.URI, "*")
			if !isPrivileged {
				readErr = fmt.Errorf("resource %s is strictly accessible only in privileged mode", params.URI)
			} else {
				content, readErr = worker.SpawnWorker(session.User, "read_modules", []byte("{}"), isPrivileged, sudoCfg, 30)
				mimeType = "application/json"
			}
		case params.URI == "network://routes":
			isPrivileged := sudoCfg.CanReadResourceAsRoot(session.User, params.URI, "*")
			content, readErr = worker.SpawnWorker(session.User, "read_routes", []byte("{}"), isPrivileged, sudoCfg, 30)
			mimeType = "application/json"
		case strings.HasPrefix(params.URI, "disks://") && strings.HasSuffix(params.URI, "/stats"):
			content, mimeType, readErr = disks.Handle(params.URI, session.User, sudoCfg)
		default:
			readErr = fmt.Errorf("unknown resource: %s", params.URI)
		}

		if readErr != nil {
			resp.Error = map[string]interface{}{"code": -32603, "message": readErr.Error()}
		} else {
			// Cache the result if applicable: 60 seconds for static
			// resources (long TTLs like the former 24h meant e.g. a changed
			// hostname went unseen for a day), 5 seconds for network state,
			// which changes often.
			switch params.URI {
			case "devices://dmi", "devices://pci", "devices://usb", "kernel://modules",
				"os://release", "os://uname", "system://hostname":
				h.ResourceCache.Set(params.URI, content, mimeType, 60*time.Second)
			case "network://interfaces", "network://routes":
				h.ResourceCache.Set(params.URI, content, mimeType, 5*time.Second)
			}

			resp.Result = map[string]interface{}{
				"contents": []interface{}{
					map[string]interface{}{
						"uri":      params.URI,
						"mimeType": mimeType,
						"text":     content,
					},
				},
			}
		}
	} else {
		resp.Error = map[string]interface{}{"code": -32602, "message": "Invalid params"}
	}
}
