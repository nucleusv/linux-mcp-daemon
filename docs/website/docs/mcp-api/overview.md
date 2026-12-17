---
sidebar_label: 'Overview'
sidebar_position: 1
---

# MCP API Overview

Use the MCP API to find tools and resources on a Linux host and send requests to mcpd. The examples in this reference show both the `linuxctl` command and the JSON-RPC message it sends.

## The two JSON-RPC methods you'll use most

| To | Send | Parameters |
|---|---|---|
| Run an operation, such as checking memory | `tools/call` | A tool `name` and its `arguments` |
| Read a named item, such as the host name | `resources/read` | A resource `uri` |

A resource template describes a URI with a parameter. For example, fill in the process ID and the kind of information you want before reading a process resource.

To see what the server offers, use `tools/list`, `resources/list`, and `resources/templates/list`. See [Protocol Methods](./protocol) for the message format and [Tools](/category/tools) for examples by task. Tool discovery lists available operations. Your token and grants determine which calls may succeed.

## Calling the API directly with curl

Use the endpoint that your server provides. Builds with Streamable HTTP accept JSON-RPC POSTs at `/mcp` and return the result on the same request, as JSON or SSE. With legacy SSE, open `/sse` first and send requests to the endpoint it returns. Current `linuxctl` and the raw examples on the tool and resource pages use legacy SSE.

For either transport, have the mcpd bearer token and a certificate the client trusts. The commands below use `--cacert mcpd.crt` for a generated self-signed certificate. See [AI Agent Configuration](../ai-agent-configuration) for other certificate setups.

### Streamable HTTP

On a build with `/mcp`, send `initialize` first and note the `protocolVersion` in the response. Set `MCP_TOKEN` to your token before running these curl examples.

```bash
curl --cacert mcpd.crt https://localhost:9091/mcp \
  -H "Authorization: Bearer $MCP_TOKEN" \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  --data '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"curl","version":"1"}}}'
```

Send `notifications/initialized`, then use the negotiated version in the headers of later requests. The notification returns HTTP 202 with no body. This example uses `2025-06-18`.

```bash
curl --cacert mcpd.crt https://localhost:9091/mcp \
  -H "Authorization: Bearer $MCP_TOKEN" \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -H 'MCP-Protocol-Version: 2025-06-18' \
  --data '{"jsonrpc":"2.0","method":"notifications/initialized"}'

curl --cacert mcpd.crt https://localhost:9091/mcp \
  -H "Authorization: Bearer $MCP_TOKEN" \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -H 'MCP-Protocol-Version: 2025-06-18' \
  --data '{"jsonrpc":"2.0","id":2,"method":"tools/list"}'
```

The response to the second POST contains the tool list and the ID `2`.

### Legacy SSE

In one terminal, open the stream and keep it running.

```bash
curl -N --cacert mcpd.crt -H "Authorization: Bearer $MCP_TOKEN" https://localhost:9091/sse
```

The first event gives you a URL path such as `/message?session_id=abc`. Use the exact path printed by your server. In another terminal with the same token, send the request.

```bash
curl --cacert mcpd.crt 'https://localhost:9091/message?session_id=<session-id>' \
  -H "Authorization: Bearer $MCP_TOKEN" \
  -H 'Content-Type: application/json' \
  --data '{"jsonrpc":"2.0","id":1,"method":"tools/list"}'
```

The POST returns HTTP 202. The response with ID `1` appears in the first terminal.

## Full Catalog

Use this list to look up a tool name, a resource URI, or the parameters in a resource template.

### Resources, by group

**system**
- [`os://uname`](./resources/OS Uname) - Reports kernel and node information.
- [`os://release`](./resources/OS Release) - Reports the distribution and version from `/etc/os-release`.
- [`system://hostname`](./resources/System Hostname) - Reports the system hostname.
- [`system://timezone`](./resources/System Timezone) - Reports the configured IANA time zone.
- [`system://locale`](./resources/System Locale) - Configured locale settings (LANG, LC_*).

**network**
- [`network://interfaces`](./resources/Network Interfaces) - Network interfaces, assigned IP addresses, and detailed RX/TX traffic statistics for all interfaces.
- [`network://routes`](./resources/Network Routes) - IPv4 Routing Table (/proc/net/route).

**devices**
- [`devices://usb`](./resources/USB Devices) - Connected USB devices (lsusb equivalent).
- [`devices://pci`](./resources/PCI Devices) - Connected PCI devices (lspci equivalent).
- [`devices://dmi`](./resources/DMI Hardware Info) - Desktop Management Interface info (lshw/hwinfo equivalent).

**kernel**
- [`kernel://modules`](./resources/Kernel Modules) - Loaded kernel drivers (lsmod equivalent).

### Tools, by group

**files**
- [`files/list`](./tools/files/list) - Lists one directory like `ls -l` (permissions, owner, size, dates, symlink targets; dotfiles with `all`).
- [`files/read`](./tools/files/read) - Reads a text file as raw text: by line range or byte range, default cap 10 KiB, binary refused.
- [`files/create`](./tools/files/create) - Writes a whole file (creates parents, replaces existing content; empty content only touches).
- [`files/update`](./tools/files/update) - Appends text to a file or replaces specified lines.
- [`files/find`](./tools/files/find) - Searches a directory tree by name, type, age or size (no result cap, so narrow it).
- [`files/filetype`](./tools/files/filetype) - Determines a file's MIME type natively (what `file -b --mime-type` answers).
- [`files/chmod`](./tools/files/chmod) - Changes permission bits (octal or symbolic); never follows symlinks.
- [`files/chown`](./tools/files/chown) - Changes owner and/or group; never follows symlinks.

**disks**
- [`disks/free`](./tools/disks/free) - Reports free and used space on the filesystem that contains a path.
- [`disks/usage`](./tools/disks/usage) - Measures the disk space used by a directory tree.
- [`disks/list`](./tools/disks/list) - Lists block devices and partitions.
- [`disks/mounts`](./tools/disks/mounts) - Lists mounted filesystems (device, mount point, type, options) - equivalent to `mount`/`findmnt`'s basic view.
- [`disks/performance`](./tools/disks/performance) - Reports I/O statistics for block devices.
- [`disks/health`](./tools/disks/health) - Reports SMART health data for a drive.
- [`disks/partitions`](./tools/disks/partitions) - Retrieves partition boundaries for a drive (start/size, in sectors and bytes), parsed natively from /sys/class/block - no fdisk dependency.

**processes**
- [`processes/list`](./tools/processes/list) - Lists running processes on the system.
- [`processes/top`](./tools/processes/top) - A `top -b -n 1` snapshot: load, tasks, CPU and memory header plus all of top's columns.
- [`processes/delete`](./tools/processes/delete) - Sends one signal (default SIGTERM) to one PID; does not verify the process exited.

**network**
- [`network/nslookup`](./tools/network/nslookup) - Resolves A, AAAA, CNAME, TXT, MX, NS records through the host's resolver.
- [`network/curl`](./tools/network/curl) - Fetches a URL from the server.
- [`network/arp`](./tools/network/arp) - Lists IPv4-to-MAC mappings in the ARP cache.
- [`network/ping`](./tools/network/ping) - Measure TCP reachability and latency to a host.
- [`network/connections`](./tools/network/connections) - TCP and UDP sockets with their owning processes, like `ss -tuanp`, read natively from /proc.
- [`network/trace-path`](./tools/network/trace-path) - Traces the network path to a host (equivalent to traceroute).

**cron**
- [`cron/manage`](./tools/cron/manage) - Reads, lists or replaces crontabs. Writing schedules commands as that user: read the [risks](../configuration/permissions-and-risks#crontabs) before granting it.

**timers**
- [`timers/list`](./tools/timers/list) - Lists systemd timers with the unit they start, schedule, and next and last run (read-only).

**memory**
- [`memory/usage`](./tools/memory/usage) - Reports memory and swap usage.

**system**
- [`services/manage`](./tools/services/manage) - Control systemd services (start, stop, restart, enable, disable).
- [`services/list`](./tools/services/list) - Lists systemd services with optional filtering.
- [`system/os-release`](./tools/system/os-release) - Retrieves Linux distribution and kernel version.
- [`system/packages`](./tools/system/packages) - Lists installed packages, auto-detecting the package manager (dpkg, apk; rpm-based systems aren't supported natively yet).

**logs**
- [`logs/journal-control`](./tools/logs/journal-control) - Queries the systemd journal (journalctl equivalent).
- [`logs/dmesg`](./tools/logs/dmesg) - Read the kernel ring buffer for hardware/driver logs.
- [`logs/logins`](./tools/logs/logins) - Lists login history (wraps `last`) or failed login attempts (`type: "failed"`, wraps `lastb`).

**kernel**
- [`kernel/system-control`](./tools/kernel/system-control) - Reads or writes kernel parameters (sysctl equivalent) at runtime.

**cpu**
- [`cpu/list`](./tools/cpu/list) - Lists logical CPUs from `/proc/cpuinfo` (raw fields, architecture-dependent).
- [`cpu/load-average`](./tools/cpu/load-average) - Retrieves system load averages (1m, 5m, 15m).

**users**
- [`users/list`](./tools/users/list) - Lists user accounts from /etc/passwd (uid, gid, home, shell, group memberships).

**auth**
- [`auth/sudo-rules`](./tools/auth/sudo-rules) - Shows your root grants and their restrictions.

**docker**
- [`docker/containers`](./tools/docker/containers) - Lists Docker containers with image, state, status and ports, read straight from the Engine API socket.
- [`docker/manage`](./tools/docker/manage) - Starts, stops, restarts, pauses, unpauses, kills, or removes a container.
- [`docker/logs`](./tools/docker/logs) - Reads recent logs from one container.
- [`docker/exec`](./tools/docker/exec) - Runs one command inside a running container and returns its stdout, stderr and exit code.
- [`docker/images`](./tools/docker/images) - Lists Docker images with tags, size and creation time. Read-only by construction: no pull, no build, no remove.
- [`docker/volumes`](./tools/docker/volumes) - Lists Docker volumes with driver, mountpoint and the containers currently mounting each.
- [`docker/networks`](./tools/docker/networks) - Lists Docker networks with driver, scope, subnet, gateway and the containers attached to each. Read-only by construction: no create, no remove, no connect.
- [`docker/prune`](./tools/docker/prune) - ⚠ Reclaims disk by deleting unused Docker objects: stopped containers, dangling images, anonymous volumes, unused networks, the build cache. Scoped by a `prune:` list of kinds, not by container name.

**daemon**
- [`daemon/reload-config`](./tools/daemon/reload-config) - Re-reads mcpd's config files and applies them without a restart (only for users granted it).

### Resource templates, by group

**files**
- [`file:///{path}`](./resource-templates/File Reader) - Reads a file the caller can access.

**devices**
- [`devices://{type}`](./resource-templates/Hardware Devices) - Hardware device metadata.

**network**
- [`network://interfaces/{name}`](./resource-templates/Network Interface Detail) - Detailed properties and RX/TX traffic statistics of a specific network interface.

**system**
- [`service://{name}/status`](./resource-templates/Service Status) - Exposes DBus service properties (ActiveState, LoadState, SubState).

**disks**
- [`disks://{name}/stats`](./resource-templates/Disk I-O Statistics) - Reports I/O counters for a block device.

**processes**
- [`process://{pid}/{target}`](./resource-templates/Process Introspection) - Reads process metadata from procfs.

**docker**
- [`docker-container://{name}/{view}`](./resource-templates/Docker Container Introspection) - One Docker container's own view of itself (status, inspect, stats, top).
- [`docker-image://{name}/inspect`](./resource-templates/Docker Image Inspect) - Full configuration of one Docker image (layers, env, entrypoint, labels, digests).
- [`docker-volume://{name}/inspect`](./resource-templates/Docker Volume Inspect) - Driver, mountpoint, options and labels of one Docker volume.
- [`crontab://{user}/{view}`](./resource-templates/Crontab) - A user's crontab as raw text or metadata (read-only; the same rules as `cron/manage`).
- [`docker-network://{name}/inspect`](./resource-templates/Docker Network Inspect) - IPAM, options, labels and every attached container's address and MAC for one Docker network. Prefixed on purpose: `network://` is the host's own networking.
