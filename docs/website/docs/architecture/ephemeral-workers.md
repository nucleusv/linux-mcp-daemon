---
sidebar_position: 1
---

# Ephemeral Workers

A worker is a short-lived process that runs a tool and exits. Running tools in separate processes lets mcpd give each worker the Linux credentials it needs.

## How it works

![linux-mcp-daemon architecture: clients call the mcpd master, which authenticates, rate-limits, routes and checks mcp-sudo.yaml, then spawns an ephemeral worker under the caller's OS user](/linux-mcp-daemon-architecture.svg)

1. The daemon accepts a connection, checks the bearer token, and applies the user's rate limit.
2. When a request needs a worker, the daemon checks its arguments and grants. It refuses a call that needs privileges the account does not have.
3. The daemon starts `mcpd worker <tool>` with the Linux user's UID, GID, and supplementary groups. For an approved root call, it starts the worker as UID 0. An approved crontab request for another user runs under that user's account.
4. The daemon passes tool arguments through stdin to keep them out of the process's command line. The worker writes its result to stdout and exits. The daemon returns the result to the client.

The daemon handles operations such as listing tools and reloading configuration itself. A systemd installation runs the daemon as root so it can start workers as other users. In [stdio mode](../configuration/stdio-mode), tool workers always run under a non-root Linux account.

## Which filesystem a worker sees

On a direct Linux installation, the worker sees the host filesystem. In a container, an ordinary call sees the container. With host access enabled, an approved root worker switches to the host filesystem before it runs the tool. See [Host filesystem access](../configuration/mcp-sudo#host-filesystem-access-containers).

## Timeouts and repeated requests

The daemon stops a worker if it exceeds its timeout. Set a longer limit for a slow tool under `tools:` in [Daemon Configuration](../configuration/daemon).

Some resource results and `disks/usage` results are cached briefly. Identical `disks/usage` requests that arrive together can share one scan.
