import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Logical volumes

**Tool Name**: `lvm/lvs`

Use `lvm/lvs` to list logical volumes and see which devices back each one. The report includes the volume name, UUID, volume group, size in bytes, LVM attributes and device mapping.

The command needs an `lvm/lvs` grant when it runs with `--privileged true`. For setup instructions, see [Install LVM2](./pvs.md#install-lvm2).

If the worker can read LVM metadata and finds no logical volumes, the command returns an empty list.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `privileged` | boolean | no | Inspect host devices with the matching grant. Defaults to `false`. |

## Usage

### Trace a logical volume to its backing device

```sh
linuxctl get lvm lvs --privileged true -o yaml
```

The Text tab shows `-o yaml`. Use `-o json` for the JSON tab. Both outputs were recorded with linuxctl 0.7.0 on a VPS using two temporary loop devices.

<Tabs>
<TabItem value="text" label="Text" default>

```text
lvs:
    - attributes: -wi-a-----
      devices: /dev/loop1(96)
      name: backups
      size_bytes: 100663296
      uuid: xxdxRY-xmfP-Y6vg-8UqI-sJ6E-XiSA-it308y
      vg_name: mcpd_lab_a7241368
    - attributes: -wi-a-----
      devices: /dev/loop1(0)
      name: data
      size_bytes: 268435456
      uuid: euqdjM-G1HV-9rfm-lIS0-iAXM-06Hc-Wv8f5y
      vg_name: mcpd_lab_a7241368
    - attributes: -wi-a-----
      devices: /dev/loop1(64)
      name: logs
      size_bytes: 134217728
      uuid: oMARRZ-jNtZ-ff1R-zdBp-g3If-GF3Q-f0ZXuq
      vg_name: mcpd_lab_a7241368
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "lvs": [
    {
      "attributes": "-wi-a-----",
      "devices": "/dev/loop1(96)",
      "name": "backups",
      "size_bytes": 100663296,
      "uuid": "xxdxRY-xmfP-Y6vg-8UqI-sJ6E-XiSA-it308y",
      "vg_name": "mcpd_lab_a7241368"
    },
    {
      "attributes": "-wi-a-----",
      "devices": "/dev/loop1(0)",
      "name": "data",
      "size_bytes": 268435456,
      "uuid": "euqdjM-G1HV-9rfm-lIS0-iAXM-06Hc-Wv8f5y",
      "vg_name": "mcpd_lab_a7241368"
    },
    {
      "attributes": "-wi-a-----",
      "devices": "/dev/loop1(64)",
      "name": "logs",
      "size_bytes": 134217728,
      "uuid": "oMARRZ-jNtZ-ff1R-zdBp-g3If-GF3Q-f0ZXuq",
      "vg_name": "mcpd_lab_a7241368"
    }
  ]
}
```

</TabItem>
</Tabs>

The three volumes use 480 MiB in total. `data` uses 256 MiB, `logs` uses 128 MiB and `backups` uses 96 MiB. All three start on `/dev/loop1`. The number in parentheses is the starting physical extent. Check [Physical volumes](./pvs.md) for the other device and [Volume groups](./vgs.md) for the remaining capacity.
