import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# System Activity

**Tool Name**: `system/activity`

Measure current Linux activity over a few seconds. The tool reads an initial snapshot, waits for the requested interval, and reads again. Each result covers one interval. Gauges such as available memory describe the end of that interval. Rates use the actual elapsed time.

## Arguments

| Argument | Type | Description |
| --- | --- | --- |
| `view` | string | Report to collect. The default is `vmstat`. |
| `count` | integer | Number of results, from 1 to 10. The default is 1. |
| `interval_seconds` | integer | Delay between reads, from 1 to 10 seconds. The default is 1. |

`count × interval_seconds` must be 20 seconds or less.

## Views

| View | What it reports |
| --- | --- |
| `vmstat` | CPU percentages, runnable and blocked tasks, memory and swap in bytes, swap in and out in pages per second, block reads and writes in bytes per second, page faults, interrupts, and context switches per second. |
| `cpu` | Total CPU time by category as a percentage of elapsed CPU time. Guest time is reported separately from user and nice time. |
| `load` | Load averages over 1, 5, and 15 minutes, with current runnable, blocked, and total task counts when available. |
| `memory` | Total, free, available, and used memory, buffers, cache, reclaimable slab memory, and swap in bytes. Used memory is total minus available. |
| `paging` | Swap in and out in pages per second, block reads and writes in bytes per second, and total and major page faults per second. |
| `disk` | Reads and writes per second, bytes per second, and mean request time in milliseconds for each disk. This view uses the same sampler as [disk performance](../disks/performance). |
| `network` | Received and sent bytes, packets, errors, and dropped packets per second for each interface in the worker's network namespace. |

Most views describe the worker's Linux procfs. Inside a container, that can include host-wide counters. When comparing with `vmstat`, use its interval rows. Its `bi` and `bo` columns use KiB per second, so divide the MCP byte rates by 1,024 first.

The response contains the selected `view`, the `scope`, and a `samples` array ordered by `ended_at` in UTC. Each sample includes `elapsed_seconds`. An unavailable counter is omitted. A measured zero is returned as 0. If a procfs read fails, check `unavailable_sources` or `unavailable_baseline_sources`. When a counter drops between reads, the affected rate is omitted and the reset is reported. An interface or device that appears or disappears during the interval is reported as `new` or `missing`.

## Usage

<span id="examples" />

The `linuxctl` examples were captured over HTTPS from a Docker test instance. JSON values are shown as returned. For disk and network, the examples show one row from the relevant array.

### Overview across two intervals

<details>
<summary><b>linuxctl and JSON output</b></summary>

```bash
linuxctl get system activity --view vmstat --interval_seconds 1 --count 2 -o json
```

**Output**

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
view: vmstat
scope: worker procfs
samples:
- block_read_bytes_per_second: 0
  block_write_bytes_per_second: 0
  blocked_tasks: 0
  buffers_bytes: 102739968
  cached_bytes: 6274351104
  context_switches_per_second: 16841.93801380515
  cpu_percent:
    guest: 0
    guest_nice: 0
    idle: 76.05633802816901
    iowait: 0
    irq: 0
    nice: 0
    softirq: 1.232394366197183
    steal: 1.408450704225352
    system: 11.091549295774648
    user: 10.211267605633802
  cpu_status: available
  elapsed_seconds: 1.002675582
  ended_at: '2026-12-21T18:22:15.666226569Z'
  interrupts_per_second: 11880.213514564275
  major_page_faults_per_second: 0
  memory_available_bytes: 5644718080
  memory_free_bytes: 914653184
  memory_total_bytes: 12536066048
  memory_used_bytes: 6891347968
  page_faults_per_second: 817.8118772618121
  reclaimable_slab_bytes: 998703104
  runnable_tasks: 5
  swap_free_bytes: 0
  swap_in_pages_per_second: 0
  swap_out_pages_per_second: 0
  swap_total_bytes: 0
  swap_used_bytes: 0
- block_read_bytes_per_second: 2764739.914891628
  block_write_bytes_per_second: 351207.7292181389
  blocked_tasks: 1
  buffers_bytes: 102739968
  cached_bytes: 6277140480
  context_switches_per_second: 21665.334177161378
  cpu_percent:
    guest: 0
    guest_nice: 0
    idle: 46.95652173913044
    iowait: 5.043478260869565
    irq: 0
    nice: 0
    softirq: 1.9130434782608696
    steal: 3.4782608695652173
    system: 18.434782608695652
    user: 24.17391304347826
  cpu_status: available
  elapsed_seconds: 1.00298476
  ended_at: '2026-12-21T18:22:16.669211513Z'
  interrupts_per_second: 15616.388827283878
  major_page_faults_per_second: 674.9853307840889
  memory_available_bytes: 5641076736
  memory_free_bytes: 908320768
  memory_total_bytes: 12536066048
  memory_used_bytes: 6894989312
  page_faults_per_second: 8856.56527822018
  reclaimable_slab_bytes: 998703104
  runnable_tasks: 16
  swap_free_bytes: 0
  swap_in_pages_per_second: 0
  swap_out_pages_per_second: 0
  swap_total_bytes: 0
  swap_used_bytes: 0
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "view": "vmstat",
  "scope": "worker procfs",
  "samples": [
    {
      "block_read_bytes_per_second": 0,
      "block_write_bytes_per_second": 0,
      "blocked_tasks": 0,
      "buffers_bytes": 102739968,
      "cached_bytes": 6274351104,
      "context_switches_per_second": 16841.93801380515,
      "cpu_percent": {
        "guest": 0,
        "guest_nice": 0,
        "idle": 76.05633802816901,
        "iowait": 0,
        "irq": 0,
        "nice": 0,
        "softirq": 1.232394366197183,
        "steal": 1.408450704225352,
        "system": 11.091549295774648,
        "user": 10.211267605633802
      },
      "cpu_status": "available",
      "elapsed_seconds": 1.002675582,
      "ended_at": "2026-12-21T18:22:15.666226569Z",
      "interrupts_per_second": 11880.213514564275,
      "major_page_faults_per_second": 0,
      "memory_available_bytes": 5644718080,
      "memory_free_bytes": 914653184,
      "memory_total_bytes": 12536066048,
      "memory_used_bytes": 6891347968,
      "page_faults_per_second": 817.8118772618121,
      "reclaimable_slab_bytes": 998703104,
      "runnable_tasks": 5,
      "swap_free_bytes": 0,
      "swap_in_pages_per_second": 0,
      "swap_out_pages_per_second": 0,
      "swap_total_bytes": 0,
      "swap_used_bytes": 0
    },
    {
      "block_read_bytes_per_second": 2764739.914891628,
      "block_write_bytes_per_second": 351207.7292181389,
      "blocked_tasks": 1,
      "buffers_bytes": 102739968,
      "cached_bytes": 6277140480,
      "context_switches_per_second": 21665.334177161378,
      "cpu_percent": {
        "guest": 0,
        "guest_nice": 0,
        "idle": 46.95652173913044,
        "iowait": 5.043478260869565,
        "irq": 0,
        "nice": 0,
        "softirq": 1.9130434782608696,
        "steal": 3.4782608695652173,
        "system": 18.434782608695652,
        "user": 24.17391304347826
      },
      "cpu_status": "available",
      "elapsed_seconds": 1.00298476,
      "ended_at": "2026-12-21T18:22:16.669211513Z",
      "interrupts_per_second": 15616.388827283878,
      "major_page_faults_per_second": 674.9853307840889,
      "memory_available_bytes": 5641076736,
      "memory_free_bytes": 908320768,
      "memory_total_bytes": 12536066048,
      "memory_used_bytes": 6894989312,
      "page_faults_per_second": 8856.56527822018,
      "reclaimable_slab_bytes": 998703104,
      "runnable_tasks": 16,
      "swap_free_bytes": 0,
      "swap_in_pages_per_second": 0,
      "swap_out_pages_per_second": 0,
      "swap_total_bytes": 0,
      "swap_used_bytes": 0
    }
  ]
}
```

</TabItem>
</Tabs>

</details>

The output has two interval rows. CPU idle was 76.1% and 47.0% across the two windows. Runnable tasks are sampled at the end of each interval.

### CPU time by category

<details>
<summary><b>linuxctl and JSON output</b></summary>

```bash
linuxctl get system activity --view cpu --interval_seconds 1 -o json
```

**Output**

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
view: cpu
scope: worker procfs
samples:
- cpu_percent:
    guest: 0
    guest_nice: 0
    idle: 77.01543739279589
    iowait: 2.7444253859348198
    irq: 0
    nice: 0
    softirq: 0.5145797598627787
    steal: 0.17152658662092624
    system: 4.11663807890223
    user: 15.437392795883362
  cpu_status: available
  elapsed_seconds: 1.001051735
  ended_at: '2026-12-21T18:22:18.289653827Z'
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "view": "cpu",
  "scope": "worker procfs",
  "samples": [
    {
      "cpu_percent": {
        "guest": 0,
        "guest_nice": 0,
        "idle": 77.01543739279589,
        "iowait": 2.7444253859348198,
        "irq": 0,
        "nice": 0,
        "softirq": 0.5145797598627787,
        "steal": 0.17152658662092624,
        "system": 4.11663807890223,
        "user": 15.437392795883362
      },
      "cpu_status": "available",
      "elapsed_seconds": 1.001051735,
      "ended_at": "2026-12-21T18:22:18.289653827Z"
    }
  ]
}
```

</TabItem>
</Tabs>

</details>

The CPUs spent 77.0% of this interval idle and 4.1% running kernel code.

### Run queue and load averages

<details>
<summary><b>linuxctl and JSON output</b></summary>

```bash
linuxctl get system activity --view load --interval_seconds 1 -o json
```

**Output**

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
view: load
scope: worker procfs
samples:
- blocked_tasks: 0
  elapsed_seconds: 1.001388705
  ended_at: '2026-12-21T18:22:19.471851959Z'
  load_15m: 3.06
  load_1m: 2.76
  load_5m: 2.71
  runnable_tasks: 5
  total_tasks: 1392
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "view": "load",
  "scope": "worker procfs",
  "samples": [
    {
      "blocked_tasks": 0,
      "elapsed_seconds": 1.001388705,
      "ended_at": "2026-12-21T18:22:19.471851959Z",
      "load_15m": 3.06,
      "load_1m": 2.76,
      "load_5m": 2.71,
      "runnable_tasks": 5,
      "total_tasks": 1392
    }
  ]
}
```

</TabItem>
</Tabs>

</details>

The 1-minute load average was 2.76. At the end of the interval Linux reported 5 runnable tasks and 0 blocked tasks.

### Available memory and swap

<details>
<summary><b>linuxctl and JSON output</b></summary>

```bash
linuxctl get system activity --view memory --interval_seconds 1 -o json
```

**Output**

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
view: memory
scope: worker procfs
samples:
- buffers_bytes: 102739968
  cached_bytes: 6283276288
  elapsed_seconds: 1.00149408
  ended_at: '2026-12-21T18:22:20.903979477Z'
  memory_available_bytes: 5661851648
  memory_free_bytes: 922861568
  memory_total_bytes: 12536066048
  memory_used_bytes: 6874214400
  reclaimable_slab_bytes: 998703104
  swap_free_bytes: 0
  swap_total_bytes: 0
  swap_used_bytes: 0
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "view": "memory",
  "scope": "worker procfs",
  "samples": [
    {
      "buffers_bytes": 102739968,
      "cached_bytes": 6283276288,
      "elapsed_seconds": 1.00149408,
      "ended_at": "2026-12-21T18:22:20.903979477Z",
      "memory_available_bytes": 5661851648,
      "memory_free_bytes": 922861568,
      "memory_total_bytes": 12536066048,
      "memory_used_bytes": 6874214400,
      "reclaimable_slab_bytes": 998703104,
      "swap_free_bytes": 0,
      "swap_total_bytes": 0,
      "swap_used_bytes": 0
    }
  ]
}
```

</TabItem>
</Tabs>

</details>

Linux estimated that 5.27 GiB was available to applications. Use this field to judge how much memory could be allocated without swapping.

### Page faults and swap activity

<details>
<summary><b>linuxctl and JSON output</b></summary>

```bash
linuxctl get system activity --view paging --interval_seconds 1 -o json
```

**Output**

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
view: paging
scope: worker procfs
samples:
- block_read_bytes_per_second: 0
  block_write_bytes_per_second: 0
  elapsed_seconds: 1.003217425
  ended_at: '2026-12-21T18:22:22.610435394Z'
  major_page_faults_per_second: 0
  page_faults_per_second: 651.902552430247
  swap_in_pages_per_second: 0
  swap_out_pages_per_second: 0
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "view": "paging",
  "scope": "worker procfs",
  "samples": [
    {
      "block_read_bytes_per_second": 0,
      "block_write_bytes_per_second": 0,
      "elapsed_seconds": 1.003217425,
      "ended_at": "2026-12-21T18:22:22.610435394Z",
      "major_page_faults_per_second": 0,
      "page_faults_per_second": 651.902552430247,
      "swap_in_pages_per_second": 0,
      "swap_out_pages_per_second": 0
    }
  ]
}
```

</TabItem>
</Tabs>

</details>

The worker observed 651.9 page faults per second. The major fault rate was 0.0 per second. Swap reads and writes have separate counters.

### Disk I/O by device

<details>
<summary><b>linuxctl and JSON output</b></summary>

```bash
linuxctl get system activity --view disk --interval_seconds 1 -o json
```

**Output**

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
view: disk
scope: worker procfs
samples:
- ended_at: '2026-12-21T18:22:24.18263346Z'
  elapsed_seconds: 1.00098424
  devices:
  - device_name: vda
    mean_read_ms: null
    mean_write_ms: null
    read_bytes_per_second: 0
    reads_per_second: 0
    write_bytes_per_second: 0
    writes_per_second: 0
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "view": "disk",
  "scope": "worker procfs",
  "samples": [
    {
      "ended_at": "2026-12-21T18:22:24.18263346Z",
      "elapsed_seconds": 1.00098424,
      "devices": [
        {
          "device_name": "vda",
          "mean_read_ms": null,
          "mean_write_ms": null,
          "read_bytes_per_second": 0,
          "reads_per_second": 0,
          "write_bytes_per_second": 0,
          "writes_per_second": 0
        }
      ]
    }
  ]
}
```

</TabItem>
</Tabs>

</details>

`vda` recorded 0.0 reads and 0.0 writes per second. Request times are in milliseconds and use `null` when no requests of that type completed.

### Traffic by interface

<details>
<summary><b>linuxctl and JSON output</b></summary>

```bash
linuxctl get system activity --view network --interval_seconds 1 -o json
```

**Output**

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
view: network
scope: worker network namespace
samples:
- elapsed_seconds: 1.002105243
  ended_at: '2026-12-21T18:22:25.764946428Z'
  interfaces:
  - interface: lo
    rx_bytes_per_second: 71.848740941075
    rx_dropped_per_second: 0
    rx_errors_per_second: 0
    rx_packets_per_second: 0.9978991797371527
    status: available
    tx_bytes_per_second: 71.848740941075
    tx_dropped_per_second: 0
    tx_errors_per_second: 0
    tx_packets_per_second: 0.9978991797371527
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "view": "network",
  "scope": "worker network namespace",
  "samples": [
    {
      "elapsed_seconds": 1.002105243,
      "ended_at": "2026-12-21T18:22:25.764946428Z",
      "interfaces": [
        {
          "interface": "lo",
          "rx_bytes_per_second": 71.848740941075,
          "rx_dropped_per_second": 0,
          "rx_errors_per_second": 0,
          "rx_packets_per_second": 0.9978991797371527,
          "status": "available",
          "tx_bytes_per_second": 71.848740941075,
          "tx_dropped_per_second": 0,
          "tx_errors_per_second": 0,
          "tx_packets_per_second": 0.9978991797371527
        }
      ]
    }
  ]
}
```

</TabItem>
</Tabs>

</details>

This container's report shows its loopback interface `lo`. Under `scope`, the worker reports which network namespace it sampled. The traffic rates are bytes per second.

### Table output

```bash
linuxctl get system activity --view load --interval_seconds 1 -o table
```

**Output**

```text
VIEW    load
SCOPE   worker procfs

SAMPLES:
BLOCKED_TASKS   ELAPSED_SECONDS   ENDED_AT                         LOAD_15M   LOAD_1M   LOAD_5M   RUNNABLE_TASKS   TOTAL_TASKS
0               1.001925315       2026-12-21T18:24:21.233184894Z   2.91       2.09      2.44      5                1399
```

The table has one row per interval. For `disk` and `network`, devices and interfaces are grouped in a cell for each interval. Use `-o json` to see the individual fields for each device or interface.

### MCP request and response

<details>
<summary><b>Raw MCP JSON-RPC</b></summary>

Send this request to the [MCP endpoint](../../overview#streamable-http).

```json
{
  "jsonrpc": "2.0",
  "id": 3,
  "method": "tools/call",
  "params": {
    "name": "system/activity",
    "arguments": {
      "view": "load",
      "interval_seconds": 1
    }
  }
}
```

**Response captured on the test VPS**

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
view: load
scope: worker procfs
samples:
- blocked_tasks: 0
  elapsed_seconds: 1.001684892
  ended_at: '2026-12-21T18:21:37.975299308Z'
  load_15m: 3.03
  load_1m: 1.98
  load_5m: 2.57
  runnable_tasks: 14
  total_tasks: 1361
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "jsonrpc": "2.0",
  "id": 3,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "{\"view\":\"load\",\"scope\":\"worker procfs\",\"samples\":[{\"blocked_tasks\":0,\"elapsed_seconds\":1.001684892,\"ended_at\":\"2026-12-21T18:21:37.975299308Z\",\"load_15m\":3.03,\"load_1m\":1.98,\"load_5m\":2.57,\"runnable_tasks\":14,\"total_tasks\":1361}]}"
      }
    ]
  }
}
```

</TabItem>
</Tabs>

</details>
