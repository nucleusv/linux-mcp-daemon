import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# PCI Devices

**URI**: `devices://pci`

List PCI devices, including network cards, GPUs, and controllers. The result is similar to `lspci`.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `uri` | string | yes | Exact URI `devices://pci` for `resources/read`. Requires an explicit resource grant in `mcp-sudo.yaml`. |

<span id="example" />

## Usage

```bash
linuxctl resource devices://pci
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
[
  {
    "slot": "0000:00:00.0",
    "vendor_id": "0x106b",
    "device_id": "0x1a05",
    "class": "0x060000"
  },
  {
    "slot": "0000:00:01.0",
    "vendor_id": "0x1af4",
    "device_id": "0x1041",
    "class": "0x020000"
  },
  {
    "slot": "0000:00:05.0",
    "vendor_id": "0x1af4",
    "device_id": "0x1043",
    "class": "0x078000"
  },
  {
    "slot": "0000:00:06.0",
    "vendor_id": "0x1af4",
    "device_id": "0x1042",
    "class": "0x018000"
  },
  {
    "slot": "0000:00:07.0",
    "vendor_id": "0x1af4",
    "device_id": "0x1042",
    "class": "0x018000"
  },
  {
    "slot": "0000:00:08.0",
    "vendor_id": "0x1af4",
    "device_id": "0x105a",
    "class": "0x018000"
  },
  {
    "slot": "0000:00:09.0",
    "vendor_id": "0x1af4",
    "device_id": "0x105a",
    "class": "0x018000"
  },
  {
    "slot": "0000:00:0a.0",
    "vendor_id": "0x1af4",
    "device_id": "0x105a",
    "cl
...
```

</TabItem>
<TabItem value="json" label="JSON">

MCP response for the same request.

```text
{
  "jsonrpc": "2.0",
  "id": "39",
  "result": {
    "contents": [
      {
        "mimeType": "application/json",
        "text": "[\n  {\n    \"slot\": \"0000:00:00.0\",\n    \"vendor_id\": \"0x106b\",\n    \"device_id\": \"0x1a05\",\n    \"class\": \"0x060000\"\n  },\n  {\n    \"slot\": \"0000:00:01.0\",\n    \"vendor_id\": \"0x1af4\",\n    \"device_id\": \"0x1041\",\n    \"class\": \"0x020000\"\n  },\n  {\n    \"slot\": \"0000:00:05.0\",\n    \"vendor_id\": \"0x1af4\",\n    \"device_id\": \"0x1043\",\n    \"class\": \"0x078000\"\n  },\n  {\n    \"slot\": \"0000:00:06.0\",\n    \"vendor_id\": \"0x1af4\",\n    \"device_id\": \"0x1042\",\n    \"class\": \"0x018000\"\n  },\n  {\n    \"slot\": \"0000:00:07.0\",\n    \"vendor_id\": \"0x1af4\",\n    \"device_id\": \"0x1042\",\n    \"class\": \"0x018000\"\n  },\n  {\n    \"slot\": \"0000:00:08.0\",\n    \"vendor_id\": \"0x1af4\",\n    \"device_id\": \"0x105a\",\n    \"class\": \"0x018000\"\n  },\n  {\n    \"slot\": \"0000:00:09.0\",\n    \"vendor_id\": \"0x1af4\",\n    \"device_id\": \"0x105a\",\n    \"class\": \"0x018000\"\n  },\n  {\n    \"slot\": \"0000:00:0a.0\",\n    \"vendor_id\": \"0x1af4\",\n    \"device_id\": \"0x105a\",\n    \"cl\n...",
        "uri": "devices://pci"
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
  -d '{"jsonrpc": "2.0", "id": "39", "method": "resources/read", "params": {"uri": "devices://pci"}}'
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
[
  {
    "slot": "0000:00:00.0",
    "vendor_id": "0x106b",
    "device_id": "0x1a05",
    "class": "0x060000"
  },
  {
    "slot": "0000:00:01.0",
    "vendor_id": "0x1af4",
    "device_id": "0x1041",
    "class": "0x020000"
  },
  {
    "slot": "0000:00:05.0",
    "vendor_id": "0x1af4",
    "device_id": "0x1043",
    "class": "0x078000"
  },
  {
    "slot": "0000:00:06.0",
    "vendor_id": "0x1af4",
    "device_id": "0x1042",
    "class": "0x018000"
  },
  {
    "slot": "0000:00:07.0",
    "vendor_id": "0x1af4",
    "device_id": "0x1042",
    "class": "0x018000"
  },
  {
    "slot": "0000:00:08.0",
    "vendor_id": "0x1af4",
    "device_id": "0x105a",
    "class": "0x018000"
  },
  {
    "slot": "0000:00:09.0",
    "vendor_id": "0x1af4",
    "device_id": "0x105a",
    "class": "0x018000"
  },
  {
    "slot": "0000:00:0a.0",
    "vendor_id": "0x1af4",
    "device_id": "0x105a",
    "cl
...
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "jsonrpc": "2.0",
  "id": "39",
  "result": {
    "contents": [
      {
        "mimeType": "application/json",
        "text": "[\n  {\n    \"slot\": \"0000:00:00.0\",\n    \"vendor_id\": \"0x106b\",\n    \"device_id\": \"0x1a05\",\n    \"class\": \"0x060000\"\n  },\n  {\n    \"slot\": \"0000:00:01.0\",\n    \"vendor_id\": \"0x1af4\",\n    \"device_id\": \"0x1041\",\n    \"class\": \"0x020000\"\n  },\n  {\n    \"slot\": \"0000:00:05.0\",\n    \"vendor_id\": \"0x1af4\",\n    \"device_id\": \"0x1043\",\n    \"class\": \"0x078000\"\n  },\n  {\n    \"slot\": \"0000:00:06.0\",\n    \"vendor_id\": \"0x1af4\",\n    \"device_id\": \"0x1042\",\n    \"class\": \"0x018000\"\n  },\n  {\n    \"slot\": \"0000:00:07.0\",\n    \"vendor_id\": \"0x1af4\",\n    \"device_id\": \"0x1042\",\n    \"class\": \"0x018000\"\n  },\n  {\n    \"slot\": \"0000:00:08.0\",\n    \"vendor_id\": \"0x1af4\",\n    \"device_id\": \"0x105a\",\n    \"class\": \"0x018000\"\n  },\n  {\n    \"slot\": \"0000:00:09.0\",\n    \"vendor_id\": \"0x1af4\",\n    \"device_id\": \"0x105a\",\n    \"class\": \"0x018000\"\n  },\n  {\n    \"slot\": \"0000:00:0a.0\",\n    \"vendor_id\": \"0x1af4\",\n    \"device_id\": \"0x105a\",\n    \"cl\n...",
        "uri": "devices://pci"
      }
    ]
  }
}
```

</TabItem>
</Tabs>
