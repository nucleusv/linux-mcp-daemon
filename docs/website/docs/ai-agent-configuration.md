---
sidebar_position: 3
---

# AI Agent Configuration

Choose a connection based on where your MCP client runs and which transports it supports.

| Connection | When to use it | What to configure |
|---|---|---|
| HTTPS with SSE | Connect to a running daemon from a client that supports the existing MCP SSE transport. | Set the URL to `https://<host>:9091/sse` and send `Authorization: Bearer <token>`. |
| [Stdio](./configuration/stdio-mode) | Let the client start `mcpd` on the Linux host, through SSH, or inside a container. | Configure a command such as `mcpd stdio` or `ssh host mcpd stdio`. Stdio uses the Linux account and needs no MCP token. |
| Streamable HTTP | Connect directly from a Streamable HTTP client, such as Codex. | Set the URL to `https://<host>:9091/mcp` and send `Authorization: Bearer <token>`. |

Create a token for each network client’s MCP user with `linuxctl create mcpd user`. See [Installation](./installation) for setup steps.

## Trusting mcpd's certificate

For HTTPS, the client must trust the server's certificate and the URL must use a name or IP address on that certificate.

- With a certificate issued by a CA the client already trusts, point `server.tls.cert_file` and `server.tls.key_file` at the files in [`daemon.yaml`](./configuration/daemon). Restart mcpd to use the new certificate.
- With the generated self-signed certificate, copy the public certificate to the client. It is usually at `/etc/mcpd/configs/tls/mcpd.crt`. Compare its fingerprint with `linuxctl describe mcpd tls` on the server before trusting it. The Node.js examples below use `NODE_EXTRA_CA_CERTS`. For Codex, use a CA its client trusts.

A generated certificate covers the host name, `localhost`, and the addresses found at generation time. To use a new DNS name, add it to `server.tls.hosts` and regenerate the certificate.

## Claude Code

```bash
export NODE_EXTRA_CA_CERTS=~/.config/mcpd/my-host.crt    # when launching claude
claude mcp add --transport sse linux-my-host https://my-host:9091/sse \
  --header "Authorization: Bearer <token>"
```

## Claude Desktop and other `mcp_config.json`-style clients

```json
{
  "mcpServers": {
    "linux-my-host": {
      "command": "npx",
      "args": [
        "-y",
        "mcp-remote",
        "https://my-host:9091/sse",
        "--transport", "sse-only",
        "--header", "Authorization:Bearer <token>"
      ],
      "env": {
        "NODE_EXTRA_CA_CERTS": "/Users/me/.config/mcpd/my-host.crt"
      }
    }
  }
}
```

[`mcp-remote`](https://www.npmjs.com/package/mcp-remote) bridges clients that only start local processes to mcpd's SSE endpoint. Set `--transport sse-only` to select the transport served by `/sse`.

## Streamable HTTP

Use `/mcp` with mcpd 0.6.0 or later. This endpoint uses the same TLS settings, bearer tokens, and tool permissions as the existing SSE endpoint. Keep using `/sse` for clients configured for the older transport.

For Codex, set the full URL and the bearer token in your local `~/.codex/config.toml`. Replace `<mcpd-token>` with a token issued by mcpd for this client.

```toml
[mcp_servers.linux-my-host]
url = "https://my-host:9091/mcp"
http_headers = { Authorization = "Bearer <mcpd-token>" }
```

Keep the token in your private client configuration. You can also forward the HTTPS port over SSH. Use a hostname or IP address covered by the certificate, and trust the certificate on the client machine.

The client sends one JSON-RPC message per POST. The response can be JSON or an SSE stream on that request. The endpoint uses no session IDs and returns HTTP 405 for GET. Accepted notifications return HTTP 202 with an empty body. Requests with a browser `Origin` header receive HTTP 403. See the [MCP transport specification](https://modelcontextprotocol.io/specification/2025-06-18/basic/transports).

### linuxctl

[linuxctl](./linuxctl/overview#select-a-transport) defaults to SSE. To use Streamable HTTP, pass `--transport streamable-http` before the command.

```bash
linuxctl --transport streamable-http --server https://my-host:9091/mcp get mcp-api info
```

## Plain HTTP

Enable `server.http.enabled` in `daemon.yaml` only on a trusted link or behind a TLS-terminating reverse proxy. Use the same endpoint path on the HTTP port, such as `http://<host>:9090/sse`. Plain HTTP sends the bearer token in clear text.

## What the agent may do

A network token authenticates an MCP user tied to a Linux account. Ordinary calls run with that account’s permissions. A call requesting `privileged: true` needs an explicit grant for the tool. Some operations, including Docker tools and config reload, require a grant even to call them. See [Permissions and Risks](./configuration/permissions-and-risks) for the defaults and [Sudo Privileges](./configuration/mcp-sudo) for examples of scoped grants.
