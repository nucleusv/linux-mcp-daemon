# System Timezone

**URI**: `system://timezone`

Read the configured time zone name, such as `America/New_York`. The response also shows the current local time and its UTC offset.

## Example

Use the `linuxctl` command or send the JSON-RPC example through a legacy SSE session. To open the session and find its POST URL, see [MCP API Overview](../overview#legacy-sse).

<details>
<summary><b>linuxctl</b></summary>

```bash
linuxctl resource system://timezone
```

Output:
```text
Time zone: UTC
Abbreviation: UTC
UTC offset: +0.0
Current local time: Wed, 23 Sep 2026 11:43:50 UTC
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
  -d '{"jsonrpc": "2.0", "id": "1", "method": "resources/read", "params": {"uri": "system://timezone"}}'
```

Response:
```json
{
  "jsonrpc": "2.0",
  "id": "34",
  "result": {
    "contents": [
      {
        "mimeType": "text/plain",
        "text": "Time zone: UTC\nAbbreviation: UTC\nUTC offset: +0.0\nCurrent local time: Wed, 23 Sep 2026 11:43:50 UTC",
        "uri": "system://timezone"
      }
    ]
  }
}
```

</details>

