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

```bash
linuxctl resource kernel://modules
```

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

```text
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

### Read the resource through MCP

Use the POST URL from your [legacy SSE session](../overview#legacy-sse).

```bash
curl -N -s --cacert mcpd.crt -H "Authorization: Bearer $MCP_TOKEN" https://localhost:9091/sse &
# server sends: event: endpoint / data: /message?session_id=...

curl -s --cacert mcpd.crt -X POST "https://localhost:9091/message?session_id=<from step 1>" \
  -H "Authorization: Bearer $MCP_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "id": "40", "method": "resources/read", "params": {"uri": "kernel://modules"}}'
```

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

```text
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
