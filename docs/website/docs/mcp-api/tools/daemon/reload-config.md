import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Reload-Config

**Tool Name**: `daemon/reload-config`

Apply changes to users, root grants, rate limits, or tool timeouts. It reloads `daemon.yaml`, `users.yaml`, and `mcp-sudo.yaml` while the daemon is running.

The files themselves are edited on the host (linuxctl); this only reloads them. Mutating (replaces the in-memory config) and always needs `allowed: true` for `daemon/reload-config` in the caller's grant; there is no unprivileged mode.

The files are validated strictly first (a misspelled key is an error): if any is invalid nothing changes and the error is returned. Sessions of removed users and of users whose token changed are closed, possibly the caller's own.

Server settings (port, TLS, `worker.containerized`, Docker socket) still need a restart. Returns free text listing what changed.

Takes no parameters; verify grants afterwards with `auth/sudo-rules`.

- **It only reads the files.** They are edited on the host - with `linuxctl create|update|delete mcpd user` or `linuxctl edit mcpd config`, which call this tool afterwards themselves. There is deliberately no MCP tool that writes them.
- **Validated first, strictly.** If any file is invalid - including a key mcpd doesn't know, such as `path:` for `paths:` - nothing changes, the daemon keeps running on the config it has, and the error is returned.
- **Takes effect at once.** A new user can connect right away; a removed user, or one whose token changed, can't - and their open sessions are closed. Cached tool and resource results are dropped, since they may have been produced under grants that no longer apply.
- **Needs a restart:** `server.port`, `server.tls` and `worker.containerized`. When they changed, the reply lists them under "Need a restart to take effect".
- **Only for users granted it** in `mcp-sudo.yaml` (`daemon/reload-config: {allowed: true}`); for everyone else it isn't in `tools/list`. `scripts/install.sh` grants it to the first user. See [mcp-sudo.yaml](../../../configuration/mcp-sudo#applying-config-changes-daemonreload-config).

The daemon writes every reload as an audit line - at any log level - with the calling user and the changes, e.g. `2026-09-24T10:41:28.180Z INFO  config reloaded audit=true user=privileged changes=2 detail="user testuser: added; grants testuser: + disks/usage (root; paths [/var])"`; a rejected reload is a `WARN  config reload rejected, keeping the current config` line. Token values and hashes never appear in the reply or the log.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| None | — | — | This tool takes no arguments. |

This tool takes no arguments.

## Usage

<span id="example" />

```bash
linuxctl reload daemon
```

Output, after adding `testuser` and granting it `disks/usage`:
<Tabs>
<TabItem value="text" label="Text" default>

```text
Reloaded configs/daemon.yaml, configs/users.yaml and configs/mcp-sudo.yaml.
Changes:
  user testuser: added
  grants testuser: + disks/usage (root; paths [/var])
```

</TabItem>
<TabItem value="json" label="JSON">

MCP response for the same request.

```text
{
  "jsonrpc": "2.0",
  "id": "1",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "Reloaded configs/daemon.yaml, configs/users.yaml and configs/mcp-sudo.yaml.\nChanges:\n  user testuser: added\n  grants testuser: + disks/usage (root; paths [/var])\n"
      }
    ]
  }
}
```

</TabItem>
</Tabs>

With nothing changed since the last load:
<Tabs>
<TabItem value="text" label="Text" default>

```text
Reloaded configs/daemon.yaml, configs/users.yaml and configs/mcp-sudo.yaml.
No changes.
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"Reloaded configs/daemon.yaml, configs/users.yaml and configs/mcp-sudo.yaml.\nNo changes.\n"
```

</TabItem>
</Tabs>

With an invalid file - the running config stays as it was:
<Tabs>
<TabItem value="text" label="Text" default>

```text
config not reloaded, the current one stays in effect: configs/users.yaml: yaml: line 1: did not find expected node content
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"config not reloaded, the current one stays in effect: configs/users.yaml: yaml: line 1: did not find expected node content\n"
```

</TabItem>
</Tabs>

### Call the tool through MCP

Use the POST URL from your [legacy SSE session](../../overview#legacy-sse).

```bash
# 1. Open the SSE stream (in the background) and capture the one-time POST endpoint
curl -N -s --cacert mcpd.crt -H "Authorization: Bearer $MCP_TOKEN" https://localhost:9091/sse &
# server sends: event: endpoint / data: /message?session_id=...

# 2. POST the tools/call request to that endpoint
curl -s --cacert mcpd.crt -X POST "https://localhost:9091/message?session_id=<from step 1>" \
  -H "Authorization: Bearer $MCP_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "id": "1", "method": "tools/call", "params": {"name": "daemon/reload-config", "arguments": {}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
Reloaded configs/daemon.yaml, configs/users.yaml and configs/mcp-sudo.yaml.
Changes:
  user testuser: added
  grants testuser: + disks/usage (root; paths [/var])
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "jsonrpc": "2.0",
  "id": "1",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "Reloaded configs/daemon.yaml, configs/users.yaml and configs/mcp-sudo.yaml.\nChanges:\n  user testuser: added\n  grants testuser: + disks/usage (root; paths [/var])\n"
      }
    ]
  }
}
```

</TabItem>
</Tabs>
