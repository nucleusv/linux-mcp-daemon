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
