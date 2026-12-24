import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# DMI Hardware Info

**URI**: `devices://dmi`

Read the hardware inventory reported by the system firmware. It includes memory banks, BIOS information, and chassis details, similar to the corresponding sections of `lshw` or `hwinfo`.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `uri` | string | yes | Exact URI `devices://dmi` for `resources/read`. Requires an explicit resource grant in `mcp-sudo.yaml`. |

<span id="example" />

## Usage

```bash
linuxctl resource devices://dmi
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
Error: DMI data not available on this system
 (Code: -32603)
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"Error: DMI data not available on this system\n (Code: -32603)\n"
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
  -d '{"jsonrpc": "2.0", "id": "d1", "method": "resources/read", "params": {"uri": "devices://dmi"}}'
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
jsonrpc: '2.0'
id: d1
error:
  code: -32603
  message: 'DMI data not available on this system

    '
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "jsonrpc": "2.0",
  "id": "d1",
  "error": {
    "code": -32603,
    "message": "DMI data not available on this system\n"
  }
}
```

</TabItem>
</Tabs>
