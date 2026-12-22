# Exec

**Tool Name**: `docker/exec`

Run one command inside a running container. It returns stdout, stderr, and the exit code. The call has no interactive input or terminal.

The daemon needs root access to the Docker socket. The caller needs a `docker/exec` grant with `allowed: true` and a `containers` list that covers the target. Inside the container, Docker runs the command as its configured user by default. Set `user` to choose an account with the permissions the command needs.

Pass the executable and each argument as a separate string in `command`. To use shell syntax, pass a shell and its arguments explicitly, such as `["sh", "-c", "ls /app"]`.

`timeout` defaults to 30 seconds and is capped at 300. It covers the Docker API calls, including collecting output and reading the exit status. The daemon's worker limit also applies. A command can keep running in the container after a timeout. Output is capped at 1 MiB.

Check `exit_code` to see whether the command succeeded. Text output shows the exit code and command output. JSON includes `container`, `id`, `command`, `exit_code`, `running`, `stdout` and `stderr`. Keep passwords and tokens out of `command`, which can appear in the response and the daemon's audit log.

Use `docker/logs` to read container logs or `docker/manage` to start, stop or restart a container.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `command` | array of string | yes | argv array, e.g. ["sh", "-c", "ls /app"] |
| `container` | string | yes | Container name, full ID or ID prefix |
| `output_format` | string | no | json returns container, id, command, exit_code, running, stdout, stderr; default is text |
| `timeout` | integer | no | Seconds to wait (default 30, values above 300 are capped at 300); the worker limit (30 s unless raised in daemon.yaml) ends the call first |
| `user` | string | no | Run as this user inside the container (name or uid[:gid]); default is the image's user |
| `working_dir` | string | no | Working directory inside the container |

## Set a working directory and read the exit code

Check the working directory inside the container. The `--` passes the remaining words to the container as command arguments.

```bash
linuxctl exec docker web-1 --working_dir /usr/share/nginx/html --timeout 5 -o json -- pwd
```

In this example, `pwd` completed and printed the working directory.

```json
{
  "command": ["pwd"],
  "container": "web-1",
  "exit_code": 0,
  "id": "e36aeba4369a0123456789abcdef0123456789abcdef0123456789abcdef0123",
  "running": false,
  "stderr": "",
  "stdout": "/usr/share/nginx/html\n"
}
```

`exit_code: 0` means the command succeeded. `running: false` means it finished before the daemon read its exit status.

<details>
<summary><b>curl (raw MCP JSON-RPC)</b></summary>

```bash

## Example

Use the `linuxctl` command or send the JSON-RPC example through a legacy SSE session. To open the session and find its POST URL, see [MCP API Overview](../../overview#legacy-sse).

<details>
<summary><b>linuxctl</b></summary>

Trailing words are the argv, so a plain command needs no quoting. A bare `--` ends `linuxctl`'s own flag parsing, so an argument that looks like a flag reaches the container untouched (`linuxctl exec docker web-1 -- ls --color`):

```bash
linuxctl exec docker web-1 ls /usr/share/nginx/html
```

Output (Docker-in-Docker test host):
```text
Container web-1 (e36aeba4369a): ls /usr/share/nginx/html
Exit code: 0

--- stdout ---
50x.html
data
index.html
```

Shell syntax - a pipe, a redirect, `&&` - needs a shell, which means a JSON argv (a single argument the local shell will not split):

```bash
linuxctl exec docker web-1 '["sh","-c","nginx -v 2>&1; id -un"]'
```

Output:
```text
Container web-1 (e36aeba4369a): sh -c nginx -v 2>&1; id -un
Exit code: 0

--- stdout ---
nginx version: nginx/1.31.6
root
```

A non-zero exit is an answer, not an error - the exit code and stderr are reported:

```bash
linuxctl exec docker web-1 cat /etc/nope
```

Output:
```text
Container web-1 (e36aeba4369a): cat /etc/nope
Exit code: 1

--- stderr ---
cat: can't open '/etc/nope': No such file or directory
```

</details>

<details>
<summary><b>curl (raw MCP JSON-RPC)</b></summary>

```bash
# 1. Open the SSE stream (in the background) and capture the one-time POST endpoint
curl -N -s --cacert mcpd.crt -H "Authorization: Bearer $MCP_TOKEN" https://localhost:9091/sse &
# server sends: event: endpoint / data: /message?session_id=...

# 2. POST the tools/call request to that endpoint
curl -s --cacert mcpd.crt -X POST "https://localhost:9091/message?session_id=<from step 1>" \
  -H "Authorization: Bearer $MCP_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "id": "1", "method": "tools/call", "params": {"name": "docker/exec", "arguments": {"container": "web-1", "command": ["sh", "-c", "nginx -v 2>&1; id -un"]}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

Response:
```json
{
  "jsonrpc": "2.0",
  "id": "1",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "Container web-1 (e36aeba4369a): sh -c nginx -v 2>&1; id -un\nExit code: 0\n\n--- stdout ---\nnginx version: nginx/1.31.6\nroot\n"
      }
    ]
  }
}
```

</details>
