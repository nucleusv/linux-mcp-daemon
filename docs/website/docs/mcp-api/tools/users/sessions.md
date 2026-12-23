import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Login Sessions

**Tool Name**: `users/sessions`

List the sessions that systemd-logind tracks now. Each entry has a session ID, user name and UID. Where logind provides them, the result includes the seat, TTY, session state, login time in UTC, login service and remote host.

An empty array means logind reported zero sessions. If a session exits or its details cannot be read during the call, its row has `details_available: false`. The tool needs access to a system D-Bus with systemd-logind. A container without that bus returns an error.

To use the tool over MCP, call `tools/call` with `{"name":"users/sessions","arguments":{}}`. To look up past logins, use [Login History](../logs/logins).

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| None | — | — | This tool takes no arguments. |

## Usage

```bash
linuxctl get users sessions
```

One SSH session from the Ubuntu VPS response. The user name is anonymized and the remote address is omitted.

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
- id: '255'
  uid: 1001
  user: example-user
  state: active
  login_at: '2026-12-23T22:24:40.528448Z'
  remote: true
  service: sshd
  details_available: true
```

</TabItem>
<TabItem value="json" label="JSON">

```json
[
  {
    "id": "255",
    "uid": 1001,
    "user": "example-user",
    "state": "active",
    "login_at": "2026-12-23T22:24:40.528448Z",
    "remote": true,
    "service": "sshd",
    "details_available": true
  }
]
```

</TabItem>
</Tabs>
