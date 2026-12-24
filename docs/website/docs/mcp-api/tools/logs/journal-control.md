import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Journal-Control

**Tool Name**: `logs/journal-control`

Read the systemd journal. It runs `journalctl -n LINES --no-pager`.

The recent-entries view returns up to `lines` entries, 100 by default. Set `reverse: true` for newest first. Filter with `unit`, `since` and `until`, or select a boot. When both `boot` and `boot_offset` are set, `boot_offset` takes priority.

Without root an ordinary user sees only their own entries unless in the `systemd-journal` or `adm` group. Requires privileged: true in containerized deployments (needs a grant), since journalctl only exists on the host, never in this daemon's own image.

Plain text by default; `output_format: json` gives one JSON object per line (journalctl -o json), not an array. For kernel messages use `logs/dmesg`, for logins `logs/logins`, for container output `docker/logs`, for unit state `services/list`.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `boot` | boolean | no | Restrict output to the current boot (journalctl -b) |
| `boot_offset` | integer | no | Select a prior boot relative to the current one, e.g. -1 for the previous boot (implies boot) |
| `contains` | string | no | Find journal messages containing this literal text. |
| `regex` | string | no | Match the message with Go regexp (RE2). |
| `ignore_case` | boolean | no | Match `contains` without regard to case. |
| `max_matches` | integer | no | Maximum matches with `contains`, from 1 to 100. Defaults to 20. |
| `lines` | integer | no | Number of recent entries, 100 by default. Omit when using `contains`. |
| `output_format` | string | no | Recent entries are plain text by default or one JSON object per line. Search returns one JSON object. |
| `privileged` | boolean | no | Run as root and join the host mount namespace - required in containerized deployments (needs a grant for this tool in mcp-sudo.yaml) |
| `reverse` | boolean | no | Output newest entries first |
| `since` | string | no | journalctl time syntax, e.g. '1 hour ago', 'today', '2026-09-29 10:00' |
| `unit` | string | no | Filter by systemd unit (e.g., 'kubelet.service') |
| `until` | string | no | Filter logs until a specific time (e.g., 'yesterday', '12:00') |

In a containerized deployment `journalctl` and the journal it reads are host-only and are never bundled into this daemon's image; without `privileged: true` the call fails with `journalctl: executable file not found in $PATH`.

## Usage

### Find a message

```bash
linuxctl get logs journal --unit nginx.service --since "1 hour ago" \
  --contains "upstream timed out" --max_matches 1 -o json
```

The response includes the journal fields for the matching entry.

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
entries:
- MESSAGE: upstream timed out while reading the response header
  __REALTIME_TIMESTAMP: '1790503857843251'
  __CURSOR: s=d96bb78110ad4c42a2846c9261799912;i=42;b=fa2699ec23d84d8889f1327ef8dd3a70;m=7534c21;t=65c742a6a6c33;x=eac737a529fe6053
scan_status: match_limit
scanned: 4
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "entries": [
    {
      "MESSAGE": "upstream timed out while reading the response header",
      "__REALTIME_TIMESTAMP": "1790503857843251",
      "__CURSOR": "s=d96bb78110ad4c42a2846c9261799912;i=42;b=fa2699ec23d84d8889f1327ef8dd3a70;m=7534c21;t=65c742a6a6c33;x=eac737a529fe6053"
    }
  ],
  "scan_status": "match_limit",
  "scanned": 4
}
```

</TabItem>
</Tabs>

The search examined four entries and stopped after finding the requested match.

`contains` searches the text of each journal message for a literal string. Set `ignore_case` to include differences in capitalization. Each matching entry includes its message, journal cursor and timestamp in microseconds since the Unix epoch. The default is 20 matches. Use `max_matches` (1–100) in place of `lines` for this search.

The search starts at the most recent entry in the selected unit and time range. It returns matches in chronological order unless you set `reverse`. The `scan_status` field tells you why it stopped: `complete`, `match_limit`, `entry_limit` (10,000 entries), or `byte_limit` (8 MiB of journal JSON).

Use `--regex` to match journal messages with Go regexp (RE2). It accepts up to 4,096 bytes. Use either `--regex` or `--contains`.

### Search with a regular expression

The Ubuntu VPS test unit emitted a warning and an error. The search also matched systemd's start message because it included the unit's command line.

```bash
linuxctl get logs journal --unit mcpd-doc-log-p2uuo2ic.service --since '1 hour ago' \
  --regex '(?i)timeout|connection refused' --max_matches 20 --privileged true -o yaml
```

Use `-o json` for JSON output.

<Tabs>
<TabItem value="text" label="Text" default>

```text
entries:
    - MESSAGE: Started mcpd-doc-log-p2uuo2ic.service - [systemd-run] /bin/sh -c "printf '%s\\n' 'INFO ready' 'WARN Request TIMEOUT' 'ERROR connection refused'".
      __REALTIME_TIMESTAMP: "1798066503709088"
      __CURSOR: s=897b24ca41c74886943a1a1cdcd11de7;i=5c719;b=34927ce651cf4c51bdea33899dc386c5;m=179bbc6331;t=66354fb3c71a0;x=3fb8aabb9521b0f8
    - MESSAGE: WARN Request TIMEOUT
      __REALTIME_TIMESTAMP: "1798066503784751"
      __CURSOR: s=897b24ca41c74886943a1a1cdcd11de7;i=5c71b;b=34927ce651cf4c51bdea33899dc386c5;m=179bbd8ac1;t=66354fb3d992f;x=1b0c25f889501d87
    - MESSAGE: ERROR connection refused
      __REALTIME_TIMESTAMP: "1798066503784751"
      __CURSOR: s=897b24ca41c74886943a1a1cdcd11de7;i=5c71c;b=34927ce651cf4c51bdea33899dc386c5;m=179bbd8ac1;t=66354fb3d992f;x=84b10dd057515cbf
scan_status: complete
scanned: 5
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "entries": [
    {
      "MESSAGE": "Started mcpd-doc-log-p2uuo2ic.service - [systemd-run] /bin/sh -c \"printf '%s\\\\n' 'INFO ready' 'WARN Request TIMEOUT' 'ERROR connection refused'\".",
      "__REALTIME_TIMESTAMP": "1798066503709088",
      "__CURSOR": "s=897b24ca41c74886943a1a1cdcd11de7;i=5c719;b=34927ce651cf4c51bdea33899dc386c5;m=179bbc6331;t=66354fb3c71a0;x=3fb8aabb9521b0f8"
    },
    {
      "MESSAGE": "WARN Request TIMEOUT",
      "__REALTIME_TIMESTAMP": "1798066503784751",
      "__CURSOR": "s=897b24ca41c74886943a1a1cdcd11de7;i=5c71b;b=34927ce651cf4c51bdea33899dc386c5;m=179bbd8ac1;t=66354fb3d992f;x=1b0c25f889501d87"
    },
    {
      "MESSAGE": "ERROR connection refused",
      "__REALTIME_TIMESTAMP": "1798066503784751",
      "__CURSOR": "s=897b24ca41c74886943a1a1cdcd11de7;i=5c71c;b=34927ce651cf4c51bdea33899dc386c5;m=179bbd8ac1;t=66354fb3d992f;x=84b10dd057515cbf"
    }
  ],
  "scan_status": "complete",
  "scanned": 5
}
```

</TabItem>
</Tabs>

```bash
linuxctl get logs journal --unit cron.service --lines 3 --privileged true
```

Output (Ubuntu 24.04 VPS):

<Tabs>
<TabItem value="text" label="Text" default>

```text
Sep 26 08:05:01 vps.example.com CRON[29847]: pam_unix(cron:session): session opened for user root(uid=0) by root(uid=0)
Sep 26 08:05:01 vps.example.com CRON[29848]: (root) CMD (command -v debian-sa1 > /dev/null && debian-sa1 1 1)
Sep 26 08:05:01 vps.example.com CRON[29847]: pam_unix(cron:session): session closed for user root
```

</TabItem>
<TabItem value="json" label="JSON">

MCP response for the same request.

```text
{
  "jsonrpc": "2.0",
  "id": "1",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "Sep 26 08:05:01 vps.example.com CRON[29847]: pam_unix(cron:session): session opened for user root(uid=0) by root(uid=0)\nSep 26 08:05:01 vps.example.com CRON[29848]: (root) CMD (command -v debian-sa1 > /dev/null && debian-sa1 1 1)\nSep 26 08:05:01 vps.example.com CRON[29847]: pam_unix(cron:session): session closed for user root\n"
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
curl -N -s --cacert mcpd.crt -H "Authorization: Bearer $MCP_TOKEN" https://localhost:9091/sse &
# server sends: event: endpoint / data: /message?session_id=...

curl -s --cacert mcpd.crt -X POST "https://localhost:9091/message?session_id=<from step 1>" \
  -H "Authorization: Bearer $MCP_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "id": "1", "method": "tools/call", "params": {"name": "logs/journal-control", "arguments": {"unit": "cron.service", "lines": 3, "privileged": true}}}'
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
Sep 26 08:05:01 vps.example.com CRON[29847]: pam_unix(cron:session): session opened for user root(uid=0) by root(uid=0)
Sep 26 08:05:01 vps.example.com CRON[29848]: (root) CMD (command -v debian-sa1 > /dev/null && debian-sa1 1 1)
Sep 26 08:05:01 vps.example.com CRON[29847]: pam_unix(cron:session): session closed for user root
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "jsonrpc": "2.0",
  "id": "1",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "Sep 26 08:05:01 vps.example.com CRON[29847]: pam_unix(cron:session): session opened for user root(uid=0) by root(uid=0)\nSep 26 08:05:01 vps.example.com CRON[29848]: (root) CMD (command -v debian-sa1 > /dev/null && debian-sa1 1 1)\nSep 26 08:05:01 vps.example.com CRON[29847]: pam_unix(cron:session): session closed for user root\n"
      }
    ]
  }
}
```

</TabItem>
</Tabs>
