import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Hardware Devices

**URI Template**: `devices://{type}`

Choose `usb`, `pci`, or `dmi` to read the corresponding hardware inventory.

## Arguments

Substitute the values below and pass the completed URI as the string argument `uri` to `resources/read`.

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `type` | string | yes | `usb`, `pci`, or `dmi`. Each choice requires an elevated grant for its resource URI. |

<span id="example" />

## Usage

Use the `linuxctl` command or send the JSON-RPC example through a legacy SSE session. To open the session and find its POST URL, see [MCP API Overview](../overview#legacy-sse).

<details>
<summary><b>linuxctl</b></summary>

```bash
linuxctl resource devices://usb
```

Output (Ubuntu 24.04 VPS):
<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
- bus_id: usb1
  vendor_id: 1d6b
  product_id: '0001'
  manufacturer: Linux 6.8.0-142-generic uhci_hcd
  product: UHCI Host Controller
```

</TabItem>
<TabItem value="json" label="JSON">

```json
[
  {
    "bus_id": "usb1",
    "vendor_id": "1d6b",
    "product_id": "0001",
    "manufacturer": "Linux 6.8.0-142-generic uhci_hcd",
    "product": "UHCI Host Controller"
  }
]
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
  -d '{"jsonrpc": "2.0", "id": "1", "method": "resources/read", "params": {"uri": "devices://usb"}}'
```

Response:
<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
- bus_id: usb1
  vendor_id: 1d6b
  product_id: '0001'
  manufacturer: Linux 6.8.0-142-generic uhci_hcd
  product: UHCI Host Controller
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
        "text": "[\n  {\n    \"bus_id\": \"usb1\",\n    \"vendor_id\": \"1d6b\",\n    \"product_id\": \"0001\",\n    \"manufacturer\": \"Linux 6.8.0-142-generic uhci_hcd\",\n    \"product\": \"UHCI Host Controller\"\n  }\n]",
        "uri": "devices://usb"
      }
    ]
  }
}
```

</TabItem>
</Tabs>

</details>

