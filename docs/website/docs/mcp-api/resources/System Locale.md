import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# System Locale

**URI**: `system://locale`

Read the configured locale settings, including `LANG` and any `LC_*` values.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `uri` | string | yes | Exact URI `system://locale` for `resources/read`. |

<span id="example" />

## Usage

```bash
linuxctl resource system://locale
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
Source: /etc/default/locale
LANG=C.UTF-8
```

</TabItem>
<TabItem value="json" label="JSON">

MCP response for the same request.

```text
{
  "jsonrpc": "2.0",
  "id": "35",
  "result": {
    "contents": [
      {
        "mimeType": "text/plain",
        "text": "Source: /etc/default/locale\nLANG=C.UTF-8",
        "uri": "system://locale"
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
  -d '{"jsonrpc": "2.0", "id": "35", "method": "resources/read", "params": {"uri": "system://locale"}}'
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
Source: /etc/default/locale
LANG=C.UTF-8
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "jsonrpc": "2.0",
  "id": "35",
  "result": {
    "contents": [
      {
        "mimeType": "text/plain",
        "text": "Source: /etc/default/locale\nLANG=C.UTF-8",
        "uri": "system://locale"
      }
    ]
  }
}
```

</TabItem>
</Tabs>
