# Process Environment Variable

**URI Template**: `process://{pid}/env/{name}`

Ask for one exact name. The response has `name` and `present`, and includes `value` when the variable exists. An empty variable returns `"present": true, "value": ""`. When constructing a URI yourself, percent-encode the name as a path segment. A variable value can contain sensitive information.

```bash
linuxctl get processes env 1234 TZ
```

Linux exposes the initial environment in `/proc/PID/environ`. The process can change its environment after startup. The same access rules apply as for [Process Introspection](./Process%20Introspection.md). If the process exits or the read is denied, the request returns an error.

To use this view over MCP, call `resources/read` with `{"uri":"process://1234/env/TZ"}`.
