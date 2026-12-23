import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Kernel Modules

**URI**: `kernel://modules`

See which kernel modules are loaded, as you would with `lsmod`. To read or change a kernel parameter, use [kernel/system-control](../tools/kernel/system-control.md).

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `uri` | string | yes | Exact URI `kernel://modules` for `resources/read`. Requires an explicit resource grant in `mcp-sudo.yaml`. |

<span id="example" />

## Usage

Use the `linuxctl` command or send the JSON-RPC example through a legacy SSE session. To open the session and find its POST URL, see [MCP API Overview](../overview#legacy-sse).

<details>
<summary><b>linuxctl</b></summary>

```bash
linuxctl resource kernel://modules
```

Output:
<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
- name: selfowner
  size: '32768'
  used_by_count: '-'
  used_by: null
  state: Live
  address: '0xffff80007a63c000'
- name: shiftfs
  size: '32768'
  used_by_count: '-'
  used_by: null
  state: Live
  address: '0xffff80007a631000'
- name: rosetta
  size: '12288'
  used_by_count: '-'
  used_by: null
  state: Live
  address: '0xffff80007a62b000'
- name: grpcfuse
  size: '12288'
  used_by_count: '-'
  used_by: null
  state: Live
  address: '0xffff80007a625000'
- name: fakeowner
  size: '135168'
  used_by_count: '-'
  used_by: null
  state: Live
  address: '0xffff80007a600000'
```

</TabItem>
<TabItem value="json" label="JSON">

```json
[
  {
    "name": "selfowner",
    "size": "32768",
    "used_by_count": "-",
    "used_by": null,
    "state": "Live",
    "address": "0xffff80007a63c000"
  },
  {
    "name": "shiftfs",
    "size": "32768",
    "used_by_count": "-",
    "used_by": null,
    "state": "Live",
    "address": "0xffff80007a631000"
  },
  {
    "name": "rosetta",
    "size": "12288",
    "used_by_count": "-",
    "used_by": null,
    "state": "Live",
    "address": "0xffff80007a62b000"
  },
  {
    "name": "grpcfuse",
    "size": "12288",
    "used_by_count": "-",
    "used_by": null,
    "state": "Live",
    "address": "0xffff80007a625000"
  },
  {
    "name": "fakeowner",
    "size": "135168",
    "used_by_count": "-",
    "used_by": null,
    "state": "Live",
    "address": "0xffff80007a600000"
  }
]
```

</TabItem>
</Tabs>

</details>

<details>
<summary><b>curl (raw MCP JSON-RPC)</b></summary>

```bash
curl -N -s --cacert mcpd.crt -H "Authorization: Bearer $MCP_TOKEN" https://localhost:9091/sse &
# server sends: event: endpoint / data: /message?session_id=...

curl -s --cacert mcpd.crt -X POST "https://localhost:9091/message?session_id=<from step 1>" \
  -H "Authorization: Bearer $MCP_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "id": "1", "method": "resources/read", "params": {"uri": "kernel://modules"}}'
```

Response:
<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
- name: selfowner
  size: '32768'
  used_by_count: '-'
  used_by: null
  state: Live
  address: '0xffff80007a63c000'
- name: shiftfs
  size: '32768'
  used_by_count: '-'
  used_by: null
  state: Live
  address: '0xffff80007a631000'
- name: rosetta
  size: '12288'
  used_by_count: '-'
  used_by: null
  state: Live
  address: '0xffff80007a62b000'
- name: grpcfuse
  size: '12288'
  used_by_count: '-'
  used_by: null
  state: Live
  address: '0xffff80007a625000'
- name: fakeowner
  size: '135168'
  used_by_count: '-'
  used_by: null
  state: Live
  address: '0xffff80007a600000'
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "jsonrpc": "2.0",
  "id": "40",
  "result": {
    "contents": [
      {
        "mimeType": "application/json",
        "text": "[\n  {\n    \"name\": \"selfowner\",\n    \"size\": \"32768\",\n    \"used_by_count\": \"-\",\n    \"used_by\": null,\n    \"state\": \"Live\",\n    \"address\": \"0xffff80007a63c000\"\n  },\n  {\n    \"name\": \"shiftfs\",\n    \"size\": \"32768\",\n    \"used_by_count\": \"-\",\n    \"used_by\": null,\n    \"state\": \"Live\",\n    \"address\": \"0xffff80007a631000\"\n  },\n  {\n    \"name\": \"rosetta\",\n    \"size\": \"12288\",\n    \"used_by_count\": \"-\",\n    \"used_by\": null,\n    \"state\": \"Live\",\n    \"address\": \"0xffff80007a62b000\"\n  },\n  {\n    \"name\": \"grpcfuse\",\n    \"size\": \"12288\",\n    \"used_by_count\": \"-\",\n    \"used_by\": null,\n    \"state\": \"Live\",\n    \"address\": \"0xffff80007a625000\"\n  },\n  {\n    \"name\": \"fakeowner\",\n    \"size\": \"135168\",\n    \"used_by_count\": \"-\",\n    \"used_by\": null,\n    \"state\": \"Live\",\n    \"address\": \"0xffff80007a600000\"\n  }\n]",
        "uri": "kernel://modules"
      }
    ]
  }
}
```

</TabItem>
</Tabs>

</details>

