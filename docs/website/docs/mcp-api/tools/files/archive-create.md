import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Create a Tar Archive

**Tool Name**: `files/archive-create`

Pack a directory into a new archive.

Use `--format tar` for a plain archive. Add `--compression gz` to compress it with gzip. Existing calls with `--format tar.gz` still work. The archive stores paths relative to the source directory. It includes regular files, directories and symbolic links. It stores link targets as metadata and leaves them unread. An unsupported file type causes the call to fail.

The result reports the destination path, the entry count and the number of archive bytes written. The input is limited to 10,000 entries and 256 MiB of file data. The destination directory must already exist and support Linux unnamed temporary files (`O_TMPFILE`). An archive is published only after the write succeeds. An existing destination is left intact.

Both paths must be absolute. With `privileged: true`, the grant must cover both the source directory and archive destination. Use [Read a Tar Archive](./archive-read) to review the contents.

To call it over MCP, send `tools/call` with `{"name":"files/archive-create","arguments":{"source":"/tmp/report","destination":"/tmp/report.tar.gz","format":"tar","compression":"gz"}}`.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `source` | string | yes | Absolute path to the source directory. |
| `destination` | string | yes | Absolute path to the new archive. |
| `format` | string | yes | Use tar for plain tar. The legacy tar.gz value also selects gzip compression. |
| `compression` | string | no | Set to gz for gzip compression. Omit for plain tar with format tar. |
| `privileged` | boolean | no | Run as root with a files/archive-create grant covering both paths. Defaults to `false`. |

## Usage

### Pack a log directory

Use the temporary fixture from [Read](./read.md#examples-with-plain-and-gzip-logs). Place only the intended file in a source subdirectory, then create both formats in the parent directory.

```bash
mkdir "$demo/report"
cp "$demo/app.log" "$demo/report/app.log"
```

Linuxctl returned the following responses on the Ubuntu test VPS. The temporary directory is shown as `/tmp/mcpd-files.demo`.

Create the gzip-compressed tar archive.

```bash
linuxctl create files archive "$demo/report" \
  --destination "$demo/report.tar.gz" --format tar --compression gz -o json
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
bytes_written: 170
destination: /tmp/mcpd-files.demo/report.tar.gz
entry_count: 1
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "bytes_written": 170,
  "destination": "/tmp/mcpd-files.demo/report.tar.gz",
  "entry_count": 1
}
```

</TabItem>
</Tabs>

Create a plain tar archive from the same directory.

```bash
linuxctl create files archive "$demo/report" \
  --destination "$demo/report.tar" --format tar -o json
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
bytes_written: 2048
destination: /tmp/mcpd-files.demo/report.tar
entry_count: 1
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "bytes_written": 2048,
  "destination": "/tmp/mcpd-files.demo/report.tar",
  "entry_count": 1
}
```

</TabItem>
</Tabs>

List the entries in the compressed archive.

```bash
linuxctl get files archive-read "$demo/report.tar.gz" -o json
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
entries:
- name: app.log
  type: file
  size: 70
scan_limit: ''
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "entries": [
    {
      "name": "app.log",
      "type": "file",
      "size": 70
    }
  ],
  "scan_limit": ""
}
```

</TabItem>
</Tabs>

Both archives contain one entry named `app.log`. The create response reports `entry_count: 1`. The listing shows the member's uncompressed size, while the create response's `bytes_written` is the size of the archive.

To keep an existing archive, pick a new destination before repeating the command. A request with `format: "zip"` returns an error.
