import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Docker Volume Inspect

**URI Template**: `docker-volume://{name}/inspect`

Read a Docker volume’s driver, mount path, options, and labels. To find a volume and see which containers use it, use [docker/volumes](../tools/docker/volumes.md).

A read needs two grants in [mcp-sudo.yaml](../../configuration/mcp-sudo.md): the template itself (`docker-volume://{name}/inspect`) and the internal worker it spawns (`docker/inspect`). A volume name is a single identifier, so a slash in it is refused rather than cleaned - the name can never address another Engine API endpoint.

Which container mounts a volume is not in this answer; Docker keeps only a refcount. The `docker/volumes` tool cross-references the container list and reports the names.

## Arguments

Substitute the values below and pass the completed URI as the string argument `uri` to `resources/read`.

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `name` | string | yes | Name of the Docker volume to inspect. |

<span id="example" />

## Usage

Use the `linuxctl` command or send the JSON-RPC example through a legacy SSE session. To open the session and find its POST URL, see [MCP API Overview](../overview#legacy-sse).

<details>
<summary><b>linuxctl</b></summary>

```bash
linuxctl resource docker-volume://app-data/inspect
```

Output (Docker-in-Docker test host):
<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
CreatedAt: '2026-09-27T10:04:49Z'
Driver: local
Labels: null
Mountpoint: /var/lib/docker/volumes/app-data/_data
Name: app-data
Options: null
Scope: local
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "CreatedAt": "2026-09-27T10:04:49Z",
  "Driver": "local",
  "Labels": null,
  "Mountpoint": "/var/lib/docker/volumes/app-data/_data",
  "Name": "app-data",
  "Options": null,
  "Scope": "local"
}
```

</TabItem>
</Tabs>

`Mountpoint` is a path on the Docker host, not inside any container - and for a `local` volume it is readable with the `files/*` tools, which is the usual way to look at what a volume holds without an exec into something that mounts it. A volume created with driver options (an NFS or CIFS mount) reports them in `Options`.

</details>

<details>
<summary><b>curl (raw MCP JSON-RPC)</b></summary>

```bash
curl -N -s --cacert mcpd.crt -H "Authorization: Bearer $MCP_TOKEN" https://localhost:9091/sse &
# server sends: event: endpoint / data: /message?session_id=...

curl -s --cacert mcpd.crt -X POST "https://localhost:9091/message?session_id=<from step 1>" \
  -H "Authorization: Bearer $MCP_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "id": "1", "method": "resources/read", "params": {"uri": "docker-volume://app-data/inspect"}}'
```

Response:
<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
CreatedAt: '2026-09-27T10:04:49Z'
Driver: local
Labels: null
Mountpoint: /var/lib/docker/volumes/app-data/_data
Name: app-data
Options: null
Scope: local
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "jsonrpc": "2.0",
  "id": "1",
  "result": {
    "contents": [
      {
        "mimeType": "application/json",
        "text": "{\n  \"CreatedAt\": \"2026-09-27T10:04:49Z\",\n  \"Driver\": \"local\",\n  \"Labels\": null,\n  \"Mountpoint\": \"/var/lib/docker/volumes/app-data/_data\",\n  \"Name\": \"app-data\",\n  \"Options\": null,\n  \"Scope\": \"local\"\n}",
        "uri": "docker-volume://app-data/inspect"
      }
    ]
  }
}
```

</TabItem>
</Tabs>

</details>
