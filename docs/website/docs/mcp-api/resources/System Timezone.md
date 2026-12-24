import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# System Timezone

**URI**: `system://timezone`

Read the configured time zone name, such as `America/New_York`. The response also shows the current local time and its UTC offset.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `uri` | string | yes | Exact URI `system://timezone` for `resources/read`. |

<span id="example" />

## Usage

```bash
linuxctl resource system://timezone
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
Time zone: UTC
Abbreviation: UTC
UTC offset: +0.0
Current local time: Wed, 23 Sep 2026 11:43:50 UTC
```

</TabItem>
<TabItem value="json" label="JSON">

MCP response for the same request.

```text
{
  "jsonrpc": "2.0",
  "id": "34",
  "result": {
    "contents": [
      {
        "mimeType": "text/plain",
        "text": "Time zone: UTC\nAbbreviation: UTC\nUTC offset: +0.0\nCurrent local time: Wed, 23 Sep 2026 11:43:50 UTC",
        "uri": "system://timezone"
      }
    ]
  }
}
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
  -d '{"jsonrpc": "2.0", "id": "34", "method": "resources/read", "params": {"uri": "system://timezone"}}'
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
Time zone: UTC
Abbreviation: UTC
UTC offset: +0.0
Current local time: Wed, 23 Sep 2026 11:43:50 UTC
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "jsonrpc": "2.0",
  "id": "34",
  "result": {
    "contents": [
      {
        "mimeType": "text/plain",
        "text": "Time zone: UTC\nAbbreviation: UTC\nUTC offset: +0.0\nCurrent local time: Wed, 23 Sep 2026 11:43:50 UTC",
        "uri": "system://timezone"
      }
    ]
  }
}
```

</TabItem>
</Tabs>
