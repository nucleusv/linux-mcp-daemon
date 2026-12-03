<div align="center">

![mcpd: a penguin in sunglasses](https://raw.githubusercontent.com/nucleusv/linux-mcp-daemon/main/docs/imgs/mcpd-badge-256.png)

</div>

# Linux MCP Daemon

[![Docs](https://img.shields.io/badge/docs-nucleusv.github.io-blue)](https://nucleusv.github.io/linux-mcp-daemon/)
[![Release](https://img.shields.io/github/v/release/nucleusv/linux-mcp-daemon)](https://github.com/nucleusv/linux-mcp-daemon/releases)
[![License](https://img.shields.io/badge/license-Apache%202.0-blue)](LICENSE)
[![Linux MCP daemon MCP server – quality and maintenance score on Glama](https://glama.ai/mcp/servers/nucleusv/linux-mcp-daemon/badges/score.svg)](https://glama.ai/mcp/servers/nucleusv/linux-mcp-daemon)
[![Linux MCP daemon (mcpd) on mcprush](https://mcprush.com/badge/linux-mcp-daemon-mcpd/score.svg)](https://mcprush.com/to/linux-mcp-daemon-mcpd?ref=badge)

`mcpd` is an MCP server, written in Go, that gives AI agents typed, permission-controlled access to a Linux host instead of a shell.

It is kernel-first: it reads `/proc`, `/sys` and systemd over D-Bus natively and needs only a handful of Go libraries. A few tools call host programs (such as `journalctl`, `crontab` or `smartctl`) where a native version isn't practical.

Agents connect over HTTPS (Server-Sent Events and JSON-RPC, port 9091, with a self-signed certificate generated on first start), or start `mcpd stdio` as a local process.

## Why

An AI agent that helps run a server needs to see it - load, memory, disks, processes, services, logs, the network - and sometimes to act on it. The usual way is an SSH shell, and a shell is everything at once: any command, any file the account can reach, with `sudo` all of root, and hard to tell afterwards what was done. `mcpd` gives the agent typed tools instead of a shell:

- **Diagnose without a shell.** "Why is the site slow?" - `processes/top`, `memory/usage`, `disks/usage`, `logs/journal-control`, `logs/dmesg`, `network/connections`, `services/list`, `timers/list` answer it, with structured output (`json`/`yaml`) the agent doesn't have to scrape from `top` or `df`.
- **Root per tool, not per session.** A user runs every tool as its own OS account; root is granted per tool in `mcp-sudo.yaml` and limited by paths, network destinations and sysctl keys - "may read `/var/log` as root and restart services" rather than "is root".
- **One agent, one account, one token.** Each agent gets its own user, and every call is logged with the user, tool, arguments (secrets redacted) and result - an audit trail of what the agent did.
- **Destructive calls are labelled.** Every tool carries MCP annotations (`readOnlyHint`, `destructiveHint`, ...), so a client can decide what needs a confirmation.
- **Rate-limited, with hashed tokens.** Calls are limited per user, and bearer tokens are stored salted and hashed.
- **Small and self-contained.** One static Go binary, reading `/proc`, `/sys` and systemd over D-Bus itself; it runs on a bare host, in Docker or in Kubernetes, and `linuxctl` gives people the same tools as a kubectl-like CLI.

> **Grant carefully.** A root grant is root for an agent that follows instructions found in what it reads. Some grants that look narrow are full root (writes to `/etc`, `services/manage`, sysctl writes). Read [Permissions and Risks](https://nucleusv.github.io/linux-mcp-daemon/configuration/permissions-and-risks) before granting anything.

## What it covers

48 tools, plus resources and resource templates for reading by URI. Full reference: [MCP API docs](https://nucleusv.github.io/linux-mcp-daemon/mcp-api/overview).

| Group | Tools | What for |
|---|---|---|
| `files` | 8 | list, read, find, write, permissions |
| `disks` | 7 | space, mounts, partitions, I/O, SMART health |
| `docker` | 8 | containers, images, volumes, networks, logs, exec, lifecycle, prune |
| `network` | 6 | connections, DNS, ping, HTTP, ARP, route tracing |
| `logs` | 3 | journal, kernel ring buffer, logins |
| `processes` | 3 | list, top, signal |
| `services`, `timers`, `cron` | 4 | systemd services and timers, crontabs |
| `system`, `cpu`, `memory`, `kernel` | 6 | OS release, packages, load, memory, sysctl |
| `users`, `auth`, `daemon` | 3 | accounts, your own grants, config reload |

## Get started

### Try it with no daemon

With `mcpd` on the machine, an MCP client can start it as a process - no port, token or TLS. Calls run as your own OS user, never as root:

```bash
claude mcp add linux -- mcpd stdio                       # this machine
claude mcp add web1 -- ssh admin@web1 mcpd stdio         # a remote server, over SSH
```

More in [Stdio mode](https://nucleusv.github.io/linux-mcp-daemon/configuration/stdio-mode).

### Install on Linux (systemd)

```bash
curl -fsSL https://raw.githubusercontent.com/nucleusv/linux-mcp-daemon/main/scripts/install.sh | sudo bash
```

Needs `sudo` and `curl` on an amd64/arm64 host (in a bare `ubuntu`/`debian` container: `apt update && apt install -y curl ca-certificates`, then pipe to `bash` as root). This downloads the latest release for your architecture (amd64/arm64), **verifies its sha256 checksum**, installs `mcpd` and `linuxctl` to `/usr/local/bin`, writes clean configs to `/etc/mcpd/configs` (no default users or tokens), creates a first user `mcp` and **prints its token once**, and starts the `mcpd` systemd service. Then:

```bash
export MCP_SERVER=https://127.0.0.1:9091
export MCP_TLS_FINGERPRINT=<printed by the installer>
export MCP_TOKEN=<token printed by the installer>
linuxctl get system os-release
linuxctl get processes top
```

- **Upgrade:** run the same command again - configs are kept, the service restarts only if `mcpd` changed. Notes per version: [Upgrading](https://nucleusv.github.io/linux-mcp-daemon/installation/#upgrading).
- **Pin a version / name the user:** `... | sudo bash -s -- --version vX.Y.Z --user alice`
- **More users:** each needs an OS account of the same name - see [Adding more users](https://nucleusv.github.io/linux-mcp-daemon/installation/#adding-more-users).
- **Uninstall:** `... | sudo bash -s -- --uninstall` (add `--purge` to delete `/etc/mcpd`; the `mcp` OS account stays - `sudo userdel -r mcp`)
- **Packages:** `.deb` and `.rpm` for amd64/arm64 on every [release](https://github.com/nucleusv/linux-mcp-daemon/releases) - `sudo apt install ./linux-mcp-daemon_<version>_amd64.deb` or `sudo dnf install ./linux-mcp-daemon-<version>-1.x86_64.rpm`, then the [next steps](https://nucleusv.github.io/linux-mcp-daemon/installation/#packages-deb-rpm) it prints.
- **Container image:** `ghcr.io/nucleusv/linux-mcp-daemon` (amd64/arm64) - setup steps in the [installation docs](https://nucleusv.github.io/linux-mcp-daemon/installation/).
- **macOS (CLI only):** the same script installs just `linuxctl` - `curl -fsSL .../install.sh | bash -s -- --bin-dir ~/.local/bin`, then `export PATH="$HOME/.local/bin:$PATH"` (not on macOS's default PATH) - to drive a remote mcpd.

> mcpd listens on all interfaces over **TLS** (a self-signed certificate it creates on first start; clients pin its fingerprint). Plain HTTP is off by default - bearer tokens would travel in clear text. Root access for tools is granted per user and per tool in `mcp-sudo.yaml`.

Full guide: [Installation](https://nucleusv.github.io/linux-mcp-daemon/installation/) · [mcp-sudo.yaml](https://nucleusv.github.io/linux-mcp-daemon/configuration/mcp-sudo/)

## Connect an AI agent

Copy the daemon's certificate to the machine the agent runs on, then add the server (Claude Code shown):

```bash
scp root@my-host:/etc/mcpd/configs/tls/mcpd.crt ~/.config/mcpd/my-host.crt
export NODE_EXTRA_CA_CERTS=~/.config/mcpd/my-host.crt    # also needed whenever you launch claude
claude mcp add --transport sse linux-my-host https://my-host:9091/sse \
  --header "Authorization: Bearer <token>"
```

Claude Desktop, other clients and CA-signed certificates: [Connect an AI agent](https://nucleusv.github.io/linux-mcp-daemon/ai-agent-configuration/).

## Usage with `linuxctl`

`linuxctl` is a kubectl-like CLI over the same tools: `linuxctl <verb> <group> [keyword] [args]`. It discovers tools and resources from the running daemon, so a new server-side tool works with no client change. Full reference: [linuxctl docs](https://nucleusv.github.io/linux-mcp-daemon/linuxctl/overview) or `man linuxctl`.

```bash
linuxctl ping

# files and disks
linuxctl get files list /var/log --output table
linuxctl get files /etc/hosts
linuxctl get disks partitions vda --output json
linuxctl get disks free / --privileged true            # needs a root rule in mcp-sudo.yaml

# processes, logs, timers
linuxctl get processes --sort_by mem --limit 5
linuxctl describe processes 1234
linuxctl get logs journal --unit kubelet.service --boot true --privileged true
linuxctl get timers --pattern "apt*"

# changes
linuxctl restart system services nginx.service --privileged true
linuxctl update kernel sysctl net.ipv4.ip_forward 1 --privileged true

# by literal name or URI
linuxctl tool files/list --path /tmp
linuxctl resource os://uname
linuxctl get mcp-api tools                             # also: info, resources, prompts
```

### Docker

Talks to the Docker Engine API over its socket - no `docker` CLI needed. Every `docker/*` tool needs its own grant in `mcp-sudo.yaml`; the ones that name a container also need a `containers:` list, so an agent only touches the containers you list.

```bash
linuxctl get docker containers --all true          # running and stopped
linuxctl get docker images
linuxctl get docker network bridge                 # one network's full configuration
linuxctl get docker container web-1 status         # state, health, uptime, limits
linuxctl resource docker-container://web-1/stats   # also docker-image://, docker-volume://, docker-network://
linuxctl get docker logs web-1 --lines 50

# needs docker/manage and docker/exec grants that list web-1
linuxctl restart docker web-1
linuxctl exec docker web-1 ls /usr/share/nginx/html
linuxctl exec docker web-1 -- ls --color /etc      # after `--` everything goes to the container as-is
```

### Crontabs

Read, list and replace crontabs with the `crontab` command's own rules (`cron.allow`/`cron.deny` still apply). **Writing a crontab schedules commands as that user, and the job survives the end of the session and the revocation of the token** - read the [crontab risks](https://nucleusv.github.io/linux-mcp-daemon/configuration/permissions-and-risks#crontabs) before you grant it.

```bash
linuxctl get crontabs                                  # my own crontab, exactly as `crontab -l` prints it
linuxctl update crontabs --content "$(cat mycron.txt)" # replace my whole crontab
linuxctl edit crontabs                                 # open it in $EDITOR, write back if unchanged meanwhile

# another user's crontab: sudo plus a rule naming that account in mcp-sudo.yaml
linuxctl get crontabs --privileged true                # the users you may view that have a crontab
linuxctl get crontabs test_user --privileged true
linuxctl update crontabs test_user --privileged true --content "$(cat test_user.cron)"
```

### Users and tokens

Local only, on the host - these commands edit the config files and are deliberately not reachable over the network ([why](https://nucleusv.github.io/linux-mcp-daemon/linuxctl/mcpd-admin)).

```bash
linuxctl create mcpd user alice   # generates a token and prints it once
linuxctl list mcpd users
```

## Calling the API with curl

`mcpd` speaks JSON-RPC 2.0 over HTTP + SSE: open a stream to get a one-time POST endpoint, POST the request there, and read the result from the stream. `mcpd.crt` is the daemon's certificate (`/etc/mcpd/configs/tls/mcpd.crt` on its host).

```bash
MCP_SERVER=https://localhost:9091
curl -sN --cacert mcpd.crt -H "Authorization: Bearer $MCP_TOKEN" "$MCP_SERVER/sse" > sse.log &
sleep 1
ENDPOINT="$MCP_SERVER$(sed -n 's/^data: //p' sse.log | head -1 | tr -d '\r')"

curl -s --cacert mcpd.crt -X POST "$ENDPOINT" -H "Authorization: Bearer $MCP_TOKEN" -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":"1","method":"tools/call","params":{"name":"files/list","arguments":{"path":"/tmp"}}}'

sleep 1; cat sse.log; kill %1
```

Resources use `"method":"resources/read","params":{"uri":"os://uname"}`. Every tool and resource page in the [MCP API docs](https://nucleusv.github.io/linux-mcp-daemon/mcp-api/overview) shows the `linuxctl` and raw JSON-RPC forms.

## How it works

![linux-mcp-daemon architecture: clients call the mcpd master over JSON-RPC; the master authenticates, rate-limits, routes and checks mcp-sudo.yaml, then spawns an ephemeral worker under the caller's OS user that acts on /proc, /sys, DBus/systemd and the filesystem; or a client starts mcpd stdio as a process - no daemon, token or TLS, never root - with the same workers](https://raw.githubusercontent.com/nucleusv/linux-mcp-daemon/main/docs/imgs/linux-mcp-daemon-architecture.svg)

- **A fresh worker per call.** The daemon re-runs its own binary in worker mode under the caller's OS account (or root), and the worker exits when the call ends. The isolation is a real Linux UID, not a config flag.
- **Root is opt-in, per user and per tool.** `mcp-sudo.yaml` decides whether `privileged: true` is honored. A privileged resource read has its own grants: see [mcp-sudo.yaml](https://nucleusv.github.io/linux-mcp-daemon/configuration/mcp-sudo/).
- **Containerized, root means the host.** With `worker.containerized: true`, a privileged worker joins the host's mount namespace.
- **No tool edits users or grants.** That happens on the host with `linuxctl`; `daemon/reload-config` only re-reads the files and rejects invalid ones.

Internals: [ARCHITECTURE.md](ARCHITECTURE.md).

## Development

```bash
./scripts/build.sh                      # build the server's Docker image
./scripts/deploy.sh                     # deploy to your local Kubernetes cluster
./scripts/build-cli.sh                  # build the client: executables/linuxctl (works on macOS)
export PATH="$PWD/executables:$PATH"
```

### Project structure

- `cmd/mcpd/`, `cmd/linuxctl/`: the daemon and the CLI.
- `configs/`: daemon config and sudo rules.
- `internal/`:
  - `rpc/`: MCP JSON-RPC handlers - registry, authorization, config reload.
  - `worker/`: runs each call as a short-lived worker.
  - `tools/`, `resources/`: one package per tool and resource.
  - `config/`, `yamledit/`: config parsing, validation and editing.
  - `auth/`, `cache/`: per-user rate limiting, resource caching.
  - `fsafe/`, `netpolicy/`, `tlsutil/`: symlink-safe file opening, network destination policy, certificates.
  - `kernel/`, `procstat/`, `docker/`: `/proc` parsing and the Docker Engine API client.
  - `logging/`, `version/`: structured logging, build version.
- `k8s/`: Kubernetes manifests.
- `scripts/`: build and deployment automation.

## Releases

Pushing a SemVer tag (`git tag -a vX.Y.Z -m vX.Y.Z && git push origin vX.Y.Z`) runs [`.github/workflows/release.yml`](.github/workflows/release.yml): tests, then [GoReleaser](.goreleaser.yaml) publishes per-platform archives, `checksums.txt` and a changelog to GitHub Releases, and a multi-arch image to `ghcr.io/nucleusv/linux-mcp-daemon`.

## License

[Apache License 2.0](LICENSE) - see also [NOTICE](NOTICE).

[![Linux MCP daemon MCP server – quality and maintenance score on Glama](https://glama.ai/mcp/servers/nucleusv/linux-mcp-daemon/badges/card.svg)](https://glama.ai/mcp/servers/nucleusv/linux-mcp-daemon)
[![Linux MCP daemon (mcpd) MCP server](https://mcprush.com/badge/linux-mcp-daemon-mcpd/card.svg)](https://mcprush.com/to/linux-mcp-daemon-mcpd?ref=badge)
