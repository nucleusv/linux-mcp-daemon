# Process Environment Names

**URI Template**: `process://{pid}/env-names`

Use this view to check which variables the process received at startup. It returns a sorted JSON array of names. The response omits their values.

```bash
linuxctl get processes env-names 1234
```

Linux exposes the initial environment in `/proc/PID/environ`. The process can change its environment after startup. The same access rules apply as for [Process Introspection](./Process%20Introspection.md). If the process exits or the read is denied, the request returns an error.

To use this view over MCP, call `resources/read` with `{"uri":"process://1234/env-names"}`.
