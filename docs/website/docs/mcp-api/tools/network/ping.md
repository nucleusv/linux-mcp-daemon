import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Ping

**Tool Name**: `network/ping`

Existing calls still use TCP. Use [TCP Connect](tcp-connect.md) to check a specific port in new integrations, or [ICMP Ping](icmp-ping.md) to send ICMP echo requests.

Check whether the worker can open a TCP connection to a host and port. The tool opens one connection and closes it.

The port must accept TCP connections. The default port is 80. Single attempt, no loss statistics; latency includes DNS resolution.

Read-only, but it connects off-host and honors the user's `network:` policy in mcp-sudo.yaml. `timeout` is whole seconds (default 5).

A failed connect is not a tool error: the JSON has `success: false` and an `error` text. Returns JSON with host, port, success, latency_ms and error.

For DNS only use `network/nslookup`, for the hop path `network/trace-path`, for an HTTP check `network/curl`.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `host` | string | yes | Hostname or IP address to connect to |
| `port` | number | no | TCP port, whole number (default 80) |
| `timeout` | number | no | Seconds, whole number (default 5) |

## Usage

<span id="example" />

Use the `linuxctl` command or send the JSON-RPC example through a legacy SSE session. To open the session and find its POST URL, see [MCP API Overview](../../overview#legacy-sse).

<details>
<summary><b>linuxctl</b></summary>

```bash
linuxctl get network ping 127.0.0.1
```

Output:
<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
host: 127.0.0.1
port: 80
success: false
latency_ms: 0.264
error: 'dial tcp 127.0.0.1:80: connect: connection refused'
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "host": "127.0.0.1",
  "port": 80,
  "success": false,
  "latency_ms": 0.264,
  "error": "dial tcp 127.0.0.1:80: connect: connection refused"
}
```

</TabItem>
</Tabs>

</details>

<details>
<summary><b>curl (raw MCP JSON-RPC)</b></summary>

```bash
# 1. Open the SSE stream (in the background) and capture the one-time POST endpoint
curl -N -s --cacert mcpd.crt -H "Authorization: Bearer $MCP_TOKEN" https://localhost:9091/sse &
# server sends: event: endpoint / data: /message?session_id=...

# 2. POST the tools/call request to that endpoint
curl -s --cacert mcpd.crt -X POST "https://localhost:9091/message?session_id=<from step 1>" \
  -H "Authorization: Bearer $MCP_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "id": "1", "method": "tools/call", "params": {"name": "network/ping", "arguments": {"host": "127.0.0.1"}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

Response:
<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
host: 127.0.0.1
port: 80
success: false
latency_ms: 0.264
error: 'dial tcp 127.0.0.1:80: connect: connection refused'
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "jsonrpc": "2.0",
  "id": "16",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "{\n  \"host\": \"127.0.0.1\",\n  \"port\": 80,\n  \"success\": false,\n  \"latency_ms\": 0.264,\n  \"error\": \"dial tcp 127.0.0.1:80: connect: connection refused\"\n}"
      }
    ]
  }
}
```

</TabItem>
</Tabs>

</details>

