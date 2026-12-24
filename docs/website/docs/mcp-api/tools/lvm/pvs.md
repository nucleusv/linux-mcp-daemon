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

### Identify the devices in a volume group

```sh
linuxctl get lvm pvs --privileged true -o yaml
```

The Text tab shows `-o yaml`. Use `-o json` for the JSON tab. Both outputs were recorded with linuxctl 0.7.0 on a VPS using two temporary loop devices.

<Tabs>
<TabItem value="text" label="Text" default>

```text
pvs:
    - device: /dev/loop0
      size_bytes: 532676608
      uuid: IqxJsj-Wd2S-s211-N5Zm-8yXe-M8uK-Uvi6qY
      vg_name: mcpd_lab_a7241368
    - device: /dev/loop1
      size_bytes: 532676608
      uuid: 453t7K-rpqU-72Vu-VrHv-Ggjl-9gxA-4MUddB
      vg_name: mcpd_lab_a7241368
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "pvs": [
    {
      "device": "/dev/loop0",
      "size_bytes": 532676608,
      "uuid": "IqxJsj-Wd2S-s211-N5Zm-8yXe-M8uK-Uvi6qY",
      "vg_name": "mcpd_lab_a7241368"
    },
    {
      "device": "/dev/loop1",
      "size_bytes": 532676608,
      "uuid": "453t7K-rpqU-72Vu-VrHv-Ggjl-9gxA-4MUddB",
      "vg_name": "mcpd_lab_a7241368"
    }
  ]
}
```

</TabItem>
</Tabs>

Each physical volume contributes 508 MiB to the group. Match `vg_name` to `name` in [Volume groups](./vgs.md) to check the combined capacity and free space.
