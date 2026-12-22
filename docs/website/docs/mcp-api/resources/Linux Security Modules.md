# Linux Security Modules

**URI**: `security://lsm`

```bash
linuxctl get security lsm
```

Read the active security modules reported by the worker's filesystem. The AppArmor view reports whether AppArmor is enabled and, when the profile list is readable, the names and modes you would see in the profile section of `aa-status`. The SELinux state reports `enforcing`, `permissive` or `disabled` when the worker has enough information to determine it.

Check the status alongside each section. A container can have restricted views of securityfs or selinuxfs. `unavailable` means the source could not be read, and `denied` means access was refused. For elevated reads configure the `security://lsm` resource grant. To investigate a denial for a particular operation, read the available kernel or journal logs.

To use the resource over MCP, call `resources/read` with `{"uri":"security://lsm"}`.
