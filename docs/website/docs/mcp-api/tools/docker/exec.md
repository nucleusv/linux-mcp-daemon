import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Exec

**Tool Name**: `docker/exec`

Run one command inside a running container. It returns stdout, stderr, and the exit code. The call has no interactive input or terminal.

The highest-risk docker tool: arbitrary code, as the image's user (often root) unless `user` is set, with its own `containers:` grant list. Always runs as root at the Docker socket: no `privileged` argument, refused unless the grant has `allowed: true`.

`command` is an argv array, not a shell line: `["sh", "-c", "ls /app"]` for a shell. A non-zero exit code is not a tool error; read `exit_code`.

`timeout` defaults to 30 seconds and is capped at 300. It covers all Docker API calls for the operation, including collecting output. The daemon's worker limit also applies. A timed-out command may still be running inside the container. Output is capped at 1 MiB.

Text shows `Exit code: N` and the output; `output_format: json` returns container, id, command, exit_code, running, stdout, stderr. To read logs use `docker/logs`, to manage the container `docker/manage`.

Keep passwords and tokens out of `command`. The arguments can appear in both the tool response and the daemon's audit log.

Grant this one narrowly. A container in `docker/exec`'s `containers:` list is a container this user may run arbitrary code in, as whatever user the image runs as - usually root - which is a different thing from being allowed to restart it. Keep the list shorter than `docker/manage`'s, and use `user:` in the call when the command does not need the image's default user.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `command` | array of string | yes | argv array, e.g. ["sh", "-c", "ls /app"] |
| `container` | string | yes | Container name, full ID or ID prefix |
| `output_format` | string | no | json returns container, id, command, exit_code, running, stdout, stderr; default is text |
| `timeout` | integer | no | Seconds to wait (default 30, values above 300 are capped at 300); the worker limit (30 s unless raised in daemon.yaml) ends the call first |
| `user` | string | no | Run as this user inside the container (name or uid[:gid]); default is the image's user |
| `working_dir` | string | no | Working directory inside the container |

## Usage

### List files inside a container

Trailing words are the argv, so a plain command needs no quoting. A bare `--` ends `linuxctl`'s own flag parsing, so an argument that looks like a flag reaches the container untouched (`linuxctl exec docker web-1 -- ls --color`):

```bash
linuxctl exec docker web-1 ls /usr/share/nginx/html
```

Output (Docker-in-Docker test host):

<Tabs>
<TabItem value="text" label="Text" default>

```text
Container web-1 (e36aeba4369a): ls /usr/share/nginx/html
Exit code: 0

--- stdout ---
50x.html
data
index.html
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"Container web-1 (e36aeba4369a): ls /usr/share/nginx/html\nExit code: 0\n\n--- stdout ---\n50x.html\ndata\nindex.html\n"
```

</TabItem>
</Tabs>

Shell syntax - a pipe, a redirect, `&&` - needs a shell, which means a JSON argv (a single argument the local shell will not split):

```bash
linuxctl exec docker web-1 '["sh","-c","nginx -v 2>&1; id -un"]'
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
Container web-1 (e36aeba4369a): sh -c nginx -v 2>&1; id -un
Exit code: 0

--- stdout ---
nginx version: nginx/1.31.6
root
```

</TabItem>
<TabItem value="json" label="JSON">

MCP response for the same request.

```text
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

</TabItem>
</Tabs>

A non-zero exit is an answer, not an error - the exit code and stderr are reported:

```bash
linuxctl exec docker web-1 cat /etc/nope
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
Container web-1 (e36aeba4369a): cat /etc/nope
Exit code: 1

--- stderr ---
cat: can't open '/etc/nope': No such file or directory
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"Container web-1 (e36aeba4369a): cat /etc/nope\nExit code: 1\n\n--- stderr ---\ncat: can't open '/etc/nope': No such file or directory\n"
```

</TabItem>
</Tabs>

### Set a working directory and read the exit code

Check the working directory inside the container. The `--` passes the remaining words to the container as command arguments.

```bash
linuxctl exec docker web-1 --working_dir /usr/share/nginx/html --timeout 5 -o json -- pwd
```

In this example, `pwd` completed and printed the working directory.

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
command:
- pwd
container: web-1
exit_code: 0
id: e36aeba4369a0123456789abcdef0123456789abcdef0123456789abcdef0123
running: false
stderr: ''
stdout: '/usr/share/nginx/html

  '
```

</TabItem>
<TabItem value="json" label="JSON">

```text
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

</TabItem>
</Tabs>

`exit_code: 0` means the command succeeded. `running: false` means it finished before the daemon read its exit status.

### Call the tool through MCP

Use the POST URL from your [legacy SSE session](../../overview#legacy-sse).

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

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
Container web-1 (e36aeba4369a): sh -c nginx -v 2>&1; id -un
Exit code: 0

--- stdout ---
nginx version: nginx/1.31.6
root
```

</TabItem>
<TabItem value="json" label="JSON">

```text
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

</TabItem>
</Tabs>
