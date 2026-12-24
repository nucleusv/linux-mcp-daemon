import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Crontab

**URI Template**: `crontab://{user}/{view}`

Read a user’s crontab or check its metadata. Use `crontab://<user>/text` for the text returned by `crontab -l`, or `crontab://<user>/info` for JSON with `user`, `exists`, `lines`, `jobs`, `bytes`, and `sha256`. The default view is `text`. To write a crontab, use [cron/manage](../tools/cron/manage.md).

The same rules govern this resource and `cron/manage`. The caller can read their own crontab under their Linux account. For another account, grant `view: true` for that account in the [`cron/manage` grant](../../configuration/mcp-sudo). Treat read access as sensitive because job commands can contain credentials.

## Arguments

Substitute the values below and pass the completed URI as the string argument `uri` to `resources/read`.

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `user` | string | yes | Linux account whose crontab to read. Other accounts require a matching `cron/manage` view grant. |
| `view` | string | yes | `text` for the crontab contents or `info` for metadata. |

<span id="example" />

## Usage

```bash
linuxctl resource crontab://fr-test/info
```

Output (Ubuntu 24.04 VPS):

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
user: fr-test
exists: true
lines: 4
jobs: 2
bytes: 119
sha256: 9703f4a065f38cb417e1cf8040dc24eb25332c0f919155869e2f2fc894e6bb77
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "user": "fr-test",
  "exists": true,
  "lines": 4,
  "jobs": 2,
  "bytes": 119,
  "sha256": "9703f4a065f38cb417e1cf8040dc24eb25332c0f919155869e2f2fc894e6bb77"
}
```

</TabItem>
</Tabs>

```bash
linuxctl resource crontab://fr-test/text
```
<Tabs>
<TabItem value="text" label="Text" default>

```text
# nightly backup
MAILTO=ops@example.com
30 2 * * * /usr/local/bin/backup.sh
*/15 * * * * /usr/local/bin/healthcheck.sh
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"# nightly backup\nMAILTO=ops@example.com\n30 2 * * * /usr/local/bin/backup.sh\n*/15 * * * * /usr/local/bin/healthcheck.sh\n"
```

</TabItem>
</Tabs>

### Read the resource through MCP

Send the following request through an open MCP session.

```json
{"jsonrpc": "2.0", "id": "1", "method": "resources/read", "params": {"uri": "crontab://fr-test/info"}}
```
