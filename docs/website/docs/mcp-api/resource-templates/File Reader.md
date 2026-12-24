import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# File Reader

**URI Template**: `file:///{path}`

Read a file the caller can access. Add `/stat` for metadata, `/content` for the contents, or `/type` for the file type.

## Arguments

Substitute the values below and pass the completed URI as the string argument `uri` to `resources/read`.

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `path` | string | yes | Absolute path to the file. Append `/content`, `/stat`, or `/type` after the path to select a view. The default is contents. |

<span id="example" />

## Usage

```bash
linuxctl resource file:///etc/hosts/stat
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
Error: Permission denied. Hint: You are not authorized to use 'privileged: true' for this tool in mcp-sudo.yaml (Code: -32603)
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"Error: Permission denied. Hint: You are not authorized to use 'privileged: true' for this tool in mcp-sudo.yaml (Code: -32603)\n"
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
  -d '{"jsonrpc": "2.0", "id": "41", "method": "resources/read", "params": {"uri": "file:///etc/hosts/stat"}}'
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
jsonrpc: '2.0'
id: '41'
error:
  code: -32603
  message: 'Permission denied. Hint: You are not authorized to use ''privileged: true'' for this tool
    in mcp-sudo.yaml'
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "jsonrpc": "2.0",
  "id": "41",
  "error": {
    "code": -32603,
    "message": "Permission denied. Hint: You are not authorized to use 'privileged: true' for this tool in mcp-sudo.yaml"
  }
}
```

</TabItem>
</Tabs>
