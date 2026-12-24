import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Create

**Tool Name**: `files/create`

Write a whole file. If the file already exists, the supplied content replaces it.

The write is not atomic. Missing parent directories are created (mode 0755); a new file gets mode 0644, an existing file keeps its mode.

With `content` omitted or empty it only touches: creates an empty file or refreshes the modification time and never truncates an existing file. To change part of an existing file use `files/update` (append or replace lines); to check first whether a path exists use `files/list` or `files/find`; afterwards set mode or owner with `files/chmod`/`files/chown`.

`content` is text and no trailing newline is added; `path` must be absolute. Writing where your account cannot needs `privileged: true` (a grant, and for root a `paths:` entry covering the path, which also refuses symlinks in the path; otherwise a symlink at the path is followed).

Returns one line, `Successfully created and wrote to PATH` or `Successfully touched PATH`; failures are plain text such as `failed to write to file`.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `path` | string | yes | Absolute path of the file; missing parent directories are created |
| `content` | string | no | Text to write; replaces any existing content entirely, no newline is added. Omit or leave empty to only create an empty file or refresh its mtime (never truncates) |
| `privileged` | boolean | no | Run as root. Needs a grant for this tool in mcp-sudo.yaml and a `paths:` entry covering the path, otherwise refused |

## Usage

<span id="example" />

```bash
linuxctl create files /tmp/note.txt --content hello
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
Successfully created and wrote to /tmp/note.txt
```

</TabItem>
<TabItem value="json" label="JSON">

MCP response for the same request.

```text
{
  "jsonrpc": "2.0",
  "id": "c1",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "Successfully created and wrote to /tmp/note.txt"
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
  -d '{"jsonrpc": "2.0", "id": "c1", "method": "tools/call", "params": {"name": "files/create", "arguments": {"path": "/tmp/note.txt", "content": "hello"}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
Successfully created and wrote to /tmp/note.txt
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "jsonrpc": "2.0",
  "id": "c1",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "Successfully created and wrote to /tmp/note.txt"
      }
    ]
  }
}
```

</TabItem>
</Tabs>
