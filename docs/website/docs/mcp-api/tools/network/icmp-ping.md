# ICMP Ping

**Tool Name**: `network/icmp-ping`

Send ICMP echo requests from the machine running the worker. The tool uses the Linux `ping` command from iputils. The worker's account needs permission to send ICMP echo requests.

| Argument | Type | Required | Description |
|---|---|---|---|
| `host` | string | yes | Hostname or IP address |
| `count` | integer | no | Number of requests from 1 to 5, default 3 |
| `timeout` | integer | no | Ping deadline in seconds from 1 to 20, default 5 |

The JSON result includes the requested host, the tested IP address, a success flag, and the output of `ping`. Check the output for replies, packet loss and round-trip times. When some or all replies are missing at the deadline, the result can have `success: false`. Use [TCP Connect](tcp-connect.md) to test a service port.

The tool uses its own [network policy](../../../configuration/mcp-sudo.md#restricting-network-destinations-networkcurl-networkping) when one exists. Otherwise it uses the policy for `network/ping`.

```bash
linuxctl get network icmp-ping 127.0.0.1 --count 3 --timeout 5
```

The corresponding MCP call is:

```json
{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"network/icmp-ping","arguments":{"host":"127.0.0.1","count":3,"timeout":5}}}
```
