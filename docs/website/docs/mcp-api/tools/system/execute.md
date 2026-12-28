import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Execute

**Tool Name**: `system/execute`

Run a supported command by specifying its full path and arguments. [Match a changing argument with a regex](#match-one-argument-with-a-regular-expression) in the grant. The call returns the exit code, standard output and standard error. It uses the Linux account associated with the MCP token by default.

Everything after `--` is passed as an argument to the program. Quote an argument that contains spaces or JSON.

For a direct MCP call, set `name` to `system/execute` in `tools/call` and pass the corresponding object as `arguments`.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `path` | string | yes | Absolute executable path from the caller's grant. |
| `args` | array of strings | yes | Send each argument as a separate string in the order of one granted sequence. Send `[]` for zero arguments when the grant allows that invocation. |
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

Each inner array in a grant is one complete argument sequence. The path, argument count, order and literal values must match. A quoted `*` remains a literal argument and has no wildcard meaning in a grant. An omitted or empty outer `args` list is invalid. An inner empty list, `args: [[]]`, permits exactly zero arguments for a command that supports that form. For a root grant, set `allowed: true` and request elevation with `--privileged true`.

The current implementation accepts a fixed set of commands. `/usr/bin/id` with no arguments or `--user`, `/usr/bin/lsblk --json`, and `/usr/sbin/nft -j list ruleset` can be granted with or without elevation. `/usr/bin/ls -l /var/log` and `/usr/bin/printf` with the documented format and one string argument can be granted only without elevation. The executable and its directories must be controlled by root. In a container, the same executable path must be present in both the daemon's and the worker's filesystem views.

MCPd checks the complete request before assigning it to a worker, which starts the program directly. Each process has a five-second deadline and a 64 KiB limit per output stream. The response includes `exit_code`, `stdout`, `stderr`, and flags for truncation or timeout. A process that runs and exits with a nonzero code still returns those result fields.

For Elasticsearch and other HTTP APIs, see [Check Elasticsearch cluster health](../network/curl#check-elasticsearch-cluster-health).

### Match one argument with a regular expression

Starting with MCPd 0.7.1, use a `regex` object for a value that changes from one call to the next. Keep the executable path and fixed flags literal. The caller still sends an array of strings.

For example, add these two sequences under the caller's `executables`. The first permits a job number or a lowercase task name. The second permits the literal word `ready`.

```yaml
/usr/bin/printf:
  args:
    - ["%s\n", {regex: 'job-[0-9]+|task-[a-z]+'}]
    - ["%s\n", "ready"]
```

The same grant in block form looks like this. Each outer dash starts a separate invocation. Each inner dash adds one argument to that invocation.

```yaml
/usr/bin/printf:
  args:
    - - "%s\n"
      - regex: 'job-[0-9]+|task-[a-z]+'
    - - "%s\n"
      - "ready"
```

MCPd compiles each expression when it loads `mcp-sudo.yaml`. A typo such as `regexp:`, a missing pattern or an invalid expression prevents the new configuration from loading. Check the reload result before trying the new grant. Keep a copy of the previous grants if you plan to roll back to 0.7.0. That version only understands literal strings.

#### How the matcher reads each position

- **One complete sequence must match.** The number and order of arguments matter. A match in one sequence cannot fill a missing position in another.
- **A pattern covers one whole argument.** `job-[0-9]+` matches `job-42`. Both `xjob-42` and `job-42.extra` fail. You can omit anchors, including around alternatives.
- **Use a string for an exact value.** `'*'` matches one asterisk. `'regex: job-.*'` is also a literal. Use a YAML mapping such as `{regex: 'job-[0-9]+'}` for a pattern.
- **Quote patterns with single quotes in YAML.** `'\.'` passes a backslash and a dot to the regex engine. In double quotes write `"\\."` instead. The caller passes a plain dot.
- **Use Go regular expressions.** See the [Go syntax reference](https://pkg.go.dev/regexp/syntax). `[0-9]+` requires one or more digits. `(dev|test)` permits either name. `(?i)` enables case-insensitive matching. Lookaround and backreferences are unsupported.
- **Keep the built-in command limits.** A pattern can narrow a supported invocation. It cannot authorize a new executable, add flags to a command or grant elevation. For `printf` the format stays `"%s\n"` and the value is limited to 8,192 bytes with no NUL. The worker passes the arguments directly to the program.

#### Use patterns in two positions

This grant checks both positions. The first pattern matches the single format that MCPd accepts for `printf`. The second matches a database name and a three-digit job number in **one** argument. Keep the fixed format literal in a normal grant to make it easier to read.

```yaml
/usr/bin/printf:
  args:
    - - regex: '%s\n'
      - regex: 'shop_(dev|test) job-[0-9]{3}'
```

| Arguments after the executable (JSON) | Decision |
| --- | --- |
| `["%s\n", "shop_dev job-042"]` | Allow |
| `["%s\n", "shop_test job-139"]` | Allow |
| `["%s\n", "shop_prod job-042"]` | Deny the database name. |
| `["%s\n", "shop_dev", "job-042"]` | Deny the extra position. |
| `["shop_dev job-042", "%s\n"]` | Deny the reversed arguments. |

### Check a matching value

Use the first grant in this section, which allows job IDs, task names and the literal `ready`. This example ran on a Linux VPS. The caller passes `job-42` in the second position after `--`.

```bash
linuxctl execute command /usr/bin/printf -o json -- $'%s\n' job-42
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the recorded JSON response.

```text
exit_code: 0
stderr: ''
stderr_truncated: false
stdout: 'job-42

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
  "stdout": "job-42\n",
  "stdout_truncated": false,
  "timed_out": false
}
```

</TabItem>
</Tabs>

### Check a refusal

The extra `x` prevents a full match. MCPd rejects the call before starting the command.

```bash
linuxctl execute command /usr/bin/printf -o json -- $'%s\n' xjob-42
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

### Test SQL and file names as strings

These rules let you test SQL and path patterns with `printf`. The program prints the string without opening a database or file. MCPd 0.7.1 does not run `psql` through `system/execute`.

```yaml
/usr/bin/printf:
  args:
    - ["%s\n", {regex: 'SELECT \* FROM [a-z_][a-z0-9_]*;'}]
    - ["%s\n", {regex: '/run/lab/[0-9]{3}\.sql'}]
```

| Argument | Result | Reason |
| --- | --- | --- |
| `SELECT * FROM orders;` | Allow | `\*` matches the literal star. The caller sends `*`. |
| `SELECT * FROM orders; SELECT 1;` | Deny | The second statement extends past the match. |
| `/run/lab/001.sql` | Allow | The filename has three digits and a literal dot. |
| `/run/lab/../001.sql` | Deny | The pattern requires the digits immediately after `lab/`. |

A path match checks the spelling of an argument. It does not inspect file contents or follow symbolic links. Use database permissions to control access to tables.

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
