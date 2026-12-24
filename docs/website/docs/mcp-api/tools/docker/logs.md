import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Logs

**Tool Name**: `docker/logs`

Read recent logs from one container. It returns stdout and stderr in Docker's order. The default is the last 100 lines, and the call ends after returning them.

`since` and `until` accept Unix seconds or an RFC 3339 timestamp. Both output streams are included by default. Set `timestamps: true` to show when Docker recorded each line. The tail response is capped at 1 MiB. If it reaches that limit, it can omit the newest lines without a marker. Ask for fewer lines or narrow the time range.

Only containers in the grant's `containers:` list; always runs as root, refused unless the grant has `allowed: true`. Plain log text by default (`Container X (ID) has no log output for this selection.` when empty); `output_format: json` returns container, id, lines, logs.

To run a command use `docker/exec`; for host logs `logs/journal-control`.

Docker selects the tail before filtering by stream. With `lines: 4` and `stdout: false`, the response contains the stderr entries among the last four lines. Increase `lines` if you need more entries from one stream.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `container` | string | yes | Container name, full ID or ID prefix |
| `contains` | string | no | Find lines containing this literal text. |
| `regex` | string | no | Find lines matching a Go regexp (RE2) expression. |
| `ignore_case` | boolean | no | Match `contains` without regard to case. |
| `max_matches` | integer | no | Maximum recent matches with `contains`, from 1 to 100. Defaults to 20. |
| `lines` | integer | no | Number of recent lines, 100 by default. Omit when using `contains`. |
| `output_format` | string | no | Tail output is text by default or a JSON object with `logs`. Search results are JSON. |
| `since` | string | no | Only entries after this time: unix timestamp (e.g. 1759005000) or RFC3339 |
| `stderr` | boolean | no | Include stderr (default true) |
| `stdout` | boolean | no | Include stdout (default true) |
| `timestamps` | boolean | no | Prefix every line with Docker's own timestamp |
| `until` | string | no | Only entries before this time: unix timestamp or RFC3339 |

## Usage

### Search log lines

```bash
linuxctl get docker logs web-1 --contains "upstream timed out" --ignore_case \
  --max_matches 20 --timestamps -o json
```

This response contains one match on stderr.

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
container: web-1
id: e36aeba4369a0123456789abcdef0123456789abcdef0123456789abcdef0123
matched_lines: 1
matches:
- stream: stderr
  timestamp: '2026-09-27T10:10:57.843251429Z'
  line: Upstream timed out while reading the response header
omitted_matches: 0
scan_status: complete
scanned_lines: 6
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "container": "web-1",
  "id": "e36aeba4369a0123456789abcdef0123456789abcdef0123456789abcdef0123",
  "matched_lines": 1,
  "matches": [
    {
      "stream": "stderr",
      "timestamp": "2026-09-27T10:10:57.843251429Z",
      "line": "Upstream timed out while reading the response header"
    }
  ],
  "omitted_matches": 0,
  "scan_status": "complete",
  "scanned_lines": 6
}
```

</TabItem>
</Tabs>

`scanned_lines` counts every line examined. `omitted_matches` counts matching lines left out of the result.

Use `contains` to search the message text for a literal string. Use `ignore_case: true` to ignore case. Use `max_matches` instead of `lines` to return up to 100 matches. The default is 20. The result includes the matching lines and streams saved by Docker. If the container uses a TTY, Docker merges its streams and the result labels them as `stdout`. Set `timestamps: true` to include a timestamp with each match.

The scan requests the last 10,000 selected lines from Docker and reads up to 8 MiB of its response. When `scan_status` is `line_limit` or `byte_limit`, refine the time range to search a smaller window. For the byte limit, the search covers the beginning of that window. The result includes up to 1 MiB of matching text and reports the number of omitted matches.

Use `--regex` to match log messages with Go regexp (RE2), with a limit of 4,096 bytes. Use either `--regex` or `--contains`.

### Search with a regular expression

The Ubuntu VPS test container emitted matching messages on both streams. Replace the temporary container name with the container you want to inspect.

```bash
linuxctl get docker logs mcpd-doc-log-p2uuo2ic --regex '(?i)timeout|connection refused' \
  --timestamps --max_matches 20 -o yaml
```

Use `-o json` for JSON output.

<Tabs>
<TabItem value="text" label="Text" default>

```text
container: mcpd-doc-log-p2uuo2ic
id: 50feb09e6a671d5a940bf92bc36e9e4af0cf294a3b6d5c14bebfa88c7558e961
matched_lines: 2
matches:
    - stream: stdout
      timestamp: "2026-12-23T22:55:05.810877696Z"
      line: ERROR connection refused
    - stream: stderr
      timestamp: "2026-12-23T22:55:05.810824020Z"
      line: WARN Request TIMEOUT
omitted_matches: 0
scan_status: complete
scanned_lines: 3
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "container": "mcpd-doc-log-p2uuo2ic",
  "id": "50feb09e6a671d5a940bf92bc36e9e4af0cf294a3b6d5c14bebfa88c7558e961",
  "matched_lines": 2,
  "matches": [
    {
      "stream": "stdout",
      "timestamp": "2026-12-23T22:55:05.810877696Z",
      "line": "ERROR connection refused"
    },
    {
      "stream": "stderr",
      "timestamp": "2026-12-23T22:55:05.810824020Z",
      "line": "WARN Request TIMEOUT"
    }
  ],
  "omitted_matches": 0,
  "scan_status": "complete",
  "scanned_lines": 3
}
```

</TabItem>
</Tabs>

```bash
linuxctl get docker logs logger-1 --lines 6 --timestamps
```

Output (Docker-in-Docker test host - a container writing one line to each stream every two seconds):

<Tabs>
<TabItem value="text" label="Text" default>

```text
2026-09-27T10:10:55.842295012Z tick 10452
2026-09-27T10:10:55.842295220Z warn 10452
2026-09-27T10:10:57.843251513Z tick 10453
2026-09-27T10:10:57.843251429Z warn 10453
2026-09-27T10:10:59.845572930Z tick 10454
2026-09-27T10:10:59.845638139Z warn 10454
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
        "text": "2026-09-27T10:10:55.842295012Z tick 10452\n2026-09-27T10:10:55.842295220Z warn 10452\n2026-09-27T10:10:57.843251513Z tick 10453\n2026-09-27T10:10:57.843251429Z warn 10453\n2026-09-27T10:10:59.845572930Z tick 10454\n2026-09-27T10:10:59.845638139Z warn 10454\n"
      }
    ]
  }
}
```

</TabItem>
</Tabs>

The following command shows the stderr entries among the last four lines.

```bash
linuxctl get docker logs logger-1 --lines 4 --stdout=false
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
warn 10453
warn 10454
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"warn 10453\nwarn 10454\n"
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
  -d '{"jsonrpc": "2.0", "id": "1", "method": "tools/call", "params": {"name": "docker/logs", "arguments": {"container": "logger-1", "lines": 6, "timestamps": true}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
2026-09-27T10:10:55.842295012Z tick 10452
2026-09-27T10:10:55.842295220Z warn 10452
2026-09-27T10:10:57.843251513Z tick 10453
2026-09-27T10:10:57.843251429Z warn 10453
2026-09-27T10:10:59.845572930Z tick 10454
2026-09-27T10:10:59.845638139Z warn 10454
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
        "text": "2026-09-27T10:10:55.842295012Z tick 10452\n2026-09-27T10:10:55.842295220Z warn 10452\n2026-09-27T10:10:57.843251513Z tick 10453\n2026-09-27T10:10:57.843251429Z warn 10453\n2026-09-27T10:10:59.845572930Z tick 10454\n2026-09-27T10:10:59.845638139Z warn 10454\n"
      }
    ]
  }
}
```

</TabItem>
</Tabs>
