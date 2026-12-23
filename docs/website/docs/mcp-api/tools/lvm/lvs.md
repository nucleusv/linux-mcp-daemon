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

```sh
linuxctl get lvm lvs --privileged true
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
lvs: []
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{"lvs":[]}
```

</TabItem>
</Tabs>

The test logical volume appeared in the report with this device mapping.

| Logical volume | Volume group | Size (bytes) | Devices |
| --- | --- | ---: | --- |
| `example` | `mcpd_test_14c89068` | 8388608 | `/dev/loop0(0)` |
