import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Sudo-Rules

**Tool Name**: `auth/sudo-rules`

See your root grants and their restrictions in `mcp-sudo.yaml`. The response includes any path, container, prune, network, or sysctl rules in those grants.

It does not list which tools you may call at all: unprivileged calls need no grant, except docker/* and daemon/reload-config, which always do. Read-only and answered by the daemon itself.

Call it before a `privileged: true` request or after a permission-denied error. Text is `Your authorized privileged tools:` followed by JSON; `output_format: json` returns only that JSON, whose keys are capitalised Go field names (Tools, Resources, Allowed, Paths, Containers, Prune, Network, Sysctl).

No grants gives `You have no privileged tools authorized in mcp-sudo.yaml.` (JSON: `{}`). After an operator edits grants, `daemon/reload-config` applies them.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `output_format` | string | no | Use json for structured output (yaml, table and wide return the same JSON); default is text |

## Usage

<span id="example" />

```bash
linuxctl get auth sudo-rules
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
Your authorized privileged tools:
{
  "Tools": {
    "auth/sudo-rules": {
      "Allowed": true,
      "Paths": null
    },
    "cpu/list": {
      "Allowed": true,
      "Paths": null
    },
    "cpu/load-average": {
      "Allowed": true,
      "Paths": null
    },
    "disks/free": {
      "Allowed": true,
      "Paths": null
    },
    "disks/health": {
      "Allowed": true,
      "Paths": null
    },
    "disks/list": {
      "Allowed": true,
      "Paths": null
    },
    "disks/mounts": {
      "Allowed": true,
      "Paths": null
    },
    "disks/partitions": {
      "Allowed": true,
      "Paths": null
    },
    "disks/performance": {
      "Allowed": true,
      "Paths": null
    },
    "disks/usage": {
      "Allowed": true,
      "Paths": null
    },
    "files/content": {
      "Allowed": true,
      "Paths": null
    },
    "files/create": {
      "Allowed": true,
...
```

</TabItem>
<TabItem value="json" label="JSON">

MCP response for the same request.

```text
{
  "jsonrpc": "2.0",
  "id": "30",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "Your authorized privileged tools:\n{\n  \"Tools\": {\n    \"auth/sudo-rules\": {\n      \"Allowed\": true,\n      \"Paths\": null\n    },\n    \"cpu/list\": {\n      \"Allowed\": true,\n      \"Paths\": null\n    },\n    \"cpu/load-average\": {\n      \"Allowed\": true,\n      \"Paths\": null\n    },\n    \"disks/free\": {\n      \"Allowed\": true,\n      \"Paths\": null\n    },\n    \"disks/health\": {\n      \"Allowed\": true,\n      \"Paths\": null\n    },\n    \"disks/list\": {\n      \"Allowed\": true,\n      \"Paths\": null\n    },\n    \"disks/mounts\": {\n      \"Allowed\": true,\n      \"Paths\": null\n    },\n    \"disks/partitions\": {\n      \"Allowed\": true,\n      \"Paths\": null\n    },\n    \"disks/performance\": {\n      \"Allowed\": true,\n      \"Paths\": null\n    },\n    \"disks/usage\": {\n      \"Allowed\": true,\n      \"Paths\": null\n    },\n    \"files/content\": {\n      \"Allowed\": true,\n      \"Paths\": null\n    },\n    \"files/create\": {\n      \"Allowed\": true,\n..."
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
  -d '{"jsonrpc": "2.0", "id": "30", "method": "tools/call", "params": {"name": "auth/sudo-rules", "arguments": {}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
Your authorized privileged tools:
{
  "Tools": {
    "auth/sudo-rules": {
      "Allowed": true,
      "Paths": null
    },
    "cpu/list": {
      "Allowed": true,
      "Paths": null
    },
    "cpu/load-average": {
      "Allowed": true,
      "Paths": null
    },
    "disks/free": {
      "Allowed": true,
      "Paths": null
    },
    "disks/health": {
      "Allowed": true,
      "Paths": null
    },
    "disks/list": {
      "Allowed": true,
      "Paths": null
    },
    "disks/mounts": {
      "Allowed": true,
      "Paths": null
    },
    "disks/partitions": {
      "Allowed": true,
      "Paths": null
    },
    "disks/performance": {
      "Allowed": true,
      "Paths": null
    },
    "disks/usage": {
      "Allowed": true,
      "Paths": null
    },
    "files/content": {
      "Allowed": true,
      "Paths": null
    },
    "files/create": {
      "Allowed": true,
...
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "jsonrpc": "2.0",
  "id": "30",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "Your authorized privileged tools:\n{\n  \"Tools\": {\n    \"auth/sudo-rules\": {\n      \"Allowed\": true,\n      \"Paths\": null\n    },\n    \"cpu/list\": {\n      \"Allowed\": true,\n      \"Paths\": null\n    },\n    \"cpu/load-average\": {\n      \"Allowed\": true,\n      \"Paths\": null\n    },\n    \"disks/free\": {\n      \"Allowed\": true,\n      \"Paths\": null\n    },\n    \"disks/health\": {\n      \"Allowed\": true,\n      \"Paths\": null\n    },\n    \"disks/list\": {\n      \"Allowed\": true,\n      \"Paths\": null\n    },\n    \"disks/mounts\": {\n      \"Allowed\": true,\n      \"Paths\": null\n    },\n    \"disks/partitions\": {\n      \"Allowed\": true,\n      \"Paths\": null\n    },\n    \"disks/performance\": {\n      \"Allowed\": true,\n      \"Paths\": null\n    },\n    \"disks/usage\": {\n      \"Allowed\": true,\n      \"Paths\": null\n    },\n    \"files/content\": {\n      \"Allowed\": true,\n      \"Paths\": null\n    },\n    \"files/create\": {\n      \"Allowed\": true,\n..."
      }
    ]
  }
}
```

</TabItem>
</Tabs>
