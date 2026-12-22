---
sidebar_position: 4
---

# Permissions and Risks

Start with a dedicated Linux account and try the calls the agent needs. Grant root only for calls that require it. An agent may act on instructions found in files, logs, or web pages, so limit access even when you trust the person using it.

For the grant syntax, see [Sudo Privileges](./mcp-sudo). To run a local client with no root workers, see [Stdio mode](./stdio-mode).

## Who a call runs as

A network token identifies an MCP user. Most calls run under the Linux account with the same name, including its groups. Linux checks the account's access to files and processes.

For a tool that accepts `privileged: true`, mcpd normally checks the user's grant before starting a root worker. Docker tools always require their own grant. Config reload has a separate grant and runs in the daemon. Crontab calls for another user follow the account rules below.

Use a non-root account for each MCP user. mcpd rejects accounts with UID 0. Avoid groups that grant broad access. For example, `adm` and `systemd-journal` may expose sensitive logs. Membership in `docker`, `lxd`, or `disk` can provide access comparable to root.

## The defaults

| Configuration | What the user can do |
|---|---|
| A token with no grants | Run ordinary calls within the account's Linux permissions. Docker calls, config reload, and strictly privileged device and kernel resources are denied. |
| `allowed: true` for a root tool | Request root for that tool. Add any restriction required by the tool, such as a path list. |
| `paths: [/var/log]` for a root path tool | Use that grant within `/var/log`. An attempt to leave the directory through a symbolic link is refused. |
| `network:` on HTTP, TCP, ICMP, or TLS certificate tools | Limit destinations on ordinary and privileged calls. See [which tools use this policy and when they fall back to another policy](./mcp-sudo#restricting-network-destinations-networkcurl-networkping). |
| `sysctl.write_keys:` | Limit privileged writes to the listed kernel parameters. Ordinary reads use the account's permissions. |
| `resources:` | Allow privileged reads of the listed resources. Fixed resources such as `devices://usb` use `"*"` in the grant. A `file://` grant can name a path prefix. |

### Examples

A user with a token and no root grants can read a public file such as `/etc/os-release`. Reading a file restricted to root fails under that account. Adding `privileged: true` to the request still fails unless the user has a grant for the tool and the path.

This rule lets a log reader list and read files under `/var/log` and read the systemd journal.

```yaml
users:
  logs:
    privileged:
      tools:
        files/read:
          allowed: true
          paths: [/var/log]
        files/list:
          allowed: true
          paths: [/var/log]
        logs/journal-control:
          allowed: true
```

| Call | Result |
|---|---|
| `files/read` `/var/log/auth.log`, `privileged: true` | Allowed. |
| `files/read` `/var/log/../../etc/shadow`, `privileged: true` | Denied. `user logs is not authorized to run files/read on path /var/log/../../etc/shadow as root` |
| `files/read` `/var/log/link-to-shadow` (a symbolic link), `privileged: true` | Denied. `refusing to follow a symbolic link` |
| `files/update` `/var/log/x`, `privileged: true` | Denied. not granted |

## Grants that amount to full root

Some grants give an agent control of the host or access to secrets that can lead to the same result. Review these grants as you would a request for an administrator account.

| Grant | What it can expose or change |
|---|---|
| Write access to sensitive paths such as `/etc`, `/usr`, `/root` or `/var/spool/cron` | System configuration, programs, service definitions, and scheduled jobs. |
| Write access to `/etc/mcpd/configs` | The daemon's own users and grants. |
| Broad grants for `files/chmod` or `files/chown` | Access protections on system files. |
| Read access to the whole filesystem | Password hashes, service credentials, private keys, and other users' files. |
| `services/manage` | Control of systemd units across the host. There is no per-unit restriction. |
| Unrestricted writes through `kernel/system-control` | Kernel settings that can affect access to the host or change what the kernel runs. |
| `processes/delete` as root | The ability to signal critical processes, including SSH, databases, and mcpd itself. |
| `docker/exec` on a container with host access | Command execution in a container that can reach host files or the Docker socket. |
| `docker/manage` with `containers: ["*"]` | Control of every container on that Docker daemon, including mcpd if it runs there. Omitting the list denies all containers. |

Docker tools appear in the tool list even when the user has no grant for them. Review the scope of each grant before giving access. See [Limiting containers](./mcp-sudo#limiting-containers-containers).

### Also dangerous without any grant

- **Network access.** The worker can reach internal services and cloud metadata addresses if it has network access to them. For tools that use [destination policies](./mcp-sudo#restricting-network-destinations-networkcurl-networkping), set `deny_private: true` and add any private destinations the agent needs under `allow:`.
- **Logs and process data.** Command lines, environment fields, and logs can contain secrets. Review which of these the Linux account can read.
- **Tokens.** Anyone with a token can act as that MCP user. Use HTTPS, issue a separate token per agent, and rotate it if it may have leaked.

## Crontabs

A crontab contains commands that run on a schedule under an account. A user can manage its own crontab if Linux allows it. To act on another account, the caller must request `privileged: true` and have a `view` or `edit` rule for that account. The worker runs as the target account, and `crontab` applies the system's normal `cron.allow` and `cron.deny` rules. mcpd permits `view` for root and refuses an `edit` rule for root.

| If you need to | Check |
|---|---|
| Limit what an agent can schedule | Grant `edit` only for named accounts whose shell access you would give to that agent. mcpd applies the submitted text as written. |
| Review a change | Read the crontab back. The audit log records the caller, target, size, line count, and content hash. |
| Revoke access | Rotate or revoke the token and review existing jobs. A saved job can run after the token is revoked. |
| Avoid losing a concurrent edit | Send the hash from your last read as `if_match`. The write is refused if the file changed. |
| Check why a saved job did not run | Check the cron service on the host. A successful write only confirms that the crontab was saved. |

Keep secrets out of job commands and output. Cron can include command text in its logs or send output by email. For examples and field definitions, see [`cron/manage`](../mcp-api/tools/cron/manage).

## Recipes

**Network diagnostics.** Start with the Linux account's normal permissions. This example limits destinations without granting root. For `network/curl`, the HTTP method determines what the request can do on the remote service.

```yaml
users:
  diag:
    privileged:
      tools:
        network/curl:
          network: { deny_private: true }
        network/ping:
          network: { deny_private: true }
```

**Log reader.** Use the example under [The defaults](#the-defaults). It grants root reads under `/var/log` and access to the journal.

**Web server diagnostics.** Grant read access to the directories the agent needs. Use a host operator to apply changes or restart services when the agent only needs to diagnose problems.

```yaml
users:
  web:
    privileged:
      tools:
        files/read:
          allowed: true
          paths: [/etc/nginx, /var/www, /var/log/nginx]
        files/list:
          allowed: true
          paths: [/etc/nginx, /var/www, /var/log/nginx]
        network/curl:
          network:
            allow: [127.0.0.1]
            deny_private: true
```

## Before granting - a checklist

1. Try the call under the user's ordinary Linux permissions.
2. Check the account's groups and limit any root grant to the required paths, containers, or keys.
3. Restrict network destinations if the agent does not need the whole network.
4. Read the reload summary and verify one request that should be allowed and one that should be refused.
