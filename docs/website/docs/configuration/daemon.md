---
sidebar_position: 1
---

import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Master Daemon Configuration

Use `daemon.yaml` to set the ports, certificates, request limits, worker timeouts, and logging. A standard systemd or container installation keeps the file in `/etc/mcpd/configs`.

mcpd looks for its configuration directory in this order.

1. The directory passed to `--config-dir`.
2. The directory named by `MCPD_CONFIG_DIR`. The container image sets this variable.
3. The `configs/` directory under the current working directory. The systemd service runs in `/etc/mcpd`.

| File | What it controls |
|---|---|
| `daemon.yaml` | Server and worker settings |
| [`users.yaml`](./users) | Who can connect with a bearer token |
| [`mcp-sudo.yaml`](./mcp-sudo) | Grants and restrictions for individual users and tools |

## Example `daemon.yaml`

```yaml
server:
  tls:
    enabled: true
    port: 9091
    cert_file: tls/mcpd.crt      # relative to the config directory
    key_file: tls/mcpd.key
    generate: true               # self-signed pair on first start if missing
    # hosts: [mcp.example.com]   # extra names for a generated certificate
  http:
    enabled: false               # plain HTTP - tokens in clear text
    port: 9090

worker:
  timeout_seconds: 30
  containerized: true
  # docker_socket: /var/run/docker.sock   # Engine API socket for the docker/* tools

rate_limits:
  default_rps: 5
  default_burst: 10

tools:
  disks/usage:
    timeout_seconds: 120
```

## Settings breakdown

### Listeners

HTTPS is on port 9091 by default. The sample uses `generate: true` to create a self-signed certificate and key when neither file exists. Relative paths are resolved inside the configuration directory. Use `server.tls.hosts` to add DNS names to the generated certificate. It already covers `localhost`, the host name, and the machine's addresses.

To use a certificate issued by a CA, set `cert_file` and `key_file` to its files. To regenerate a self-signed pair, move the old pair aside and restart. Verify the new fingerprint with `linuxctl describe mcpd tls` and update client trust settings. See [AI Agent Configuration](../ai-agent-configuration).

Plain HTTP is disabled by default. Enable `server.http.enabled` only on a trusted link or behind a TLS-terminating proxy. With plain HTTP, requests carry the bearer token in clear text. Legacy configurations with `server.port` use that port for HTTP. Move to the `server.tls` and `server.http` blocks when updating an older file.

### Workers and limits

| Setting | What it does |
|---|---|
| `worker.timeout_seconds` | Sets the time limit for a worker. mcpd terminates it when the deadline is reached. |
| `tools.<name>.timeout_seconds` | Overrides the worker timeout for one tool. Use the full name, such as `disks/usage`. |
| `worker.containerized` | Enables host access for approved root calls from a container set up for host access. Set it to `false` on a direct systemd installation. |
| `worker.docker_socket` | Selects the Docker Engine socket. The default is `/var/run/docker.sock`. Use the host path with `worker.containerized: true`. |
| `rate_limits.default_rps`, `rate_limits.default_burst` | Set the request rate and burst size for each authenticated user. |
| `server.sse_keepalive_seconds` | Sends a keepalive comment on an idle legacy SSE connection every 20 seconds by default. Set the interval below the proxy's idle timeout if the connection passes through one. |

The example sets `worker.containerized: true` for a deployment that needs host access from a container. For requirements and expected behavior, see [Host filesystem access](./mcp-sudo#host-filesystem-access-containers).

## Logging

```yaml
logging:
  level: info        # error | warn | info | debug
  format: text       # text | json
  access_log: true   # one line per HTTP request, at any level
```

mcpd logs to stderr (the systemd journal, `docker logs`, `kubectl logs`) with Go's `log/slog`, one line per event. `format: text` puts time, level and message first, then the fields as `key=value`:

```text
2026-09-24T10:41:26.138Z INFO  tool call user=testuser session=6471f456fbb2aa86-1 tool=system/os-release privileged=false duration_ms=4 ok=true args={}
2026-09-24T10:41:26.147Z WARN  tool call denied user=testuser session=7c63513180d95a29-2 tool=disks/usage privileged=true duration_ms=0 ok=false args="{\"path\":\"/root\",\"privileged\":true}" error="Permission denied. Hint: You are not authorized to use 'privileged: true' for this tool in mcp-sudo.yaml"
2026-09-24T10:41:28.180Z INFO  config reloaded audit=true user=privileged changes=0 detail=""
2026-09-24T10:41:30.249Z ERROR cannot serve HTTP addr=:9091 err="listen tcp :9091: bind: address already in use"
```

`format: json` writes one JSON object per line with every field keyed (`time`, `level`, `msg`, ...) - use it when journald, Loki or ELK should pick the fields apart:

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
time: '2026-09-24T10:41:26.138Z'
level: INFO
msg: tool call
user: testuser
session: 6471f456fbb2aa86-1
tool: system/os-release
privileged: false
duration_ms: 4
ok: true
args: '{}'
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{"time":"2026-09-24T10:41:26.138Z","level":"INFO","msg":"tool call","user":"testuser","session":"6471f456fbb2aa86-1","tool":"system/os-release","privileged":false,"duration_ms":4,"ok":true,"args":"{}"}
```

</TabItem>
</Tabs>

| Level | What it adds |
|---|---|
| `error` | failures to start or listen |
| `warn` | denied privileged calls, rate limiting, a session used by another user, UID-pin mismatches, rejected config reloads, startup warnings |
| `info` (default) | startup, one line per tool call (`user`, `session`, `tool`, `privileged`, `duration_ms`, `ok`, redacted `args`, `error`), config reloads, UID pins |
| `debug` | RPC details such as method, ID and response size, and SSE sessions opening and closing |

Audit lines record operations such as changes to files, services, or configuration. They are written at every log level. With `access_log: true`, mcpd also logs a line for each HTTP request.

Network tool calls use the standard mcpd tool log. This includes `network/curl` calls that change data on a remote service, such as POST or DELETE. These logs work without Linux Audit.

mcpd redacts recognized sensitive fields in logged arguments and leaves out tool response bodies. Protect access to the logs and keep tokens out of request URLs. You can reload changes to the logging level, format, and access log setting.

## Applying changes

Use `linuxctl reload daemon` with a token that has the reload grant. The local `linuxctl mcpd` commands also try to reload after a config edit or user change.

The daemon validates all three files before applying a change. If validation fails, the current settings stay active. On success, the response lists what changed and which settings still need a restart. Changes to `server.*`, `worker.containerized`, and `worker.docker_socket` need a restart.

Reload closes open SSE sessions for removed users and users whose tokens changed. Other SSE sessions stay open. On builds with `/mcp`, Streamable HTTP checks the current token on each request.

Use `linuxctl edit mcpd config daemon`, `linuxctl edit mcpd config users`, or `linuxctl edit mcpd config sudo` to edit a file with validation before saving. See [Applying config changes](./mcp-sudo#applying-config-changes-daemonreload-config).
