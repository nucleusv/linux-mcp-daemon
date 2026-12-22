# Logical volumes

Use `lvm/lvs` to read the LVM2 report on the Linux worker. Volume name, UUID, group, size, attributes and device mapping. Sizes are bytes. The JSON object contains an array named `lvs`. If LVM2 emits a warning, the response includes its text.

```sh
linuxctl get lvm lvs
```

The worker looks for `lvs` or the `lvm` executable in the standard system binary directories. Install the lvm2 package in the worker environment if the tool description reports it missing. Use `privileged: true` with a matching grant when device access requires root. In a configured host worker the report uses the host installation and devices.
