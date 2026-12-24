import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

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

For direct MCP use, send the following request.

```json
{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"network/icmp-ping","arguments":{"host":"127.0.0.1","count":3,"timeout":5}}}
```

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `host` | string | yes | Hostname or IP address to ping. |
| `count` | integer | no | Number of echo requests (default 3). |
| `timeout` | integer | no | Ping deadline in seconds (default 5). |

## Usage

```bash
linuxctl get network icmp-ping 127.0.0.1 --count 3 --timeout 5
```

Recorded on an Ubuntu VPS in an isolated network namespace. The loopback address replied to all three requests.

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
address: 127.0.0.1
host: 127.0.0.1
output: 'PING 127.0.0.1 (127.0.0.1) 56(84) bytes of data.

  64 bytes from 127.0.0.1: icmp_seq=1 ttl=64 time=0.090 ms

  64 bytes from 127.0.0.1: icmp_seq=2 ttl=64 time=0.087 ms

  64 bytes from 127.0.0.1: icmp_seq=3 ttl=64 time=0.094 ms


  --- 127.0.0.1 ping statistics ---

  3 packets transmitted, 3 received, 0% packet loss, time 2048ms

  rtt min/avg/max/mdev = 0.087/0.090/0.094/0.003 ms'
success: true
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "address": "127.0.0.1",
  "host": "127.0.0.1",
  "output": "PING 127.0.0.1 (127.0.0.1) 56(84) bytes of data.\n64 bytes from 127.0.0.1: icmp_seq=1 ttl=64 time=0.090 ms\n64 bytes from 127.0.0.1: icmp_seq=2 ttl=64 time=0.087 ms\n64 bytes from 127.0.0.1: icmp_seq=3 ttl=64 time=0.094 ms\n\n--- 127.0.0.1 ping statistics ---\n3 packets transmitted, 3 received, 0% packet loss, time 2048ms\nrtt min/avg/max/mdev = 0.087/0.090/0.094/0.003 ms",
  "success": true
}
```

</TabItem>
</Tabs>
