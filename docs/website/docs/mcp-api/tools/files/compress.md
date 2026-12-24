import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Compress a File

**Tool Name**: `files/compress`

Compress a file into a new gzip file.

Use [Decompress a Gzip File](./decompress.md) to restore the original bytes.

The source stays in place. The destination appears after the operation succeeds. If the destination already exists, the tool returns an error. The result reports the destination path and the input and output byte counts.

Existing scripts can still use `linuxctl create files compressed` with `--operation gzip` or `--operation gunzip`.

Both paths must be absolute. The destination directory must already exist on a filesystem that supports Linux unnamed temporary files (`O_TMPFILE`). Input is limited to 256 MiB, as is decompressed output. With `privileged: true`, the tool's path grant must cover both paths.

To call it directly over MCP, send `tools/call` with `{"name":"files/compress","arguments":{"source":"/tmp/app.log","destination":"/tmp/app.log.gz"}}`. The legacy `operation: "gunzip"` argument still works.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `source` | string | yes | Absolute path to the input file. |
| `destination` | string | yes | Absolute path to the new output file. |
| `operation` | string | no | Legacy option. Defaults to gzip. Use files/decompress for new decompression calls. |
| `privileged` | boolean | no | Run as root with a files/compress grant covering both paths. Defaults to `false`. |

## Usage

### Check a gzip round trip

Use the fixture from [Read](./read.md#examples-with-plain-and-gzip-logs). Create a separate gzip copy and decompress it into a new file.

Linuxctl returned the following results on the Ubuntu test VPS. The temporary directory is shown as `/tmp/mcpd-files.demo`.

Compress the original log.

```bash
linuxctl compress files "$demo/app.log" \
  --destination "$demo/archive-copy.gz" -o json
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
destination: /tmp/mcpd-files.demo/archive-copy.gz
input_bytes: 70
output_bytes: 95
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "destination": "/tmp/mcpd-files.demo/archive-copy.gz",
  "input_bytes": 70,
  "output_bytes": 95
}
```

</TabItem>
</Tabs>

Restore the log to a new file.

```bash
linuxctl decompress files "$demo/archive-copy.gz" \
  --destination "$demo/round-trip.log" -o json
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
destination: /tmp/mcpd-files.demo/round-trip.log
input_bytes: 95
output_bytes: 70
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "destination": "/tmp/mcpd-files.demo/round-trip.log",
  "input_bytes": 95,
  "output_bytes": 70
}
```

</TabItem>
</Tabs>

Each result contains `destination`, `input_bytes`, and `output_bytes`. For decompression, `output_bytes` is the size of the restored file. Verify the bytes on the Linux worker host.

```bash
cmp "$demo/app.log" "$demo/round-trip.log"
```

A successful `cmp` prints nothing and exits with status 0. A repeat request to the same destination fails because the file already exists. For directories, use [Create a Tar Archive](./archive-create.md). The compression tool supports gzip files. ZIP archives require a separate tool.
