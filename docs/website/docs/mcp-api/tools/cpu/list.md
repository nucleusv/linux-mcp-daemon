import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# List

**Tool Name**: `cpu/list`

See the logical processors Linux reports in `/proc/cpuinfo`.

Text output shows the number of logical processors and, for the first processor only, vendor, model name, MHz (or BogoMIPS) and cache size. `output_format: json` (also yaml/table/wide) returns an array with one object per logical CPU using /proc/cpuinfo's own field names, which differ by architecture (x86 `model name`, `cpu MHz`, `flags`; ARM `CPU implementer`).

It does not report sockets, cores or threads separately, and `topology_only` has no effect. For current load use `cpu/load-average`, for per-process CPU `processes/top`, for OS and kernel `system/os-release`.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `output_format` | string | no | Use json for structured output (yaml, table and wide return the same JSON); default is text |
| `topology_only` | boolean | no | Has no effect: accepted but ignored, the output is the same |

## Usage

<span id="example" />

```bash
linuxctl get cpu
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
CPU Information (Total Processors: 4)
Vendor ID: 0x61
Model Name: 8
CPU MHz/BogoMIPS: 48.00
Cache Size: N/A
```

</TabItem>
<TabItem value="json" label="JSON">

MCP response for the same request.

```text
{
  "jsonrpc": "2.0",
  "id": "25",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "CPU Information (Total Processors: 4)\nVendor ID: 0x61\nModel Name: 8\nCPU MHz/BogoMIPS: 48.00\nCache Size: N/A"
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
  -d '{"jsonrpc": "2.0", "id": "25", "method": "tools/call", "params": {"name": "cpu/list", "arguments": {}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
CPU Information (Total Processors: 4)
Vendor ID: 0x61
Model Name: 8
CPU MHz/BogoMIPS: 48.00
Cache Size: N/A
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "jsonrpc": "2.0",
  "id": "25",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "CPU Information (Total Processors: 4)\nVendor ID: 0x61\nModel Name: 8\nCPU MHz/BogoMIPS: 48.00\nCache Size: N/A"
      }
    ]
  }
}
```

</TabItem>
</Tabs>
