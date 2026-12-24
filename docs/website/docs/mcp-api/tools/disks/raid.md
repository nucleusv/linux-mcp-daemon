import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Software RAID

**Tool Name**: `disks/raid`

Run `linuxctl get disks raid` to inspect the arrays reported in the worker's `/proc/mdstat`. The JSON includes each array's level, state, member devices and member flags such as `(F)` for a failed member. When the kernel reports expected and active device counts, the tool returns their difference as `degraded_devices`. A rebuild or consistency check includes its operation and percentage or pending state when available.

If `/proc/mdstat` is absent, the result has `available: false`. When it is readable and no arrays are listed, the result has `available: true` and `arrays: []`.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| None | — | — | This tool takes no arguments. |

## Usage

<span id="examples" />

```bash
linuxctl get disks raid
```

Recorded on an Ubuntu VPS. The worker read `/proc/mdstat` and found no arrays.

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
arrays: []
available: true
source: /proc/mdstat
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "arrays": [],
  "available": true,
  "source": "/proc/mdstat"
}
```

</TabItem>
</Tabs>

To use the tool over MCP, call `tools/call` with `{"name":"disks/raid","arguments":{}}`. Use `privileged: true` with a matching grant only when the worker needs elevated access.
