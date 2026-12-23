---
sidebar_label: 'Protocol Methods'
sidebar_position: 1.5
---

import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Protocol Methods

Start with `initialize` to learn the server's protocol version and capabilities. Then use `tools/list`, `resources/list`, or `resources/templates/list` to find the tool names, arguments, and resource URIs.

The responses below were captured on Ubuntu 24.04 over legacy SSE. For connection steps for SSE or Streamable HTTP, see [MCP API Overview](./overview).

## `initialize`

The first call of a session: the protocol version and what the server implements.

```bash
# POST to the endpoint the SSE stream gave you (see the Overview), then read the reply on the stream
curl -s --cacert mcpd.crt -X POST "https://localhost:9091/message?session_id=<from the SSE stream>" \
  -H "Authorization: Bearer $MCP_TOKEN" -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "id": "1", "method": "initialize", "params": {"protocolVersion": "2024-11-05", "capabilities": {}, "clientInfo": {"name": "curl", "version": "1"}}}'
```

Response:
<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
jsonrpc: '2.0'
id: '1'
result:
  capabilities:
    resources: {}
    tools: {}
  protocolVersion: '2024-11-05'
  serverInfo:
    name: linux-mcp-daemon
    version: 0.5.0
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "jsonrpc": "2.0",
  "id": "1",
  "result": {
    "capabilities": {
      "resources": {},
      "tools": {}
    },
    "protocolVersion": "2024-11-05",
    "serverInfo": {
      "name": "linux-mcp-daemon",
      "version": "0.5.0"
    }
  }
}
```

</TabItem>
</Tabs>

mcpd implements `tools` and `resources` (without subscriptions); `prompts`, `logging` and `completion` aren't declared - see [the `mcp-api` meta-group](../linuxctl/mcp-meta-group) for the details.

## `tools/list`

This method returns the tool names and input schemas. The description can also show which calls your account is allowed to run as root. Here is one entry.

```bash
# POST to the endpoint the SSE stream gave you (see the Overview), then read the reply on the stream
curl -s --cacert mcpd.crt -X POST "https://localhost:9091/message?session_id=<from the SSE stream>" \
  -H "Authorization: Bearer $MCP_TOKEN" -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "id": "1", "method": "tools/list"}'
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
annotations:
  destructiveHint: false
  idempotentHint: true
  openWorldHint: false
  readOnlyHint: true
  title: Filesystem free space
description: 'Reports space on the ONE filesystem holding `path` (statfs, like `df` for a single path):
  total, used and free bytes and use percent (`human_readable` for GiB). Read-only; `path` must be absolute.
  It does not name the device or mount point: use `disks/mounts` for that, `disks/list` for block devices,
  `disks/usage` to see which folders use the space. There is no all-filesystems mode; call it once per
  mount point. `free_bytes` is available to non-root users. `used_bytes` excludes all free blocks, including
  reserved ones. `use_percent` is 100 × used / (used + available), with fractional precision. With `inodes:
  true`, the tool reports inode counts as text or JSON. `human_readable` applies only to byte counts.
  Text output is three lines; `output_format: json` returns an object (path, total_bytes, used_bytes,
  free_bytes, use_percent, plus total_human, used_human, free_human with `human_readable`). `privileged:
  true` (a grant, and a `paths:` entry for root) only for paths you cannot stat.'
inputSchema:
  properties:
    human_readable:
      description: Sizes like 53.2 GiB (df -h); default is bytes
      type: boolean
    inodes:
      description: Report inode counts instead of block usage (-i); the reply is always plain text and
        ignores output_format and human_readable
      type: boolean
    output_format:
      description: Use json for structured output (yaml, table and wide return the same JSON); default
        is text
      type: string
    path:
      description: Absolute path to check
      type: string
    privileged:
      description: Run as root. Needs a grant for this tool in mcp-sudo.yaml and a `paths:` entry covering
        the path, otherwise refused
      type: boolean
  required:
  - path
  type: object
linuxctl_verb: free
name: disks/free
tools_group: disks
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "annotations": {
    "destructiveHint": false,
    "idempotentHint": true,
    "openWorldHint": false,
    "readOnlyHint": true,
    "title": "Filesystem free space"
  },
  "description": "Reports space on the ONE filesystem holding `path` (statfs, like `df` for a single path): total, used and free bytes and use percent (`human_readable` for GiB). Read-only; `path` must be absolute. It does not name the device or mount point: use `disks/mounts` for that, `disks/list` for block devices, `disks/usage` to see which folders use the space. There is no all-filesystems mode; call it once per mount point. `free_bytes` is available to non-root users. `used_bytes` excludes all free blocks, including reserved ones. `use_percent` is 100 × used / (used + available), with fractional precision. With `inodes: true`, the tool reports inode counts as text or JSON. `human_readable` applies only to byte counts. Text output is three lines; `output_format: json` returns an object (path, total_bytes, used_bytes, free_bytes, use_percent, plus total_human, used_human, free_human with `human_readable`). `privileged: true` (a grant, and a `paths:` entry for root) only for paths you cannot stat.",
  "inputSchema": {
    "properties": {
      "human_readable": {
        "description": "Sizes like 53.2 GiB (df -h); default is bytes",
        "type": "boolean"
      },
      "inodes": {
        "description": "Report inode counts instead of block usage (-i); the reply is always plain text and ignores output_format and human_readable",
        "type": "boolean"
      },
      "output_format": {
        "description": "Use json for structured output (yaml, table and wide return the same JSON); default is text",
        "type": "string"
      },
      "path": {
        "description": "Absolute path to check",
        "type": "string"
      },
      "privileged": {
        "description": "Run as root. Needs a grant for this tool in mcp-sudo.yaml and a `paths:` entry covering the path, otherwise refused",
        "type": "boolean"
      }
    },
    "required": [
      "path"
    ],
    "type": "object"
  },
  "linuxctl_verb": "free",
  "name": "disks/free",
  "tools_group": "disks"
}
```

</TabItem>
</Tabs>

| Field | Meaning |
|---|---|
| `name` | What `tools/call` takes: `<group>/<command>` |
| `description` | What the tool does, which tool to use instead for related questions, and - for a few tools, when the user holds a root grant - a note saying so |
| `annotations` | MCP hints for clients: `title`, `readOnlyHint`, `destructiveHint`, `idempotentHint`, `openWorldHint` - what needs a confirmation |
| `inputSchema` | JSON Schema of the arguments; `required` lists the mandatory ones |
| `tools_group`, `linuxctl_verb` | mcpd's own additions, for `linuxctl`'s `<verb> <group>` grammar; MCP clients ignore them |

To list all tools exposed by your daemon, run `linuxctl get mcp-api tools`. See the [tool reference](./overview#tools-by-group) for arguments and examples.

### What differs between users

Every user sees the tool catalog. MCPd checks permissions when a tool is called. For some tools, the description also tells the caller when their account has a root grant. See [mcp-sudo.yaml](../configuration/mcp-sudo).

The following `disks/free` excerpts show the difference for users without and with a root grant.

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
name: disks/free
description: '... : true` (a grant, and a `paths:` entry for root) only for paths you cannot stat.'
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "name": "disks/free",
  "description": "... : true` (a grant, and a `paths:` entry for root) only for paths you cannot stat."
}
```

</TabItem>
</Tabs>

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
name: disks/free
description: '... ry for root) only for paths you cannot stat. (Authorized for ''privileged: true'')'
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "name": "disks/free",
  "description": "... ry for root) only for paths you cannot stat. (Authorized for 'privileged: true')"
}
```

</TabItem>
</Tabs>

So an agent learns from `tools/list` alone where `privileged: true` would be honored - and cannot use the list to find out what other users were granted.

## `resources/list`

Read a fixed resource by passing its `uri` to `resources/read`. Here is one entry.

```bash
# POST to the endpoint the SSE stream gave you (see the Overview), then read the reply on the stream
curl -s --cacert mcpd.crt -X POST "https://localhost:9091/message?session_id=<from the SSE stream>" \
  -H "Authorization: Bearer $MCP_TOKEN" -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "id": "1", "method": "resources/list"}'
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
description: 'Native system uname information (kernel version, node name). Hint: For CPU hardware architecture
  use cpu/list tool.'
group: system
linuxctl_verb: uname
mimeType: text/plain
name: OS Uname
uri: os://uname
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "description": "Native system uname information (kernel version, node name). Hint: For CPU hardware architecture use cpu/list tool.",
  "group": "system",
  "linuxctl_verb": "uname",
  "mimeType": "text/plain",
  "name": "OS Uname",
  "uri": "os://uname"
}
```

</TabItem>
</Tabs>

To list resources and resource templates exposed by your daemon, run `linuxctl get mcp-api resources`. See [Resources, by group](./overview#resources-by-group) for fixed addresses.

## `resources/templates/list`

A resource template contains a parameter such as `{pid}` or `{name}`. Fill in the parameter before you call `resources/read`. Here is one entry.

```bash
# POST to the endpoint the SSE stream gave you (see the Overview), then read the reply on the stream
curl -s --cacert mcpd.crt -X POST "https://localhost:9091/message?session_id=<from the SSE stream>" \
  -H "Authorization: Bearer $MCP_TOKEN" -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "id": "1", "method": "resources/templates/list"}'
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
description: Reads any file on the system. Append /stat for file metadata, /content for contents, or /type
  for file type.
group: files
mimeType: text/plain
name: File Reader
uriTemplate: file:///{path}
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "description": "Reads any file on the system. Append /stat for file metadata, /content for contents, or /type for file type.",
  "group": "files",
  "mimeType": "text/plain",
  "name": "File Reader",
  "uriTemplate": "file:///{path}"
}
```

</TabItem>
</Tabs>

The [resource template reference](./overview#resource-templates-by-group) lists the supported URI patterns. The live `resources/templates/list` response includes templates added in the server version you are running.
