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

## Incident investigation

The [Grafana OnCall integration](integrations/grafana-oncall/index.md) helps on-call engineers investigate alerts. When an engineer starts an investigation, the worker automatically collects metrics, logs and host data. The model uses that evidence to suggest possible causes and choose follow-up checks. The [investigation reports](integrations/grafana-oncall/test-reports/index.mdx) show what each check found, which cause the evidence supports and what the engineer can do next.

The [50 debugging examples with videos](examples/debugging-cases.mdx) show how an AI agent works with MCPd. Each example shows the requests the agent sends, the responses it receives and how it reaches its conclusion. See [why a filesystem still reports its old size](examples/storage/VPS-025.mdx) or [which transaction is blocking an order update](examples/database/VPS-028.mdx). The checks an agent chooses and the conclusions it draws depend on both the agent and the model it uses.

## Where to go next

| If you want to | Start here |
|---|---|
| Set up the server or install the CLI on a Mac | [Installation](installation) |
| Run a command and see the output | [`linuxctl` command reference](linuxctl/command-reference) |
| See the available tools and resources | [MCP API reference](mcp-api/overview) |
| Understand which account runs a tool | [Architecture](architecture/ephemeral-workers) |
| Configure TLS, users, or permissions | [Configuration](configuration/daemon) |
