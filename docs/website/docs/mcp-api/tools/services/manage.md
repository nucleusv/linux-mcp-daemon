import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Manage

**Tool Name**: `services/manage`

Start, stop, restart, reload, enable, or disable one systemd service. It uses D-Bus and appends `.service` when the name has no such suffix.

Ordinary users are usually refused by polkit, so `privileged: true` (needs a grant in mcp-sudo.yaml) is normally required. start, stop, restart and reload wait for the systemd job and return `Job N completed with status: done` (or failed, canceled, timeout, dependency, skipped); a slow one can hit the 30 s worker limit.

`reload` asks the service to re-read its config without stopping it, only if the unit supports it. `enable` and `disable` only change whether it starts at boot; they do not start or stop it.

To see state use `services/list` or the `service://<name>/status` resource, for logs `logs/journal-control`, for containers `docker/manage`, for a raw signal to a PID `processes/delete`.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `action` | string | yes | start, stop, restart and reload wait for the systemd job; enable and disable only change start at boot. One of: `start`, `stop`, `restart`, `reload`, `enable`, `disable`. |
| `service` | string | yes | Unit name; '.service' is appended if missing (e.g. 'kubelet' or 'kubelet.service') |
| `privileged` | boolean | no | Run as root. Normally required (polkit); needs a grant for this tool in mcp-sudo.yaml |

## Usage

<span id="example" />

```bash
linuxctl restart system services nginx.service --privileged true
```

Output (not executed here - hypothetical, matches the tool's source code):

<Tabs>
<TabItem value="text" label="Text" default>

```text
Job 482 completed with status: done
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
        "text": "Job 482 completed with status: done"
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
  -d '{"jsonrpc": "2.0", "id": "1", "method": "tools/call", "params": {"name": "services/manage", "arguments": {"service": "nginx.service", "action": "restart", "privileged": true}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

Response (not executed here - hypothetical, matches the tool's source code):

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
Job 482 completed with status: done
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
        "text": "Job 482 completed with status: done"
      }
    ]
  }
}
```

</TabItem>
</Tabs>
