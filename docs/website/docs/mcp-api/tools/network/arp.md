import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Arp

**Tool Name**: `network/arp`

Look up IPv4 addresses and MAC addresses in the kernel's ARP cache. It reads `/proc/net/arp` in the daemon's network namespace.

Only cached IPv4 neighbours appear. `interface` is an exact device name (`eth0`); omit it for all.

For sockets and connections use `network/connections`, for reachability `network/ping`. Always returns JSON: an array of objects (ip_address, hw_type and flags as raw hex such as `0x1`, hw_address, mask, device).

When nothing matches the output is `null`, not `[]`.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `interface` | string | no | Exact interface name such as eth0; omit for all interfaces |

## Usage

<span id="example" />

```bash
linuxctl get network arp
```

Output (Ubuntu 24.04 VPS, first 25 lines):

<Tabs>
<TabItem value="text" label="Text" default>

```text
[
  {
    "ip_address": "172.29.172.2",
    "hw_type": "0x1",
    "flags": "0x2",
    "hw_address": "52:db:73:89:f9:26",
    "mask": "*",
    "device": "amn0"
  },
  {
    "ip_address": "172.17.0.3",
    "hw_type": "0x1",
    "flags": "0x2",
    "hw_address": "6a:14:de:e7:cd:85",
    "mask": "*",
    "device": "docker0"
  },
  {
    "ip_address": "172.29.172.4",
    "hw_type": "0x1",
    "flags": "0x0",
    "hw_address": "00:00:00:00:00:00",
    "mask": "*",
    "device": "amn0"
  },
...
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
        "text": "[\n  {\n    \"ip_address\": \"172.29.172.2\",\n    \"hw_type\": \"0x1\",\n    \"flags\": \"0x2\",\n    \"hw_address\": \"52:db:73:89:f9:26\",\n    \"mask\": \"*\",\n    \"device\": \"amn0\"\n  },\n  {\n    \"ip_address\": \"172.17.0.3\",\n    \"hw_type\": \"0x1\",\n    \"flags\": \"0x2\",\n    \"hw_address\": \"6a:14:de:e7:cd:85\",\n    \"mask\": \"*\",\n    \"device\": \"docker0\"\n  },\n  {\n    \"ip_address\": \"172.29.172.4\",\n    \"hw_type\": \"0x1\",\n    \"flags\": \"0x0\",\n    \"hw_address\": \"00:00:00:00:00:00\",\n    \"mask\": \"*\",\n    \"device\": \"amn0\"\n  },\n..."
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
  -d '{"jsonrpc": "2.0", "id": "1", "method": "tools/call", "params": {"name": "network/arp", "arguments": {}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
[
  {
    "ip_address": "172.29.172.2",
    "hw_type": "0x1",
    "flags": "0x2",
    "hw_address": "52:db:73:89:f9:26",
    "mask": "*",
    "device": "amn0"
  },
  {
    "ip_address": "172.17.0.3",
    "hw_type": "0x1",
    "flags": "0x2",
    "hw_address": "6a:14:de:e7:cd:85",
    "mask": "*",
    "device": "docker0"
  },
  {
    "ip_address": "172.29.172.4",
    "hw_type": "0x1",
    "flags": "0x0",
    "hw_address": "00:00:00:00:00:00",
    "mask": "*",
    "device": "amn0"
  },
...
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
        "text": "[\n  {\n    \"ip_address\": \"172.29.172.2\",\n    \"hw_type\": \"0x1\",\n    \"flags\": \"0x2\",\n    \"hw_address\": \"52:db:73:89:f9:26\",\n    \"mask\": \"*\",\n    \"device\": \"amn0\"\n  },\n  {\n    \"ip_address\": \"172.17.0.3\",\n    \"hw_type\": \"0x1\",\n    \"flags\": \"0x2\",\n    \"hw_address\": \"6a:14:de:e7:cd:85\",\n    \"mask\": \"*\",\n    \"device\": \"docker0\"\n  },\n  {\n    \"ip_address\": \"172.29.172.4\",\n    \"hw_type\": \"0x1\",\n    \"flags\": \"0x0\",\n    \"hw_address\": \"00:00:00:00:00:00\",\n    \"mask\": \"*\",\n    \"device\": \"amn0\"\n  },\n..."
      }
    ]
  }
}
```

</TabItem>
</Tabs>
