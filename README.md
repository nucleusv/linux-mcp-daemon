<div align="center">

![mcpd: a penguin in sunglasses](https://raw.githubusercontent.com/nucleusv/linux-mcp-daemon/main/docs/imgs/mcpd-badge-256.png)

</div>

# Linux MCP Daemon

[![Docs](https://img.shields.io/badge/docs-nucleusv.github.io-blue)](https://nucleusv.github.io/linux-mcp-daemon/)
[![Release](https://img.shields.io/github/v/release/nucleusv/linux-mcp-daemon)](https://github.com/nucleusv/linux-mcp-daemon/releases)
[![License](https://img.shields.io/badge/license-Apache%202.0-blue)](LICENSE)
[![Linux MCP daemon MCP server – quality and maintenance score on Glama](https://glama.ai/mcp/servers/nucleusv/linux-mcp-daemon/badges/score.svg)](https://glama.ai/mcp/servers/nucleusv/linux-mcp-daemon)
![Linux MCP daemon (mcpd) on Mcprush](https://mcprush.com/badge/linux-mcp-daemon-mcpd/score.svg)

`mcpd` lets an AI agent look after a Linux server without handing it a shell. It is an MCP server, written in Go, that offers the agent a set of clearly defined tools and lets the server's administrator decide what each agent is allowed to do.

## Why

The quickest way to let an AI agent work on a server is to give it SSH access. It is also a risky one. The agent can run any command its account can run. With `sudo`, that means anything at all. And afterwards, working out what it actually did can be hard.

`mcpd` takes a narrower approach. Ask an agent why a website is slow, and it can check processes, memory, disk space, logs, network connections, services and timers, one tool at a time. It can request the answers as JSON instead of picking through the output of `top` or `df`.

Each agent gets its own user and token, and its calls run under the Linux account of the same name. Root access is the exception: the administrator grants it tool by tool in a file called `mcp-sudo.yaml`, and some grants can be narrowed further, for example to files under `/var/log`.

There is a paper trail, too. The log records who called which tool, with what arguments (secrets are hidden), and whether the call worked. Requests are rate-limited per user, and tokens are stored only as salted hashes. Tools are also marked as read-only or destructive, so an MCP client can ask a person for approval before anything risky.

The whole thing is a single program. It runs directly on a host, in Docker or in Kubernetes, and a companion command-line tool, `linuxctl`, puts the same tools in human hands.

> **A warning about root.** AI agents can be fooled by text they read, such as a line in a log or on a web page. Whatever an agent has been allowed to do as root, a fooled agent may do too. Some permissions that look small amount to full root: writing to `/etc`, managing services or changing kernel settings. Read [Permissions and Risks](https://nucleusv.github.io/linux-mcp-daemon/configuration/permissions-and-risks) before granting anything.

## What it covers

The MCP API provides tools and addressable resources such as `os://uname`. See the [MCP API reference](https://nucleusv.github.io/linux-mcp-daemon/mcp-api/overview/) for the full catalog.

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
| `users`, `auth`, `daemon` | 3 | accounts, the user's own grants, config reload |

## Get started

### Try it with no daemon

`mcpd` can be tried without setting up a server process. Once the program is on the machine, an MCP client can start it itself, with no network port, token or certificate. It then runs as the person's own user, never as root:

```bash
claude mcp add linux -- mcpd stdio                       # this machine
claude mcp add web1 -- ssh admin@web1 mcpd stdio         # a remote server, over SSH
```

More in [Stdio mode](https://nucleusv.github.io/linux-mcp-daemon/configuration/stdio-mode).

### Install on Linux (systemd)

```bash
curl -fsSL https://raw.githubusercontent.com/nucleusv/linux-mcp-daemon/main/scripts/install.sh | sudo bash
```

Installation requires an amd64 or arm64 machine with `sudo` and `curl`. (Bare `ubuntu` and `debian` containers have neither: as root, run `apt update && apt install -y curl ca-certificates`, then pipe the script to plain `bash`.)

The installer verifies the release archive's SHA-256 checksum. On a fresh Linux installation, it puts `mcpd` and `linuxctl` in `/usr/local/bin`, writes configuration to `/etc/mcpd/configs`, creates the `mcp` account, and starts the service. Save the token when the installer displays it. Replace the fingerprint placeholder with the full value printed by the installer, including the `sha256:` prefix. Enter the token at the prompt below.

```bash
export MCP_SERVER=https://127.0.0.1:9091
export MCP_TLS_FINGERPRINT='REPLACE_WITH_INSTALLER_FINGERPRINT'
read -rsp 'MCP token: ' MCP_TOKEN
printf '\n'
export MCP_TOKEN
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

> **Network security.** `mcpd` listens on all network interfaces and encrypts traffic with TLS. On first start it creates its own certificate, which clients recognise by its fingerprint. Unencrypted HTTP is switched off, because tokens would travel in plain text.

Full guide: [Installation](https://nucleusv.github.io/linux-mcp-daemon/installation/) · [mcp-sudo.yaml](https://nucleusv.github.io/linux-mcp-daemon/configuration/mcp-sudo/)

## Connect an AI agent

An agent running on another computer needs a copy of the server's certificate before the server can be added. In Claude Code it looks like this:

```bash
scp root@my-host:/etc/mcpd/configs/tls/mcpd.crt ~/.config/mcpd/my-host.crt
export NODE_EXTRA_CA_CERTS=~/.config/mcpd/my-host.crt    # also needed each time claude is launched
claude mcp add --transport sse linux-my-host https://my-host:9091/sse \
  --header "Authorization: Bearer <token>"
```

Claude Desktop, other clients and CA-signed certificates: [Connect an AI agent](https://nucleusv.github.io/linux-mcp-daemon/ai-agent-configuration/).

## Investigate a Grafana OnCall alert

[OnCall Diagnostics](oncall-diagnostics/README.md) is a demo integration. Trigger a webhook on an alert group to collect read-only host checks through Linux MCPd, metrics from Prometheus and application logs from VictoriaLogs. The Node.js worker asks OpenAI for an English and Russian report and posts the report and history links in the same alert group.

Use the [installation guide](oncall-diagnostics/docs/install.md) to set up an isolated test environment. See the [webhook menu](oncall-diagnostics/docs/screenshots/actions-webhook.jpg) and the [report link in OnCall](oncall-diagnostics/docs/screenshots/report-note.jpg).

## Usage with `linuxctl`

`linuxctl` will feel familiar to anyone who has used `kubectl`. Commands follow one pattern, `linuxctl <verb> <group> [keyword] [args]`. The program asks the server what it offers, so new tools work without updating the client. See the [linuxctl docs](https://nucleusv.github.io/linux-mcp-daemon/linuxctl/overview) or `man linuxctl`.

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

`mcpd` talks to Docker directly, so the `docker` command isn't needed. Each Docker tool must be granted in `mcp-sudo.yaml`. Tools that act on a particular container also need a list of allowed containers, so an agent can touch only those.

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

Agents can read and replace crontabs, the lists of scheduled jobs, and the system's usual `cron.allow` and `cron.deny` rules still apply. Allowing changes deserves a second thought: **a scheduled job runs as that user, and it keeps running after the session ends and even after the token is revoked.** The [crontab risks](https://nucleusv.github.io/linux-mcp-daemon/configuration/permissions-and-risks#crontabs) are worth reading first.

```bash
linuxctl get crontabs                                  # the caller's own crontab, exactly as `crontab -l` prints it
linuxctl update crontabs --content "$(cat mycron.txt)" # replace that whole crontab
linuxctl edit crontabs                                 # open it in $EDITOR, write back if unchanged meanwhile

# another user's crontab: sudo plus a rule naming that account in mcp-sudo.yaml
linuxctl get crontabs --privileged true                # the users the caller may view that have a crontab
linuxctl get crontabs test_user --privileged true
linuxctl update crontabs test_user --privileged true --content "$(cat test_user.cron)"
```

### Users and tokens

Users are managed only on the server itself. These commands edit the config files, and by design [they cannot be run over the network](https://nucleusv.github.io/linux-mcp-daemon/linuxctl/mcpd-admin).

```bash
linuxctl create mcpd user alice   # generates a token and prints it once
linuxctl list mcpd users
```

## Calling the API with curl

`mcpd` can also be called by hand. It takes two steps: a client opens a stream, which returns a one-time address, and then sends its request there. The answer arrives on the stream. In the example, `mcpd.crt` is a copy of the server's certificate, found at `/etc/mcpd/configs/tls/mcpd.crt`.

```bash
MCP_SERVER=https://localhost:9091
curl -sN --cacert mcpd.crt -H "Authorization: Bearer $MCP_TOKEN" "$MCP_SERVER/sse" > sse.log &
sleep 1
ENDPOINT="$MCP_SERVER$(sed -n 's/^data: //p' sse.log | head -1 | tr -d '\r')"

curl -s --cacert mcpd.crt -X POST "$ENDPOINT" -H "Authorization: Bearer $MCP_TOKEN" -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":"1","method":"tools/call","params":{"name":"files/list","arguments":{"path":"/tmp"}}}'

sleep 1; cat sse.log; kill %1
```

A request to read a resource uses `"method":"resources/read","params":{"uri":"os://uname"}` instead. Each page in the [MCP API docs](https://nucleusv.github.io/linux-mcp-daemon/mcp-api/overview) shows both the `linuxctl` command and the raw request.

## How it works

![linux-mcp-daemon architecture: clients call the mcpd master over JSON-RPC; the master authenticates, rate-limits, routes and checks mcp-sudo.yaml, then spawns an ephemeral worker under the caller's OS user that acts on /proc, /sys, DBus/systemd and the filesystem; or a client starts mcpd stdio as a process - no daemon, token or TLS, never root - with the same workers](https://raw.githubusercontent.com/nucleusv/linux-mcp-daemon/main/docs/imgs/linux-mcp-daemon-architecture.svg)

- **Every call gets a fresh process.** The main service starts a short-lived "worker" under the user's own Linux account, or as root if that is allowed. The worker does one job and exits. The separation is enforced by Linux itself, not by a setting.
- **Root is off until the administrator turns it on,** user by user and tool by tool. Reading some resources as root needs its own permission; see [mcp-sudo.yaml](https://nucleusv.github.io/linux-mcp-daemon/configuration/mcp-sudo/).
- **In a container, root means the real machine.** With `worker.containerized: true`, a root call reaches the host's files, not just the container's.
- **No tool can change users or permissions.** That is done on the server with `linuxctl`. The `daemon/reload-config` tool only re-reads the files, and rejects broken ones.
- **Close to the system.** `mcpd` reads Linux's own files (`/proc`, `/sys`) and talks to systemd directly. For a few jobs it calls standard programs such as `journalctl`, `crontab` or `smartctl`.

Internals: [ARCHITECTURE.md](ARCHITECTURE.md).

## Development

```bash
./scripts/build.sh                      # build the server's Docker image
./scripts/deploy.sh                     # deploy to the local Kubernetes cluster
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
- [`oncall-diagnostics/`](oncall-diagnostics/): Grafana OnCall demo, agent instructions, worker, report reader, Kubernetes manifests and tests.
- `scripts/`: build and deployment automation.

## Releases

Before tagging, write the [GitHub release message](GUIDELINES.md#github-release-message) in `docs/release-notes/vX.Y.Z.md` and run `python3 scripts/check_release_notes.py vX.Y.Z` with the actual version. The workflow publishes this Markdown as the release description.

Pushing a SemVer tag (`git tag -a vX.Y.Z -m vX.Y.Z && git push origin vX.Y.Z`) runs [`.github/workflows/release.yml`](.github/workflows/release.yml): tests, then [GoReleaser](.goreleaser.yaml) publishes per-platform archives, `checksums.txt` and the release message to GitHub Releases, and a multi-arch image to `ghcr.io/nucleusv/linux-mcp-daemon`.

## License

[Apache License 2.0](LICENSE) - see also [NOTICE](NOTICE).

[![Linux MCP daemon MCP server – quality and maintenance score on Glama](https://glama.ai/mcp/servers/nucleusv/linux-mcp-daemon/badges/card.svg)](https://glama.ai/mcp/servers/nucleusv/linux-mcp-daemon)
![Linux MCP daemon (mcpd) MCP server on Mcprush](https://mcprush.com/badge/linux-mcp-daemon-mcpd/card.svg)
