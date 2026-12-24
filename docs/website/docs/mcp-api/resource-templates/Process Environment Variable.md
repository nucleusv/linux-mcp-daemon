import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Process Environment Variable

**URI Template**: `process://{pid}/env/{name}`

Ask for one exact name. The response has `name` and `present`, and includes `value` when the variable exists. An empty variable returns `"present": true, "value": ""`. When constructing a URI yourself, percent-encode the name as a path segment. A variable value can contain sensitive information.

Linux exposes the initial environment in `/proc/PID/environ`. The process can change its environment after startup. The same access rules apply as for [Process Introspection](./Process%20Introspection.md). If the process exits or the read is denied, the request returns an error.

To use this view over MCP, call `resources/read` with `{"uri":"process://789106/env/TZ"}`.

Use [the full environment](./Process%20Introspection.md#read-all-names-and-values-in-one-request) to get all names and values in one request.

## Arguments

Substitute the values below and pass the completed URI as the string argument `uri` to `resources/read`.

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `pid` | integer | yes | Positive PID of the process to inspect. |
| `name` | string | yes | Exact variable name. Percent-encode the name as one URI path segment. |

## Usage

```bash
linuxctl get processes env 789106 TZ
```

Output for a test process started with `TZ=UTC` on an Ubuntu VPS. Substitute the PID of your process.

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
name: TZ
present: true
value: UTC
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "name": "TZ",
  "present": true,
  "value": "UTC"
}
```

</TabItem>
</Tabs>
