# Login Sessions

**Tool Name**: `users/sessions`

```bash
linuxctl get users sessions
```

List the sessions that systemd-logind tracks now. Each entry has a session ID, user name and UID. Where logind provides them, the result includes the seat, TTY, session state, login time in UTC, login service and remote host.

An empty array means logind reported zero sessions. If a session exits or its details cannot be read during the call, its row has `details_available: false`. The tool needs access to a system D-Bus with systemd-logind. A container without that bus returns an error.

To use the tool over MCP, call `tools/call` with `{"name":"users/sessions","arguments":{}}`. To look up past logins, use [Login History](../logs/logins).
