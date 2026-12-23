import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Open deleted files

**Tool Name**: `files/deleted-open`

Find regular files that processes still hold open after the files were deleted.

Pass an absolute path for `mount`. The scan includes its entire filesystem. If /var shares the root filesystem, the result can include paths outside /var. The limit defaults to 50 descriptors and accepts 1 through 1000.

The JSON object contains `files`, `partial` and `truncated`. Each row identifies the PID, descriptor, path, device, inode and logical size in bytes. Multiple rows can refer to the same file. Group by device and inode before adding sizes. Sparse files can occupy fewer blocks than their logical size suggests.

A permission error during the scan sets `partial`. The kernel can also hide processes from the worker entirely. A privileged scan requires a tool grant covering the root path. When the result limit omits a matching descriptor, `truncated` is true.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `mount` | string | yes | Absolute path on the filesystem to inspect. |
| `limit` | integer | no | Maximum descriptors to report, from 1 to 1000. Defaults to 50. |
| `privileged` | boolean | no | Request an elevated scan. Requires a grant with `/` in its allowed paths. Defaults to `false`. |

## Usage

The test ran on an Ubuntu VPS in private PID, mount, and network namespaces. One test process kept a 20-byte log open after unlinking it. Replace `/tmp/mcpd-deleted-demo` with a path on the filesystem you want to check. The temporary mount path has been shortened in both outputs.

```bash
linuxctl get files deleted-open --mount /tmp/mcpd-deleted-demo --limit 50 --privileged true -o yaml
```

Use `-o json` for JSON output.

<Tabs>
<TabItem value="text" label="Text" default>

```text
files:
    - pid: 1
      fd: 3
      path: /tmp/mcpd-deleted-demo/removed.log (deleted)
      device: 161
      inode: 2
      size_bytes: 20
partial: false
truncated: false
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "files": [
    {
      "pid": 1,
      "fd": 3,
      "path": "/tmp/mcpd-deleted-demo/removed.log (deleted)",
      "device": 161,
      "inode": 2,
      "size_bytes": 20
    }
  ],
  "partial": false,
  "truncated": false
}
```

</TabItem>
</Tabs>
