import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Read a Tar Archive

**Tool Name**: `files/archive-read`

List the names, types, sizes and link targets in a tar archive.

Use the exact name from the listing to read one regular text member. With `contains`, the result keeps only lines with the given text.

The worker reads tar and gzip-compressed tar and makes no files on disk. It reports archive links in listings, and a member read requires a uniquely named regular file. To read an archive that your account cannot open, use `privileged: true` with a grant covering the archive path.

Use `--regex` to match the member's lines with Go regexp (RE2). Specify a member and choose either `--regex` or `--contains`. The pattern can contain up to 4,096 bytes.

A listing includes up to 1,000 entries or 256 KiB of names and link targets. The scan reads at most 128 MiB of compressed input and 128 MiB after expansion. If a listing stops at a limit, `scan_limit` identifies it. A member request must finish scanning for duplicates before it returns up to 256 KiB of UTF-8 text. If the member is larger than this, `truncated` is true.

To use the tool over MCP, call `tools/call` with `{"name":"files/archive-read","arguments":{"path":"/tmp/support.tar.gz","member":"nginx/error.log"}}`.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `path` | string | yes | Absolute archive path. |
| `contains` | string | no | Keep lines of the selected member containing this literal text. |
| `member` | string | no | Exact entry name from the archive listing. |
| `regex` | string | no | Match a line or log message using Go regexp (RE2) syntax, up to 4096 bytes. Example: (?i)timeout\|connection refused. Lookaround and backreferences are unsupported. Use either regex or contains. Requires member. |
| `privileged` | boolean | no | Run as root with a files/archive-read grant covering the archive path. Defaults to `false`. |

## Usage

### Inspect a support archive without extracting it

After [creating the sample archive](./archive-create.md#pack-a-log-directory), list its entries and then use the exact member name from the output.

Linuxctl returned these responses for listing and filtered reading on the Ubuntu test VPS.

List the entries in the archive.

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

Read the matching lines from the named member.

```bash
linuxctl get files archive-read "$demo/report.tar.gz" --member app.log --contains 'upstream timed out' -o json
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
name: app.log
type: file
size: 70
text: 'WARN upstream timed out

  '
truncated: false
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "name": "app.log",
  "type": "file",
  "size": 70,
  "text": "WARN upstream timed out\n",
  "truncated": false
}
```

</TabItem>
</Tabs>

To match both spellings in the same fixture, use a case-insensitive regular expression.

```bash
linuxctl get files archive-read "$demo/report.tar.gz" --member app.log --regex '(?i)upstream timed out' -o json
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
name: app.log
type: file
size: 70
text: 'WARN upstream timed out

  WARN UPSTREAM TIMED OUT

  '
truncated: false
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "name": "app.log",
  "type": "file",
  "size": 70,
  "text": "WARN upstream timed out\nWARN UPSTREAM TIMED OUT\n",
  "truncated": false
}
```

</TabItem>
</Tabs>

The literal filter matches the lowercase message text. The case-insensitive pattern also matches the all-uppercase message. Omit the filter to read the member within the response limit.
