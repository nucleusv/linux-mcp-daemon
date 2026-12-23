import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Process Environment Names

**URI Template**: `process://{pid}/env-names`

Use this view to check which variables the process received at startup. It returns a sorted JSON array of names. The response omits their values.

Linux exposes the initial environment in `/proc/PID/environ`. The process can change its environment after startup. The same access rules apply as for [Process Introspection](./Process%20Introspection.md). If the process exits or the read is denied, the request returns an error.

To use this view over MCP, call `resources/read` with `{"uri":"process://789106/env-names"}`.

## Arguments

Substitute the values below and pass the completed URI as the string argument `uri` to `resources/read`.

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `pid` | integer | yes | Positive PID of the process to inspect. |

## Usage

```bash
linuxctl get processes env-names 789106
```

Output for a test process started with three environment variables on an Ubuntu VPS. Substitute the PID of your process.

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
- DEMO_LABEL
- LANG
- TZ
```

</TabItem>
<TabItem value="json" label="JSON">

```json
[
  "DEMO_LABEL",
  "LANG",
  "TZ"
]
```

</TabItem>
</Tabs>
