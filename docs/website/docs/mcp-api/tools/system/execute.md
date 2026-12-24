import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Execute

**Tool Name**: `system/execute`

Execute a command by specifying its full path and arguments. The call returns the exit code, standard output and standard error. It uses the Linux account associated with the MCP token by default.

Everything after `--` is passed as an argument to the program. Quote an argument that contains spaces or JSON.

For a direct MCP call, set `name` to `system/execute` in `tools/call` and pass the corresponding object as `arguments`.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `path` | string | yes | Absolute executable path from the caller's grant. |
| `args` | array of strings | yes | Arguments in order, each as a separate string. Send `[]` for zero arguments when the grant allows that invocation. |
| `privileged` | boolean | no | Request execution as root. Defaults to `false`. Requires `allowed: true` for this tool and an invocation that supports elevation. |

## Usage

### Try a command and grant its exact arguments

In this example, the token belongs to the Linux account `nobody`. Use your own MCP account when following the steps. The commands and responses below were checked on an Ubuntu VPS.

```bash
linuxctl execute command /usr/bin/id -- --user
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
system/execute executable is not authorized in mcp-sudo.yaml
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"system/execute executable is not authorized in mcp-sudo.yaml\n"
```

</TabItem>
</Tabs>

On the MCPd host, open the grants file with the configuration editor. Use `--no-reload` to review the changes before applying them.

```bash
sudo /usr/local/bin/linuxctl edit mcpd config sudo --config-path /etc/mcpd/configs --no-reload
```

Merge this grant into the caller's entry in `mcp-sudo.yaml`. It permits `id --user` as the caller.

```yaml
users:
  nobody:
    privileged:
      tools:
        system/execute:
          executables:
            /usr/bin/id:
              args: [["--user"]]
```

Apply the saved change with a token that already has [the reload grant](../../../configuration/mcp-sudo#applying-config-changes-daemonreload-config). Then switch back to the caller's token.

```bash
linuxctl reload daemon
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
Reloaded /etc/mcpd/configs/daemon.yaml, /etc/mcpd/configs/users.yaml and /etc/mcpd/configs/mcp-sudo.yaml.
Changes:
  grants nobody: + system/execute (no root)
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"Reloaded /etc/mcpd/configs/daemon.yaml, /etc/mcpd/configs/users.yaml and /etc/mcpd/configs/mcp-sudo.yaml.\nChanges:\n  grants nobody: + system/execute (no root)\n"
```

</TabItem>
</Tabs>

```bash
linuxctl execute command /usr/bin/id -o json -- --user
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
exit_code: 0
stderr: ''
stderr_truncated: false
stdout: '65534

  '
stdout_truncated: false
timed_out: false
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "exit_code": 0,
  "stderr": "",
  "stderr_truncated": false,
  "stdout": "65534\n",
  "stdout_truncated": false,
  "timed_out": false
}
```

</TabItem>
</Tabs>

```bash
linuxctl execute command /usr/bin/id -- '--user '
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
argument list does not match any allowed sequence in mcp-sudo.yaml
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"argument list does not match any allowed sequence in mcp-sudo.yaml\n"
```

</TabItem>
</Tabs>

```bash
linuxctl execute command /usr/bin/id --privileged true -- --user
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
system/execute executable is not authorized in mcp-sudo.yaml
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"system/execute executable is not authorized in mcp-sudo.yaml\n"
```

</TabItem>
</Tabs>

Each inner array is a complete invocation. The path, argument count, order and literal values must match. A quoted `*` remains a literal argument and has no wildcard meaning in a grant. An omitted or empty outer `args` list is invalid. An inner empty list, `args: [[]]`, permits exactly zero arguments for a command that supports that form. For a root grant, set `allowed: true` and request elevation with `--privileged true`.

The current implementation accepts a fixed set of commands. `/usr/bin/id` with no arguments or `--user`, `/usr/bin/lsblk --json`, and `/usr/sbin/nft -j list ruleset` can be granted with or without elevation. `/usr/bin/ls -l /var/log` and `/usr/bin/printf` with the documented format and one string argument can be granted only without elevation. The executable and its directories must be controlled by root. In a container, the same executable path must be present in both the daemon's and the worker's filesystem views.

MCPd checks the complete request before assigning it to a worker, which starts the program directly. Each process has a five-second deadline and a 64 KiB limit per output stream. The response includes `exit_code`, `stdout`, `stderr`, and flags for truncation or timeout. A process that runs and exits with a nonzero code still returns those result fields.

For Elasticsearch and other HTTP APIs, see [Check Elasticsearch cluster health](../network/curl#check-elasticsearch-cluster-health).

### Pass JSON as one argument

Add this rule to the caller's `executables` map. The double-quoted YAML format string decodes to `%s` followed by a newline. The JSON is the second argument.

```yaml
/usr/bin/printf:
  args: [["%s\n", '{"service":"my app"}']]
```

In Bash or Zsh, use the same format string and JSON bytes in the command.

```bash
linuxctl execute command /usr/bin/printf -- $'%s\n' '{"service":"my app"}'
```

Recorded on an Ubuntu VPS. The command returned an exit code of zero and printed the JSON argument on one line.

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
exit_code: 0
stderr: ''
stderr_truncated: false
stdout: '{"service":"my app"}

  '
stdout_truncated: false
timed_out: false
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "exit_code": 0,
  "stderr": "",
  "stderr_truncated": false,
  "stdout": "{\"service\":\"my app\"}\n",
  "stdout_truncated": false,
  "timed_out": false
}
```

</TabItem>
</Tabs>
