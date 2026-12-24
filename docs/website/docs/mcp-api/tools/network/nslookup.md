import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Nslookup

**Tool Name**: `network/nslookup`

Look up DNS records through the host resolver. It uses `/etc/resolv.conf`, and the resolver may return a cached answer.

Read-only, but it sends queries off-host. `record_type` (case-insensitive) is A, AAAA, CNAME, TXT, MX, NS or ANY; the default ANY is not a DNS ANY query but runs the CNAME, A/AAAA, TXT, MX and NS lookups in turn.

Other types (SOA, PTR, SRV) are rejected, and `host` must be a name: an IP address is not reverse-resolved. Always returns JSON: an object with `host` and `records` (array of objects with `type` and `value`; an MX value looks like `10 mail.example.com.`).

If the hostname resolves to an address and has no records of the requested type, `records` is empty. A missing hostname returns `HOST: no such host`. The deadline applies to all lookups and to the address check used to distinguish an empty answer from a missing hostname. If the deadline expires, the tool returns a timeout error.

Use `network/ping` to test reachability and `network/curl` to fetch a URL.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `timeout` | integer | no | Whole-query deadline in seconds, from 1 to 20. Defaults to 5 seconds. |
| `host` | string | yes | Hostname to resolve, e.g. example.com (an IP address is not reverse-resolved) |
| `record_type` | string | no | A, AAAA, CNAME, TXT, MX, NS or ANY (default ANY: all of these are looked up in turn) |

## Usage

### Set a deadline for a DNS lookup

Use a short deadline when checking whether the configured resolver answers promptly. This example requests only IPv4 addresses.

```bash
linuxctl get network nslookup example.org --record_type A --timeout 1
```

If the resolver has not finished after one second, `linuxctl` prints this error to standard error and exits with status 1.

<Tabs>
<TabItem value="text" label="Text" default>

```text
DNS query timed out after 1s
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"DNS query timed out after 1s\n"
```

</TabItem>
</Tabs>

A timeout means the lookup did not finish in time. A `no such host` error means the resolver returned a negative answer.

```bash
linuxctl get network nslookup google.com --timeout 3
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
{
  "host": "google.com",
  "records": [
    {
      "type": "CNAME",
      "value": "google.com."
    },
    {
      "type": "A",
      "value": "142.250.65.238"
    },
    {
      "type": "AAAA",
      "value": "2607:f8b0:4006:813::200e"
    },
    {
      "type": "TXT",
      "value": "v=spf1 include:_spf.google.com ~all"
    },
    {
      "type": "TXT",
      "value": "onetrust-domain-verification=0d477fe608074e6f9c12bca7826035cc"
    },
    {
      "type": "TXT",
      "value": "MS=E4A68B9AB2BB9670BCE15412F62916164C0B20BB"
    },
    {
      "type": "TXT",
      "value": "globalsign-smime-dv=CDYX+XFHUw2wml6/Gb8+59BsH31KzUr6c1l2BPvqKX8="
    },
    {
      "type": "TXT",
      "value": "Z29vZ2xl"
    },
    {
      "type": "TXT",
      "value": "apple-domain-verification=30afIBcvSuDV2PLX"
    },
    {
      "type": "TXT",
      "value": "facebook-domain-verification=22rm551cu4k0ab0b
...
```

</TabItem>
<TabItem value="json" label="JSON">

MCP response for the same request.

```text
{
  "jsonrpc": "2.0",
  "id": "13",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "{\n  \"host\": \"google.com\",\n  \"records\": [\n    {\n      \"type\": \"CNAME\",\n      \"value\": \"google.com.\"\n    },\n    {\n      \"type\": \"A\",\n      \"value\": \"142.250.65.238\"\n    },\n    {\n      \"type\": \"AAAA\",\n      \"value\": \"2607:f8b0:4006:813::200e\"\n    },\n    {\n      \"type\": \"TXT\",\n      \"value\": \"v=spf1 include:_spf.google.com ~all\"\n    },\n    {\n      \"type\": \"TXT\",\n      \"value\": \"onetrust-domain-verification=0d477fe608074e6f9c12bca7826035cc\"\n    },\n    {\n      \"type\": \"TXT\",\n      \"value\": \"MS=E4A68B9AB2BB9670BCE15412F62916164C0B20BB\"\n    },\n    {\n      \"type\": \"TXT\",\n      \"value\": \"globalsign-smime-dv=CDYX+XFHUw2wml6/Gb8+59BsH31KzUr6c1l2BPvqKX8=\"\n    },\n    {\n      \"type\": \"TXT\",\n      \"value\": \"Z29vZ2xl\"\n    },\n    {\n      \"type\": \"TXT\",\n      \"value\": \"apple-domain-verification=30afIBcvSuDV2PLX\"\n    },\n    {\n      \"type\": \"TXT\",\n      \"value\": \"facebook-domain-verification=22rm551cu4k0ab0b\n..."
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
  -d '{"jsonrpc": "2.0", "id": "13", "method": "tools/call", "params": {"name": "network/nslookup", "arguments": {"host": "google.com"}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
{
  "host": "google.com",
  "records": [
    {
      "type": "CNAME",
      "value": "google.com."
    },
    {
      "type": "A",
      "value": "142.250.65.238"
    },
    {
      "type": "AAAA",
      "value": "2607:f8b0:4006:813::200e"
    },
    {
      "type": "TXT",
      "value": "v=spf1 include:_spf.google.com ~all"
    },
    {
      "type": "TXT",
      "value": "onetrust-domain-verification=0d477fe608074e6f9c12bca7826035cc"
    },
    {
      "type": "TXT",
      "value": "MS=E4A68B9AB2BB9670BCE15412F62916164C0B20BB"
    },
    {
      "type": "TXT",
      "value": "globalsign-smime-dv=CDYX+XFHUw2wml6/Gb8+59BsH31KzUr6c1l2BPvqKX8="
    },
    {
      "type": "TXT",
      "value": "Z29vZ2xl"
    },
    {
      "type": "TXT",
      "value": "apple-domain-verification=30afIBcvSuDV2PLX"
    },
    {
      "type": "TXT",
      "value": "facebook-domain-verification=22rm551cu4k0ab0b
...
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "jsonrpc": "2.0",
  "id": "13",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "{\n  \"host\": \"google.com\",\n  \"records\": [\n    {\n      \"type\": \"CNAME\",\n      \"value\": \"google.com.\"\n    },\n    {\n      \"type\": \"A\",\n      \"value\": \"142.250.65.238\"\n    },\n    {\n      \"type\": \"AAAA\",\n      \"value\": \"2607:f8b0:4006:813::200e\"\n    },\n    {\n      \"type\": \"TXT\",\n      \"value\": \"v=spf1 include:_spf.google.com ~all\"\n    },\n    {\n      \"type\": \"TXT\",\n      \"value\": \"onetrust-domain-verification=0d477fe608074e6f9c12bca7826035cc\"\n    },\n    {\n      \"type\": \"TXT\",\n      \"value\": \"MS=E4A68B9AB2BB9670BCE15412F62916164C0B20BB\"\n    },\n    {\n      \"type\": \"TXT\",\n      \"value\": \"globalsign-smime-dv=CDYX+XFHUw2wml6/Gb8+59BsH31KzUr6c1l2BPvqKX8=\"\n    },\n    {\n      \"type\": \"TXT\",\n      \"value\": \"Z29vZ2xl\"\n    },\n    {\n      \"type\": \"TXT\",\n      \"value\": \"apple-domain-verification=30afIBcvSuDV2PLX\"\n    },\n    {\n      \"type\": \"TXT\",\n      \"value\": \"facebook-domain-verification=22rm551cu4k0ab0b\n..."
      }
    ]
  }
}
```

</TabItem>
</Tabs>
