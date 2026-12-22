# Extract a Tar Archive

**Tool Name**: `files/archive-extract`

```bash
linuxctl create files extracted /tmp/report.tar.gz --destination /tmp/unpacked
```

Extract regular files and directories from tar or gzip-compressed tar. The result gives the destination, the number of entries extracted and the number of file bytes written. The tool refuses links, special files, absolute member names, parent-directory components and duplicate paths.

The destination must be new and its parent must already exist. Use a parent owned by root or the worker's account. If the parent is writable by other users, it must have the sticky bit set. The worker creates files and directories with private permissions. Archive ownership and mode bits are ignored. The destination appears only after the extraction succeeds.

Each call reads up to 256 MiB of input, up to 256 MiB after expansion and up to 10,000 entries. With `privileged: true`, the path grant must cover both the archive and the destination.

To use this tool over MCP, send `tools/call` with `{"name":"files/archive-extract","arguments":{"path":"/tmp/report.tar.gz","destination":"/tmp/unpacked"}}`.

## Restore a sample archive into a new directory

After [creating the sample archive](./archive-create.md#pack-a-log-directory), extract it into a new child of your temporary directory.

```bash
linuxctl create files extracted "$demo/report.tar.gz" --destination "$demo/restored" -o json
linuxctl get files "$demo/restored/app.log" --tail_lines 2 -o json
```

The extract result reports `entry_count: 1` and `bytes_written` for the uncompressed file. On the Linux host, `cmp "$demo/report/app.log" "$demo/restored/app.log"` verifies the restored bytes. A repeat extraction to `restored` returns an error. Choose a fresh destination for another run.
