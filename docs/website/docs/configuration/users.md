---
sidebar_position: 2
---

# Users and Tokens

Each network client connects with a bearer token. In `users.yaml`, the token belongs to an MCP user with the same name as an existing Linux account. For example, a request authenticated as `alice` normally runs under the Linux account `alice`. Root grants for that user are stored separately in [`mcp-sudo.yaml`](./mcp-sudo).

Use a dedicated non-root Linux account for each agent. An account with UID 0 is invalid. For the permissions the agent gets through its OS account and groups, see [Permissions and Risks](./permissions-and-risks).

## Managing users

Run these commands on the server. Pass `--config-path /etc/mcpd/configs` for a standard systemd installation if the CLI is using another directory.

```bash
linuxctl create   mcpd user alice [--grant TOOL,...]   # random token, printed once
linuxctl update   mcpd user alice                      # rotate the token
linuxctl delete   mcpd user alice                      # from users.yaml and mcp-sudo.yaml together
linuxctl list     mcpd users
linuxctl edit     mcpd config users                    # hand edit, validated before saving
```

The create and update commands print the token once. Save it in the client's private configuration. Keep `users.yaml` readable only by its owner (`0600`). Use `linuxctl` to generate and rotate tokens.

User changes and edits try to reload the daemon. The token used for that reload must have the [`daemon/reload-config`](../mcp-api/tools/daemon/reload-config) grant. After a successful reload, a new user can connect, a revoked token stops working, and the daemon closes SSE sessions tied to removed users or changed tokens. See [Daemon User Administration](../linuxctl/mcpd-admin) for commands and output.

## Fields in `users.yaml`

| Field | Meaning |
|---|---|
| `username` | Linux account name and the key used for grants in `mcp-sudo.yaml`. |
| `token_salt`, `token_hash` | The random salt and the hex SHA-256 hash of the salt followed by the token. `linuxctl` writes both. |
| `created_at` | When the account record was created. |
| `pinned_uid`, `os_uid` | Linux identity fields written by mcpd after successful authentication. |
| `token` | Legacy plaintext token field. Rotating the token with `linuxctl update mcpd user` replaces it with a salted hash. |

If a username later resolves to a different Linux UID, mcpd refuses its requests. Use `linuxctl update mcpd user NAME` to provision the user again and issue a new token.

## Upgrading from `users:` in `daemon.yaml`

Older installations can still use an inline `users:` list. If you manage a user with `linuxctl`, it moves that list to `users.yaml`. Keep the list in one file. If both files contain users, mcpd reports an error.

Older installations may have no user with the reload grant. Grant it to your operator account and restart mcpd once. See [Upgrading](../installation#upgrading).
