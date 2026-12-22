# Compress or Expand a File

**Tool Name**: `files/compress`

Compress a file into a new gzip file.

```bash
linuxctl create files compressed /tmp/app.log --destination /tmp/app.log.gz --operation gzip
```

Use `gunzip` to expand it.

```bash
linuxctl create files compressed /tmp/app.log.gz --destination /tmp/app-copy.log --operation gunzip
```

The source stays in place. The destination appears after the operation succeeds. If the destination already exists, the tool returns an error. The result reports the destination path and the input and output byte counts.

Both paths must be absolute. The destination directory must already exist on a filesystem that supports Linux unnamed temporary files (`O_TMPFILE`). Input is limited to 256 MiB, as is decompressed output. With `privileged: true`, the tool's path grant must cover both paths.

To call it directly over MCP, send `tools/call` with `{"name":"files/compress","arguments":{"source":"/tmp/app.log","destination":"/tmp/app.log.gz","operation":"gzip"}}`.

## Check a gzip round trip

Use the fixture from [Read](./read.md#examples-with-plain-and-gzip-logs). Create a separate gzip copy and expand it to another new file.

```bash
linuxctl create files compressed "$demo/app.log" \
  --destination "$demo/archive-copy.gz" --operation gzip -o json
linuxctl create files compressed "$demo/archive-copy.gz" \
  --destination "$demo/round-trip.log" --operation gunzip -o json
```

Each result contains `destination`, `input_bytes`, and `output_bytes`. For decompression, `output_bytes` is the size of the restored file. Verify the bytes on the Linux worker host.

```bash
cmp "$demo/app.log" "$demo/round-trip.log"
```

A successful `cmp` prints nothing and exits with status 0. A repeat request to the same destination fails because the file already exists. For directories, use [Create a Tar Archive](./archive-create.md). The compression tool supports gzip files. ZIP archives require a separate tool.
