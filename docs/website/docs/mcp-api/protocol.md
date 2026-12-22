---
sidebar_label: 'Protocol Methods'
sidebar_position: 1.5
---

# Protocol Methods

Call `initialize` to learn the server's protocol version and capabilities. Then use the discovery methods to list tools and resource addresses. See the [MCP API overview](./overview#calling-the-api-directly-with-curl) for complete curl commands for Streamable HTTP and legacy SSE.

## `initialize`

Send `initialize` when opening a connection. The response gives you the protocol version to use, the server name and version, and the server's capabilities.

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "initialize",
  "params": {
    "protocolVersion": "2025-06-18",
    "capabilities": {},
    "clientInfo": { "name": "example-client", "version": "1.0" }
  }
}
```

mcpd declares `tools` and `resources`. Resource subscriptions, prompts, logging and completion are outside those capabilities. To print the initialization response from your server, run `linuxctl get mcp-api info`. See the [MCP meta-group](../linuxctl/mcp-meta-group) for the discovery commands.

## `tools/list`

Send `{"jsonrpc":"2.0","id":2,"method":"tools/list"}` to get `result.tools`. Each entry gives you the name to send to `tools/call`, the argument schema and hints about what the call does.

This abbreviated `disks/free` entry shows the structure of a tool definition.

```json
{
  "name": "disks/free",
  "description": "Report space on the filesystem that contains the absolute path.",
  "inputSchema": {
    "type": "object",
    "required": ["path"],
    "properties": {
      "path": { "type": "string" },
      "human_readable": { "type": "boolean" },
      "inodes": { "type": "boolean" },
      "output_format": { "type": "string" },
      "privileged": { "type": "boolean" }
    }
  },
  "annotations": {
    "title": "Filesystem free space",
    "readOnlyHint": true,
    "destructiveHint": false,
    "idempotentHint": true,
    "openWorldHint": false
  },
  "tools_group": "disks",
  "linuxctl_verb": "free"
}
```

| Field | Meaning |
|---|---|
| `name` | The tool name to pass to `tools/call`. |
| `description` | What the tool does and when to use it. |
| `inputSchema` | The JSON Schema for the `arguments` object. |
| `annotations` | Client hints about the call, such as whether it reads data or may change state. |
| `tools_group`, `linuxctl_verb` | mcpd extensions used by `linuxctl` to organize commands. |

All authenticated users see the same tool names. For some tools, a description can include a note about the current user's root grant. The daemon checks grants and any path or other restrictions when the user calls the tool. See [Sudo Privileges](../configuration/mcp-sudo).

Run `linuxctl get mcp-api tools` to see your server's list. The [Tools reference](./overview#tools-by-group) covers all 63 tools in this version.

## `resources/list`

Send `{"jsonrpc":"2.0","id":3,"method":"resources/list"}` to get `result.resources`. Take an entry's `uri` and pass it to `resources/read`.

```json
{
  "name": "OS Uname",
  "uri": "os://uname",
  "description": "Returns the daemon's system name, node name, kernel release and build version, and machine architecture as text. Use os://release for the Linux distribution version.",
  "mimeType": "text/plain",
  "group": "system",
  "linuxctl_verb": "uname"
}
```

Run `linuxctl get mcp-api resources` to list fixed resources and resource templates on your server. See [Resources by group](./overview#resources-by-group) for the 17 fixed URIs in this version.

## `resources/templates/list`

Send `{"jsonrpc":"2.0","id":4,"method":"resources/templates/list"}` to get `result.resourceTemplates`. Fill in the placeholders in a `uriTemplate` to get a concrete URI for `resources/read`.

```json
{
  "name": "File Reader",
  "uriTemplate": "file:///{path}",
  "description": "Reads a file by absolute path. The default and /content return up to 10 KiB of content. Use /stat for JSON metadata or /type for MIME type. The caller's file permissions apply unless an elevated resource grant covers the path.",
  "mimeType": "text/plain",
  "group": "files"
}
```

For example, the URI `file:///etc/os-release` reads the contents of `/etc/os-release`. See [Resource templates by group](./overview#resource-templates-by-group) for all 14 patterns in this version.
