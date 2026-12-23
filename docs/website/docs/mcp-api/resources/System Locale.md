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

Use the `linuxctl` command or send the JSON-RPC example through a legacy SSE session. To open the session and find its POST URL, see [MCP API Overview](../overview#legacy-sse).

<details>
<summary><b>linuxctl</b></summary>

```bash
linuxctl resource system://locale
```

Output:
```text
Source: /etc/default/locale
LANG=C.UTF-8
```

</details>

<details>
<summary><b>curl (raw MCP JSON-RPC)</b></summary>

```bash
curl -N -s --cacert mcpd.crt -H "Authorization: Bearer $MCP_TOKEN" https://localhost:9091/sse &
# server sends: event: endpoint / data: /message?session_id=...

curl -s --cacert mcpd.crt -X POST "https://localhost:9091/message?session_id=<from step 1>" \
  -H "Authorization: Bearer $MCP_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "id": "1", "method": "resources/read", "params": {"uri": "system://locale"}}'
```

Response:
<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
Source: /etc/default/locale
LANG=C.UTF-8
```

</TabItem>
<TabItem value="json" label="JSON">

```json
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

</details>

