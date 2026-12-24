import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Linux Audit Status

**URI**: `security://audit/status`

Read the running kernel's audit status. The daemon runs `auditctl -s` and returns these fields. [auditctl manual](https://man7.org/linux/man-pages/man8/auditctl.8.html)

| Field | Meaning |
| --- | --- |
| `scope` | `host kernel` |
| `enabled` | `0` means disabled, `1` means enabled, and `2` means locked until reboot. |
| `backlog` | Audit records waiting in the kernel queue. |
| `backlog_limit` | Maximum size of that queue. |
| `lost` | Audit records the kernel has dropped. |
| `auditd_pid` | PID reported by the kernel, present when an audit daemon is registered. |

The MCP account needs an explicit `security://audit/status` grant under `privileged.resources` in [`mcp-sudo.yaml`](../../configuration/mcp-sudo). The elevated worker needs `auditctl` and access to the kernel audit interface. A container can share the host kernel while its worker is denied access. The resource returns an error if the command is missing, access is denied, or the interface is unavailable.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `uri` | string | yes | Exact URI `security://audit/status` for `resources/read`. Requires an explicit resource grant in `mcp-sudo.yaml`. |

## Usage

```bash
linuxctl get security audit-status
```

On an Ubuntu test host with auditing disabled, `linuxctl get security audit-status` returned:

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
scope: host kernel
enabled: 0
backlog_limit: 64
lost: 0
backlog: 0
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "scope": "host kernel",
  "enabled": 0,
  "backlog_limit": 64,
  "lost": 0,
  "backlog": 0
}
```

</TabItem>
</Tabs>

## Install auditctl

With the resource grant in place, a worker that lacks `auditctl` reports:

<Tabs>
<TabItem value="text" label="Text" default>

```text
Error: auditctl not found where the MCPd worker runs. Install it with apt install auditd (Debian/Ubuntu), dnf install audit (RHEL/Fedora), or apk add audit (Alpine) (Code: -32603)
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"Error: auditctl not found where the MCPd worker runs. Install it with apt install auditd (Debian/Ubuntu), dnf install audit (RHEL/Fedora), or apk add audit (Alpine) (Code: -32603)\n"
```

</TabItem>
</Tabs>

If MCPd reports `auditctl not found`, install the package in the environment where the worker runs. A systemd deployment uses the host's package. A container worker that runs in its own filesystem needs the package in the image. If MCPd runs the elevated worker in the host filesystem, install the package on the host.

| Distribution | Run as root | Package reference |
| --- | --- | --- |
| Debian or Ubuntu | `apt install auditd` | [Debian](https://packages.debian.org/trixie/amd64/auditd/filelist), [Ubuntu](https://ubuntu.com/os/docs/latest/how-to/system-management/system-services/auditd/) |
| RHEL or Fedora | `dnf install audit` | [Red Hat](https://www.redhat.com/en/blog/configure-linux-auditing-auditd), [Fedora](https://packages.fedoraproject.org/pkgs/audit/audit/) |
| Alpine | `apk add audit` | [Alpine package index](https://pkgs.alpinelinux.org/package/v3.22/main/x86_64/audit) |

Retry `linuxctl get security audit-status` after installation. If the error says access is denied, check the resource grant and the worker's access to the kernel audit interface.

Use `services/list` to check the `auditd` systemd unit and [`security://audit/rules`](./Linux%20Audit%20Rules.md) to list rules loaded into the kernel. On a host that writes audit logs, `ausearch` searches records already written to disk. [Ubuntu auditd guide](https://ubuntu.com/os/docs/latest/how-to/system-management/system-services/auditd/)

To read the resource over MCP, call `resources/read` with `{"uri":"security://audit/status"}`.
