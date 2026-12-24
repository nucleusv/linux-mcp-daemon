import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Volumes

**Tool Name**: `docker/volumes`

Find Docker volumes and see which containers mount them. The result includes the driver and mount path on the host, and lists both running and stopped containers.

This tool only lists volumes. `pattern` is a glob on the volume name.

Text is a block per volume; `output_format: json` (also yaml/table/wide) returns an array of objects (name, driver, mountpoint, created, scope, labels, options, in_use_by), `[]` when empty. `docker/prune` with target `volumes` removes anonymous unused volumes only.

For one volume's details use the `docker-volume://<name>/inspect` resource, for containers `docker/containers`. Always runs as root: no `privileged` argument, refused unless the grant has `allowed: true`.

`In use by` is computed from the container list, so it names containers whether they are running or stopped - a stopped container still holds its volume. An empty list means no container mounts it, which is the closest thing to "safe to delete" this tool will tell you; deleting it is still someone else's job.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `output_format` | string | no | Use json for structured output (yaml, table and wide return the same JSON); default is text |
| `pattern` | string | no | Only volumes whose name matches this glob |

## Usage

<span id="example" />

```bash
linuxctl get docker volumes
```

Output (Docker-in-Docker test host):

<Tabs>
<TabItem value="text" label="Text" default>

```text
app-data
  Driver: local | Scope: local
  Mountpoint: /var/lib/docker/volumes/app-data/_data
  In use by: web-1

Hint: For one volume's options and labels, read docker-volume://<name>/inspect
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
        "text": "app-data\n  Driver: local | Scope: local\n  Mountpoint: /var/lib/docker/volumes/app-data/_data\n  In use by: web-1\n\nHint: For one volume's options and labels, read docker-volume://<name>/inspect\n"
      }
    ]
  }
}
```

</TabItem>
</Tabs>

```bash
linuxctl get docker volumes -o json
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
- created: '2026-09-27T10:04:49Z'
  driver: local
  in_use_by:
  - web-1
  labels: null
  mountpoint: /var/lib/docker/volumes/app-data/_data
  name: app-data
  options: null
  scope: local
```

</TabItem>
<TabItem value="json" label="JSON">

```text
[
  {
    "created": "2026-09-27T10:04:49Z",
    "driver": "local",
    "in_use_by": [
      "web-1"
    ],
    "labels": null,
    "mountpoint": "/var/lib/docker/volumes/app-data/_data",
    "name": "app-data",
    "options": null,
    "scope": "local"
  }
]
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
  -d '{"jsonrpc": "2.0", "id": "1", "method": "tools/call", "params": {"name": "docker/volumes", "arguments": {}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
app-data
  Driver: local | Scope: local
  Mountpoint: /var/lib/docker/volumes/app-data/_data
  In use by: web-1

Hint: For one volume's options and labels, read docker-volume://<name>/inspect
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
        "text": "app-data\n  Driver: local | Scope: local\n  Mountpoint: /var/lib/docker/volumes/app-data/_data\n  In use by: web-1\n\nHint: For one volume's options and labels, read docker-volume://<name>/inspect\n"
      }
    ]
  }
}
```

</TabItem>
</Tabs>
