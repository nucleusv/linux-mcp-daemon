import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Memory Usage

**Tool Name**: `memory/usage`

Check the host's memory and swap usage. It reads `/proc/meminfo`.

`used` is total minus `available` (MemAvailable). If MemAvailable is missing or exceeds total, available is estimated as free + buffers + cached + reclaimable slab, capped at total.

Text output is a `free`-like table with Mem: and Swap: rows (bytes, or e.g. `1.8Gi` with `human_readable`); `detailed: true` returns the raw /proc/meminfo instead, but only for text output (it is ignored with `output_format: json`). JSON (also yaml/table/wide) returns an object (total, used, free, shared, buffCache, available, swap_total, swap_used, swap_free) in bytes; `human_readable` is ignored there.

For per-process memory use `processes/top` or `processes/list`, for CPU load `cpu/load-average`.

Sizes are in **bytes** by default, laid out like `free -b` with a `Swap` row; `human_readable: true` gives `free -h`. Structured output (`json`/`yaml`) is always in bytes.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `detailed` | boolean | no | Return the raw /proc/meminfo instead of the summary (text output only; ignored with output_format json) |
| `human_readable` | boolean | no | Sizes like free -h (1.8Gi); default is bytes |
| `output_format` | string | no | Use json for structured output (yaml, table and wide return the same JSON); default is text |

## Usage

<span id="example" />

```bash
linuxctl get memory usage
```

Output (Ubuntu 24.04 VPS, 2 GB RAM):

<Tabs>
<TabItem value="text" label="Text" default>

```text
              total         used         free       shared   buff/cache    available
Mem:     1984503808    552292352    366071808      4481024   1271738368   1432211456
Swap:    3955224576            0   3955224576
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
        "text": "              total         used         free       shared   buff/cache    available\nMem:     1984503808    552292352    366071808      4481024   1271738368   1432211456\nSwap:    3955224576            0   3955224576\n"
      }
    ]
  }
}
```

</TabItem>
</Tabs>

### Use human-readable sizes

```bash
linuxctl get memory usage --human_readable true
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
              total         used         free       shared   buff/cache    available
Mem:          1.8Gi        527Mi        357Mi        4.3Mi        1.2Gi        1.3Gi
Swap:         3.7Gi           0B        3.7Gi
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"              total         used         free       shared   buff/cache    available\nMem:          1.8Gi        527Mi        357Mi        4.3Mi        1.2Gi        1.3Gi\nSwap:         3.7Gi           0B        3.7Gi\n"
```

</TabItem>
</Tabs>

### Request JSON

```bash
linuxctl get memory usage -o json
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
available: 1450258432
buffCache: 1271738368
free: 384110592
shared: 4481024
swap_free: 3955224576
swap_total: 3955224576
swap_used: 0
total: 1984503808
used: 534245376
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "available": 1450258432,
  "buffCache": 1271738368,
  "free": 384110592,
  "shared": 4481024,
  "swap_free": 3955224576,
  "swap_total": 3955224576,
  "swap_used": 0,
  "total": 1984503808,
  "used": 534245376
}
```

</TabItem>
</Tabs>

In this sample, `1984503808 - 1450258432` gives `534245376` bytes used. `free` is the memory currently unused. `available` estimates how much memory the kernel can give applications, including memory it can reclaim.

### Read raw kernel counters

Use the detailed view to check the kernel's `MemAvailable` value and see counters such as buffers and reclaimable slab.

```bash
linuxctl get memory usage --detailed true
```

The first three counters in this example come directly from `/proc/meminfo`.

<Tabs>
<TabItem value="text" label="Text" default>

```text
MemTotal:        1937992 kB
MemFree:          357492 kB
MemAvailable:    1398644 kB
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"MemTotal:        1937992 kB\nMemFree:          357492 kB\nMemAvailable:    1398644 kB\n"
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
  -d '{"jsonrpc": "2.0", "id": "1", "method": "tools/call", "params": {"name": "memory/usage", "arguments": {}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
              total         used         free       shared   buff/cache    available
Mem:     1984503808    552292352    366071808      4481024   1271738368   1432211456
Swap:    3955224576            0   3955224576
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
        "text": "              total         used         free       shared   buff/cache    available\nMem:     1984503808    552292352    366071808      4481024   1271738368   1432211456\nSwap:    3955224576            0   3955224576\n"
      }
    ]
  }
}
```

</TabItem>
</Tabs>
