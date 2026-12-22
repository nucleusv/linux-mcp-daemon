# TLS Certificate

**Tool Name**: `network/certificate`

Check the certificate presented by a TLS endpoint from the machine running the worker. The tool opens a single connection through the daemon's [network policy](../../../configuration/mcp-sudo.md#restricting-network-destinations-networkcurl-networkping) and closes it without sending an application request.

| Argument | Type | Required | Description |
|---|---|---|---|
| `host` | string | yes | Hostname or bare IPv4 or IPv6 address |
| `port` | integer | no | TCP port from 1 to 65535. Default is 443. |
| `timeout` | integer | no | Time limit in seconds for DNS, TCP and TLS, from 1 to 20. Default is 5. |

The JSON result includes the leaf certificate's subject, issuer, subject alternative names (`sans`), and the UTC timestamps `not_before`, `not_after` and `checked_at`. The `validity` field is `valid`, `expired` or `not_yet_valid`.

The `verification` object reports whether TLS verified the certificate, whether the certificate matches the requested host, and whether the chain is valid under the worker's trust store. The chain check includes certificate dates and server usage. If TLS rejects an expired, mismatched or untrusted certificate, the tool still reports its diagnostic fields with `verified: false`. Network policy denials, timeouts and failures to obtain a certificate return a tool error.

```bash
linuxctl get network certificate example.org --port 443
```

The corresponding MCP call is:

```json
{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"network/certificate","arguments":{"host":"example.org","port":443}}}
```
