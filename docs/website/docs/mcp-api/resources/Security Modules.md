---
slug: /mcp-api/resources/security-modules
---

import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Security Modules

**URI**: `security://modules`

Read the active security modules reported by the worker's filesystem. The AppArmor view reports whether AppArmor is enabled and, when the profile list is readable, the names and modes you would see in the profile section of `aa-status`. The SELinux state reports `enforcing`, `permissive` or `disabled` when the worker has enough information to determine it.

Check the status alongside each section. A container can have restricted views of securityfs or selinuxfs. `unavailable` means the source could not be read, and `denied` means access was refused. For elevated reads configure the `security://modules` resource grant. To investigate a denial for a particular operation, read the available kernel or journal logs.

To use the resource over MCP, call `resources/read` with `{"uri":"security://modules"}`.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `uri` | string | yes | Exact URI `security://modules` for `resources/read`. |

## Usage

### AppArmor enabled with restricted profile access

```bash
linuxctl get security modules -o yaml
```

Use `-o json` for JSON output. These responses came from an unprivileged worker on an Ubuntu VPS. AppArmor was enabled, the kernel denied access to the profile list, and SELinux was disabled.

<Tabs>
<TabItem value="text" label="Text" default>

```text
apparmor:
    state: enabled
    profiles_status:
        state: denied
        detail: 'open sys/kernel/security/apparmor/profiles: permission denied'
modules:
    - lockdown
    - capability
    - landlock
    - yama
    - apparmor
    - bpf
    - ima
    - evm
modules_status:
    state: available
scope: worker filesystem
selinux:
    state: disabled
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "apparmor": {
    "state": "enabled",
    "profiles_status": {
      "state": "denied",
      "detail": "open sys/kernel/security/apparmor/profiles: permission denied"
    }
  },
  "modules": [
    "lockdown",
    "capability",
    "landlock",
    "yama",
    "apparmor",
    "bpf",
    "ima",
    "evm"
  ],
  "modules_status": {
    "state": "available"
  },
  "scope": "worker filesystem",
  "selinux": {
    "state": "disabled"
  }
}
```

</TabItem>
</Tabs>
