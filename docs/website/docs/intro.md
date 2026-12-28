---
title: Introduction
slug: /introduction
sidebar_position: 1
---

import ProjectBadge from '@site/src/components/ProjectBadge';

<p align="center"><ProjectBadge size={240} alt="mcpd: a penguin in sunglasses" /></p>

# Introduction

`mcpd` runs on the Linux machine you want to inspect. A client such as Codex or `linuxctl` connects to it and calls tools. For example, `memory/usage` reports how much memory the host is using, and `services/list` shows systemd services and their states.

## How a request works

A network client sends a bearer token to identify its MCP account. Most tools run in a new Linux process under that account's permissions. If a tool needs root, grant it to the account in `mcp-sudo.yaml`. The configuration can limit a grant to a directory, a set of containers, or specific kernel parameters.

The usual setup is a daemon over HTTPS. A client can also start [`mcpd stdio`](configuration/stdio-mode) on Linux, including through SSH. For the connection options and required settings, see [AI Agent Configuration](ai-agent-configuration).

## Investigate a Grafana OnCall alert

Suppose Grafana reports that a disk is almost full. In **OnCall → Alert groups**, open the alert group and choose **Actions → Trigger webhook**. Select **Investigate root cause via MCP** and click **Trigger webhook**.

The OnCall Diagnostics worker posts a start note, checks the Prometheus history and uses MCPd to inspect the affected host. It adds a report link to the alert group. In the [disk space example](integrations/grafana-oncall/test-reports/disk-space.mdx), free space drops from 68% to 8%. Compare the graph with the export files in the report to see what took up the space.

Open **Integrations → Grafana OnCall** for the [webhook setup and request flow](integrations/grafana-oncall/index.md). The integration is a demo for an isolated lab. The [test reports](integrations/grafana-oncall/test-reports/index.mdx) also cover a failed job and a pod quota.

## Follow a debugging session

Open **How it works → [50 debugging cases and videos](examples/debugging-cases.mdx)**. Pick a step in the player to jump to the MCP request, then choose **Response** to see what came back.

| Symptom | What to look for |
| --- | --- |
| [Large uploads return HTTP 413](examples/web-and-network/VPS-004.mdx) | Compare the first rejected upload with the proxy limit. |
| [A resized disk still looks too small](examples/storage/VPS-025.mdx) | Compare the filesystem capacity with the size of the backing device. |
| [One order update hangs](examples/database/VPS-028.mdx) | Find the PostgreSQL session holding the lock. This case uses a test extension. |
| [Only the shop charts stop updating](examples/monitoring/VPS-040.mdx) | Compare the shop endpoint with the other Prometheus targets. |

## Where to go next

| If you want to | Start here |
|---|---|
| Set up the server or install the CLI on a Mac | [Installation](installation) |
| Run a command and see the output | [`linuxctl` command reference](linuxctl/command-reference) |
| See the available tools and resources | [MCP API reference](mcp-api/overview) |
| Understand which account runs a tool | [Architecture](architecture/ephemeral-workers) |
| Configure TLS, users, or permissions | [Configuration](configuration/daemon) |
