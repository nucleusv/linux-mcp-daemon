# Physical volumes

Use `lvm/pvs` to read the LVM2 report on the Linux worker. Device path, PV UUID, volume group and size. Sizes are bytes. The JSON object contains an array named `pvs`. If LVM2 emits a warning, the response includes its text.

```sh
linuxctl get lvm pvs
```

The worker looks for `pvs` or the `lvm` executable in the standard system binary directories. Install the lvm2 package in the worker environment if the tool description reports it missing. Use `privileged: true` with a matching grant when device access requires root. In a configured host worker the report uses the host installation and devices.
