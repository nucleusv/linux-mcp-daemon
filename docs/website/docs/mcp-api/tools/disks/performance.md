# Performance

**Tool Name**: `disks/performance`

Read a block device's I/O counters from `/proc/diskstats`. It reports completed and merged requests, 512-byte sectors, time spent, in-flight requests, and weighted I/O time.

Use `device` to select a block device such as `sda`. Find its name with `disks/list`. Without `device`, the tool lists all visible block devices except `loop*` and `ram*`. An unknown name returns `no such block device`.

## Read counters or measure rates

With neither `count` nor `interval_seconds`, the tool reads cumulative counters once. The default output is a text table. With `output_format: json` or `yaml`, it returns an array of device records.

Set `count` or `interval_seconds` to sample across intervals. The response contains a `samples` array in JSON by default or YAML when requested. Each sample includes its end time, elapsed seconds, transferred bytes and completed operations per second for reads and writes, and mean request times in milliseconds. A missing, newly visible, or reset device has a status field in place of rates for that interval.

```bash
linuxctl get disks performance vda --count 3 --interval_seconds 2
```

Use `disks/free` to check capacity or `disks/health` to read SMART data.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `count` | integer | no | Number of intervals, 1–10. Defaults to one in sampling mode. |
| `interval_seconds` | integer | no | Delay between reads, from 1 to 10 seconds. Defaults to 1 in sampling mode. Multiply by `count` to get the requested duration, up to 20 seconds. |
| `device` | string | no | Block device name such as 'sda' (see disks/list); omit for all except loop* and ram* |
| `output_format` | string | no | Use `json` or `yaml` for structured output. The default is a text table for one read and JSON for interval samples. |

## Measure I/O over two intervals

Use `disks/list` to find the block device name, then collect two samples about two seconds apart. The first read provides the baseline for the first sample.

```bash
linuxctl get disks performance vda --count 2 --interval_seconds 2 -o json
```

Example response

```json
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

The second interval had writes and no completed reads, so `mean_read_ms` is `null`. A device added, removed, or reset during an interval has a `status` of `new`, `missing`, or `reset` and no rates for that interval.

## Example

Use the `linuxctl` command or send the JSON-RPC example through a legacy SSE session. To open the session and find its POST URL, see [MCP API Overview](../../overview#legacy-sse).

<details>
<summary><b>linuxctl</b></summary>

```bash
linuxctl get disks performance vda
```

Output (Ubuntu 24.04 VPS):
```text
Device       Reads        Writes       SectRead     SectWrite    I/O(ms)     
----------------------------------------------------------------------------
vda          18284        208946       1869176      5710280      26466       
```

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
  -d '{"jsonrpc": "2.0", "id": "1", "method": "tools/call", "params": {"name": "disks/performance", "arguments": {"device": "vda"}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

Response:
```json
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

</details>

