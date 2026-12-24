import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Connections

**Tool Name**: `network/connections`

Find TCP and UDP sockets and the processes that own them. It reads `/proc/net` and includes sockets in all states by default.

Read-only; unix and raw sockets are not included. `state` (case-insensitive, `_` and `-` interchangeable) filters by LISTEN (includes unconnected UDP), ESTABLISHED, TIME_WAIT, CLOSE_WAIT, SYN_SENT, ...

or the groups connected/synchronized; an invalid state is an error listing the valid names. `port` matches the local OR peer port.

The owning process (pid, fd) is shown only for sockets whose /proc/PID/fd you can read; other users' processes need `privileged: true` (needs a grant). Text output has `ss -tuanp` columns; `output_format: json` returns an array of objects (netid, state, recv_q, send_q, local_address, local_port, peer_address, peer_port, uid, inode, processes), `[]` when empty.

For the ARP cache use `network/arp`, for interfaces and IPs the `network://interfaces` resource, for process details `processes/list`.

Two things only netlink knows, which `/proc/net` doesn't carry, differ from `ss`: a dual-stack IPv6 wildcard socket is shown with its real address `[::]:9091` (ss: `*:9091`), and a socket bound to a device has no `%iface` suffix (ss: `127.0.0.53%lo:53`).

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `pid` | integer | no | Positive owning PID. Only sockets with a visible owner matching this PID are returned. |
| `output_format` | string | no | Use json for structured output (yaml, table and wide return the same JSON); default is text |
| `port` | integer | no | Match sockets whose local or peer port equals this |
| `privileged` | boolean | no | Run as root to see PIDs of other users. Needs a grant for this tool in mcp-sudo.yaml, otherwise refused |
| `state` | string | no | Filter by TCP state, case-insensitive (LISTEN/listening, ESTABLISHED, TIME_WAIT, CLOSE_WAIT, SYN_SENT, ...). Omit to list all sockets - active connections and listening ports. |

## Usage

### Find sockets owned by a process

Use the PID from `processes/list` to check which sockets a process owns. Add `--state listening` to show only listening TCP and unconnected UDP sockets.

```bash
linuxctl get network connections --pid 124908 --state listening --privileged true
```

Example response for an account with a root grant

<Tabs>
<TabItem value="text" label="Text" default>

```text
Netid  State   Recv-Q  Send-Q  Local Address:Port  Peer Address:Port  Process
tcp    LISTEN  0       0       [::]:9091           [::]:*             users:(("mcpd",pid=124908,fd=4))
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"Netid  State   Recv-Q  Send-Q  Local Address:Port  Peer Address:Port  Process\ntcp    LISTEN  0       0       [::]:9091           [::]:*             users:((\"mcpd\",pid=124908,fd=4))\n"
```

</TabItem>
</Tabs>

The PID filter needs access to the process's file descriptors. Omit `--privileged true` when your account can already read them. An empty result means the worker found no matching sockets with an owner it could see.

### List listening sockets and filter by port

Output captured live on an Ubuntu 24.04 host.

```bash
linuxctl get network connections --state listening --privileged true
```

Output (Ubuntu 24.04 VPS):

<Tabs>
<TabItem value="text" label="Text" default>

```text
Netid  State   Recv-Q  Send-Q  Local Address:Port  Peer Address:Port  Process
tcp    LISTEN  0       0       0.0.0.0:22          0.0.0.0:*          users:(("systemd",pid=1,fd=118),("sshd",pid=837,fd=3))
tcp    LISTEN  0       0       127.0.0.1:45861     0.0.0.0:*          users:(("containerd",pid=813,fd=15))
tcp    LISTEN  0       0       [::]:22             [::]:*             users:(("systemd",pid=1,fd=119),("sshd",pid=837,fd=4))
tcp    LISTEN  0       0       [::]:9091           [::]:*             users:(("mcpd",pid=29372,fd=4))
tcp    LISTEN  0       0       [::]:9092           [::]:*             users:(("mcpd",pid=29447,fd=4))
udp    UNCONN  0       0       0.0.0.0:40414       0.0.0.0:*          users:(("docker-proxy",pid=7295,fd=7))
udp    UNCONN  0       0       203.0.113.117:68   0.0.0.0:*          users:(("systemd-network",pid=399,fd=21))
udp    UNCONN  0       0       [::]:40414          [::]:*             users:(("docker-proxy",pid=7300,fd=7))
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
        "text": "Netid  State   Recv-Q  Send-Q  Local Address:Port  Peer Address:Port  Process\ntcp    LISTEN  0       0       0.0.0.0:22          0.0.0.0:*          users:((\"systemd\",pid=1,fd=118),(\"sshd\",pid=837,fd=3))\ntcp    LISTEN  0       0       127.0.0.1:45861     0.0.0.0:*          users:((\"containerd\",pid=813,fd=15))\ntcp    LISTEN  0       0       [::]:22             [::]:*             users:((\"systemd\",pid=1,fd=119),(\"sshd\",pid=837,fd=4))\ntcp    LISTEN  0       0       [::]:9091           [::]:*             users:((\"mcpd\",pid=29372,fd=4))\ntcp    LISTEN  0       0       [::]:9092           [::]:*             users:((\"mcpd\",pid=29447,fd=4))\nudp    UNCONN  0       0       0.0.0.0:40414       0.0.0.0:*          users:((\"docker-proxy\",pid=7295,fd=7))\nudp    UNCONN  0       0       203.0.113.117:68   0.0.0.0:*          users:((\"systemd-network\",pid=399,fd=21))\nudp    UNCONN  0       0       [::]:40414          [::]:*             users:((\"docker-proxy\",pid=7300,fd=7))\n"
      }
    ]
  }
}
```

</TabItem>
</Tabs>

Structured, for one port:

```bash
linuxctl get network connections --state listening --port 9091 --privileged true -o json
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
- netid: tcp
  state: LISTEN
  recv_q: 0
  send_q: 0
  local_address: '::'
  local_port: 9091
  peer_address: '::'
  peer_port: 0
  uid: 0
  inode: 529827
  processes:
  - name: mcpd
    pid: 124908
    fd: 4
```

</TabItem>
<TabItem value="json" label="JSON">

```text
[
  {
    "netid": "tcp",
    "state": "LISTEN",
    "recv_q": 0,
    "send_q": 0,
    "local_address": "::",
    "local_port": 9091,
    "peer_address": "::",
    "peer_port": 0,
    "uid": 0,
    "inode": 529827,
    "processes": [
      {
        "name": "mcpd",
        "pid": 124908,
        "fd": 4
      }
    ]
  }
]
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
  -d '{"jsonrpc": "2.0", "id": "1", "method": "tools/call", "params": {"name": "network/connections", "arguments": {"state": "listening", "privileged": true}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
Netid  State   Recv-Q  Send-Q  Local Address:Port  Peer Address:Port  Process
tcp    LISTEN  0       0       0.0.0.0:22          0.0.0.0:*          users:(("systemd",pid=1,fd=118),("sshd",pid=837,fd=3))
tcp    LISTEN  0       0       127.0.0.1:45861     0.0.0.0:*          users:(("containerd",pid=813,fd=15))
tcp    LISTEN  0       0       [::]:22             [::]:*             users:(("systemd",pid=1,fd=119),("sshd",pid=837,fd=4))
tcp    LISTEN  0       0       [::]:9091           [::]:*             users:(("mcpd",pid=29372,fd=4))
tcp    LISTEN  0       0       [::]:9092           [::]:*             users:(("mcpd",pid=29447,fd=4))
udp    UNCONN  0       0       0.0.0.0:40414       0.0.0.0:*          users:(("docker-proxy",pid=7295,fd=7))
udp    UNCONN  0       0       203.0.113.117:68   0.0.0.0:*          users:(("systemd-network",pid=399,fd=21))
udp    UNCONN  0       0       [::]:40414          [::]:*             users:(("docker-proxy",pid=7300,fd=7))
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
        "text": "Netid  State   Recv-Q  Send-Q  Local Address:Port  Peer Address:Port  Process\ntcp    LISTEN  0       0       0.0.0.0:22          0.0.0.0:*          users:((\"systemd\",pid=1,fd=118),(\"sshd\",pid=837,fd=3))\ntcp    LISTEN  0       0       127.0.0.1:45861     0.0.0.0:*          users:((\"containerd\",pid=813,fd=15))\ntcp    LISTEN  0       0       [::]:22             [::]:*             users:((\"systemd\",pid=1,fd=119),(\"sshd\",pid=837,fd=4))\ntcp    LISTEN  0       0       [::]:9091           [::]:*             users:((\"mcpd\",pid=29372,fd=4))\ntcp    LISTEN  0       0       [::]:9092           [::]:*             users:((\"mcpd\",pid=29447,fd=4))\nudp    UNCONN  0       0       0.0.0.0:40414       0.0.0.0:*          users:((\"docker-proxy\",pid=7295,fd=7))\nudp    UNCONN  0       0       203.0.113.117:68   0.0.0.0:*          users:((\"systemd-network\",pid=399,fd=21))\nudp    UNCONN  0       0       [::]:40414          [::]:*             users:((\"docker-proxy\",pid=7300,fd=7))\n"
      }
    ]
  }
}
```

</TabItem>
</Tabs>
