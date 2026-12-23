# CLAUDE.md

Agent context for `linux-mcp-daemon`. Full detail lives in [ARCHITECTURE.md](ARCHITECTURE.md) (tool/resource notes, known gotchas) and [GUIDELINES.md](GUIDELINES.md) (naming, code structure, checklists) — read those before non-trivial changes. This file is the condensed, always-loaded version.

## What this is
`mcpd` gives MCP clients access to Linux tools and resources. The daemon serves Streamable HTTP at `/mcp` and legacy SSE at `/sse` with POSTs to `/message`. It uses HTTPS on port 9091 by default. Clients can also start `mcpd stdio`.

Build the daemon for Linux with `GOOS=linux go build ./...`. The `linuxctl` client also runs on macOS and uses legacy SSE for network calls.

## Architecture
- `cmd/mcpd/main.go` is dual-mode: `mcpd worker <tool> <json-args>` executes one tool and exits; default mode runs the network daemon with Streamable HTTP and SSE.
- `internal/worker/spawner.go` re-execs the binary in worker mode with `syscall.Credential{Uid: targetUID}` — this is the actual privilege isolation. **The master daemon loop must never read `/proc`/`/sys` or exec external binaries directly.**
- `internal/rpc/tools.go` / `resources.go` — JSON-RPC schema registry (what `tools/list` returns).
- `internal/config/sudo.go` + `configs/mcp-sudo.yaml` — per-user, per-tool root authorization.
- `internal/tools/<group>/<command>/` — one package per tool, entrypoint `func X([]byte) (string, error)`.

## Writing and editing
Follow the [writing and editing instructions in AGENTS.md](AGENTS.md) when working on project text or documentation.

## Tasks go through backlog/
Every idea or task from the owner becomes a ticket `backlog/<status>/FR-NNN-name.md` (description, acceptance criteria, a test set written up front, dated comments) before work starts - rules and template in `backlog/README.md`. The folder is the status (`new`, `in-progress`, `blocked`, `review`, `closed`, `rejected`); change it with `git mv` plus a dated comment. Each test's run is recorded in the ticket with date, target and result, with the real output as evidence. Move to `review/` only with every criterion met and every test passing; never move anything to `closed/` - only the owner closes a ticket.

## Adding or changing a tool — do all of these
1. Implement under `internal/tools/<group>/<command>/<command>.go`.
2. Register in the `handlers` map in `cmd/mcpd/main.go` (worker mode dispatch).
3. Register the schema in `internal/rpc/tools.go` (`HandleToolsList`), with a rich `description`, `tools_group` and MCP `annotations`. The description follows the checklist in GUIDELINES.md §9 (purpose vs siblings, when to use / not use with named alternatives, side effects and grants, parameter interactions, what comes back) - Glama scores every tool on it.
4. Add to the `tools/call` router in `internal/rpc/tools.go` (`HandleToolsCall`).
5. Write `internal/tools/<group>/<command>/README.md` — verify with `bash scripts/check_readmes.sh`.
6. If it needs root, add it to `configs/mcp-sudo.yaml` and note it in `docs/website/docs/configuration/mcp-sudo.md`.
7. **Always** add the new tool (or resource) to the `privileged` user block in `configs/mcp-sudo.yaml`, regardless of whether it needs root — that block is intentionally a complete reference granting every tool/resource this daemon exposes, and it's the fastest way to notice a registry change was missed elsewhere: if `privileged` doesn't list something, either the something is stale or the update was incomplete.
8. Add/update `docs/website/docs/mcp-api/tools/<group>/<command>.md`. Write the page by hand, following an existing page's format (see `docs/website/docs/mcp-api/tools/services/manage.md`), with output captured live; Docusaurus auto-generates the sidebar from the folder structure.
9. Add the tool to the hand-written list in `docs/website/docs/mcp-api/overview.md` (and to `linuxctl/command-reference.md` / `docs/man/linuxctl.1` if it adds a verb). `tools/list` is generated from the schema and can't drift, but these lists can.
10. Run `bash scripts/check_docs.sh` — it checks every tool, resource and resource template in code against its docs page, the overview list and the reference `privileged` grants (including the second grant a privileged template read needs: the internal worker tool the template spawns), and flags anything listed that no longer exists. The release workflow runs it too. Same for adding a resource or template. Then refresh the API catalog, `cmd/linuxctl/testdata/catalog.tsv` (every tool, resource and template with its `linuxctl` calls; read its `git diff` to see what changed): on Linux, `UPDATE_CATALOG=1 go test -run Catalog ./cmd/linuxctl`. The test is Linux-only and fails when registry and catalog differ.
11. Changed how mcpd or linuxctl is *operated* (a new/renamed `linuxctl` verb or flag, an `mcpd` flag, a `daemon.yaml` key, install/package behavior)? Update "Operating mcpd" below in the same commit - it's the always-loaded cheat sheet, and a stale one leads to hand-rolled workarounds.

## Operating mcpd - use the project's own commands
Before giving any ops instruction (install, users, tokens, grants, TLS, reload), use what already exists - never a `journalctl | grep` / hand-edited-YAML workaround:
- mcpd itself: `mcpd [--config-dir DIR]` (default `configs/` relative to the working dir; systemd unit: `WorkingDirectory=/etc/mcpd`), `mcpd --version`, `mcpd worker <tool> <json>` (internal - spawned per call, never run by hand), `mcpd stdio [--user NAME] [--config-dir DIR]` (MCP over stdin/stdout for local, `ssh host mcpd stdio` or `docker exec -i` clients; runs as the caller, never root - `privileged` refused, mcp-sudo.yaml unused; see `docs/website/docs/configuration/stdio-mode.md`). Configs: `daemon.yaml` (listen, TLS, `server.sse_keepalive_seconds`, logging, `worker.containerized`), `users.yaml`, `mcp-sudo.yaml`; live reload via the `daemon/reload-config` tool. It logs its version, listen address and TLS fingerprint at startup.
- Network clients: use HTTPS with a bearer token. For Codex, set the full `/mcp` URL and the `Authorization` header in `config.toml`. For legacy SSE clients, use `/sse`. See the [client setup guide](docs/website/docs/ai-agent-configuration.md).
- Crontabs: `linuxctl explain crontabs` lists the commands. Use `get crontabs` for your own crontab, `describe crontabs <user>` for metadata and text, and `edit crontabs [user]` or `update crontabs [user] --content <text>` to write. Other accounts require the matching view or edit grant.
- Gzip files: use `linuxctl compress files <source> --destination <path>` or `linuxctl decompress files <source> --destination <path>`. They call `files/compress` and `files/decompress` respectively and keep the source file.
- Command execution: `linuxctl execute command <absolute-path> -- <args>` calls `system/execute`. Both the path and exact argument array require an `executables` grant. Elevation also requires `allowed: true`.
- Users & grants: `linuxctl create|delete|update mcpd user <name> [--grant TOOL,...] [--set-token V] [--config-path DIR]`, `linuxctl list mcpd users`, `linuxctl describe mcpd user <name>` - they edit `users.yaml`/`mcp-sudo.yaml` atomically and reload the daemon.
- Config by hand: `linuxctl edit mcpd config sudo|users|daemon` (validates, then reloads); apply: `linuxctl reload daemon`.
- TLS: `linuxctl describe mcpd tls --config-path DIR` prints the fingerprint and a ready `export MCP_SERVER=… MCP_TLS_FINGERPRINT=…` line. As root on the mcpd host no fingerprint is needed - linuxctl trusts the cert file directly.
- Client env: `MCP_SERVER`, `MCP_TOKEN`, `MCP_TLS_FINGERPRINT` (or `MCP_CA_CERT`); shell completion: `linuxctl completion bash|zsh`.
- Install: `scripts/install.sh` (`--uninstall` keeps configs), `.deb`/`.rpm` (postinstall prints the next steps; `apt purge` deletes `/etc/mcpd`). Details: `docs/website/docs/installation.md`, `docs/website/docs/linuxctl/`.

## Keeping documentation in sync

- When a CLI command changes, update its website command reference, man page, and Unreleased notes. Verify the commands and their success and failure behavior.
- When the MCP API changes, update the tool or resource page and example, the API overview, the reference grant if needed, and the CLI catalog fixture. Follow the tool checklist above for the exact files.
- Run `bash scripts/check_docs.sh`, `bash scripts/check_readmes.sh`, and the Docusaurus build before publishing. The docs workflow builds from the Markdown and MDX sources in `docs/website/docs/`.

## Releasing vX.Y.Z - in this order
1. Test fixes on local k8s and the dedicated systemd and Docker test instances identified in the private backlog/README.md. The remote server also runs unrelated workloads. Leave its Kubernetes cluster and existing daemon untouched.
2. Docs current for everything since the last tag (`git log <last-tag>..HEAD`): tool pages with live output, `configuration/*`, `linuxctl/*`, man pages, README, ARCHITECTURE.md; `bash scripts/check_docs.sh` and `bash scripts/check_readmes.sh` pass.
3. Version bumped everywhere it's written by hand: install commands in `docs/website/docs/installation.md`, `"version"` in `server.json`. Release notes written twice: `docs/release-notes/vX.Y.Z.md` (becomes the GitHub release text) and a new `## X.Y.Z` section at the top of `docs/website/docs/release-notes.md` (the docs site's Release Notes page).
4. Push the checked release commit to main and verify the [Next site](https://nucleusv.github.io/linux-mcp-daemon/next/). Confirm that the comparison with the previous tag contains only the intended changes.
5. Tag `vX.Y.Z` and push the tag (release.yml: GoReleaser binaries, .deb/.rpm, GHCR image). Verify the release assets, the docs root, `/vX.Y.Z/` and `versions.json`.
6. Publish to the official MCP Registry: `mcp-publisher publish` from the repo root (log in first with `mcp-publisher login github` if the token expired - the owner confirms the device code). Verify: `curl "https://registry.modelcontextprotocol.io/v0/servers?search=io.github.nucleusv/linux-mcp-daemon"` shows the new version, status active. Glama, PulseMCP and others pick it up from the registry/repo.

## Naming rules (GUIDELINES.md has full detail)
- Tool names: `<group>/<command>` (`files/list`, not `list_files`). No intermediate verb directories (`get/`, `read/`).
- Go package names avoid hyphens/keywords (`cpu/load-average` → package `loadaverage`).
- CLI (`linuxctl <group> <command>`) maps directly to `<group>/<command>` — no fuzzy matching.

## Known stale spots (don't trust blindly)
- `plan/*.md` roadmap docs use pre-rename tool names (e.g. `network/list-interfaces`, `system/get-os-release`) that don't match the current `<group>/<command>` convention. Verify actual tool names against `internal/rpc/tools.go` / `cmd/mcpd/main.go`, not `plan/`.
- The local working directory, Docker image tag, and Kubernetes namespace/deployment/service names (`k8s/*.yaml`, `scripts/build.sh`, `scripts/deploy.sh`, the `Dockerfile`) still say `linux-mcp-daemon-by-claude` - this is a separate, independent naming choice from the GitHub remote and hasn't been renamed to match it. Don't rename these opportunistically either; it would mean tearing down and recreating the live namespace.

## Testing
- Go unit tests adjacent to code (`*_test.go`).
- Integration tests in `tests/` (`test_mcp.sh`, `test_linuxctl.sh`) go through the **MCP JSON-RPC interface**, not raw HTTP/curl against the server.
- `tests/test_linuxctl.sh` runs against any stand: defaults are local k8s; for a VPS stand set `DAEMON_URL`, `MCP_CA_CERT`, `TOKEN`/`PRIV_TOKEN`/`UNPRIV_TOKEN`, `LINUXCTL=$(which linuxctl)`, `SERVICE`, `SVC_PATTERN`, `CURL_URL`, `LOGINS_MAY_FAIL=no`, `DOCKER_EXEC_CONTAINER` (see the script header and private backlog/README.md for current targets); disk and interface are discovered, the docker section runs when the privileged user has docker grants.

## graphify

This project has a knowledge graph at graphify-out/ with god nodes, community structure, and cross-file relationships.

Rules:
- For codebase questions, first run `graphify query "<question>"` when graphify-out/graph.json exists. Use `graphify path "<A>" "<B>"` for relationships and `graphify explain "<concept>"` for focused concepts. These return a scoped subgraph, usually much smaller than GRAPH_REPORT.md or raw grep output.
- If graphify-out/wiki/index.md exists, use it for broad navigation instead of raw source browsing.
- Read graphify-out/GRAPH_REPORT.md only for broad architecture review or when query/path/explain do not surface enough context.
- After modifying code, run `graphify update .` to keep the graph current (AST-only, no API cost).
