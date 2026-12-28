---
sidebar_position: 3
---

# Sudo Privileges

Most tools run as the Linux account linked to the caller's token. Use `mcp-sudo.yaml` to grant an account permission to run a specific tool as root. When a client sends `privileged: true`, mcpd checks the grant before starting a worker. It refuses the request if the grant is missing or the request falls outside the grant.

## Give a user access to one directory

Suppose Alice needs to list protected directories under `/var/log`. On a standard systemd installation, open the sudo configuration on the server.

```bash
sudo -E /usr/local/bin/linuxctl edit mcpd config sudo --config-path /etc/mcpd/configs
```

Add this entry under `users:`. If Alice already has an entry, add `files/list` under her existing `privileged.tools` section.

```yaml
users:
  alice:
    privileged:
      tools:
        files/list:
          allowed: true
          paths: [/var/log]
```

On save, the editor validates the file and tries to reload the running configuration. Use an operator token with the reload grant. If the reload fails or you use `--no-reload`, follow [Applying config changes](#applying-config-changes-daemonreload-config).

Then run these commands with Alice's token. The first should list `/var/log`. With only the grant above, the second should return a permission error.

```bash
linuxctl get files list /var/log --privileged true
linuxctl get files list /etc --privileged true
```

:::warning[Some grants can give full control of the host]
Write access under `/etc`, service management, and unrestricted sysctl writes can give a user control of the host. Read [Permissions and Risks](./permissions-and-risks) before granting write access.
:::

## Choose the right restriction

| To limit access to | Use |
|---|---|
| Files and directories a tool can access as root | [`paths:`](#limiting-paths-paths) |
| Destinations for HTTP requests, TCP and ICMP probes, and TLS certificate checks | [`network:`](#restricting-network-destinations-networkcurl-networkping) |
| Kernel parameters a user can change | [`sysctl.write_keys:`](#restricting-kernel-parameter-writes-kernelsystem-control) |
| Containers a tool can act on | [`containers:`](#limiting-containers-containers) |
| Types of unused Docker objects a user can remove | [`prune:`](#limiting-what-may-be-reclaimed-prune) |
| Who can apply changes to the running daemon | [`daemon/reload-config`](#applying-config-changes-daemonreload-config) |

## Limiting paths (`paths:`)

A path entry covers the path itself and its children. For example, `/var` covers `/var/log` and leaves `/varnish` outside the grant. mcpd cleans the requested path before checking it, so `/var/../root` is checked as `/root`.

A root grant for any of the following tools needs a `paths:` list.

| Group | Tools |
|---|---|
| Files | `files/list`, `files/read`, `files/create`, `files/update`, `files/find`, `files/filetype`, `files/chmod`, `files/chown` |
| Disks | `disks/usage`, `disks/free` |

A missing list denies root access. The editor and config reload reject the grant, and startup logs a warning. They also flag `paths:` on tools outside this table. Use `paths: ["/"]` only when the tool needs access to the whole filesystem.

The list applies to root calls. Ordinary calls use the permissions of the caller's Linux account.

### Symbolic links

For a restricted root call, `files/read`, `files/create`, `files/update`, `files/list`, `files/filetype`, `files/find`, and `disks/usage` open each path component with `O_NOFOLLOW`. If a path requires following a symbolic link, mcpd refuses it. `files/list` and `files/filetype` can still report a link at the end of a path.

A grant that includes `/` lets those tools follow links as usual. `files/chmod` and `files/chown` refuse paths containing symbolic links even with a grant that covers the whole filesystem.

## File permission tools (`files/chmod`, `files/chown`)

A user can change the mode of a file they own when Linux permits it. To change a file's owner, grant `files/chown` and use `privileged: true`. This example limits privileged mode and owner changes to `/srv/app`.

```yaml
        files/chmod:
          allowed: true
          paths: [/srv/app]
        files/chown:
          allowed: true
          paths: [/srv/app]
```

## Restricting network destinations (`network/curl`, `network/ping`)

These tools connect from the machine running the worker. Without a `network:` policy, a caller can ask them to reach local and private addresses, including cloud metadata addresses. Set a policy for each user and tool you want to restrict. It applies to ordinary and privileged calls. You can set this policy without granting root access.

`network/tcp-connect` and `network/icmp-ping` use their own policy when defined. Otherwise, both use the user's policy for `network/ping`. For `network/certificate`, the first configured policy in this order applies: `network/certificate`, `network/curl`, `network/tcp-connect`, then `network/ping`.

`network/nslookup` and `network/trace-path` send network traffic using the system resolver and the host's `traceroute`, respectively. Their destinations are outside the scope of this setting.

```yaml
users:
  alice:
    privileged:
      tools:
        network/curl:
          network:
            deny_private: true
            allow:
              - "10.0.5.0/24"
              - "intranet.example.com"
              - "*.corp.example.com"
            deny:
              - "10.0.5.66"
        network/ping:
          network:
            deny_private: true
```

mcpd checks `deny` first, then `allow`, then `deny_private`. If no rule matches, it permits the destination. In this example, `network/curl` can reach `10.0.5.20`, and the explicit denial blocks `10.0.5.66`. A pattern such as `*.corp.example.com` covers subdomains.

`deny_private` blocks loopback, private IPv4 addresses, unique local IPv6 addresses, link-local, shared carrier ranges, unspecified addresses, addresses in `0.0.0.0/8`, and multicast. IPv4-mapped IPv6 addresses are checked as IPv4 addresses.

The network worker checks the resolved address before connecting. It repeats the check for each HTTP redirect. With a policy active, `network/curl` ignores HTTP proxy environment variables so the policy can apply to the actual destination. mcpd rejects invalid entries, such as a malformed CIDR range, when loading the policy.

## Restricting kernel parameter writes (`kernel/system-control`)

Use `sysctl.write_keys` to list the kernel parameters a user may change as root. In this example Bob can write `net.ipv4.ip_forward` and the matching `rp_filter` keys.

```yaml
users:
  bob:
    privileged:
      tools:
        kernel/system-control:
          allowed: true
          sysctl:
            write_keys:
              - net.ipv4.ip_forward
              - net.ipv4.conf.*.rp_filter
```

A wildcard matches within one dotted component. mcpd normalizes keys before checking the list, so `net/ipv4/ip_forward` and `net.ipv4.ip_forward` match the same entry. An invalid pattern prevents the config from loading.

For ordinary reads, omit the grant and let Linux enforce the account's read permissions. The older `read_only` setting is invalid. If you grant root access and omit the `sysctl:` block, the grant adds no limit on writes. Changes to some parameters can give full control of the host.

## Limiting containers (`containers:`)

All users can see Docker tools in `tools/list`. Each Docker tool needs its own `allowed: true` grant. Without that grant, mcpd rejects the call before contacting Docker. For an allowed call, the worker runs as root.

Use `containers:` for tools that target one container. The worker resolves the requested container and checks its name and full ID against the list. The rule applies to `docker/logs`, `docker/manage`, `docker/exec`, and the internal `docker/inspect` tool used by `docker-container://` resources.

This example lets `agent-web` list containers and read logs from containers whose names start with `web-`.

```yaml
users:
  agent-web:
    privileged:
      tools:
        docker/containers:
          allowed: true
        docker/logs:
          allowed: true
          containers: ["web-*"]
```

If these containers exist, the first command should return logs and the second should be refused. Use the `agent-web` token for both commands.

```bash
linuxctl get docker logs web-api --lines 10
linuxctl get docker logs db-primary --lines 10
```

A missing list denies access to all containers for that tool. `containers: ["*"]` covers every container, including mcpd's own container if it uses the same Docker daemon. Give `docker/manage` and `docker/exec` separate, narrow lists. An exec grant can let a user run commands inside the container, and an inspect grant can expose details such as environment variables and mounts. See [Permissions and Risks](./permissions-and-risks) for the effect of host mounts and other sensitive container settings.

## Limiting what may be reclaimed (`prune:`)

Use `prune:` to allow specific categories of unused objects. In this example, `agent-web` may remove dangling images and unused build cache. A request to prune volumes is refused before mcpd contacts Docker.

```yaml
users:
  agent-web:
    privileged:
      tools:
        docker/prune:
          allowed: true
          prune: [images, build-cache]
```

Each call names one [prune target](../mcp-api/tools/docker/prune). List each target explicitly. Wildcards and `all` are invalid. If `allowed: true` has an empty list, the editor and config reload reject the grant, and a daemon started with that grant refuses all prune requests.

### Docker socket path

Set `worker.docker_socket` in [`daemon.yaml`](./daemon.md) if the socket is at a different path. Its default is `/var/run/docker.sock`. For a container that uses a mounted socket, mount it at the configured path. With `worker.containerized: true`, specify the host path. mcpd handles the `/proc/1/root` prefix when it needs it.

## Applying config changes (`daemon/reload-config`)

Run `linuxctl reload daemon` to apply changes to a running daemon. The caller needs this grant.

```yaml
users:
  alice:
    privileged:
      tools:
        daemon/reload-config:
          allowed: true
```

This grant permits a reload. The daemon handles it without a root worker. Edit the files on the host with `linuxctl` and use the reload command when you need to apply the saved changes separately.

The daemon validates `daemon.yaml`, `users.yaml`, and `mcp-sudo.yaml` before applying changes. For example, if you type `path:` instead of `paths:`, the reload fails and the old configuration stays active. On success, the response and the audit log list the changes.

```text
Changes:
  grants testuser: + disks/usage (root; paths [/var])
```

See [`daemon/reload-config`](../mcp-api/tools/daemon/reload-config) for settings that still require a restart.

## Match command arguments

For `system/execute`, grant each executable by absolute path. Each inner `args` list describes one complete invocation. A string matches literally. Starting in 0.7.1, a `regex` object matches the entire argument at that position. See [both YAML formats and the examples](../mcp-api/tools/system/execute#match-one-argument-with-a-regular-expression).

## Full reference example

Use the `privileged` example in `configs/mcp-sudo.yaml` to look up grant names and settings. It includes every tool and resource, and access to the whole filesystem for path tools. Copy only the entries your user needs.

<details>
<summary>Complete grant reference</summary>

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
        files/deleted-open:  # inspect visible descriptors across a whole filesystem
          allowed: true
          paths:
            - /
        files/compress:
          allowed: true
          paths:
            - /
        files/decompress:
          allowed: true
          paths:
            - /
        files/archive-extract:
          allowed: true
          paths:
            - /
        files/archive-create:
          allowed: true
          paths:
            - /
        files/archive-read:
          allowed: true
          paths:
            - /
        disks/raid:
          allowed: true
        lvm/pvs:
          allowed: true
        lvm/vgs:
          allowed: true
        lvm/lvs:
          allowed: true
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
        network/firewall:
          allowed: true
        system/execute:
          allowed: true
          executables:
            /usr/bin/id:
              args: [["--user"]]
            /usr/sbin/nft:
              args: [["-j", "list", "ruleset"]]
        network/arp:  # root adds little: readable by any user
          allowed: true
        network/connections:  # the owning process of every socket
          allowed: true
        network/curl:  # root doesn't change what it can reach - limit that with network:
          allowed: true
          # Optional per-tool destination restrictions. Unlike `allowed`
          # (root only), `network:` applies
          # to every call of the tool. Absent = unrestricted. Example:
          # network:
          #   deny_private: true        # loopback, 10/8, 172.16/12, 192.168/16, 169.254/16, CGNAT, ULA, ...
          #   allow: ["10.0.5.0/24", "intranet.example.com", "*.corp.example.com"]
          #   deny: ["10.0.5.66"]       # always wins over allow
        network/nslookup:  # root adds little
          allowed: true
        network/ping:  # root doesn't change what it can reach - limit that with network:
          allowed: true
        network/certificate:  # falls back to network/curl, network/tcp-connect, network/ping
          allowed: true
        network/tcp-connect:  # uses network/ping policy when none is set here
          allowed: true
        network/icmp-ping:  # uses network/ping policy when none is set here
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
        system/activity:
          allowed: true
        system/packages:  # containerized: the host's packages
          allowed: true
        users/sessions:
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
        security://modules:
          - "*"
        security://audit/status:
          - "*"
        security://audit/rules:
          - "*"
        system://time-sync:
          - "*"
        system://reboot-required:
          - "*"
        system://pressure:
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

Docker's `--privileged` flag applies when you start a container. MCP's `privileged: true` applies to one tool call and requires a grant for that user and tool.

When mcpd runs directly on Linux, an allowed privileged call runs as root on that host. With the [container installation](../installation#container-image), `worker.containerized: true` tells a privileged worker to enter the host's mount namespace and use the host filesystem. An ordinary call stays in the container.

The host switch needs both `--privileged` and `--pid host`. With host switching enabled, a privileged call fails if the worker cannot enter the host. For example, a container started with `--pid host` alone can fail with `unshare(CLONE_FS): operation not permitted`.

To check which filesystem the worker sees, compare these calls using an account with the required grant.

```bash
linuxctl get system os-release
linuxctl get system os-release --privileged true
```

On the test stand, the first reported the container's Ubuntu version, and the second reported the host's.

```text
Container  PRETTY_NAME="Ubuntu 24.04.5 LTS"
Host       PRETTY_NAME="Ubuntu 24.04 LTS"
```
