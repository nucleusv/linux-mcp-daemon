import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Service Status

**URI Template**: `service://{name}/status`

Read `ActiveState`, `LoadState`, and `SubState` from systemd over D-Bus. Use this resource after [services/manage](../tools/services/manage.md) to check the service state.

## Arguments

Substitute the values below and pass the completed URI as the string argument `uri` to `resources/read`.

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `name` | string | yes | Systemd service unit name, such as `ssh.service`. |

<span id="example" />

## Usage

Use the `linuxctl` command or send the JSON-RPC example through a legacy SSE session. To open the session and find its POST URL, see [MCP API Overview](../overview#legacy-sse).

<details>
<summary><b>linuxctl</b></summary>

```bash
linuxctl resource service://ssh.service/status
```

Output (Ubuntu 24.04 VPS):
<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
name: ssh.service
description: OpenBSD Secure Shell server
load_state: loaded
active_state: active
sub_state: running
fragment_path: /usr/lib/systemd/system/ssh.service
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "name": "ssh.service",
  "description": "OpenBSD Secure Shell server",
  "load_state": "loaded",
  "active_state": "active",
  "sub_state": "running",
  "fragment_path": "/usr/lib/systemd/system/ssh.service"
}
```

</TabItem>
</Tabs>

</details>

<details>
<summary><b>curl (raw MCP JSON-RPC)</b></summary>

```bash
curl -N -s --cacert mcpd.crt -H "Authorization: Bearer $MCP_TOKEN" https://localhost:9091/sse &
# server sends: event: endpoint / data: /message?session_id=...

curl -s --cacert mcpd.crt -X POST "https://localhost:9091/message?session_id=<from step 1>" \
  -H "Authorization: Bearer $MCP_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "id": "1", "method": "resources/read", "params": {"uri": "service://ssh.service/status"}}'
```

Response:
<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
name: ssh.service
description: OpenBSD Secure Shell server
load_state: loaded
active_state: active
sub_state: running
fragment_path: /usr/lib/systemd/system/ssh.service
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "jsonrpc": "2.0",
  "id": "1",
  "result": {
    "contents": [
      {
        "mimeType": "application/json",
        "text": "{\n  \"name\": \"ssh.service\",\n  \"description\": \"OpenBSD Secure Shell server\",\n  \"load_state\": \"loaded\",\n  \"active_state\": \"active\",\n  \"sub_state\": \"running\",\n  \"fragment_path\": \"/usr/lib/systemd/system/ssh.service\"\n}",
        "uri": "service://ssh.service/status"
      }
    ]
  }
}
```

</TabItem>
</Tabs>

</details>

