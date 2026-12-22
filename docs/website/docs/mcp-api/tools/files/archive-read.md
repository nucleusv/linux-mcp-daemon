# Read a Tar Archive

**Tool Name**: `files/archive-read`

List the names, types, sizes and link targets in a tar archive.

```bash
linuxctl get files archive-read /tmp/support.tar.gz
```

Use the exact name from the listing to read one regular text member. With `contains`, the result keeps only lines with the given text.

```bash
linuxctl get files archive-read /tmp/support.tar.gz --member nginx/error.log --contains timeout
```

The worker reads tar and gzip-compressed tar and makes no files on disk. It reports archive links in listings, and a member read requires a uniquely named regular file. To read an archive that your account cannot open, use `privileged: true` with a grant covering the archive path.

A listing includes up to 1,000 entries or 256 KiB of names and link targets. The scan reads at most 128 MiB of compressed input and 128 MiB after expansion. If a listing stops at a limit, `scan_limit` identifies it. A member request must finish scanning for duplicates before it returns up to 256 KiB of UTF-8 text. If the member is larger than this, `truncated` is true.

To use the tool over MCP, call `tools/call` with `{"name":"files/archive-read","arguments":{"path":"/tmp/support.tar.gz","member":"nginx/error.log"}}`.

## Inspect a support archive without extracting it

After [creating the sample archive](./archive-create.md#pack-a-log-directory), list its entries and then use the exact member name from the output.

```bash
linuxctl get files archive-read "$demo/report.tar.gz" -o json
linuxctl get files archive-read "$demo/report.tar.gz" --member app.log --contains 'upstream timed out' -o json
```

The second result includes metadata for `app.log`, `truncated: false`, and `text` containing `WARN upstream timed out` followed by a newline. The filter is case-sensitive, so the uppercase warning is excluded. Omit `contains` to read the member's full text within the response limit.
