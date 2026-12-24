import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Network Routes

**URI**: `network://routes`

See the host’s IPv4 routes from `/proc/net/route`. To check whether a TCP port is reachable, use [network/ping](../tools/network/ping.md).

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `uri` | string | yes | Exact URI `network://routes` for `resources/read`. |

<span id="example" />

## Usage

```bash
linuxctl resource network://routes
```

Output (Ubuntu 24.04 VPS, first 25 lines):

<Tabs>
<TabItem value="text" label="Text" default>

```text
[
  {
    "destination": "0.0.0.0/0",
    "gateway": "203.0.113.1",
    "iface": "eth0",
    "metric": 100,
    "flags": [
      "up",
      "gateway"
    ],
    "mtu": 0,
    "window": 0,
    "irtt": 0,
    "default": true
  },
  {
    "destination": "1.1.1.1/32",
    "gateway": "203.0.113.1",
    "iface": "eth0",
    "metric": 100,
    "flags": [
      "up",
      "gateway",
      "host"
    ],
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
    "contents": [
      {
        "mimeType": "application/json",
        "text": "[\n  {\n    \"destination\": \"0.0.0.0/0\",\n    \"gateway\": \"203.0.113.1\",\n    \"iface\": \"eth0\",\n    \"metric\": 100,\n    \"flags\": [\n      \"up\",\n      \"gateway\"\n    ],\n    \"mtu\": 0,\n    \"window\": 0,\n    \"irtt\": 0,\n    \"default\": true\n  },\n  {\n    \"destination\": \"1.1.1.1/32\",\n    \"gateway\": \"203.0.113.1\",\n    \"iface\": \"eth0\",\n    \"metric\": 100,\n    \"flags\": [\n      \"up\",\n      \"gateway\",\n      \"host\"\n    ],\n...",
        "uri": "network://routes"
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
  -d '{"jsonrpc": "2.0", "id": "1", "method": "resources/read", "params": {"uri": "network://routes"}}'
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
[
  {
    "destination": "0.0.0.0/0",
    "gateway": "203.0.113.1",
    "iface": "eth0",
    "metric": 100,
    "flags": [
      "up",
      "gateway"
    ],
    "mtu": 0,
    "window": 0,
    "irtt": 0,
    "default": true
  },
  {
    "destination": "1.1.1.1/32",
    "gateway": "203.0.113.1",
    "iface": "eth0",
    "metric": 100,
    "flags": [
      "up",
      "gateway",
      "host"
    ],
...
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
        "mimeType": "application/json",
        "text": "[\n  {\n    \"destination\": \"0.0.0.0/0\",\n    \"gateway\": \"203.0.113.1\",\n    \"iface\": \"eth0\",\n    \"metric\": 100,\n    \"flags\": [\n      \"up\",\n      \"gateway\"\n    ],\n    \"mtu\": 0,\n    \"window\": 0,\n    \"irtt\": 0,\n    \"default\": true\n  },\n  {\n    \"destination\": \"1.1.1.1/32\",\n    \"gateway\": \"203.0.113.1\",\n    \"iface\": \"eth0\",\n    \"metric\": 100,\n    \"flags\": [\n      \"up\",\n      \"gateway\",\n      \"host\"\n    ],\n...",
        "uri": "network://routes"
      }
    ]
  }
}
```

</TabItem>
</Tabs>
