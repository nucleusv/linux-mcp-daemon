---
sidebar_position: 99
sidebar_label: 'Release Notes'
---

# Release Notes

What changed in each release, and what to do when upgrading. Every release, with its binaries, packages and the full commit list, is on [GitHub Releases](https://github.com/nucleusv/linux-mcp-daemon/releases).

<span id="unreleased" />

## 0.7.1

### Grant a range of argument values

Use [`system/execute`](./mcp-api/tools/system/execute#match-one-argument-with-a-regular-expression) to allow values such as `job-42` and `job-137` with one rule. Replace the variable argument in `mcp-sudo.yaml` with `{regex: 'job-[0-9]+'}`. MCPd checks the full value at that position. The executable, argument count, order and other literals still have to match a single sequence.

Existing literal lists keep their meaning. Upgrade the daemon before loading a pattern. Remove regex objects before downgrading to 0.7.0. The supported command list and root permissions stay the same.

### Try the Grafana OnCall demo

[OnCall Diagnostics](https://github.com/nucleusv/linux-mcp-daemon/tree/v0.7.1/oncall-diagnostics) includes a webhook receiver, evidence collection, English and Russian reports and Kubernetes manifests. Use the sample configuration in an isolated environment.

See the [Grafana OnCall integration](integrations/grafana-oncall/index.md) for the updated request flow, including the model’s follow-up checks and the reader’s access check. Browse the [50 debugging cases](examples/debugging-cases.mdx) for step-by-step recordings.

## 0.7.0

### Run a command with `system/execute`

Use [`system/execute`](./mcp-api/tools/system/execute.md) to run an approved executable as the account linked to the caller's token. For example, `linuxctl execute command /usr/bin/id -- --user` prints the caller's numeric user ID when the grant allows that exact invocation. MCPd checks the path and every argument in order before starting the worker.

### MCP clients and linuxctl

- Select [Streamable HTTP in linuxctl](./linuxctl/command-reference.md) with `--transport streamable-http`. Legacy SSE remains the default.
- MCP discovery describes what each tool or resource returns, how to select a view, and which calls need permissions or can change state. See [MCP API Overview](./mcp-api/overview.md).
- Use `linuxctl compress files` and `linuxctl decompress files` for gzip. The CLI uses `files/compress` and `files/decompress`. Scripts using `create files compressed --operation` still work. See [Compress a File](./mcp-api/tools/files/compress.md) and [Decompress a Gzip File](./mcp-api/tools/files/decompress.md).

### Network diagnostics

- Check whether a port accepts a connection with [TCP Connect](./mcp-api/tools/network/tcp-connect.md), or send echo requests with [ICMP Ping](./mcp-api/tools/network/icmp-ping.md). Existing `network/ping` calls still use TCP.
- Pass `--timings true` to [Curl](./mcp-api/tools/network/curl.md#measure-http-response-times) to get DNS, TCP, TLS, first-byte, and total time for every HTTP response, including redirects.
- Set a deadline for the whole [DNS lookup](./mcp-api/tools/network/nslookup.md) and filter [network connections](./mcp-api/tools/network/connections.md) by PID.
- Read a [TLS certificate](./mcp-api/tools/network/certificate.md) to check expiry, names, and trust, and inspect [firewall rules](./mcp-api/tools/network/firewall.md) visible to the worker.

### System and storage diagnostics

- Sample live [system activity](./mcp-api/tools/system/activity.md) and [disk I/O](./mcp-api/tools/disks/performance.md) over one or more intervals. Read CPU, memory, and I/O stalls with [System Pressure](./mcp-api/resources/System%20Pressure.md).
- Check [disk space and inode counts](./mcp-api/tools/disks/free.md), inspect [software RAID](./mcp-api/tools/disks/raid.md), and list LVM physical volumes, volume groups, and logical volumes with [LVM Physical Volumes](./mcp-api/tools/lvm/pvs.md), [LVM Volume Groups](./mcp-api/tools/lvm/vgs.md), and [LVM Logical Volumes](./mcp-api/tools/lvm/lvs.md).
- Find [deleted files that still occupy disk space](./mcp-api/tools/files/deleted-open.md) because a process keeps them open.
- Check [clock synchronization](./mcp-api/resources/Time%20Synchronization.md), [active login sessions](./mcp-api/tools/users/sessions.md), [available package updates](./mcp-api/tools/system/packages.md), and the [reboot-required marker](./mcp-api/resources/System%20Reboot%20Required.md).

### Linux Audit and process details

- Read [Linux Audit status](./mcp-api/resources/Linux%20Audit%20Status.md) and [active audit rules](./mcp-api/resources/Linux%20Audit%20Rules.md). Each resource needs its own grant. If the worker lacks `auditctl`, it reports how to install it.
- See which [AppArmor profiles and SELinux mode](./mcp-api/resources/Security%20Modules.md) the worker can read.
- Check a process's [open file descriptor count and limits](./mcp-api/resource-templates/Process%20File%20Descriptor%20Usage.md) or read its [environment names](./mcp-api/resource-templates/Process%20Environment%20Names.md) and [individual variables](./mcp-api/resource-templates/Process%20Environment%20Variable.md).

### Logs, files, and Docker

- Search [plain or gzip-compressed files](./mcp-api/tools/files/read.md) and get matching line numbers. Filter [journal messages](./mcp-api/tools/logs/journal-control.md) or [Docker logs](./mcp-api/tools/docker/logs.md) by literal text.
- Use `--regex` with Go regexp (RE2) to filter file lines, tar members, journal messages, and Docker logs. Use `--contains` for literal text.
- [Read files from a tar archive](./mcp-api/tools/files/archive-read.md) without extracting it, [create an archive](./mcp-api/tools/files/archive-create.md), or [extract files](./mcp-api/tools/files/archive-extract.md) into a new directory. Use `--format tar --compression gz` to create a compressed tar archive or require gzip when extracting it.
- Set `truncate: true` in [Update File](./mcp-api/tools/files/update.md) to empty a regular file while preserving its inode.
- [Docker Exec](./mcp-api/tools/docker/exec.md) uses one deadline for all Docker API calls in the operation. The daemon's worker limit also applies.

## 0.6.0

You can upgrade from 0.5.1 with your existing configuration.

### Streamable HTTP

A client can connect to `/mcp` over HTTPS and send JSON-RPC requests using Streamable HTTP. The endpoint shares the daemon's token and grant checks. Codex can connect with a bearer token in `config.toml`. The existing SSE and stdio transports remain available, and `linuxctl` continues to use SSE for network connections. See [AI Agent Configuration](./ai-agent-configuration.md).

### Disk and memory reporting

- `disks/free` excludes reserved free blocks from used space. It calculates usage percent from used bytes and the space available to ordinary users. JSON field names and units stay the same.
- `memory/usage` calculates used RAM as total RAM minus `MemAvailable`, as current versions of `free` do. When that field is missing or exceeds total RAM, mcpd estimates available memory from free memory, buffers, and reclaimable cache.

### Crontab commands in `linuxctl`

`explain crontabs` lists the read and write commands. `describe crontabs` requires an account name and reports a usage error before connecting if the name is missing. A plain `get crontabs` with no crontab prints a note on stderr and leaves stdout empty. `edit crontabs` keeps the edited file when a save is refused or cannot be confirmed. See [the crontab command reference](./linuxctl/command-reference.md#crontabs).

### Compatibility checks

A test now checks the published tool, resource, and template catalog against the daemon registry. The test includes the commands used to reach each entry from `linuxctl`.

### Documentation

The introduction, installation guide, configuration pages, and tool and resource reference use simpler language. The Tools page now includes links for common tasks. Search on the documentation site uses the pages for the version you are reading.

## 0.5.1

A bug-fix release; upgrading from 0.5.0 needs no changes to your configs.

### Fixed: `linuxctl exec docker <container> -- <command>`

In 0.5.0 this failed with `docker API returned 404: No such container: <command>`. The crontab work taught `linuxctl` to take a username as a positional word, and `docker/exec` also has an optional `user` argument ("run as this user inside the container"), so the container name was taken as the user and the first word of the command as the container. A required argument is now always filled first. The raw `docker/exec` tool and `linuxctl exec docker <container> --user root -- <command>` were not affected, and only 0.5.0 had the bug. See [`docker/exec`](./mcp-api/tools/docker/exec.md).

### Docs

Six warning, danger, caution and tip boxes (among them the one on [`cron/manage`](./mcp-api/tools/cron/manage.md)) showed as plain text with literal `:::` in the 0.5.0 documentation. They render as boxes now, and danger boxes have a matching muted red.

## 0.5.0

**One breaking change: the Docker resource templates were renamed.** Everything else in this release needs no changes to your configs.

:::warning[Known issue in 0.5.0, fixed in 0.5.1]
`linuxctl exec docker <container> -- <command>` fails in 0.5.0 with `docker API returned 404: No such container: <command>`: the container name is taken as `--user`. Upgrade to 0.5.1, or pass `--user` explicitly (`linuxctl exec docker <container> --user root -- <command>`). The raw `docker/exec` tool is not affected.
:::

### Breaking: Docker resource templates are prefixed with `docker-`

`container://`, `image://` and `volume://` are now `docker-container://`, `docker-image://` and `docker-volume://`. `docker-network://` already had the prefix, so all four now match, and the bare nouns stay free. **There are no aliases**: the old names are `unknown resource`, and a user whose `resources:` grant in `mcp-sudo.yaml` still lists them cannot read the new ones.

| 0.4.1 | 0.5.0 |
|---|---|
| `container://{name}/{view}` | `docker-container://{name}/{view}` |
| `image://{name}/inspect` | `docker-image://{name}/inspect` |
| `volume://{name}/inspect` | `docker-volume://{name}/inspect` |
| `docker-network://{name}/inspect` | unchanged |

Rename the keys under `resources:` in each user's grant. This command does it, then restart or reload the daemon (the `docker/inspect` grant under `tools:` does not change):

```bash
sed -i -E 's#^(\s+)(container|image|volume)://:#\1docker-\2://:#' /etc/mcpd/configs/mcp-sudo.yaml
systemctl restart mcpd        # or: linuxctl reload daemon
```

The keyword forms of `linuxctl` (`linuxctl get docker container web-1 status`) are unchanged; only the explicit `linuxctl resource <uri>` form and raw `resources/read` calls use the new names. See [Docker templates](./mcp-api/resource-templates/Docker%20Container%20Introspection.md) and [mcp-sudo.yaml](./configuration/mcp-sudo.md).

### New: crontabs - `cron/manage` and `crontab://`

Read, list and replace crontabs: `linuxctl get crontabs`, `linuxctl update crontabs --content "$(cat mycron.txt)"`, and `linuxctl edit crontabs`, which opens `$EDITOR` like `crontab -e` and refuses to save if the crontab changed in the meantime. The `crontab://{user}/text` and `/info` resource template reads the same data.

- **Your own crontab needs no grant.** Another account's needs `privileged: true` and a rule naming it in your `cron/manage` grant: `users: {deploy: {view: true, edit: true}}`. Rules name accounts one by one (no wildcards), `edit` implies `view`, and `root` can be viewed but never edited.
- **It runs as the target account**, through the `crontab` command, so `cron.allow` and `cron.deny` still apply and the syntax is checked by `crontab` itself. A stale `if_match` hash is refused.
- **Writing a crontab schedules commands as that user, and the job outlives the session and the token.** mcpd stores the text exactly as given and does not inspect it; the named `edit` rule is the only control. Every write is audit-logged (size, lines, hash, never the content). Read the [crontab risks](./configuration/permissions-and-risks.md#crontabs) before granting `edit`.

See [`cron/manage`](./mcp-api/tools/cron/manage.md) and [`crontab://`](./mcp-api/resource-templates/Crontab.md).

### New: `timers/list` - systemd timers

Lists the systemd timers of the host with the unit each starts, its schedule, next and last run, and last result. Read-only; `services/list` never showed them. See [`timers/list`](./mcp-api/tools/timers/list.md).

### New: MCP annotations on every tool

`tools/list` now carries `title`, `readOnlyHint`, `destructiveHint`, `idempotentHint` and `openWorldHint` for all 48 tools, so a client can decide what needs a confirmation.

### Changed: all tool descriptions rewritten

Every description now says what the tool is for, when to use a sibling instead, its side effects and grants, how parameters interact and what comes back. Several descriptions that overstated what a tool does were corrected.

### Image: `cron` included

The container image now has the `crontab` command, so `cron/manage` works in the Docker and Kubernetes deployments. Inside a container a call sees the container's own crontabs.

### Fixed

- `timers/list` reported the next run of monotonic timers (`OnBootSec=`, `OnUnitActiveSec=`) as `never`.
- The crontab worker resolves the target account in its own namespace: a master running in a container numbers accounts differently from the host.

### Docs

Real READMEs for every resource template, the [`docker/manage`](./mcp-api/tools/docker/manage.md) page lists all seven actions, and the [command reference](./linuxctl/command-reference.md) is in alphabetical order with `timers` and `crontabs` as their own sections.

## 0.4.1

Upgrading from 0.4.0 needs no changes to your configs.

### Changed: every tool is listed to every user

In 0.4.0 the `docker/*` tools and `daemon/reload-config` were listed in `tools/list` only for users whose grant allowed them. Now every tool is listed for everyone, and a call the user's grant does not allow fails with an error that names the missing grant, before anything reaches the Docker socket:

```text
user testuser is not authorized to run docker/exec: the Docker socket is root-owned, so every docker/* tool needs `allowed: true` in its grant in mcp-sudo.yaml ...
```

A wrong call no longer looks like a typo (`no read target ...`), and `get mcp-api tools`, `linuxctl` tab completion and any client's tool list show the same surface to every user. What a user may *do* is unchanged - it is still decided by [mcp-sudo.yaml](./configuration/mcp-sudo.md). The four Docker resource templates were already listed to everyone; the tools now match them.

### New: SSE keepalive

An idle `/sse` stream now gets a `: ping` comment line every 20 seconds (`server.sse_keepalive_seconds` in [`daemon.yaml`](./configuration/daemon.md), read at startup). Bridges such as `mcp-remote` - what Claude Desktop uses - drop a stream that is silent for 300 seconds, reconnect with a new session and lose the calls in flight, for example while the agent waits for a human's approval. Clients ignore comment lines, so nothing else changes. Open sessions still survive a config reload; only the sessions of removed users, or users whose token changed, are closed.

### Tests

`tests/test_linuxctl.sh` runs against any target - local k8s by default, a VPS stand through environment variables - and has a docker section.

## 0.4.0

Upgrading from 0.3.5 needs no changes: existing configs, tools and their output are the same. The new Docker tools are refused until you grant them in `mcp-sudo.yaml`, and a `docker/*` tool without its grant is not listed in `tools/list`. The four Docker resource templates (`container://`, `image://`, `volume://`, `docker-network://`) are listed for every user, but reading one is refused without its own `resources:` grant.

### New: Docker tools

Read and manage containers on the host through the Docker Engine API over its unix socket - no `docker` CLI, no new dependency. Docker must already be installed and running; mcpd never installs it.

| | |
|---|---|
| Read | [`docker/containers`](./mcp-api/tools/docker/containers.md), [`docker/images`](./mcp-api/tools/docker/images.md), [`docker/volumes`](./mcp-api/tools/docker/volumes.md), [`docker/networks`](./mcp-api/tools/docker/networks.md), [`docker/logs`](./mcp-api/tools/docker/logs.md) |
| One object | `container://{name}/{view}`, `image://{name}/inspect`, `volume://{name}/inspect`, `docker-network://{name}/inspect` |
| Act | [`docker/manage`](./mcp-api/tools/docker/manage.md) (start, stop, restart, kill, pause, unpause, remove), [`docker/exec`](./mcp-api/tools/docker/exec.md), [`docker/prune`](./mcp-api/tools/docker/prune.md) |

```bash
linuxctl get docker containers
linuxctl get docker network bridge
linuxctl restart docker web-1
linuxctl exec docker web-1 ls /usr/share/nginx/html
```

Every `docker/*` call runs as root (the socket is root-owned) and is refused without an explicit grant. The tools that name a container take a `containers:` list of name or ID globs - one list per tool, so `exec` can be narrower than `manage` - and `prune` takes a `prune:` list of the kinds it may reclaim; a grant with no list refuses everything. Details and examples: [mcp-sudo.yaml](./configuration/mcp-sudo.md).

### Fixed in `linuxctl`

- **`get docker <keyword> <name>` read the wrong thing.** `get docker network bridge` fell through to the group's default tool; it now reads that one object (also `container`, `volume`, `image`).
- **A wrong word is an error.** `linuxctl get docker networkz` printed the container list and exited 0; it now stops with `no read target "networkz" in group "docker"`, exit 1.
- **Extra words are reported.** `describe` and template `get` reads print `Warning: N extra argument(s) ignored: ...` instead of dropping them.
- **`--` ends flags.** `linuxctl exec docker web-1 -- echo hello` lost `echo` and ran `hello`; everything after `--` now reaches the container as-is.
- **Tab completion** for `get docker` offers `containers` and the `container` / `network` / `volume` / `image` keywords.

## 0.3.5

Upgrading from 0.3.4 needs no changes: configs, tools and their output are the same.

### New: stdio mode

`mcpd stdio` serves MCP over stdin/stdout, for clients that start a server as a local process - no daemon, no port, no token, no TLS:

```bash
claude mcp add linux -- mcpd stdio                                  # this machine
claude mcp add web1 -- ssh admin@web1 mcpd stdio                    # a remote server over SSH, no open port
claude mcp add app -- docker exec -i app mcpd stdio --user app      # inside a container
```

Tool calls run as the OS user who started mcpd and **never as root**: `privileged: true` is refused and `mcp-sudo.yaml` is not read. Started as root (`docker exec`, a catalog's build), mcpd requires `--user NAME` and runs each call as that account. When to use it and when the network daemon is the better fit: [Stdio mode](./configuration/stdio-mode.md).

### Fixed

- **Notifications are no longer answered.** A message without an `id` - `notifications/cancelled`, for example - used to get a `Method not found` reply with `id: null`. JSON-RPC forbids replying to a notification; over stdio a client would read it as an unexpected message.

### Elsewhere

- mcpd is listed in the official [MCP Registry](https://registry.modelcontextprotocol.io/v0/servers?search=io.github.nucleusv/linux-mcp-daemon) as `io.github.nucleusv/linux-mcp-daemon`, and on [Glama](https://glama.ai/mcp/servers/nucleusv/linux-mcp-daemon).
