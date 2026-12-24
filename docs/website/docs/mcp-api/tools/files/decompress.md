import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Decompress a Gzip File

**Tool Name**: `files/decompress`

Write the contents of a gzip file to a new file.

Use absolute paths and a destination that does not exist. The source stays in place. Input and output are each limited to 256 MiB. The result gives the destination path and the input and output byte counts. To run as root, grant `files/decompress` for both paths in [`mcp-sudo.yaml`](../../../configuration/mcp-sudo.md).

If the source is `report.tar.gz`, the output is a tar file. Use [Extract a Tar Archive](./archive-extract.md) to extract its files and directories.

To call it over MCP, send `tools/call` with `{"name":"files/decompress","arguments":{"source":"/tmp/app.log.gz","destination":"/tmp/app-copy.log"}}`.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `source` | string | yes | Absolute path to the gzip file. |
| `destination` | string | yes | Absolute path to the new output file. |
| `privileged` | boolean | no | Run as root with a files/decompress grant covering both paths. Defaults to `false`. |

## Usage

After [compressing the sample log](./compress.md#check-a-gzip-round-trip), restore it to a new file.

```bash
linuxctl decompress files "$demo/archive-copy.gz" --destination "$demo/round-trip.log" -o json
```

Linuxctl returned this result on the Ubuntu test VPS. The temporary directory is shown as `/tmp/mcpd-files.demo`.

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
destination: /tmp/mcpd-files.demo/round-trip.log
input_bytes: 95
output_bytes: 70
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "destination": "/tmp/mcpd-files.demo/round-trip.log",
  "input_bytes": 95,
  "output_bytes": 70
}
```

</TabItem>
</Tabs>

A repeat call to the same destination returned this error.

```bash
linuxctl decompress files "$demo/archive-copy.gz" --destination "$demo/round-trip.log" -o json
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
publish destination "/tmp/mcpd-files.demo/round-trip.log": file exists
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"publish destination \"/tmp/mcpd-files.demo/round-trip.log\": file exists\n"
```

</TabItem>
</Tabs>
