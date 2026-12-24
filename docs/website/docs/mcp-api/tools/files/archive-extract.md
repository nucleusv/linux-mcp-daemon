import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Extract a Tar Archive

**Tool Name**: `files/archive-extract`

Extract regular files and directories from tar or gzip-compressed tar. The result gives the destination, the number of entries extracted and the number of file bytes written. The tool refuses links, special files, absolute member names, parent-directory components and duplicate paths.

Both options are optional. The worker detects gzip from the file contents, so the file can have any name. Use `--format tar` to specify the archive format and add `--compression gz` to require gzip compression. A plain tar file is refused if you specify `--compression gz`.

The destination must be new and its parent must already exist. Use a parent owned by root or the worker's account. If the parent is writable by other users, it must have the sticky bit set. The worker creates files and directories with private permissions. Archive ownership and mode bits are ignored. The destination appears only after the extraction succeeds.

Each call reads up to 256 MiB of input, up to 256 MiB after expansion and up to 10,000 entries. With `privileged: true`, the path grant must cover both the archive and the destination.

To use this tool over MCP, send `tools/call` with `{"name":"files/archive-extract","arguments":{"path":"/tmp/report.tar.gz","destination":"/tmp/unpacked","format":"tar","compression":"gz"}}`.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `path` | string | yes | Absolute archive path. |
| `destination` | string | yes | Absolute path to the new extraction directory. |
| `compression` | string | no | Require gzip compression. Omit to detect compression from the archive. |
| `format` | string | no | Archive format. Use tar when specifying the format. |
| `privileged` | boolean | no | Run as root with a files/archive-extract grant covering both paths. Defaults to `false`. |

## Usage

### Restore a sample archive into a new directory

After [creating the sample archive](./archive-create.md#pack-a-log-directory), extract it into a new child of your temporary directory.

Linuxctl returned the following responses from the same VPS fixture. The temporary directory is shown as `/tmp/mcpd-files.demo`.

Extract the compressed archive.

```bash
linuxctl create files extracted "$demo/report.tar.gz" --destination "$demo/restored" \
  --format tar --compression gz -o json
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
bytes_written: 70
destination: /tmp/mcpd-files.demo/restored
entry_count: 1
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "bytes_written": 70,
  "destination": "/tmp/mcpd-files.demo/restored",
  "entry_count": 1
}
```

</TabItem>
</Tabs>

Read the final two lines from the restored file.

```bash
linuxctl get files "$demo/restored/app.log" --tail_lines 2 -o json
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
matched_lines: 4
matches:
- line: 3
  text: INFO retry
- line: 4
  text: WARN UPSTREAM TIMED OUT
omitted_matches: 2
scan_limit: ''
scanned_through_line: 4
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "matched_lines": 4,
  "matches": [
    {
      "line": 3,
      "text": "INFO retry"
    },
    {
      "line": 4,
      "text": "WARN UPSTREAM TIMED OUT"
    }
  ],
  "omitted_matches": 2,
  "scan_limit": "",
  "scanned_through_line": 4
}
```

</TabItem>
</Tabs>

Repeating the extract command with the same destination returned this error.

```bash
linuxctl create files extracted "$demo/report.tar.gz" --destination "$demo/restored" \
  --format tar --compression gz -o json
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
destination already exists: /tmp/mcpd-files.demo/restored
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"destination already exists: /tmp/mcpd-files.demo/restored\n"
```

</TabItem>
</Tabs>

The extract result reports `entry_count: 1` and `bytes_written` for the uncompressed file. On the Linux host, `cmp "$demo/report/app.log" "$demo/restored/app.log"` verifies the restored bytes. A repeat extraction to `restored` returns an error. Choose a fresh destination for another run.
