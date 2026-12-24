import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Process File Descriptor Usage

**URI Template**: `process://{pid}/fd-usage`

Use the PID of the process that is running out of file descriptors.

The result contains `pid`, `open_fd_count`, `nofile_soft` and `nofile_hard`. The limits are strings, such as `"1024"` or `"unlimited"`. The count includes sockets and pipes. Descriptor names and targets are omitted. The count can change while the process runs.

For a systemd service, use its worker PID or look up the main PID with `systemctl show --property=MainPID --value nginx.service`. These limits belong to the running PID. Running `ulimit -n` in a shell shows that shell's limit.

The worker must be able to read the PID's descriptor directory and limits in procfs. An exited process or a denied read returns an error. Existing process resource grants control elevated reads.

To read the same data over MCP, call `resources/read` with `{"uri":"process://789106/fd-usage"}`.

## Arguments

Substitute the values below and pass the completed URI as the string argument `uri` to `resources/read`.

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `pid` | integer | yes | Positive PID of the process to inspect. |

## Usage

```bash
linuxctl get processes fd-usage 789106
```

Output for a test process on an Ubuntu VPS. This process had four open descriptors and a soft limit of 1,024. Substitute the PID of your process.

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
pid: 789106
open_fd_count: 4
nofile_soft: '1024'
nofile_hard: '4096'
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "pid": 789106,
  "open_fd_count": 4,
  "nofile_soft": "1024",
  "nofile_hard": "4096"
}
```

</TabItem>
</Tabs>
