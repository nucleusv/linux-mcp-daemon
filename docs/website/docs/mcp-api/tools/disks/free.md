import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Free

**Tool Name**: `disks/free`

Check the free space on the filesystem that contains an absolute `path`. The tool reports one filesystem per call. Use `disks/mounts` to find mount points, or `disks/usage` to see how much space a directory uses.

| JSON field | Meaning |
|---|---|
| `total_bytes` | Filesystem size in bytes |
| `used_bytes` | Bytes in use, excluding all free blocks |
| `free_bytes` | Free bytes available to ordinary users |
| `use_percent` | Used bytes divided by used plus available bytes, expressed as a percentage |

When a filesystem reserves free blocks, they do not count as used or as available to ordinary users. The percentage keeps its fractional precision.

Set `human_readable: true` for sizes in units such as GiB. With JSON output it adds readable sizes alongside the raw byte counts. Set `inodes: true` for inode counts. JSON returns path, total_inodes, used_inodes, free_inodes and use_percent.

Use `privileged: true` only if your account cannot inspect the path and your grant covers it.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `path` | string | yes | Absolute path to check |
| `human_readable` | boolean | no | Sizes like 53.2 GiB (df -h); default is bytes |
| `inodes` | boolean | no | Report inode counts instead of block usage (-i); supports JSON counts and percent |
| `output_format` | string | no | Use json for structured output (yaml, table and wide return the same JSON); default is text |
| `privileged` | boolean | no | Run as root. Needs a grant for this tool in mcp-sudo.yaml and a `paths:` entry covering the path, otherwise refused |

## Usage

### Check inode usage

If creating a file fails even though space is available, check how many inodes remain on the filesystem that contains the path.

```bash
linuxctl get disks free /var --inodes true -o json
```

Example response

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
path: /var
total_inodes: 16384
used_inodes: 12288
free_inodes: 4096
use_percent: 75
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "path": "/var",
  "total_inodes": 16384,
  "used_inodes": 12288,
  "free_inodes": 4096,
  "use_percent": 75
}
```

</TabItem>
</Tabs>

In this example, 25% of the inodes are still free. If `free_inodes` reaches zero, the filesystem can run out of inodes while it still has free bytes.

```bash
linuxctl get disks free /
```

Output (Ubuntu 24.04 VPS, 2 GB RAM):

<Tabs>
<TabItem value="text" label="Text" default>

```text
Filesystem space on /
Total:     57078390784
Used:      12853035008 (22.5%)
Available: 44225355776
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
        "text": "Filesystem space on /\nTotal:     57078390784\nUsed:      12853035008 (22.5%)\nAvailable: 44225355776\n"
      }
    ]
  }
}
```

</TabItem>
</Tabs>

### Use human-readable sizes

```bash
linuxctl get disks free / --human_readable true
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
Filesystem space on /
Total:     53.2 GiB
Used:      12.0 GiB (22.5%)
Available: 41.2 GiB
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"Filesystem space on /\nTotal:     53.2 GiB\nUsed:      12.0 GiB (22.5%)\nAvailable: 41.2 GiB\n"
```

</TabItem>
</Tabs>

### Read human-readable sizes as JSON

```bash
linuxctl get disks free / --human_readable true -o json
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
free_bytes: 44225351680
free_human: 41.2 GiB
path: /
total_bytes: 57078390784
total_human: 53.2 GiB
use_percent: 22.51822261885301
used_bytes: 12853039104
used_human: 12.0 GiB
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "free_bytes": 44225351680,
  "free_human": "41.2 GiB",
  "path": "/",
  "total_bytes": 57078390784,
  "total_human": "53.2 GiB",
  "use_percent": 22.51822261885301,
  "used_bytes": 12853039104,
  "used_human": "12.0 GiB"
}
```

</TabItem>
</Tabs>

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
  -d '{"jsonrpc": "2.0", "id": "1", "method": "tools/call", "params": {"name": "disks/free", "arguments": {"path": "/"}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
Filesystem space on /
Total:     57078390784
Used:      12853035008 (22.5%)
Available: 44225355776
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
        "text": "Filesystem space on /\nTotal:     57078390784\nUsed:      12853035008 (22.5%)\nAvailable: 44225355776\n"
      }
    ]
  }
}
```

</TabItem>
</Tabs>
