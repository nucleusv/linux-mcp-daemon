# TCP Connect

**Tool Name**: `network/tcp-connect`

Check whether the machine running the worker can open a TCP connection to a host and port. The tool closes the connection as soon as it opens. To see which local process is listening, use [Connections](connections.md).

| Argument | Type | Required | Description |
|---|---|---|---|
| `host` | string | yes | Hostname or IP address |
| `port` | integer | yes | TCP port from 1 to 65535 |
| `timeout` | integer | no | Seconds to wait, default 5 |

The JSON result includes the host, port, elapsed time in milliseconds, and status. `connected` means the port accepted the connection. `refused` means the connection was rejected. `timeout` means it did not connect in time. `error` covers other failures and includes a message.

The tool uses its own [network policy](../../../configuration/mcp-sudo.md#restricting-network-destinations-networkcurl-networkping) when one exists. Otherwise it uses the policy for `network/ping`.

```bash
linuxctl get network tcp-connect 127.0.0.1 --port 9091 --timeout 3
```

The corresponding MCP call is:

```json
{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"network/tcp-connect","arguments":{"host":"127.0.0.1","port":9091,"timeout":3}}}
```
