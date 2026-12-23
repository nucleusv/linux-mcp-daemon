---
sidebar_label: 'MCP Meta-Group'
sidebar_position: 3
---

# The `mcp-api` meta-group

Use `linuxctl get mcp-api` to see what the connected daemon offers. Choose `tools`, `resources`, `prompts`, or `info`. To run one tool or read one resource, use `linuxctl tool NAME` or `linuxctl resource URI`.

```bash
$ linuxctl get mcp-api tools
Available tools:
  files/list                - Lists contents of a directory. ...
  files/read                - Precision reading of file contents ...
  ...

$ linuxctl get mcp-api resources
Available static resources:
  os://uname           - Native system uname information ...
  ...

$ linuxctl get mcp-api prompts
This mcpd daemon does not implement the MCP prompts capability (Method not found).
Its initialize response only declares "tools" and "resources" - see `linuxctl get mcp-api info`.

$ linuxctl get mcp-api info
{
  "capabilities": {
    "resources": {},
    "tools": {}
  },
  "protocolVersion": "2024-11-05",
  "serverInfo": {
    "name": "linux-mcp-daemon",
    "version": "<mcpd version>"
  }
}
```

`get mcp-api info` prints the server's `initialize` response. With Streamable HTTP, it prints the result from the connection handshake. With legacy SSE, it sends an `initialize` request for this command. `get mcp-api prompts` calls `prompts/list` and reports the server's response.

## What `mcpd` does and doesn't implement

The protocol version in `get mcp-api info` depends on the selected transport. The example above uses legacy SSE. On either transport, the daemon supports tools and resources.

| Capability | Implemented? | Notes |
|---|---|---|
| `tools` | ✅ | `tools/list`, `tools/call` |
| `resources` | ✅ (partial) | `resources/list`, `resources/read`, `resources/templates/list` - but not `subscribe`/`unsubscribe` (see below) |
| `prompts` | ❌ | Not declared in `initialize`; `get mcp-api prompts` reports this plainly |
| `resources.subscribe`/`unsubscribe` | ❌ | Push/watch mechanism - the server notifies the client when a specific resource changes, instead of the client re-polling `resources/read`. Deliberately not planned: it would require the daemon to hold a persistent background watcher (e.g. inotify) per subscription, which doesn't fit the current architecture where every tool/resource call spawns a fresh, short-lived worker process and exits (`internal/worker/spawner.go`) - there's no long-lived process to hold the watch. |
| `logging` | ❌ | The server pushing log messages to the client via `notifications/message` |
| `completion` | ❌ | `completion/complete`, argument autocompletion for prompt/resource-template parameters |

`roots` and `sampling` are *client*-side capabilities in the spec - the client declaring filesystem roots or offering its own LLM back to the server - so they're not something `mcpd` would ever expose as a server, and don't belong in this table at all.
