import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Curl

**Tool Name**: `network/curl`

Send one HTTP or HTTPS request from the worker. It returns the response status, headers, and body.

The tool sends the requested `method` and defaults to GET. Methods such as POST, PUT, and DELETE may change the remote system. Follows redirects (up to 10); a non-2xx status is not an error, check `status_code`.

The default timeout is 10 s (`timeout`, whole seconds) and the 30 s worker limit caps anything larger. The body is cut at `max_body` (default 1 MiB, max 10 MiB) and `truncated` is then true.

`insecure` skips TLS verification. The daemon's proxy environment is honored unless the user has a `network:` policy in mcp-sudo.yaml; such a policy applies to every call and redirect hop, and a blocked destination fails to connect.

Header and body values are redacted in the audit log. Returns JSON with `status_code`, `status`, `headers` (values comma-joined), `body`, `truncated`; `output_format` is ignored.

For DNS use `network/nslookup`, for TCP reachability `network/ping`, for local files `files/read`.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `url` | string | yes | Full URL including scheme, e.g. https://example.com/api |
| `body` | string | no | Request body |
| `headers` | object | no | Request headers, e.g. \{"Content-Type": "application/json"\} |
| `insecure` | boolean | no | Skip TLS certificate verification |
| `max_body` | integer | no | Return at most this many bytes of the response body (default 1048576 = 1 MiB, max 10 MiB); a cut body has truncated: true |
| `method` | string | no | HTTP method, default GET; any method is sent as given |
| `timeout` | number | no | Whole seconds (default 10; the 30 s worker limit caps it) |
| `timings` | boolean | no | Return a timing row for each HTTP response, including redirects. Defaults to false. |

## Usage

### Measure HTTP response times

Pass `--timings true` to see where the request spends time. Replace the example URL with the service you want to check.

```bash
linuxctl get network curl http://127.0.0.1:8080/health --timings true -o json
```

This `timings` array came from a Linux test server that waited 60 ms before responding. Connecting took about 1 ms. The first response byte arrived after about 63 ms.

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
- status_code: 200
  dns_ms: null
  connect_ms: 0.959638
  tls_ms: null
  first_byte_ms: 62.934612
  total_ms: 63.439194
```

</TabItem>
<TabItem value="json" label="JSON">

```text
[
  {
    "status_code": 200,
    "dns_ms": null,
    "connect_ms": 0.959638,
    "tls_ms": null,
    "first_byte_ms": 62.934612,
    "total_ms": 63.439194
  }
]
```

</TabItem>
</Tabs>

The DNS, TCP and TLS fields are durations for those phases. A skipped phase is `null`. For example, an IP address needs no DNS lookup, plain HTTP needs no TLS, and a reused connection needs none of the three.

`first_byte_ms` starts at the beginning of that request. For a redirect, `total_ms` ends when the client receives the redirect response headers. For the final response, it includes reading the body up to the tool's size limit.

#### Compare a redirect and its destination

Use the same flag on a URL that redirects. In this example, the HTTP server on the worker redirects `/old-health` to `/health`.

```bash
linuxctl get network curl http://127.0.0.1:8080/old-health --timings true -o json
```

The rows in `timings` follow the request order. This example shows a quick redirect (`302`), followed by a slower `200` on the same connection.

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
- status_code: 302
  dns_ms: null
  connect_ms: 0.9
  tls_ms: null
  first_byte_ms: 1.2
  total_ms: 1.3
- status_code: 200
  dns_ms: null
  connect_ms: null
  tls_ms: null
  first_byte_ms: 62.4
  total_ms: 62.8
```

</TabItem>
<TabItem value="json" label="JSON">

```text
[
  {
    "status_code": 302,
    "dns_ms": null,
    "connect_ms": 0.9,
    "tls_ms": null,
    "first_byte_ms": 1.2,
    "total_ms": 1.3
  },
  {
    "status_code": 200,
    "dns_ms": null,
    "connect_ms": null,
    "tls_ms": null,
    "first_byte_ms": 62.4,
    "total_ms": 62.8
  }
]
```

</TabItem>
</Tabs>

### Check Elasticsearch cluster health

Run the request from the MCPd worker. Use an Elasticsearch API key with the cluster `monitor` privilege. In production use the cluster's trusted HTTPS URL. [Elasticsearch cluster health API](https://www.elastic.co/docs/api/elasticsearch/operation/operation-cluster-health)

#### Allow the destination in MCPd

The example uses a loopback HTTP fixture on a VPS. With `deny_private: true`, the initial request is refused before it reaches the HTTP server.

```bash
linuxctl get network curl http://127.0.0.1:19200/_cluster/health -o json
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
http request failed: Get "http://127.0.0.1:19200/_cluster/health": destination 127.0.0.1 (127.0.0.1) is a private/internal address, blocked by this user's network policy (deny_private)
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"http request failed: Get \"http://127.0.0.1:19200/_cluster/health\": destination 127.0.0.1 (127.0.0.1) is a private/internal address, blocked by this user's network policy (deny_private)\n"
```

</TabItem>
</Tabs>

Edit `mcp-sudo.yaml` on the MCPd host with [the configuration editor](../../../linuxctl/mcpd-admin#editing-a-config-file-by-hand-linuxctl-edit-mcpd-config). Merge the destination into the caller's existing rule and apply the change with `linuxctl reload daemon` using a token with the reload grant.

```yaml
users:
  nobody:
    privileged:
      tools:
        network/curl:
          network:
            deny_private: true
            allow: ["127.0.0.1"]
```

The loopback exception allows connections to that address. The policy matches destinations at the address or hostname level. Elasticsearch checks authentication and privileges for its API endpoints.

#### Read the HTTP status and response body

From the caller's session, run the request without an API key to check whether the service can be reached. The examples use `jq` to decode `body`, which `network/curl` returns as a string.

```bash
es_url=http://127.0.0.1:19200
linuxctl get network curl "$es_url/_cluster/health" -o json |
  jq '{status_code, body: (.body | fromjson)}'
```

The fixture returned this authentication response. HTTP 401 means the worker reached the server.

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
status_code: 401
body:
  error:
    type: security_exception
    reason: missing authentication credentials for REST request [/_cluster/health]
  status: 401
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "status_code": 401,
  "body": {
    "error": {
      "type": "security_exception",
      "reason": "missing authentication credentials for REST request [/_cluster/health]"
    },
    "status": 401
  }
}
```

</TabItem>
</Tabs>

In Bash, read the API key into the shell and send it in the Authorization header.

```bash
read -rsp 'Elasticsearch API key: ' es_key
printf '\n'
es_headers=$(printf 'ApiKey %s' "$es_key" | jq -Rs '{Authorization: .}')
linuxctl get network curl "$es_url/_cluster/health" --headers "$es_headers" -o json |
  jq '{status_code, body: (.body | fromjson)}'
unset es_key es_headers
```

The authenticated request returned HTTP 200. The fixture represents a healthy one-node cluster.

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
status_code: 200
body:
  cluster_name: docs-fixture
  status: green
  number_of_nodes: 1
  active_primary_shards: 1
  unassigned_shards: 0
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "status_code": 200,
  "body": {
    "cluster_name": "docs-fixture",
    "status": "green",
    "number_of_nodes": 1,
    "active_primary_shards": 1,
    "unassigned_shards": 0
  }
}
```

</TabItem>
</Tabs>

```bash
linuxctl get network curl http://127.0.0.1:9091/ping
```

Output (Ubuntu 24.04 VPS):

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
status_code: 400
status: 400 Bad Request
headers: {}
body: 'Client sent an HTTP request to an HTTPS server.

  '
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "status_code": 400,
  "status": "400 Bad Request",
  "headers": {},
  "body": "Client sent an HTTP request to an HTTPS server.\n"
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
  -d '{"jsonrpc": "2.0", "id": "1", "method": "tools/call", "params": {"name": "network/curl", "arguments": {"url": "http://127.0.0.1:9091/ping"}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
status_code: 400
status: 400 Bad Request
headers: {}
body: 'Client sent an HTTP request to an HTTPS server.

  '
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
        "text": "{\n  \"status_code\": 400,\n  \"status\": \"400 Bad Request\",\n  \"headers\": {},\n  \"body\": \"Client sent an HTTP request to an HTTPS server.\\n\"\n}"
      }
    ]
  }
}
```

</TabItem>
</Tabs>
