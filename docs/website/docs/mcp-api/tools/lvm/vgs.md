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

```sh
linuxctl get lvm vgs --privileged true
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
vgs: []
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{"vgs":[]}
```

</TabItem>
</Tabs>

The same test volume group reported 52 MiB free after creating an 8 MiB logical volume.

| Volume group | Size (bytes) | Free space (bytes) |
| --- | ---: | ---: |
| `mcpd_test_14c89068` | 62914560 | 54525952 |
