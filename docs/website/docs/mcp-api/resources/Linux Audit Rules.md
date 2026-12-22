# Linux Audit Rules

**URI**: `security://audit/rules`

```bash
linuxctl get security audit-rules
```

List the audit rules loaded into the running kernel. The daemon runs `auditctl -l` and returns `scope: "host kernel"` and `rules`, an array of lines in the order reported by the kernel. A response with `complete: true` and `rules: []` means the kernel reported an empty ruleset. [auditctl manual](https://man7.org/linux/man-pages/man8/auditctl.8.html)

The MCP account needs an explicit `security://audit/rules` grant under `privileged.resources` in [`mcp-sudo.yaml`](../../configuration/mcp-sudo). The elevated worker needs `auditctl` and access to the kernel audit interface. A missing command, denied access, unavailable interface, or output beyond the 1 MiB limit returns an error.

If the error says `auditctl not found`, see [Install auditctl](./Linux%20Audit%20Status.md#install-auditctl) for commands by distribution.

To read the resource over MCP, call `resources/read` with `{"uri":"security://audit/rules"}`. Use [`security://audit/status`](./Linux%20Audit%20Status.md) to see audit state, queued records and lost records.
