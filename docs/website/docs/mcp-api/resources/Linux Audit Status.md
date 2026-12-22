# Linux Audit Status

**URI**: `security://audit/status`

```bash
linuxctl get security audit-status
```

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

## Install auditctl

If MCPd reports `auditctl not found`, install the package in the environment where the worker runs. A systemd deployment uses the host's package. A container worker that runs in its own filesystem needs the package in the image. If MCPd runs the elevated worker in the host filesystem, install the package on the host.

| Distribution | Run as root | Package reference |
| --- | --- | --- |
| Debian or Ubuntu | `apt install auditd` | [Debian](https://packages.debian.org/trixie/amd64/auditd/filelist), [Ubuntu](https://ubuntu.com/os/docs/latest/how-to/system-management/system-services/auditd/) |
| RHEL or Fedora | `dnf install audit` | [Red Hat](https://www.redhat.com/en/blog/configure-linux-auditing-auditd), [Fedora](https://packages.fedoraproject.org/pkgs/audit/audit/) |
| Alpine | `apk add audit` | [Alpine package index](https://pkgs.alpinelinux.org/package/v3.22/main/x86_64/audit) |

Retry `linuxctl get security audit-status` after installation. If the error says access is denied, check the resource grant and the worker's access to the kernel audit interface.

Use `services/list` to check the `auditd` systemd unit and [`security://audit/rules`](./Linux%20Audit%20Rules.md) to list rules loaded into the kernel. On a host that writes audit logs, `ausearch` searches records already written to disk. [Ubuntu auditd guide](https://ubuntu.com/os/docs/latest/how-to/system-management/system-services/auditd/)

To read the resource over MCP, call `resources/read` with `{"uri":"security://audit/status"}`.
