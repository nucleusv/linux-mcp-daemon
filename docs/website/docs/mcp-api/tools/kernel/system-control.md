import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# System-Control

**Tool Name**: `kernel/system-control`

Read or change a running kernel parameter. It uses `/proc/sys`.

With `value` omitted it reads: `key` (dotted `net.ipv4.ip_forward` or slash form; a directory such as `net.ipv4` prints its subtree) returns `key = value` lines, and `read_all: true` (only when `key` is empty) prints every parameter, thousands of lines, uncapped. Reading needs no grant.

With `value` it WRITES: that needs `privileged: true` and a grant, is refused for keys outside the user's `sysctl.write_keys` globs in mcp-sudo.yaml, and the reply shows the value the kernel now holds. Writes last until reboot; nothing is persisted to /etc/sysctl.d.

For OS and kernel version use `system/os-release`, for memory figures `memory/usage`.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `key` | string | no | Kernel parameter name, dotted (net.ipv4.ip_forward) or slash form (net/ipv4/conf/eth0.100/rp_filter). A directory (e.g. net.ipv4) reads its whole subtree. |
| `privileged` | boolean | no | Run as root - required for writes. Needs a grant for this tool in mcp-sudo.yaml |
| `read_all` | boolean | no | Only when key is empty: read every parameter (thousands of lines, uncapped) |
| `value` | string | no | Value to write (single line). If omitted, the parameter is read. Writing needs privileged: true and a matching sysctl.write_keys grant |

## Usage

<span id="example" />

```bash
linuxctl get kernel sysctl net.ipv4.ip_forward
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
net.ipv4.ip_forward = 1
```

</TabItem>
<TabItem value="json" label="JSON">

MCP response for the same request.

```text
{
  "jsonrpc": "2.0",
  "id": "24",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "net.ipv4.ip_forward = 1"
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
  -d '{"jsonrpc": "2.0", "id": "24", "method": "tools/call", "params": {"name": "kernel/system-control", "arguments": {"key": "net.ipv4.ip_forward"}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
net.ipv4.ip_forward = 1
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "jsonrpc": "2.0",
  "id": "24",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "net.ipv4.ip_forward = 1"
      }
    ]
  }
}
```

</TabItem>
</Tabs>
