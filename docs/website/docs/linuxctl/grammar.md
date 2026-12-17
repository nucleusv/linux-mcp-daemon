---
sidebar_label: 'Grammar & Commands'
sidebar_position: 2
---

# Grammar & Commands

## The grammar

```
linuxctl <verb> <group> [target-keyword] [name/args]
```

Use the group to name the kind of object you want to work with, such as `disks`, `files`, or `processes`. Service commands are in the `system` group. For example, use `linuxctl get system services` to list services.

| Verb | Use |
|---|---|
| `get` | Read a list or a single result. Add a name or keyword to select it. |
| `describe` | Read a detailed report for one object. For a process, the report includes its status, command line, and limits. |
| `create`, `update`, `delete` | Change an object when the tool offers that operation. |
| `start`, `stop`, `restart`, `enable`, `disable` | Apply a service action defined by the server. |
| `edit` | Open the current crontab or local daemon configuration in your editor and save the result. |

The client discovers matching tool arguments and service actions from the server's schema. Process reports omit environment variables by default.

## Standalone commands (no `<group>`)

### `ping`
Pings the `mcpd` daemon to verify connectivity and authentication.

### `explain <group>`
Lists every tool, resource, and template `linuxctl` can reach in a group, with the exact verb/keyword to use for each - dynamically generated from the daemon's live schema, not a static help page.

```bash
$ linuxctl explain files
  get list                 -> tool files/list                Lists contents of a directory.
  get                      -> tool files/read                Precision reading of file contents ... (bare - no keyword needed)
  create                   -> tool files/create              Create a new file or replace file contents.
  update                   -> tool files/update              Programmatically edit a file ...
  get find                 -> tool files/find                Search for files in a directory hierarchy.
  get filetype             -> tool files/filetype            Determines a file's MIME type ...
  describe <name>          -> template file:///{path}         Reads any file on the system. ...
```

### `resource <uri>`
Reads the exact contents of an MCP resource directly by URI. Resource URIs always use `scheme://path` syntax, e.g. `os://uname`, `system://hostname`, `file:///etc/hosts` (note the triple slash - an empty authority followed by an absolute path).

### `tool <group>/<command> [--flag val ...]`
Calls a tool directly by its literal name, symmetric with `resource <uri>` - both call the underlying MCP method (`tools/call` vs `resources/read`) directly by its exact identifier, bypassing the verb/group grammar entirely. Also doubles as the pre-redesign flat-syntax escape hatch for anything the verb resolver doesn't yet cover.

```bash
linuxctl tool files/list --path /tmp
```

See [MCP Meta-Group](./mcp-meta-group) for `get mcp-api tools/resources/prompts/info`, and [Daemon User Administration](./mcpd-admin) for the local-only `mcpd` group.

## `<verb> <group> [target-keyword] [args]`

The main grammar. Arguments can be positional or explicit flags:

```bash
linuxctl get files /etc/hosts
linuxctl get files list /var/log --privileged true
```

Append `--output table`, `--output wide`, `--output yaml`, or `--output json` to format the result (this also sets the underlying tool's own `output_format` argument where it has one, since several tools return meaningfully different data in JSON mode, not just a different rendering of the same data).

For the complete list of every group's verbs and keywords with real output, see the [Full Command Reference](./command-reference).
