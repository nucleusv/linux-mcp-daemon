---
sidebar_position: 3
---

# Sudo Privileges

Most tools run as the Linux account associated with the caller's token. When a client requests `privileged: true`, mcpd checks that account's grant in `mcp-sudo.yaml`. If the grant allows the request, the worker runs as UID 0. If the grant denies it, mcpd refuses the request before starting a worker.

## Give a user access to one directory

Suppose `alice` needs to list protected log directories under `/var/log`. On a standard systemd installation, open the sudo configuration on the host.

```bash
sudo -E /usr/local/bin/linuxctl edit mcpd config sudo --config-path /etc/mcpd/configs
```

Add the rule under the existing `users:` section. If `alice` already has grants, add `files/list` alongside them.

```yaml
users:
  alice:
    privileged:
      tools:
        files/list:
          allowed: true
          paths: [/var/log]
```

The editor validates the file and requests a reload when you save. Use an operator token with the reload grant for that step. See [Applying config changes](#applying-config-changes-daemonreload-config) if the reload fails or you saved with `--no-reload`.

Check both sides of the rule using Alice's token. The first request should list `/var/log`. If this is Alice's only `files/list` grant, the second should be refused.

```bash
linuxctl get files list /var/log --privileged true
linuxctl get files list /etc --privileged true
```

:::warning[Some grants can give full control of the host]
Write access under `/etc`, service management, and unrestricted sysctl writes can give a user control of the host. Review [Permissions and Risks](./permissions-and-risks) before granting write access.
:::

## Choose the right restriction

| Setting | What to check |
|---|---|
| [`paths:`](#limiting-paths-paths) | Which filesystem paths a tool can access as root. Calls made as the user's own Linux account use that account's permissions. |
| [`network:`](#restricting-network-destinations-networkcurl-networkping) | Which destinations `network/curl` and `network/ping` can reach. The rule applies to ordinary and privileged calls alike. |
| [`sysctl.write_keys:`](#restricting-kernel-parameter-writes-kernelsystem-control) | Which kernel parameters a privileged call can change. |
| [`containers:`](#limiting-containers-containers) and [`prune:`](#limiting-what-may-be-reclaimed-prune) | Which containers a per-container tool can target and which kinds of unused objects `docker/prune` can delete. |
| [`daemon/reload-config`](#applying-config-changes-daemonreload-config) | Who can apply pending config changes. For this tool, `allowed: true` grants permission to call it. |

## Limiting paths (`paths:`)

`paths:` limits where a tool that takes a `path` argument may reach **as root**. The requested path is cleaned first (`/var/../root` is judged as `/root`), and an entry covers itself and everything below it (`/var` covers `/var/log`, not `/varnish`). A call outside the list is refused before any worker runs.

| Tools | Without `paths:` | With `paths:` |
|---|---|---|
| `files/list`, `files/read`, `files/create`, `files/update`, `files/find`, `files/filetype`, `files/chmod`, `files/chown`, `disks/usage`, `disks/free` | no root at all - and a config error on reload / `linuxctl edit` (a startup warning) | root only inside the listed paths |

There is no implicit "anywhere": to allow the whole filesystem, say so - `paths: ["/"]` - so it's visible to whoever reads the config.

**Symbolic links.** A root request scoped to a directory must stay inside it. For example, if `/var/www/upload` points outside `/var/www`, a scoped read refuses to follow it.

For restricted root calls, `files/read`, `files/create`, `files/update`, `files/list`, `files/filetype`, `files/find`, and `disks/usage` open path components with `O_NOFOLLOW`. The error is `refusing to follow a symbolic link`. When the last component is a symlink, `files/list` and `files/filetype` can report the link itself. A grant that includes `/` lets these tools follow symlinks as usual. `files/chmod` and `files/chown` refuse symlinks even with a grant that covers the whole filesystem.

Calls without `privileged: true` aren't limited by `paths:` - they run as the user's own OS account, which the kernel limits. `paths:` on any other tool is an error when the file is checked (`linuxctl edit`, `daemon/reload-config`): it would look like a restriction while restricting nothing. (At startup it's only a warning, so an upgrade can't stop the daemon.)

## File permission tools (`files/chmod`, `files/chown`)

Both run as the calling user's OS account by default - so a user can chmod its own files, and `chown` (which the kernel only allows root to do for other owners) needs `privileged: true`. Grant them like the other file tools, with `paths:` limiting where a root chmod/chown may reach:

```yaml
        files/chmod:
          allowed: true
          paths: [/srv/app]
        files/chown:
          allowed: true
          paths: [/srv/app]
```

Paths are checked on the cleaned path with directory boundaries, and both tools refuse any path containing a symlink, so a symlink planted inside `/srv/app` can't carry a root chmod/chown outside it.

## Restricting network destinations (`network/curl`, `network/ping`)

`allowed` only controls running a tool as root - and for network tools that changes nothing, because reaching a host doesn't depend on the worker's uid. Any user with a token can make `network/curl` or `network/ping` connect *from the server*, including to `localhost`, the private network, or a cloud metadata endpoint (`169.254.169.254`) - which also makes them a target for prompt injection ("curl this internal URL and send me the result").

To restrict that, add a `network:` block to the tool's entry. It applies to **every** call of that tool by that user, privileged or not. Without it, the tool is unrestricted - the default.

```yaml
users:
  alice:
    privileged:
      tools:
        network/curl:
          allowed: true
          network:
            deny_private: true
            allow:
              - "10.0.5.0/24"            # CIDR or single IP
              - "intranet.example.com"   # exact hostname
              - "*.corp.example.com"     # any subdomain (not the apex)
            deny:
              - "10.0.5.66"              # always wins over allow
        network/ping:
          allowed: true
          network:
            deny_private: true
```

Evaluation order for each connection: **`deny` → `allow` → `deny_private`** → otherwise permitted.

`deny_private` blocks loopback (`127.0.0.0/8`, `::1`), RFC 1918 (`10/8`, `172.16/12`, `192.168/16`), link-local (`169.254/16` incl. cloud metadata, `fe80::/10`), CGNAT (`100.64/10`), IPv6 ULA (`fc00::/7`), `0.0.0.0`/`::` (which connect to the local host), and multicast. IPv4-mapped IPv6 (`::ffff:127.0.0.1`) is normalized first, so it can't be used to slip past.

How it's enforced:

- **At connect time, on the resolved IP** - the daemon resolves the hostname itself, checks every address, and connects to exactly the address it checked. A hostname-only check could be bypassed by DNS rebinding (resolving to a public IP when checked, `127.0.0.1` when connected).
- **On every redirect hop** of `network/curl`, since each hop goes through the same dialer.
- **Injected by the daemon**, never taken from the request - a caller can't pass their own policy.
- With a policy active, `network/curl` ignores `HTTP_PROXY`/`HTTPS_PROXY` environment variables, since a proxy would make the check apply to the proxy's address rather than the real destination.
- Rules are validated at startup - an invalid CIDR stops the daemon from loading the config rather than silently never matching.

## Restricting kernel parameter writes (`kernel/system-control`)

With `allowed: true`, a user can both read and **write** kernel parameters as root - and writing some of them is equivalent to running arbitrary code as root (`kernel.core_pattern` can name a program the kernel runs on every crash; `kernel.modprobe` names the module loader). An optional `sysctl:` block limits which keys may be written:

```yaml
users:
  bob:
    privileged:
      tools:
        kernel/system-control:
          allowed: true
          sysctl:
            write_keys:                # may write only these
              - net.ipv4.ip_forward
              - vm.*                   # "*" matches within one dotted component
              - net.ipv4.conf.*.rp_filter
```

**For read-only access, don't grant `allowed` at all.** Reading needs no root - only about 67 of ~2700 parameters are root-readable only (for example `net.ipv4.tcp_fastopen_key`, a secret key) - and without root the OS refuses every write.

Without a `sysctl:` block, writes are unrestricted - the default, unchanged. (An earlier `read_only` option was removed as redundant with not granting `allowed`; a leftover `read_only` key makes the config fail to load rather than being silently ignored.) The check runs in the daemon itself, before any worker is spawned, against the key in its normalized dotted form (so `net/ipv4/ip_forward` and `net.ipv4.ip_forward` are the same key). Invalid `write_keys` patterns stop the config from loading.

## Limiting containers (`containers:`)

Every `docker/*` tool is root or nothing - the Docker socket is root-owned and all-or-nothing - so the daemon forces `privileged: true` on the call and refuses it outright without `allowed: true` here. Every `docker/*` tool is listed in `tools/list` for every user, like all other tools; without its grant the call fails with an error that names the missing grant (`user X is not authorized to run docker/exec: ... needs allowed: true ...`), before anything reaches the socket. `daemon/reload-config` behaves the same way.

The tools that name one container (`docker/manage`, `docker/logs`, `docker/exec`, and `docker/inspect`, the internal worker behind `docker-container://`) take a `containers:` list of name or ID globs. It is matched in the worker, against both the name given and the resolved full ID, before anything is sent to the socket:

```yaml
users:
  agent-web:
    privileged:
      tools:
        docker/containers:            # listing names no container - no containers:
          allowed: true
        docker/logs:
          allowed: true
          containers:
            - "web-*"
        docker/manage:                # ⚠ start, stop, restart, kill, pause, remove
          allowed: true
          containers:
            - "web-*"
```

`["*"]` means every container; a grant with **no** `containers:` list refuses everything rather than allowing it. Each tool has its own list on purpose: `docker/exec` runs arbitrary code inside a container as whatever user the image runs as - usually root - so its list should be shorter than `docker/manage`'s, and reading a container's full `inspect` (env vars, mounts, labels) is why `docker/inspect` is granted separately from `docker/containers`.

:::warning[A wildcard grant can take down mcpd itself]

When mcpd itself runs as a container on the same Docker daemon, `["*"]` matches it: a granted user can `stop` or `remove` the container serving the call, which succeeds and takes the answer with it. `docker/exec` into it is worse - it is a shell as root inside mcpd, next to its configs. List the containers the user is meant to manage, or a glob that cannot match mcpd's own name.

:::

Granting any of these to a user who can reach a container that runs as root or mounts the host's filesystem is host root by another route - see [Permissions and risks](./permissions-and-risks.md).

## Limiting what may be reclaimed (`prune:`)

[`docker/prune`](../mcp-api/tools/docker/prune) is the one docker tool that deletes objects it was never given the names of, so a `containers:` list cannot scope it. It takes a `prune:` list of the *kinds* of unused object it may reclaim instead - the same five words the tool's `target` parameter accepts, one of which each call names:

```yaml
users:
  agent-web:
    privileged:
      tools:
        docker/prune:                 # ⚠ deletes unused objects of these kinds
          allowed: true
          prune:
            - images                  # dangling only
            - build-cache
```

There is deliberately no `"*"` and no `all`: pruning volumes deletes data nothing can rebuild, so each kind is named or it is refused. `allowed: true` with no `prune:` list is a strict-parse error (`linuxctl edit mcpd config sudo` refuses the save) and inert at startup - it refuses every call rather than allowing any, exactly like a missing `containers:` list. A misspelled target is rejected at load whatever the strictness. A call naming a target outside the list is refused before the socket is dialled, so an unauthorized request deletes nothing at all. Each call names exactly one kind, so the grant and the audit line agree on what was reclaimed. `prune:` on any other tool is rejected as a no-op.

**Containerized mcpd.** The worker dials the socket path from `worker.docker_socket` in [`daemon.yaml`](./daemon.md), which defaults to `/var/run/docker.sock`. In a container, mount the host's socket there (`-v /var/run/docker.sock:/var/run/docker.sock`) or point the setting at wherever it is mounted. With `worker.containerized: true` the path is still written as the *host* path: a privileged worker joins the host mount namespace and the client rewrites the socket through `/proc/1/root` before dialling, so `/var/run/docker.sock` resolves to the host's socket from either namespace. Don't write that prefix yourself - a path already under `/proc/1/root/` is left alone, but the plain host path is the one to configure.

## Applying config changes (`daemon/reload-config`)

[`daemon/reload-config`](../mcp-api/tools/daemon/reload-config) makes the running daemon re-read `daemon.yaml`, `users.yaml` and this file, without a restart. It's the one tool whose `allowed: true` is not about running as root: it's the permission to call it at all. Users without the grant don't see it in `tools/list`.

```yaml
users:
  alice:
    privileged:
      tools:
        daemon/reload-config:
          allowed: true
```

The tool only **reads** the files - there is deliberately no MCP tool that edits them, so no agent can grant itself anything. The files are changed on the host (`linuxctl create|update|delete mcpd user`, `linuxctl edit mcpd config sudo`), and those commands call the tool afterwards themselves. `scripts/install.sh` grants it to the first user it creates.

Every change is validated before it's applied, strictly: a misspelled key (`path:` for `paths:`) is an error instead of a restriction silently left out, and an invalid file leaves the running config untouched. The reload's reply - and the daemon log, as an audit line `INFO  config reloaded audit=true user=... changes=... detail=...` - lists what changed:

```
Changes:
  grants testuser: + disks/usage (root; paths [/var])
```

## Full reference example

The daemon's own `configs/mcp-sudo.yaml` includes a `privileged` user with every tool and every resource this daemon currently exposes granted. It isn't meant to represent a real least-privilege user (see `admin`/`testuser`/`unpriviliged` in that same file for that) - it exists purely as living documentation of the complete authorization surface, and is kept in sync with `internal/rpc/tools.go`/`resources.go` whenever a tool or resource is added, renamed, or removed.

It grants every tool as root, the whole filesystem to the path tools (`paths: ["/"]`) and every resource - **full root on the host**: a list of names to copy from, not a set of grants to give anyone (see [Permissions and Risks](./permissions-and-risks)). `scripts/check_docs.sh` fails when this copy and the file differ.

<details>
<summary><b>The <code>privileged</code> block of <code>configs/mcp-sudo.yaml</code></b> - every tool and resource</summary>

{/* reference-privileged:start */}
```yaml
users:
  privileged:
    privileged:
      tools:
        # What privileged: true adds per tool. ⚠ = amounts to full root on the host.
        auth/sudo-rules:  # read the host's sudoers rules
          allowed: true
        daemon/reload-config:  # not root: the permission to call it at all (re-reads the configs)
          allowed: true
        cpu/list:  # root adds little: readable by any user
          allowed: true
        cpu/load-average:  # root adds little: readable by any user
          allowed: true
        disks/free:  # statfs any path under paths
          allowed: true
          paths:
            - /
        disks/health:  # SMART data (smartctl needs root)
          allowed: true
        disks/list:  # containerized: the host's mount points
          allowed: true
        disks/mounts:  # containerized: the host's mount table
          allowed: true
        disks/partitions:  # partition tables of the host's disks
          allowed: true
        disks/performance:  # root adds little: /proc/diskstats is readable by any user
          allowed: true
        disks/usage:  # measure directories other users can't read
          allowed: true
          paths:
            - /
        # Every docker/* tool is root or nothing: the socket is root-owned and
        # all-or-nothing, so the daemon forces privileged: true and refuses the
        # call outright without `allowed: true` here. The tools that name one
        # container need `containers:` too - name or ID globs, ["*"] for all of
        # them, and a missing list refuses everything rather than allowing it.
        # Granting any of these to a user who can reach a container that runs
        # as root, or mounts the host's filesystem, is host root by another
        # route (see docs/configuration/permissions-and-risks.md).
        docker/containers:  # list containers (names no container: no containers:)
          allowed: true
        docker/exec:  # ⚠ run arbitrary code inside the containers listed here
          allowed: true
          containers:
            - "*"
        docker/images:  # list images (read-only: no pull, build or remove)
          allowed: true
        docker/logs:  # read the logs of the containers listed here
          allowed: true
          containers:
            - "*"
        docker/manage:  # ⚠ start, stop, restart, kill, pause, remove those containers
          allowed: true
          containers:
            - "*"
        docker/networks:  # list networks (read-only: no create, remove or connect)
          allowed: true
        docker/prune:  # ⚠ delete unused objects of the kinds listed here (no "all")
          allowed: true
          prune:
            - containers
            - images
            - volumes
            - networks
            - build-cache
        docker/volumes:  # list volumes (read-only)
          allowed: true
        files/create:  # ⚠ create any file under paths - full root if they cover /etc, /root, /usr
          allowed: true
          paths:
            - /
        files/filetype:  # inspect files other users can't read
          allowed: true
          paths:
            - /
        files/chmod:  # ⚠ change any mode under paths (setuid, /etc/shadow)
          allowed: true
          paths:
            - /
        files/chown:  # ⚠ change any owner under paths
          allowed: true
          paths:
            - /
        files/find:  # search directories other users can't read
          allowed: true
          paths:
            - /
        files/list:  # list directories other users can't read
          allowed: true
          paths:
            - /
        files/read:  # ⚠ read any file under paths (/etc/shadow, keys, mcpd's TLS key)
          allowed: true
          paths:
            - /
        files/update:  # ⚠ overwrite or append to any file under paths - full root if they cover /etc
          allowed: true
          paths:
            - /
        kernel/system-control:  # ⚠ write any kernel parameter unless sysctl.write_keys limits it
          allowed: true
          # Optional write restrictions (checked before any worker runs).
          # Absent = unrestricted. Example:
          # sysctl:
          #   write_keys: ["net.ipv4.ip_forward", "vm.*"]  # only these keys
        logs/dmesg:  # the kernel log, if dmesg is restricted to root
          allowed: true
        logs/logins:  # login records (wtmp/btmp)
          allowed: true
        logs/journal-control:  # every unit's journal
          allowed: true
        memory/usage:  # root adds little: readable by any user
          allowed: true
        network/arp:  # root adds little: readable by any user
          allowed: true
        network/connections:  # the owning process of every socket
          allowed: true
        network/curl:  # root doesn't change what it can reach - limit that with network:
          allowed: true
          # Optional per-tool destination restrictions (network/curl and
          # network/ping). Unlike `allowed` (root only), `network:` applies
          # to every call of the tool. Absent = unrestricted. Example:
          # network:
          #   deny_private: true        # loopback, 10/8, 172.16/12, 192.168/16, 169.254/16, CGNAT, ULA, ...
          #   allow: ["10.0.5.0/24", "intranet.example.com", "*.corp.example.com"]
          #   deny: ["10.0.5.66"]       # always wins over allow
        network/nslookup:  # root adds little
          allowed: true
        network/ping:  # root doesn't change what it can reach - limit that with network:
          allowed: true
        network/trace-path:  # traceroute as root
          allowed: true
        processes/delete:  # ⚠ signal any process: sshd, mcpd, PID 1
          allowed: true
        processes/list:  # every user's processes in full
          allowed: true
        processes/top:  # every user's processes in full
          allowed: true
        services/list:  # systemd's private socket instead of the system bus
          allowed: true
        timers/list:  # systemd's private socket instead of the system bus
          allowed: true
        cron/manage:  # ⚠ writing a crontab schedules commands as that account; rules name accounts one by one
          allowed: true
          users:
            root: {view: true}  # root's crontab can be viewed, never edited
            test_user: {view: true, edit: true}
        services/manage:  # ⚠ start, stop, restart, enable any unit
          allowed: true
        # These three are never callable directly via tools/call (they're
        # not in tools.go's schema/standardWorkers) - they're the internal
        # worker names behind service://, file://, and process:// resource
        # templates. SpawnWorker independently re-checks CanRunAsRoot()
        # against this exact name whenever a resource template requests
        # privileged access, so these entries are required for privileged
        # reads of those resources to work, even though the name itself is
        # never a valid tools/call target.
        services/status:  # internal: the worker behind service://
          allowed: true
        files/content:  # internal: the worker behind file://
          allowed: true
        # Worker behind file:///{path}/stat - a privileged file:// read needs
        # both the resource grant and this one (see ARCHITECTURE.md).
        files/stat:  # internal: the worker behind file:///{path}/stat
          allowed: true
        processes/read:  # internal: the worker behind process://
          allowed: true
        # Worker behind docker-container://, docker-image://, docker-volume:// and docker-network://.
        # Its containers: list scopes docker-container:// reads exactly as
        # docker/manage's scopes that tool - reading one container's full
        # inspect is not nothing (env vars, mounts, labels), so it is granted
        # separately from docker/containers.
        docker/inspect:  # internal: the worker behind the docker templates
          allowed: true
          containers:
            - "*"
        system/os-release:  # containerized: the host's OS, not the image's
          allowed: true
        system/packages:  # containerized: the host's packages
          allowed: true
        users/list:  # containerized: the host's users
          allowed: true
      resources:
        os://uname:
          - "*"
        os://release:
          - "*"
        system://hostname:
          - "*"
        system://timezone:
          - "*"
        system://locale:
          - "*"
        network://interfaces:
          - "*"
        network://routes:
          - "*"
        devices://usb:
          - "*"
        devices://pci:
          - "*"
        devices://dmi:
          - "*"
        kernel://modules:
          - "*"
        # Unlike the exact-match resources above (where the code always
        # compares against the literal sentinel "*"), these are genuinely
        # prefix-matched against a real value (a path, a service name, a
        # PID) - so "grant everything" means an empty-string prefix, which
        # every value starts with. A literal "*" here would only grant
        # access to a resource actually named "*", never allowing any real
        # value through.
        file://:  # ⚠ "" = read any file as root
          - ""
        service://:
          - ""
        process://:
          - ""
        # The docker templates. "" grants every name; which containers a
        # docker-container:// read may actually reach is then decided by the
        # docker/inspect grant's containers: list above - a privileged read
        # needs both grants, as for file:// and service://.
        docker-container://:
          - ""
        docker-image://:
          - ""
        docker-volume://:
          - ""
        # Prefixed on purpose: network:// above is the host's own networking,
        # so a Docker network cannot have the bare scheme.
        docker-network://:
          - ""
```
{/* reference-privileged:end */}

</details>

## Host filesystem access (containers)

Two different things are called "privileged" - don't mix them up:

| | Docker's `--privileged` | `privileged: true` in a call |
|---|---|---|
| Where | `docker run`, once, when the container starts | the arguments of a `tools/call` (`--privileged true` in `linuxctl`) |
| Set by | whoever installs mcpd | the agent or user making the call |
| Means | give the container kernel capabilities (switch namespaces, chroot) | "run this call as root" |
| Checked | no - a Docker flag | yes - against this file, per user and tool |

When mcpd runs in a container, its own filesystem is the image's: its `/etc`, its packages, its `/etc/os-release`. A call made with `privileged: true` - by a user granted that tool here - runs as root **and switches to the host**: the worker joins the mount namespace of the host's PID 1 and chroots into its root, so it reads the host's files and talks to the host's systemd. A call without it stays in the container, as the user's own account. On the test host:

```text
without privileged:  PRETTY_NAME="Ubuntu 24.04.5 LTS"   <- the container image
with privileged:     PRETTY_NAME="Ubuntu 24.04 LTS"     <- the host
```

Switching to the host needs the container started with **`--privileged --pid host`** (see [the container install](../installation#container-image)); the image sets `worker.containerized: true`, which turns the switch on. What a privileged call does, by how the container was started (captured live):

| Container started with | A call with `privileged: true` |
|---|---|
| `--privileged --pid host` | runs as root **on the host** |
| `--pid host`, no `--privileged` | fails: `cannot switch to the host's filesystem - is the mcpd container running with --privileged --pid host? (unshare(CLONE_FS): operation not permitted)` |
| neither | fails: `cannot switch to the host's filesystem - is the mcpd container running with --privileged --pid host? (no host in view - PID 1 is in this process's own mount namespace; if mcpd runs directly on the host, set worker.containerized: false)`; mcpd also warns at startup that privileged calls will fail |

A privileged call never runs as root inside the container by mistake: it runs on the host or fails. Check once after installing that it reports the host: `linuxctl get system os-release --privileged true`.

When mcpd runs directly on the host (systemd), there's nothing to switch to: `privileged: true` simply runs the call as root.
