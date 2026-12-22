# Software RAID

**Tool Name**: `disks/raid`

Run `linuxctl get disks raid` to inspect the arrays reported in the worker's `/proc/mdstat`. The JSON includes each array's level, state, member devices and member flags such as `(F)` for a failed member. When the kernel reports expected and active device counts, the tool returns their difference as `degraded_devices`. A rebuild or consistency check includes its operation and percentage or pending state when available.

If `/proc/mdstat` is absent, the result has `available: false`. When it is readable and no arrays are listed, the result has `available: true` and `arrays: []`.

To use the tool over MCP, call `tools/call` with `{"name":"disks/raid","arguments":{}}`. Use `privileged: true` with a matching grant only when the worker needs elevated access.
