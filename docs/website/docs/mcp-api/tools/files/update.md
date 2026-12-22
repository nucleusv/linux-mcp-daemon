# Update

**Tool Name**: `files/update`

Edit an existing file at an absolute `path`. The changes are made in place and preserve its mode and owner.

- Set `append: true` to add `content` exactly as supplied. This can create a missing file in an existing directory. Include a newline in `content` if you need one.
- Set both `start_line` and `end_line` to replace an inclusive range in an existing file. Numbering starts at 1. `end_line` beyond the file stops at the last line. `start_line` beyond the file adds a new last line. Empty replacement text leaves a blank line.
- Set `truncate: true` to empty an existing regular file and preserve its inode and open descriptors. Supply only the path, the truncate flag and, when needed, the privilege flag.

Writes are non-atomic. The tool returns a text confirmation. Use `files/read` to check the line range before replacing it and `files/create` to write a whole file. To edit a protected path, set `privileged: true` and use an account whose grant covers it.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `truncate` | boolean | no | Empty the file in place. |
| `content` | string | conditional | Text to append, or to replace the line range with (no newline is added when appending) |
| `path` | string | yes | Absolute path of the file to edit |
| `append` | boolean | no | If true, append content at the end (creates the file if missing); takes precedence over start_line/end_line |
| `end_line` | integer | no | Last line to replace (inclusive, >= start_line; past the end of the file is clamped) |
| `privileged` | boolean | no | Run as root. Needs a grant for this tool in mcp-sudo.yaml and a `paths:` entry covering the path, otherwise refused |
| `start_line` | integer | no | First line to replace, numbered from 1. Set both line arguments when replacing lines. |

## Empty a temporary log in place

Create a separate scratch file using the [temporary fixture](./read.md#examples-with-plain-and-gzip-logs). Truncation discards its contents.

```bash
cp "$demo/app.log" "$demo/clear-me.log"
linuxctl update files "$demo/clear-me.log" --truncate true
linuxctl get files "$demo/clear-me.log"
```

The update returns `Truncated PATH to zero bytes`, with `PATH` set to the actual file. The read returns no text. On the Linux host, `stat -c '%i %s' "$demo/clear-me.log"` shows the inode and size. The size becomes zero and the inode stays the same.

## Basic example

Use the `linuxctl` command or send the JSON-RPC example through a legacy SSE session. To open the session and find its POST URL, see [MCP API Overview](../../overview#legacy-sse).

<details>
<summary><b>linuxctl</b></summary>

```bash
linuxctl update files /tmp/note.txt --content " world" --append true
```

Output:
```text
Successfully appended to /tmp/note.txt
```

</details>

<details>
<summary><b>curl (raw MCP JSON-RPC)</b></summary>

```bash
# 1. Open the SSE stream (in the background) and capture the one-time POST endpoint
curl -N -s --cacert mcpd.crt -H "Authorization: Bearer $MCP_TOKEN" https://localhost:9091/sse &
# server sends: event: endpoint / data: /message?session_id=...

# 2. POST the tools/call request to that endpoint
curl -s --cacert mcpd.crt -X POST "https://localhost:9091/message?session_id=<from step 1>" \
  -H "Authorization: Bearer $MCP_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "id": "1", "method": "tools/call", "params": {"name": "files/update", "arguments": {"path": "/tmp/note.txt", "content": " world", "append": true}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

Response:
```json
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

</details>

