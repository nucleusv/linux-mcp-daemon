import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# List

**Tool Name**: `timers/list`

See what systemd timers run and when. Each entry includes the unit it starts, calendar or monotonic schedule, last and next run, and whether missed runs can be caught up.

On many hosts timers are the only scheduler in use (the Ubuntu test VPS has 18 timers and no user crontab), and `services/list` does not show them because it keeps only `.service` units. To inspect the unit a timer starts, use `linuxctl describe system <name>` or the `service://<name>/status` resource.

Times are RFC 3339 UTC and `never` means systemd reports none (a timer that has not fired yet, or one with no upcoming trigger). `pattern` accepts a leading and/or trailing `*` (`apt*`, `*.timer`, `*daily*`); the name includes `.timer`.

Unprivileged calls need the host's systemd bus (a bare-metal or VM host); inside a container use `privileged: true`, which joins the host. Starting, stopping or enabling a timer is not offered by this tool.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `active_state` | string | no | Only timers in this active state (e.g. 'active', 'inactive', 'failed') |
| `output_format` | string | no | 'json' (also yaml/table/wide, which return the same JSON) for an array of objects; default is text |
| `pattern` | string | no | Wildcard on the timer name (e.g. 'apt*', '*.timer', '*daily*'); no other wildcards |
| `privileged` | boolean | no | Run as root (needed inside a container to reach the host's systemd; needs a grant) |

## Usage

<span id="example" />

```bash
linuxctl get timers --pattern "apt*"
```

Output (Ubuntu 24.04 VPS, as an unprivileged user):

<Tabs>
<TabItem value="text" label="Text" default>

```text
[active] apt-daily-upgrade.timer
  Next: 2026-09-30T06:10:05Z | Last: 2026-09-29T06:37:20Z | Runs: apt-daily-upgrade.service
  Schedule: OnCalendar=*-*-* 06:00:00
  Desc: Daily apt upgrade and clean activities

[active] apt-daily.timer
  Next: 2026-09-29T10:12:15Z | Last: 2026-09-28T20:40:39Z | Runs: apt-daily.service
  Schedule: OnCalendar=*-*-* 06,18:00:00
  Desc: Daily apt download activities
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"[active] apt-daily-upgrade.timer\n  Next: 2026-09-30T06:10:05Z | Last: 2026-09-29T06:37:20Z | Runs: apt-daily-upgrade.service\n  Schedule: OnCalendar=*-*-* 06:00:00\n  Desc: Daily apt upgrade and clean activities\n\n[active] apt-daily.timer\n  Next: 2026-09-29T10:12:15Z | Last: 2026-09-28T20:40:39Z | Runs: apt-daily.service\n  Schedule: OnCalendar=*-*-* 06,18:00:00\n  Desc: Daily apt download activities\n"
```

</TabItem>
</Tabs>

JSON, one timer:
```bash
linuxctl get timers --pattern "logrotate*" --output json
```
<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
- name: logrotate.timer
  description: Daily rotation of log files
  load_state: loaded
  active_state: active
  sub_state: waiting
  unit: logrotate.service
  next_run: '2026-09-30T00:00:00Z'
  last_run: '2026-09-29T00:00:01Z'
  schedule:
  - OnCalendar=*-*-* 00:00:00
  persistent: true
  result: success
```

</TabItem>
<TabItem value="json" label="JSON">

```text
[
  {
    "name": "logrotate.timer",
    "description": "Daily rotation of log files",
    "load_state": "loaded",
    "active_state": "active",
    "sub_state": "waiting",
    "unit": "logrotate.service",
    "next_run": "2026-09-30T00:00:00Z",
    "last_run": "2026-09-29T00:00:01Z",
    "schedule": [
      "OnCalendar=*-*-* 00:00:00"
    ],
    "persistent": true,
    "result": "success"
  }
]
```

</TabItem>
</Tabs>

A timer that has never fired shows `never`, and monotonic schedules are written as in a unit file:
```bash
linuxctl get timers --active_state inactive
```
<Tabs>
<TabItem value="text" label="Text" default>

```text
[inactive] apport-autoreport.timer
  Next: never | Last: never | Runs: apport-autoreport.service
  Schedule: OnUnitActiveSec=3h0m0s; OnStartupSec=1h0m0s
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"[inactive] apport-autoreport.timer\n  Next: never | Last: never | Runs: apport-autoreport.service\n  Schedule: OnUnitActiveSec=3h0m0s; OnStartupSec=1h0m0s\n"
```

</TabItem>
</Tabs>

No match:
```bash
linuxctl get timers --pattern "nosuch*"
```
<Tabs>
<TabItem value="text" label="Text" default>

```text
No timers found matching the criteria.
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"No timers found matching the criteria.\n"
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
  -d '{"jsonrpc": "2.0", "id": "1", "method": "tools/call", "params": {"name": "timers/list", "arguments": {"pattern": "logrotate*", "output_format": "json"}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

The result's `content[0].text` is the JSON array shown above (as an escaped string).
