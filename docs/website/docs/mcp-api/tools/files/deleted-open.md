# Open deleted files

Use `files/deleted-open` to see which visible processes still have an unlinked regular file open.

```sh
linuxctl get files deleted-open --mount /var --limit 50
```

Pass an absolute path for `mount`. The scan includes its entire filesystem. If /var shares the root filesystem, the result can include paths outside /var. The limit defaults to 50 descriptors and accepts 1 through 1000.

The JSON object contains `files`, `partial` and `truncated`. Each row identifies the PID, descriptor, path, device, inode and logical size in bytes. Multiple rows can refer to the same file. Group by device and inode before adding sizes. Sparse files can occupy fewer blocks than their logical size suggests.

A permission error during the scan sets `partial`. The kernel can also hide processes from the worker entirely. A privileged scan requires a tool grant covering the root path. When the result limit omits a matching descriptor, `truncated` is true.
