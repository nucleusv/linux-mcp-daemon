---
sidebar_position: 5
---

# Stdio mode (`mcpd stdio`)

Use stdio when your MCP client can start a process on the Linux machine you want to inspect. The client sends JSON-RPC over that process's stdin and reads replies from stdout. Stdio opens no listening port and requires no MCP token or TLS certificate. Logs go to stderr.

```text
mcpd stdio [--user NAME] [--config-dir DIR]
```

Use the [network daemon](../installation) when multiple clients need separate MCP identities, when you need per-tool root grants, or when you want a central audit log.

## Connect a client

In Claude Code, choose the command for where `mcpd` is installed.

```bash
# On the same Linux machine as Claude Code
claude mcp add linux -- mcpd stdio

# On a remote Linux host reached over SSH
claude mcp add web1 -- ssh admin@web1 mcpd stdio

# In a container that starts the process as root and has an app account
claude mcp add app -- docker exec -i app mcpd stdio --user app
```

In Kubernetes, use `kubectl exec -i pod -- mcpd stdio --user app` if the process starts as root and the pod has an `app` account. Keep stdin open with `-i` and omit `-t` so the client can exchange JSON-RPC messages without a terminal.

For Claude Desktop and other clients that use an `mcpServers` JSON object, the SSH example looks like this.

```json
{
  "mcpServers": {
    "web1": {
      "command": "ssh",
      "args": ["admin@web1", "mcpd", "stdio"]
    }
  }
}
```

:::caution[SSH credentials]
This config tells the MCP client to run a specific command. Anyone with the same SSH key can still use whatever access the server gives that key, including shell access if enabled. Use a dedicated key and configure server-side restrictions if the key should only run `mcpd stdio`.
:::

## Check that it responds

On the Linux host, run MCP Inspector as an ordinary user. The first command lists the tools that the client can discover. The second reads memory usage.

```bash
npx @modelcontextprotocol/inspector --cli mcpd stdio --method tools/list
npx @modelcontextprotocol/inspector --cli mcpd stdio --method tools/call --tool-name memory/usage
```

## Which account runs the tools?

An ordinary user can start workers only as their own OS account. With the SSH example, that account is `admin` on `web1`. The tools can read or change what the account's Linux permissions and the available MCP operations allow. For access with fewer permissions, use a dedicated OS account.

If the process starts as root, pass `--user NAME` with an existing non-root account. This is common when starting a process with `docker exec`. Omitting the flag in that case produces this error.

```text
started as root: pass --user NAME (an unprivileged account) - mcpd stdio never runs tools as root
```

Stdio refuses requests for `privileged: true` and does not load `mcp-sudo.yaml`. That also means the network rules in that file do not apply to `network/curl` over stdio. The worker's network environment determines what it can reach.

## Configuration

Run `mcpd stdio` with no arguments to use the defaults when there is no `configs/daemon.yaml` in the working directory. Set `--config-dir DIR` or `MCPD_CONFIG_DIR` to choose a configuration directory. If you name a directory explicitly, a missing or invalid config stops startup.

Stdio uses `worker.timeout_seconds`, per-tool timeouts under `tools:`, and `logging:` from `daemon.yaml`. Network listeners, TLS settings, and MCP user accounts have no role in stdio authentication or transport.

- [Connect to the network daemon](../ai-agent-configuration)
- [Review permissions and risks](./permissions-and-risks)
