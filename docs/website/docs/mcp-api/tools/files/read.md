import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Read

**Tool Name**: `files/read`

Read a text file at an absolute path. The result contains the selected text. For a binary file, the tool returns `cannot read binary file`. Use `files/filetype` if you need to check its type first.

- To select lines, use `start_line` and `end_line`. Both are inclusive, and numbering begins at 1. With only `start_line`, the selection runs to the end. With only `end_line`, it starts at line 1.
- To select bytes, use `offset` and `limit`. If the request includes a line selection, it takes priority. With no selection or an offset without a limit, the read is capped at 10,240 bytes and includes a warning if truncated.

In the default read mode, each call reads its result into memory. A line longer than 64 KiB fails in line mode. An empty file returns an empty string. A starting line beyond the end returns an error.

For a file your Linux account cannot read, use `privileged: true` with a grant that covers the path.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `path` | string | yes | Absolute path of the file to read |
| `end_line` | integer | no | Last line to return (inclusive); alone it starts at line 1. Ignored if below start_line |
| `limit` | integer | no | Number of bytes to return (no upper cap). With no selection at all, the first 10240 bytes are returned |
| `offset` | integer | no | Byte offset to start at; ignored when start_line/end_line is given. Without limit at most 10240 bytes are returned |
| `privileged` | boolean | no | Run as root. Needs a grant for this tool in mcp-sudo.yaml and a `paths:` entry covering the path, otherwise refused |
| `start_line` | integer | no | First line to return (1-indexed). With or without end_line it takes precedence over offset/limit; alone it reads to the end of the file |
| `compression` | string | no | Use `gzip` for gzip files or `plain` for plain text. |
| `contains` | string | no | Keep lines that contain this literal string. |
| `regex` | string | no | Match lines using Go regexp (RE2). Use either `regex` or `contains`. |
| `ignore_case` | boolean | no | Match without regard to case. |
| `max_matches` | integer | no | Keep up to this many recent matches. Defaults to 100. |
| `tail_lines` | integer | no | Read the last lines in the scanned range. Omit `contains` and `max_matches`. |

## Usage

### Search a rotated log

Use `--regex` to match either of two messages. The pattern uses Go regexp (RE2), with a 4,096-byte limit. Use `--contains` for literal text.

```bash
linuxctl get files /var/log/nginx/error.log.1.gz --compression gzip \
  --regex 'upstream timed out|connection refused' --max_matches 10 -o json
```

To find the latest ten lines that contain `upstream timed out`, call `files/read` with these arguments.

```json
{"path":"/var/log/nginx/error.log.1.gz","compression":"gzip","contains":"upstream timed out","max_matches":10}
```

The result gives each matching line with its original line number. Use `ignore_case: true` for a case-insensitive search. For plain text, omit `compression`. To read the last lines regardless of their content, use `tail_lines` on its own or with a compression setting.

The search scans up to 8 MiB of decompressed input. If `scan_limit` is `scan_bytes`, the result covers only the beginning of the file. Check `scanned_through_line` for the last complete line examined. The default is 100 matches. Both `max_matches` and `tail_lines` accept 1 through 1,000. The tool keeps at most 1 MiB of matching text and reports how many matches it omitted.

### Examples with plain and gzip logs

Run this setup on the Linux machine where the MCP worker can read the files. Use the resulting path as `demo` on the client. The examples use only a temporary directory.

```bash
demo=$(mktemp -d /tmp/mcpd-files.XXXXXX)
printf '%s\n' 'INFO ready' 'WARN upstream timed out' 'INFO retry' 'WARN UPSTREAM TIMED OUT' > "$demo/app.log"
gzip -c "$demo/app.log" > "$demo/app.log.gz"
printf '%s\n' "$demo"
```

#### Find a literal string in a gzip log

```bash
linuxctl get files "$demo/app.log.gz" --compression gzip \
  --contains 'upstream timed out' --ignore_case true --max_matches 2 -o json
```

For the fixture above, the matches retain the original line numbers and spelling.

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
matched_lines: 2
matches:
- line: 2
  text: WARN upstream timed out
- line: 4
  text: WARN UPSTREAM TIMED OUT
omitted_matches: 0
scan_limit: ''
scanned_through_line: 4
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "matched_lines": 2,
  "matches": [
    {"line": 2, "text": "WARN upstream timed out"},
    {"line": 4, "text": "WARN UPSTREAM TIMED OUT"}
  ],
  "omitted_matches": 0,
  "scan_limit": "",
  "scanned_through_line": 4
}
```

</TabItem>
</Tabs>

#### Limit a plain-text search to a range

```bash
linuxctl get files "$demo/app.log" --contains WARN --start_line 2 --end_line 3 -o json
```

This returns the warning on line 2. The warning on line 4 is outside the range.

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
matched_lines: 1
matches:
- line: 2
  text: WARN upstream timed out
omitted_matches: 0
scan_limit: ''
scanned_through_line: 3
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "matched_lines": 1,
  "matches": [
    {
      "line": 2,
      "text": "WARN upstream timed out"
    }
  ],
  "omitted_matches": 0,
  "scan_limit": "",
  "scanned_through_line": 3
}
```

</TabItem>
</Tabs>

#### Read the last lines of a gzip file

```bash
linuxctl get files "$demo/app.log.gz" --compression gzip --tail_lines 2 -o json
```

This returns lines 3 and 4. Omit `contains` and `max_matches` when using `tail_lines`. If the scan hits its byte limit, these are the last lines of the scanned portion. Check `scan_limit` before assuming you reached the end.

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

To expand a single gzip file, see [Decompress a Gzip File](./decompress.md). To read a member inside a tar or tar.gz archive, use [Read a Tar Archive](./archive-read.md).

```bash
linuxctl get files /etc/hosts
```

Output (Ubuntu 24.04 VPS):

<Tabs>
<TabItem value="text" label="Text" default>

```text
# Generated by SolusVM
127.0.0.1	localhost localhost.localdomain
::1	localhost localhost.localdomain
203.0.113.117	vps.example.com
```

</TabItem>
<TabItem value="json" label="JSON">

MCP response for the same request.

```text
{
  "jsonrpc": "2.0",
  "id": "1",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "# Generated by SolusVM\n127.0.0.1\tlocalhost localhost.localdomain\n::1\tlocalhost localhost.localdomain\n203.0.113.117\tvps.example.com"
      }
    ]
  }
}
```

</TabItem>
</Tabs>

### Call the tool through MCP

Use the POST URL from your [legacy SSE session](../../overview#legacy-sse).

```bash
# 1. Open the SSE stream (in the background) and capture the one-time POST endpoint
curl -N -s --cacert mcpd.crt -H "Authorization: Bearer $MCP_TOKEN" https://localhost:9091/sse &
# server sends: event: endpoint / data: /message?session_id=...

# 2. POST the tools/call request to that endpoint
curl -s --cacert mcpd.crt -X POST "https://localhost:9091/message?session_id=<from step 1>" \
  -H "Authorization: Bearer $MCP_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "id": "1", "method": "tools/call", "params": {"name": "files/read", "arguments": {"path": "/etc/hosts"}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
# Generated by SolusVM
127.0.0.1	localhost localhost.localdomain
::1	localhost localhost.localdomain
203.0.113.117	vps.example.com
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "jsonrpc": "2.0",
  "id": "1",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "# Generated by SolusVM\n127.0.0.1\tlocalhost localhost.localdomain\n::1\tlocalhost localhost.localdomain\n203.0.113.117\tvps.example.com"
      }
    ]
  }
}
```

</TabItem>
</Tabs>
