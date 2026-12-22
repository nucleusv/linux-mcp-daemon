# Create a Tar Archive

**Tool Name**: `files/archive-create`

Pack a directory into a new archive.

```bash
linuxctl create files archive /tmp/report --destination /tmp/report.tar.gz --format tar.gz
```

Use `tar` for an uncompressed archive or `tar.gz` for gzip compression. The archive stores paths relative to the source directory. It includes regular files, directories and symbolic links. It stores link targets as metadata and leaves them unread. An unsupported file type causes the call to fail.

The result reports the destination path, the entry count and the number of archive bytes written. The input is limited to 10,000 entries and 256 MiB of file data. The destination directory must already exist and support Linux unnamed temporary files (`O_TMPFILE`). An archive is published only after the write succeeds. An existing destination is left intact.

Both paths must be absolute. With `privileged: true`, the grant must cover both the source directory and archive destination. Use [Read a Tar Archive](./archive-read) to review the contents.

To call it over MCP, send `tools/call` with `{"name":"files/archive-create","arguments":{"source":"/tmp/report","destination":"/tmp/report.tar.gz","format":"tar.gz"}}`.

## Pack a log directory

Use the temporary fixture from [Read](./read.md#examples-with-plain-and-gzip-logs). Place only the intended file in a source subdirectory, then create both formats in the parent directory.

```bash
mkdir "$demo/report"
cp "$demo/app.log" "$demo/report/app.log"
linuxctl create files archive "$demo/report" \
  --destination "$demo/report.tar.gz" --format tar.gz -o json
linuxctl create files archive "$demo/report" \
  --destination "$demo/report.tar" --format tar -o json
linuxctl get files archive-read "$demo/report.tar.gz" -o json
```

Both archives contain one entry named `app.log`. The create response reports `entry_count: 1`. The listing shows the member's uncompressed size, while the create response's `bytes_written` is the size of the archive.

To keep an existing archive, pick a new destination before repeating the command. The supported formats are `tar` and `tar.gz`. A request with `format: "zip"` returns an error.
