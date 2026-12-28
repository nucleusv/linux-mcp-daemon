---
title: Introduction
slug: /introduction
sidebar_position: 1
---

<p align="center"><img src={require('@site/static/img/mcpd-badge.webp').default} alt="mcpd: a penguin in sunglasses" width="240" height="240" fetchPriority="high" /></p>

# Introduction

`mcpd` runs on the Linux machine you want to inspect. A client such as Codex or `linuxctl` connects to it and calls tools. For example, `memory/usage` reports how much memory the host is using, and `services/list` shows systemd services and their states.

## How a request works

A network client sends a bearer token to identify its MCP account. Most tools run in a new Linux process under that account's permissions. If a tool needs root, grant it to the account in `mcp-sudo.yaml`. The configuration can limit a grant to a directory, a set of containers, or specific kernel parameters.

The usual setup is a daemon over HTTPS. A client can also start [`mcpd stdio`](configuration/stdio-mode) on Linux, including through SSH. For the connection options and required settings, see [AI Agent Configuration](ai-agent-configuration).

## Where to go next

| If you want to | Start here |
|---|---|
| Set up the server or install the CLI on a Mac | [Installation](installation) |
| Follow an agent through a Linux incident, one MCP call at a time | [50 debugging cases and videos](examples/debugging-cases.mdx) |
| Start an investigation from a Grafana alert group | [Grafana OnCall](integrations/grafana-oncall/index.md) |
| Run a command and see the output | [`linuxctl` command reference](linuxctl/command-reference) |
| See the available tools and resources | [MCP API reference](mcp-api/overview) |
| Understand which account runs a tool | [Architecture](architecture/ephemeral-workers) |
| Configure TLS, users, or permissions | [Configuration](configuration/daemon) |
