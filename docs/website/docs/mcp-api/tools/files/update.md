import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Update

**Tool Name**: `files/update`

Append text to an existing file or replace a range of lines. Both ends of the line range are included.

The change is not atomic. The file keeps its mode and owner. To write a whole file use `files/create`; to see the lines first use `files/read` with `start_line`/`end_line`.

With `append: true` exactly `content` is added at the end (no newline is added, include your own) and the file is created if missing, though not its parent directories; append wins over any line range. Otherwise `start_line` AND `end_line` are both required (1-indexed, `end_line` >= `start_line`), the file must exist, and those lines are replaced by `content` (one trailing newline of `content` is ignored; an `end_line` past the end is clamped; a `start_line` past the end adds `content` as a new last line).

There is no insert or delete mode: replacing with empty `content` leaves one empty line. Returns `Successfully appended to PATH` or `Successfully updated lines A-B in PATH`, no diff.

`path` must be absolute; `privileged: true` (a grant, and for root a `paths:` entry) edits files you cannot write.

Set `truncate: true` to empty an existing regular file in place, preserving its inode and open descriptors. Omit content and line arguments.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `truncate` | boolean | no | Empty the file in place. |
| `content` | string | conditional | Text to append, or to replace the line range with (no newline is added when appending) |
| `path` | string | yes | Absolute path of the file to edit |
| `append` | boolean | no | If true, append content at the end (creates the file if missing); takes precedence over start_line/end_line |
| `end_line` | integer | no | Last line to replace (inclusive, >= start_line; past the end of the file is clamped) |
| `privileged` | boolean | no | Run as root. Needs a grant for this tool in mcp-sudo.yaml and a `paths:` entry covering the path, otherwise refused |
| `start_line` | integer | no | First line to replace (1-indexed); required together with end_line unless append is true |

## Usage

### Empty a temporary log in place

Create a separate scratch file using the [temporary fixture](./read.md#examples-with-plain-and-gzip-logs). Truncation discards its contents.

```bash
cp "$demo/app.log" "$demo/clear-me.log"
```

```bash
linuxctl update files "$demo/clear-me.log" --truncate true
```

Output on the Ubuntu VPS.

<Tabs>
<TabItem value="text" label="Text" default>

```text
Truncated /tmp/mcpd-usage-files-p2uuo2ic/clear-me.log to zero bytes
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"Truncated /tmp/mcpd-usage-files-p2uuo2ic/clear-me.log to zero bytes\n"
```

</TabItem>
</Tabs>

Read the file again to confirm it is empty.

```bash
linuxctl get files "$demo/clear-me.log"
```

The read exited with status `0` and wrote nothing to stdout. On the Linux host, `stat -c '%i %s' "$demo/clear-me.log"` showed the same inode before and after the update. The size dropped from 18 bytes to zero in the test fixture.

```bash
linuxctl update files /tmp/note.txt --content " world" --append true
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
Successfully appended to /tmp/note.txt
```

</TabItem>
<TabItem value="json" label="JSON">

MCP response for the same request.

```text
{
  "jsonrpc": "2.0",
  "id": "c2",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "Successfully appended to /tmp/note.txt"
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
  -d '{"jsonrpc": "2.0", "id": "c2", "method": "tools/call", "params": {"name": "files/update", "arguments": {"path": "/tmp/note.txt", "content": " world", "append": true}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
Successfully appended to /tmp/note.txt
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "jsonrpc": "2.0",
  "id": "c2",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "Successfully appended to /tmp/note.txt"
      }
    ]
  }
}
```

</TabItem>
</Tabs>
