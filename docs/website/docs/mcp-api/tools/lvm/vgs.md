import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Volume groups

**Tool Name**: `lvm/vgs`

Use `lvm/vgs` to list LVM volume groups and check how much space each group has available for logical volumes. The report gives the name, UUID, capacity and free space in bytes.

The command needs an `lvm/vgs` grant when it runs with `--privileged true`. For setup instructions, see [Install LVM2](./pvs.md#install-lvm2).

If the worker can read LVM metadata and finds no groups, the command returns an empty list.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `privileged` | boolean | no | Inspect host devices with the matching grant. Defaults to `false`. |

## Usage

### Check whether a new volume will fit

```sh
linuxctl get lvm vgs --privileged true -o yaml
```

The Text tab shows `-o yaml`. Use `-o json` for the JSON tab. Both outputs were recorded with linuxctl 0.7.0 on a VPS using two temporary loop devices.

<Tabs>
<TabItem value="text" label="Text" default>

```text
vgs:
    - free_bytes: 562036736
      name: mcpd_lab_a7241368
      size_bytes: 1065353216
      uuid: TP2ca0-c7HV-2Qcr-z4db-U4f3-lpic-hiRROx
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "vgs": [
    {
      "free_bytes": 562036736,
      "name": "mcpd_lab_a7241368",
      "size_bytes": 1065353216,
      "uuid": "TP2ca0-c7HV-2Qcr-z4db-U4f3-lpic-hiRROx"
    }
  ]
}
```

</TabItem>
</Tabs>

The group has 1,016 MiB of usable capacity and 536 MiB free. A 512 MiB linear volume would fit and leave 24 MiB free. Compare the [physical volumes](./pvs.md) that supply this space with the [logical volumes](./lvs.md) that use it.
