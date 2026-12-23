import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# System Pressure

**URI**: `system://pressure`

Run `linuxctl get system pressure` to read CPU, memory and I/O pressure from the worker's procfs. Each available category reports the kernel's percentages over 10, 60 and 300 seconds and accumulated stall time in microseconds. Missing kernel data has an unavailable message.

`some` shows how much time at least one task spent waiting for the resource. `full` is the time when all non-idle tasks in scope were stalled. Use the `scope` field to see where the worker obtained the counters. A container can see the host's `/proc/pressure` counters.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `uri` | string | yes | Exact URI `system://pressure` for `resources/read`. |

## Usage

```sh
linuxctl get system pressure -o json
```

This example came from a Docker test on Linux. CPU pressure over the last 10 seconds was 14.42%. Memory pressure registered zero over the same window.

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
cpu:
  full:
    avg10: 0
    avg60: 0
    avg300: 0
    total_us: 0
  some:
    avg10: 14.42
    avg60: 11.55
    avg300: 10.16
    total_us: 38688929589
io:
  full:
    avg10: 0
    avg60: 0.02
    avg300: 0
    total_us: 737101953
  some:
    avg10: 0.39
    avg60: 0.15
    avg300: 0.03
    total_us: 1051033394
memory:
  full:
    avg10: 0
    avg60: 0
    avg300: 0
    total_us: 27018054
  some:
    avg10: 0
    avg60: 0
    avg300: 0
    total_us: 34420615
scope: worker /proc/pressure
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "cpu": {
    "full": {"avg10": 0, "avg60": 0, "avg300": 0, "total_us": 0},
    "some": {"avg10": 14.42, "avg60": 11.55, "avg300": 10.16, "total_us": 38688929589}
  },
  "io": {
    "full": {"avg10": 0, "avg60": 0.02, "avg300": 0, "total_us": 737101953},
    "some": {"avg10": 0.39, "avg60": 0.15, "avg300": 0.03, "total_us": 1051033394}
  },
  "memory": {
    "full": {"avg10": 0, "avg60": 0, "avg300": 0, "total_us": 27018054},
    "some": {"avg10": 0, "avg60": 0, "avg300": 0, "total_us": 34420615}
  },
  "scope": "worker /proc/pressure"
}
```

</TabItem>
</Tabs>
