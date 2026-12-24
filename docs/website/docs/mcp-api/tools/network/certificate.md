import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# TLS Certificate

**Tool Name**: `network/certificate`

Check the certificate presented by a TLS endpoint from the machine running the worker. The tool opens a single connection through the daemon's [network policy](../../../configuration/mcp-sudo.md#restricting-network-destinations-networkcurl-networkping) and closes it without sending an application request.

## Arguments

| Argument | Type | Required | Description |
|---|---|---|---|
| `host` | string | yes | Hostname or bare IPv4 or IPv6 address |
| `port` | integer | no | TCP port from 1 to 65535. Default is 443. |
| `timeout` | integer | no | Time limit in seconds for DNS, TCP and TLS, from 1 to 20. Default is 5. |

The JSON result includes the leaf certificate's subject, issuer, subject alternative names (`sans`), and the UTC timestamps `not_before`, `not_after` and `checked_at`. The `validity` field is `valid`, `expired` or `not_yet_valid`.

The `verification` object reports whether TLS verified the certificate, whether the certificate matches the requested host, and whether the chain is valid under the worker's trust store. The chain check includes certificate dates and server usage. If TLS rejects an expired, mismatched or untrusted certificate, the tool still reports its diagnostic fields with `verified: false`. Network policy denials, timeouts and failures to obtain a certificate return a tool error.

## Usage

### Inspect Google's TLS certificate

```bash
linuxctl get network certificate www.google.com -o yaml
```

Use `-o json` for JSON output. Both outputs were recorded on an Ubuntu VPS on December 23, 2026.

<Tabs>
<TabItem value="text" label="Text" default>

```text
host: www.google.com
port: 443
subject: CN=www.google.com
issuer: CN=WR2,O=Google Trust Services,C=US
sans:
    dns:
        - www.google.com
not_before: "2026-11-30T08:37:04Z"
not_after: "2027-02-22T08:37:03Z"
checked_at: "2026-12-23T22:25:56.461618695Z"
validity: valid
verification:
    verified: true
    hostname_matches: true
    chain_valid: true
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "host": "www.google.com",
  "port": 443,
  "subject": "CN=www.google.com",
  "issuer": "CN=WR2,O=Google Trust Services,C=US",
  "sans": {
    "dns": [
      "www.google.com"
    ]
  },
  "not_before": "2026-11-30T08:37:04Z",
  "not_after": "2027-02-22T08:37:03Z",
  "checked_at": "2026-12-23T22:26:51.95245243Z",
  "validity": "valid",
  "verification": {
    "verified": true,
    "hostname_matches": true,
    "chain_valid": true
  }
}
```

</TabItem>
</Tabs>

The certificate matched `www.google.com` and the worker verified the chain. Certificate details can change when Google rotates the certificate.

### Call the tool through MCP

```json
{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"network/certificate","arguments":{"host":"www.google.com","port":443}}}
```

The MCP response wraps the certificate report in `content[0].text`.

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
host: www.google.com
port: 443
subject: CN=www.google.com
issuer: CN=WR2,O=Google Trust Services,C=US
sans:
  dns:
  - www.google.com
not_before: '2026-11-30T08:37:04Z'
not_after: '2027-02-22T08:37:03Z'
checked_at: '2026-12-23T22:26:52.334825878Z'
validity: valid
verification:
  verified: true
  hostname_matches: true
  chain_valid: true
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "{\"host\":\"www.google.com\",\"port\":443,\"subject\":\"CN=www.google.com\",\"issuer\":\"CN=WR2,O=Google Trust Services,C=US\",\"sans\":{\"dns\":[\"www.google.com\"]},\"not_before\":\"2026-11-30T08:37:04Z\",\"not_after\":\"2027-02-22T08:37:03Z\",\"checked_at\":\"2026-12-23T22:26:52.334825878Z\",\"validity\":\"valid\",\"verification\":{\"verified\":true,\"hostname_matches\":true,\"chain_valid\":true}}"
      }
    ]
  }
}
```

</TabItem>
</Tabs>
