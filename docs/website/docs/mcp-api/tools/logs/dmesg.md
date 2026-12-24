import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Dmesg

**Tool Name**: `logs/dmesg`

Read kernel messages. It runs `dmesg --human` and reports relative timestamps.

Output is cut to the last 30 KiB with a `[WARNING: Output truncated to last 30KB]` prefix and cannot be paged; narrow it with `level`, a comma list of emerg, alert, crit, err, warn, notice, info, debug (`err,warn`). On hosts with `kernel.dmesg_restrict=1` an unprivileged call fails (dmesg's error is returned); use `privileged: true` (needs a grant).

`output_format` is accepted and ignored: the reply is always plain text. For older history or service logs use `logs/journal-control`, for login records `logs/logins`, for drive faults `disks/health`.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `level` | string | no | Comma-separated levels from emerg, alert, crit, err, warn, notice, info, debug (e.g. 'err,warn') |
| `output_format` | string | no | Ignored - the reply is always plain text |
| `privileged` | boolean | no | Run as root - needed when kernel.dmesg_restrict=1. Needs a grant for this tool in mcp-sudo.yaml |

## Usage

<span id="example" />

```bash
linuxctl get logs dmesg --privileged true
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
[WARNING: Output truncated to last 30KB]
...
ort 1(veth0ef6e1f) entered disabled state
[  +0.000004] veth0ef6e1f: entered allmulticast mode
[  +0.000033] veth0ef6e1f: entered promiscuous mode
[  +0.103033] eth0: renamed from veth4d63741
[  +0.000641] docker0: port 1(veth0ef6e1f) entered blocking state
[  +0.000003] docker0: port 1(veth0ef6e1f) entered forwarding state
[  +0.088267] docker0: port 1(veth0ef6e1f) entered disabled state
[  +0.000039] veth4d63741: renamed from eth0
[  +0.010448] docker0: port 1(veth0ef6e1f) entered disabled state
[  +0.000722] veth0ef6e1f (unregistering): left allmulticast mode
[  +0.000002] veth0ef6e1f (unregistering): left promiscuous mode
[  +0.000002] docker0: port 1(veth0ef6e1f) entered disabled state
[Sep23 08:55] docker0: port 1(veth37722d0) entered blocking state
[  +0.000363] docker0: port 1(veth37722d0) entered disabled state
[  +0.000318] veth37722
...
```

</TabItem>
<TabItem value="json" label="JSON">

MCP response for the same request.

```text
{
  "jsonrpc": "2.0",
  "id": "22",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "[WARNING: Output truncated to last 30KB]\n...\nort 1(veth0ef6e1f) entered disabled state\n[  +0.000004] veth0ef6e1f: entered allmulticast mode\n[  +0.000033] veth0ef6e1f: entered promiscuous mode\n[  +0.103033] eth0: renamed from veth4d63741\n[  +0.000641] docker0: port 1(veth0ef6e1f) entered blocking state\n[  +0.000003] docker0: port 1(veth0ef6e1f) entered forwarding state\n[  +0.088267] docker0: port 1(veth0ef6e1f) entered disabled state\n[  +0.000039] veth4d63741: renamed from eth0\n[  +0.010448] docker0: port 1(veth0ef6e1f) entered disabled state\n[  +0.000722] veth0ef6e1f (unregistering): left allmulticast mode\n[  +0.000002] veth0ef6e1f (unregistering): left promiscuous mode\n[  +0.000002] docker0: port 1(veth0ef6e1f) entered disabled state\n[Sep23 08:55] docker0: port 1(veth37722d0) entered blocking state\n[  +0.000363] docker0: port 1(veth37722d0) entered disabled state\n[  +0.000318] veth37722\n..."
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
# 1. Open the SSE stream (in the background) and capture the one-time POST endpoint
curl -N -s --cacert mcpd.crt -H "Authorization: Bearer $MCP_TOKEN" https://localhost:9091/sse &
# server sends: event: endpoint / data: /message?session_id=...

# 2. POST the tools/call request to that endpoint
curl -s --cacert mcpd.crt -X POST "https://localhost:9091/message?session_id=<from step 1>" \
  -H "Authorization: Bearer $MCP_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "id": "22", "method": "tools/call", "params": {"name": "logs/dmesg", "arguments": {"privileged": true}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
[WARNING: Output truncated to last 30KB]
...
ort 1(veth0ef6e1f) entered disabled state
[  +0.000004] veth0ef6e1f: entered allmulticast mode
[  +0.000033] veth0ef6e1f: entered promiscuous mode
[  +0.103033] eth0: renamed from veth4d63741
[  +0.000641] docker0: port 1(veth0ef6e1f) entered blocking state
[  +0.000003] docker0: port 1(veth0ef6e1f) entered forwarding state
[  +0.088267] docker0: port 1(veth0ef6e1f) entered disabled state
[  +0.000039] veth4d63741: renamed from eth0
[  +0.010448] docker0: port 1(veth0ef6e1f) entered disabled state
[  +0.000722] veth0ef6e1f (unregistering): left allmulticast mode
[  +0.000002] veth0ef6e1f (unregistering): left promiscuous mode
[  +0.000002] docker0: port 1(veth0ef6e1f) entered disabled state
[Sep23 08:55] docker0: port 1(veth37722d0) entered blocking state
[  +0.000363] docker0: port 1(veth37722d0) entered disabled state
[  +0.000318] veth37722
...
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "jsonrpc": "2.0",
  "id": "22",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "[WARNING: Output truncated to last 30KB]\n...\nort 1(veth0ef6e1f) entered disabled state\n[  +0.000004] veth0ef6e1f: entered allmulticast mode\n[  +0.000033] veth0ef6e1f: entered promiscuous mode\n[  +0.103033] eth0: renamed from veth4d63741\n[  +0.000641] docker0: port 1(veth0ef6e1f) entered blocking state\n[  +0.000003] docker0: port 1(veth0ef6e1f) entered forwarding state\n[  +0.088267] docker0: port 1(veth0ef6e1f) entered disabled state\n[  +0.000039] veth4d63741: renamed from eth0\n[  +0.010448] docker0: port 1(veth0ef6e1f) entered disabled state\n[  +0.000722] veth0ef6e1f (unregistering): left allmulticast mode\n[  +0.000002] veth0ef6e1f (unregistering): left promiscuous mode\n[  +0.000002] docker0: port 1(veth0ef6e1f) entered disabled state\n[Sep23 08:55] docker0: port 1(veth37722d0) entered blocking state\n[  +0.000363] docker0: port 1(veth37722d0) entered disabled state\n[  +0.000318] veth37722\n..."
      }
    ]
  }
}
```

</TabItem>
</Tabs>
