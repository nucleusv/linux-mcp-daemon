import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# System Hostname

**URI**: `system://hostname`

Read the hostname set on the system. To look up DNS records for a name, use [network/nslookup](../tools/network/nslookup.md).

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `uri` | string | yes | Exact URI `system://hostname` for `resources/read`. |

<span id="example" />

## Usage

```bash
linuxctl resource system://hostname
```

Output (Ubuntu 24.04 VPS):

<Tabs>
<TabItem value="text" label="Text" default>

```text
vps.example.com
```

</TabItem>
<TabItem value="json" label="JSON">

MCP response for the same request.

```text
{
  "jsonrpc": "2.0",
  "id": "1",
  "result": {
    "contents": [
      {
        "mimeType": "text/plain",
        "text": "vps.example.com",
        "uri": "system://hostname"
      }
    ]
  }
}
```

</TabItem>
</Tabs>

### Read the resource through MCP

Use the POST URL from your [legacy SSE session](../overview#legacy-sse).

```bash
curl -N -s --cacert mcpd.crt -H "Authorization: Bearer $MCP_TOKEN" https://localhost:9091/sse &
# server sends: event: endpoint / data: /message?session_id=...

curl -s --cacert mcpd.crt -X POST "https://localhost:9091/message?session_id=<from step 1>" \
  -H "Authorization: Bearer $MCP_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "id": "1", "method": "resources/read", "params": {"uri": "system://hostname"}}'
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
vps.example.com
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "jsonrpc": "2.0",
  "id": "1",
  "result": {
    "contents": [
      {
        "mimeType": "text/plain",
        "text": "vps.example.com",
        "uri": "system://hostname"
      }
    ]
  }
}
```

</TabItem>
</Tabs>
