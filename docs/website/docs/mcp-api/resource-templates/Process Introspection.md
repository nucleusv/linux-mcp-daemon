import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Process Introspection

**URI Template**: `process://{pid}/{target}`

Use a PID and a view to read process information from `/proc`. Choose `environ` to [read every startup variable and its value](#read-all-names-and-values-in-one-request) in a single call. The other views report process status, command arguments, resource limits and open files. Find PIDs with [processes/list](../tools/processes/list.md).

For descriptor counts and NOFILE limits, use [Process File Descriptor Usage](./Process%20File%20Descriptor%20Usage.md). To check startup variables, start with [Process Environment Names](./Process%20Environment%20Names.md) or read [one variable](./Process%20Environment%20Variable.md).

## Arguments

Substitute the values below and pass the completed URI as the string argument `uri` to `resources/read`.

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `pid` | integer | yes | Positive PID of the process to inspect. |
| `target` | string | yes | `status`, `cmdline`, `environ`, `limits`, or `open_files`. See the dedicated templates for descriptor usage and environment names or a single value. |

<span id="example" />

## Usage

The test process on the VPS ran as the worker account with only three startup variables. Replace `22` with your PID. Each command reads one target.

### Read all names and values in one request

```bash
linuxctl resource process://22/environ -o yaml
```

One MCP `resources/read` request with `{"uri":"process://22/environ"}` returns the entire initial environment. It can include credentials. The Text tab shows `-o yaml`. Use `-o json` for JSON.

<Tabs>
<TabItem value="text" label="Text" default>

```text
DEMO_LABEL: example
LANG: C
TZ: UTC
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "DEMO_LABEL": "example",
  "LANG": "C",
  "TZ": "UTC"
}
```

</TabItem>
</Tabs>

### Read the command and its arguments

```bash
linuxctl resource process://22/cmdline -o yaml
```

The array preserves argument boundaries. The second element is the duration passed to `sleep`. The Text tab shows `-o yaml`. Use `-o json` for JSON.

<Tabs>
<TabItem value="text" label="Text" default>

```text
- sleep
- "120"
```

</TabItem>
<TabItem value="json" label="JSON">

```text
[
  "sleep",
  "120"
]
```

</TabItem>
</Tabs>

### Check the process state and parent PID

```bash
linuxctl resource process://22/status
```

The kernel returns plain text. The first eight lines identify the process and its parent. The JSON tab shows the same excerpt encoded as a string with `jq -Rs .`.

<Tabs>
<TabItem value="text" label="Text" default>

```text
Name:	sleep
Umask:	0022
State:	S (sleeping)
Tgid:	22
Ngid:	0
Pid:	22
PPid:	1
TracerPid:	0
```

</TabItem>
<TabItem value="json" label="JSON">

```text
"Name:\tsleep\nUmask:\t0022\nState:\tS (sleeping)\nTgid:\t22\nNgid:\t0\nPid:\t22\nPPid:\t1\nTracerPid:\t0\n"
```

</TabItem>
</Tabs>

### Check the open file limit

```bash
linuxctl resource process://22/limits -o yaml
```

This excerpt shows the `Max open files` entry. Compare the soft limit with current usage in [Process File Descriptor Usage](./Process%20File%20Descriptor%20Usage.md). The Text tab shows `-o yaml`. Use `-o json` for JSON.

<Tabs>
<TabItem value="text" label="Text" default>

```text
- hard: "524288"
  name: Max open files
  soft: "1024"
  units: files
```

</TabItem>
<TabItem value="json" label="JSON">

```text
[
  {
    "hard": "524288",
    "name": "Max open files",
    "soft": "1024",
    "units": "files"
  }
]
```

</TabItem>
</Tabs>

### Identify open file descriptors

```bash
linuxctl resource process://22/open_files -o yaml
```

The test redirected standard input, output and error to `/dev/null`. The three entries show descriptors 0, 1 and 2. The Text tab shows `-o yaml`. Use `-o json` for JSON.

<Tabs>
<TabItem value="text" label="Text" default>

```text
- fd: "0"
  target: /dev/null
- fd: "1"
  target: /dev/null
- fd: "2"
  target: /dev/null
```

</TabItem>
<TabItem value="json" label="JSON">

```text
[
  {
    "fd": "0",
    "target": "/dev/null"
  },
  {
    "fd": "1",
    "target": "/dev/null"
  },
  {
    "fd": "2",
    "target": "/dev/null"
  }
]
```

</TabItem>
</Tabs>
