# DMI Hardware Info

**URI**: `devices://dmi`

Read the hardware inventory reported by the system firmware. It includes memory banks, BIOS information, and chassis details, similar to the corresponding sections of `lshw` or `hwinfo`.

## Example

Use the `linuxctl` command or send the JSON-RPC example through a legacy SSE session. To open the session and find its POST URL, see [MCP API Overview](../overview#legacy-sse).

<details>
<summary><b>linuxctl</b></summary>

```bash
linuxctl resource devices://dmi
```

Output:
```text
Error: DMI data not available on this system
 (Code: -32603)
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
  -d '{"jsonrpc": "2.0", "id": "1", "method": "resources/read", "params": {"uri": "devices://dmi"}}'
```

Response:
```json
{
  "jsonrpc": "2.0",
  "id": "d1",
  "error": {
    "code": -32603,
    "message": "DMI data not available on this system\n"
  }
}
```

</details>

