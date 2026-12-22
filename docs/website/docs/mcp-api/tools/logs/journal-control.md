# Journal-Control

**Tool Name**: `logs/journal-control`

Read recent entries from the systemd journal with `journalctl`. The default is 100 entries, oldest first. Set `reverse: true` to put the newest entries first. Filter by systemd `unit`, `since` and `until`, or select a boot. When both `boot` and `boot_offset` are set, `boot_offset` takes priority.

The worker can read the entries its Linux account can access. Membership in `systemd-journal` or `adm` can broaden access. In the shipped container, set `privileged: true` with a grant and configure the worker to read the host journal.

The default output is plain text. With `output_format: json`, the recent-entries view returns one JSON object per line. Use `logs/dmesg` for kernel messages, `logs/logins` for login history, or `docker/logs` for container output.

## Find a message

```bash
linuxctl get logs journal --unit nginx.service --since "1 hour ago" \
  --contains "upstream timed out" --max_matches 1 -o json
```

The response includes the journal fields for the matching entry.

```json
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

The search examined four entries and stopped after finding the requested match.

`contains` searches the text of each journal message for a literal string. Set `ignore_case` to include differences in capitalization. Each matching entry includes its message, journal cursor and timestamp in microseconds since the Unix epoch. The default is 20 matches. Use `max_matches` (1–100) in place of `lines` for this search.

The search starts at the most recent entry in the selected unit and time range. It returns matches in chronological order unless you set `reverse`. The `scan_status` field tells you why it stopped: `complete`, `match_limit`, `entry_limit` (10,000 entries), or `byte_limit` (8 MiB of journal JSON).

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `boot` | boolean | no | Restrict output to the current boot (journalctl -b) |
| `boot_offset` | integer | no | Select a prior boot relative to the current one, e.g. -1 for the previous boot (implies boot) |
| `lines` | integer | no | Number of recent entries to return, 100 by default. Omit when using `contains`. |
| `contains` | string | no | Return journal entries whose message contains this literal text. |
| `ignore_case` | boolean | no | Match `contains` without regard to case. |
| `max_matches` | integer | no | Maximum matches with `contains`, from 1 to 100. The default is 20. |
| `output_format` | string | no | json returns one JSON object per line (journalctl -o json); default is plain text |
| `privileged` | boolean | no | Run as root and join the host mount namespace - required in containerized deployments (needs a grant for this tool in mcp-sudo.yaml) |
| `reverse` | boolean | no | Output newest entries first |
| `since` | string | no | journalctl time syntax, e.g. '1 hour ago', 'today', '2026-09-29 10:00' |
| `unit` | string | no | Filter by systemd unit (e.g., 'kubelet.service') |
| `until` | string | no | Filter logs until a specific time (e.g., 'yesterday', '12:00') |

## Example

Use the `linuxctl` command or send the JSON-RPC example through a legacy SSE session. To open the session and find its POST URL, see [MCP API Overview](../../overview#legacy-sse).

<details>
<summary><b>linuxctl</b></summary>

```bash
linuxctl get logs journal --unit cron.service --lines 3 --privileged true
```

Output (Ubuntu 24.04 VPS):
```text
Sep 26 08:05:01 vps.example.com CRON[29847]: pam_unix(cron:session): session opened for user root(uid=0) by root(uid=0)
Sep 26 08:05:01 vps.example.com CRON[29848]: (root) CMD (command -v debian-sa1 > /dev/null && debian-sa1 1 1)
Sep 26 08:05:01 vps.example.com CRON[29847]: pam_unix(cron:session): session closed for user root
```

</details>

<details>
<summary><b>curl (raw MCP JSON-RPC)</b></summary>

```bash
curl -N -s --cacert mcpd.crt -H "Authorization: Bearer $MCP_TOKEN" https://localhost:9091/sse &
# server sends: event: endpoint / data: /message?session_id=...

curl -s --cacert mcpd.crt -X POST "https://localhost:9091/message?session_id=<from step 1>" \
  -H "Authorization: Bearer $MCP_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "id": "1", "method": "tools/call", "params": {"name": "logs/journal-control", "arguments": {"unit": "cron.service", "lines": 3, "privileged": true}}}'
```

Response:
```json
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

</details>

