import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Physical volumes

**Tool Name**: `lvm/pvs`

Use `lvm/pvs` to list the devices that LVM uses as physical volumes. The report includes each device path, UUID, volume group and size in bytes.

The command needs an `lvm/pvs` grant in [`mcp-sudo.yaml`](../../../configuration/mcp-sudo.md) when it runs with `--privileged true`. You can omit the flag when the worker account can read LVM metadata.

## Install LVM2

On Debian or Ubuntu, install the reporting commands with `sudo apt install lvm2`. Install the package where the worker runs. For a systemd service or a worker configured to use the host filesystem, install it on the host. For a worker that uses the container filesystem, include it in the image.

Run `sudo pvs` on the same host to check which physical volumes LVM detects.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `privileged` | boolean | no | Inspect host devices with the matching grant. Defaults to `false`. |

## Usage

On a host with no visible physical volumes, the command returns an empty `pvs` array.

```sh
linuxctl get lvm pvs --privileged true
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
pvs: []
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{"pvs":[]}
```

</TabItem>
</Tabs>

On a test host with a temporary loop device, the report included this physical volume.

| Device | Volume group | Size (bytes) |
| --- | --- | ---: |
| `/dev/loop0` | `mcpd_test_14c89068` | 62914560 |
