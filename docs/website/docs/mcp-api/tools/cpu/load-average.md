import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Load-Average

**Tool Name**: `cpu/load-average`

Use the 1-, 5-, and 15-minute load averages to see how much work is waiting for CPU or I/O.

Read-only; the only parameter is `output_format`. Load counts runnable plus uninterruptible tasks, not CPU percent: compare it with the number of logical CPUs from `cpu/list`.

Text is `Load Average: 0.52, 0.48, 0.45`; `output_format: json` (also yaml/table/wide) returns an object with numbers `1_min`, `5_min`, `15_min`. For per-process CPU use `processes/top`, for memory `memory/usage`.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `output_format` | string | no | Use json for structured output (yaml, table and wide return the same JSON); default is text |

## Usage

<span id="example" />

```bash
linuxctl get cpu load-average
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
Load Average: 0.59, 2.59, 4.79
```

</TabItem>
<TabItem value="json" label="JSON">

MCP response for the same request.

```text
{
  "jsonrpc": "2.0",
  "id": "26",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "Load Average: 0.59, 2.59, 4.79"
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
  -d '{"jsonrpc": "2.0", "id": "26", "method": "tools/call", "params": {"name": "cpu/load-average", "arguments": {}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
Load Average: 0.59, 2.59, 4.79
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "jsonrpc": "2.0",
  "id": "26",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "Load Average: 0.59, 2.59, 4.79"
      }
    ]
  }
}
```

</TabItem>
</Tabs>
