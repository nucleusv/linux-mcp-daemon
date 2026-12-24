import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# List

**Tool Name**: `services/list`

See the systemd services currently loaded. It returns their load, active, and sub states through D-Bus.

An installed but never-loaded unit file may be missing, and timers (use [`timers/list`](../timers/list)), sockets and other unit types are not included. `pattern` supports only a leading and/or trailing `*` (`kube*`, `*ssh*`); without `*` it is an exact unit name including `.service`.

The state filters are exact strings: `active_state` active/failed/inactive, `sub_state` running/exited/dead, `load_state` loaded/not-found. Text output is a block per unit plus a hint line, or `No services found matching the criteria.`; `output_format: json` returns an array of objects (name, description, load_state, active_state, sub_state), `[]` when empty.

To change a service use `services/manage`, for one unit's details the `service://<name>/status` resource, for its logs `logs/journal-control`.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `active_state` | string | no | Exact state: 'active', 'failed' or 'inactive' |
| `load_state` | string | no | Exact state: 'loaded' or 'not-found' |
| `output_format` | string | no | Use json for structured output (yaml, table and wide return the same JSON); default is text |
| `pattern` | string | no | Only a leading and/or trailing * is supported ('kube*', '*ssh*'); without * an exact unit name including '.service' |
| `privileged` | boolean | no | Run as root (may be required depending on policies) |
| `sub_state` | string | no | Exact state: 'running', 'exited' or 'dead' |

## Usage

<span id="example" />

```bash
linuxctl get system services --pattern "ssh*"
```

Output (Ubuntu 24.04 VPS):

<Tabs>
<TabItem value="text" label="Text" default>

```text
[active] ssh.service
  State: running (active) | Load: loaded
  Desc: OpenBSD Secure Shell server

Hint: To read detailed properties of a specific service, use the resource: service://<name>/status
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
        "text": "[active] ssh.service\n  State: running (active) | Load: loaded\n  Desc: OpenBSD Secure Shell server\n\nHint: To read detailed properties of a specific service, use the resource: service://<name>/status\n"
      }
    ]
  }
}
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
  -d '{"jsonrpc": "2.0", "id": "1", "method": "tools/call", "params": {"name": "services/list", "arguments": {"pattern": "ssh*"}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
[active] ssh.service
  State: running (active) | Load: loaded
  Desc: OpenBSD Secure Shell server

Hint: To read detailed properties of a specific service, use the resource: service://<name>/status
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
        "text": "[active] ssh.service\n  State: running (active) | Load: loaded\n  Desc: OpenBSD Secure Shell server\n\nHint: To read detailed properties of a specific service, use the resource: service://<name>/status\n"
      }
    ]
  }
}
```

</TabItem>
</Tabs>
