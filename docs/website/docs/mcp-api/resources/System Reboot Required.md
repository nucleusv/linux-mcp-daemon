import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# System Reboot Required

**URI**: `system://reboot-required`

The resource checks the worker's filesystem for `/run/reboot-required`. When the marker exists, it returns `required` and any packages listed in `/run/reboot-required.pkgs`. When the marker is absent and the `update-notifier` marker script is present, it returns `clear`. Without evidence from either source, it returns `unknown`.

Read `scope` before you use the result to plan a host reboot. In a container, the worker checks the container's filesystem. `clear` means that the supported marker is absent. A system can need a reboot for reasons the marker does not track.

To read the same information over MCP, call `resources/read` with `{"uri":"system://reboot-required"}`.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `uri` | string | yes | Exact URI `system://reboot-required` for `resources/read`. |

## Usage

```bash
linuxctl get system reboot-required
```

Output from a temporary MCPd instance on an Ubuntu VPS.

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
state: clear
scope: worker filesystem
source: /usr/share/update-notifier/notify-reboot-required
packages: []
note: The reboot marker is absent.
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "state": "clear",
  "scope": "worker filesystem",
  "source": "/usr/share/update-notifier/notify-reboot-required",
  "packages": [],
  "note": "The reboot marker is absent."
}
```

</TabItem>
</Tabs>
