import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Performance

**Tool Name**: `disks/performance`

Read a block device's I/O counters from `/proc/diskstats`. It reports completed and merged requests, 512-byte sectors, time spent, in-flight requests, and weighted I/O time.

Counters accumulate from boot. To measure rates, pass `count` and `interval_seconds`. Each result covers one interval and includes bytes and operations per second for reads and writes, plus mean request time in milliseconds. Without `device` all devices are listed except `loop*` and `ram*`; a name such as `sda` (find them with `disks/list`) selects one, and an unknown name gives `no such block device`.

The snapshot defaults to a text table. Select JSON or YAML for an array of counter records. Interval sampling returns a `samples` object in JSON by default and supports YAML. For capacity use `disks/free`. For drive health use `disks/health`.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `count` | integer | no | Number of intervals, 1–10. Defaults to one in sampling mode. |
| `interval_seconds` | integer | no | Delay between reads, 1–10 seconds. Total requested duration may be at most 20 seconds. |
| `device` | string | no | Block device name such as 'sda' (see disks/list); omit for all except loop* and ram* |
| `output_format` | string | no | JSON or YAML. The default is a text table for a snapshot and JSON for interval samples. |

## Usage

### Measure I/O over two intervals

Use `disks/list` to find the block device name, then collect two samples about two seconds apart. The first read provides the baseline for the first sample.

```bash
linuxctl get disks performance vda --count 2 --interval_seconds 2 -o json
```

Example response

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
samples:
- ended_at: '2026-11-18T12:00:02Z'
  elapsed_seconds: 2
  devices:
  - device_name: vda
    reads_per_second: 20
    writes_per_second: 8
    read_bytes_per_second: 81920
    write_bytes_per_second: 32768
    mean_read_ms: 1.5
    mean_write_ms: 3
- ended_at: '2026-11-18T12:00:04Z'
  elapsed_seconds: 2
  devices:
  - device_name: vda
    reads_per_second: 0
    writes_per_second: 12
    read_bytes_per_second: 0
    write_bytes_per_second: 49152
    mean_read_ms: null
    mean_write_ms: 4
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "samples": [
    {
      "ended_at": "2026-11-18T12:00:02Z",
      "elapsed_seconds": 2,
      "devices": [
        {
          "device_name": "vda",
          "reads_per_second": 20,
          "writes_per_second": 8,
          "read_bytes_per_second": 81920,
          "write_bytes_per_second": 32768,
          "mean_read_ms": 1.5,
          "mean_write_ms": 3
        }
      ]
    },
    {
      "ended_at": "2026-11-18T12:00:04Z",
      "elapsed_seconds": 2,
      "devices": [
        {
          "device_name": "vda",
          "reads_per_second": 0,
          "writes_per_second": 12,
          "read_bytes_per_second": 0,
          "write_bytes_per_second": 49152,
          "mean_read_ms": null,
          "mean_write_ms": 4
        }
      ]
    }
  ]
}
```

</TabItem>
</Tabs>

The second interval had writes and no completed reads, so `mean_read_ms` is `null`. A device added, removed, or reset during an interval has a `status` of `new`, `missing`, or `reset` and no rates for that interval.

```bash
linuxctl get disks performance vda
```

Output (Ubuntu 24.04 VPS):

<Tabs>
<TabItem value="text" label="Text" default>

```text
Device       Reads        Writes       SectRead     SectWrite    I/O(ms)     
----------------------------------------------------------------------------
vda          18284        208946       1869176      5710280      26466       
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
        "text": "Device       Reads        Writes       SectRead     SectWrite    I/O(ms)     \n----------------------------------------------------------------------------\nvda          18284        208946       1869176      5710280      26466       \n"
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
  -d '{"jsonrpc": "2.0", "id": "1", "method": "tools/call", "params": {"name": "disks/performance", "arguments": {"device": "vda"}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
Device       Reads        Writes       SectRead     SectWrite    I/O(ms)
----------------------------------------------------------------------------
vda          18284        208946       1869176      5710280      26466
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
        "text": "Device       Reads        Writes       SectRead     SectWrite    I/O(ms)     \n----------------------------------------------------------------------------\nvda          18284        208946       1869176      5710280      26466       \n"
      }
    ]
  }
}
```

</TabItem>
</Tabs>
