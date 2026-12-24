import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Manage

**Tool Name**: `cron/manage`

Read or replace a crontab, or to find accounts with a crontab. A crontab contains commands that cron runs on a schedule.

Omit `content` to read your crontab. With `privileged: true` and no `user`, the tool lists accounts with a crontab that you have permission to view.

To replace a crontab, provide the full text in `content`. An empty string clears it. The limit is 64 KiB, and the tool adds a final newline if needed. If `crontab` rejects the text, the old file stays in place.

For systemd timers use [`timers/list`](../timers/list). Needs the `crontab` command on the host; inside a container a call sees the container's own crontabs.

:::danger[Writing a crontab schedules commands as that user]
The job outlives the session and the revocation of the token. Every write is audit-logged (size, lines, hash, never the content). Read the [crontab risks](../../../configuration/permissions-and-risks#crontabs) before you grant `edit` on any account.
:::

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `content` | string | no | The complete new crontab; present = write (empty string clears it), absent = read. Standard crontab syntax: `m h dom mon dow command`, `@daily`, and NAME=value lines |
| `if_match` | string | no | sha256 of the crontab as you read it; the write is refused if it has changed since |
| `output_format` | string | no | 'json' (also yaml/table/wide, which return the same JSON) returns \{user, exists, lines, jobs, bytes, sha256, content\} for a read; default is the raw text |
| `privileged` | boolean | no | Needed to list crontabs or to act on another account (needs a cron/manage grant); ignored for your own crontab |
| `user` | string | no | Account whose crontab to read or replace; default is your own. Another account needs privileged: true and a rule for it |

## Who may do what

| Call | Needs | Worker runs as |
| --- | --- | --- |
| your own crontab, read or write | nothing | you |
| list (`privileged: true`, no `user`) | `allowed: true`; the table shows only accounts you may `view` | root (reads the spool) |
| another account, read | `privileged: true` and `users: {name: {view: true}}` | root, which starts `crontab` as that account |
| another account, write | `privileged: true` and `users: {name: {edit: true}}` | same |

Rules name accounts one by one; there are no wildcards. `edit` implies `view`. `root`'s crontab can be viewed but never edited (an `edit` rule for root is refused when the config loads). `/etc/cron.allow` and `/etc/cron.deny` still apply to the target account. Grant syntax: [mcp-sudo.yaml](../../../configuration/mcp-sudo).

```yaml
users:
  ops:
    privileged:
      tools:
        cron/manage:
          allowed: true
          users:
            root: {view: true}
            test_user: {view: true, edit: true}
```

## Usage

<span id="example" />

For CLI examples such as `describe crontabs <user>` and `edit crontabs`, see the [crontab command reference](../../../linuxctl/command-reference#crontabs).

The same data is available as the [`crontab://{user}/{view}`](../../resource-templates/Crontab) resource template, under the same rules.

### Check an account without a crontab

```bash
linuxctl get crontabs
```

For an account with no crontab, the command succeeds and leaves stdout empty. It prints `No crontab for the current account.` on stderr. In a script, use `linuxctl get crontabs -o json` and check `exists` to distinguish a missing crontab from a present one with zero jobs.

Your own crontab needs no grant (output from an Ubuntu 24.04 VPS, as `fr-test`):

```bash
linuxctl update crontabs --content "$(cat mycron.txt)"
```
<Tabs>
<TabItem value="text" label="Text" default>

```text
Crontab of fr-test replaced: 4 lines, sha256 9703f4a065f38cb417e1cf8040dc24eb25332c0f919155869e2f2fc894e6bb77 (was e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855)
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"Crontab of fr-test replaced: 4 lines, sha256 9703f4a065f38cb417e1cf8040dc24eb25332c0f919155869e2f2fc894e6bb77 (was e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855)\n"
```

</TabItem>
</Tabs>
`e3b0c442...` is the hash of an empty crontab, so this account had none before.

```bash
linuxctl get crontabs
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

```bash
linuxctl get crontabs --output json
```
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
content: '# nightly backup

  MAILTO=ops@example.com

  30 2 * * * /usr/local/bin/backup.sh

  */15 * * * * /usr/local/bin/healthcheck.sh

  '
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
  "sha256": "9703f4a065f38cb417e1cf8040dc24eb25332c0f919155869e2f2fc894e6bb77",
  "content": "# nightly backup\nMAILTO=ops@example.com\n30 2 * * * /usr/local/bin/backup.sh\n*/15 * * * * /usr/local/bin/healthcheck.sh\n"
}
```

</TabItem>
</Tabs>
`jobs` counts the lines cron runs: not comments, not `NAME=value` lines.

`--output table` and `--output wide` print the same fields one per line, `--output yaml` as YAML (output from the same host, as `fr-test`):

```bash
linuxctl get crontabs --output table
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
USER      fr-test
EXISTS    true
LINES     4
JOBS      2
BYTES     119
SHA256    9703f4a065f38cb417e1cf8040dc24eb25332c0f919155869e2f2fc894e6bb77
CONTENT   # nightly backup
MAILTO=ops@example.com
30 2 * * * /usr/local/bin/backup.sh
*/15 * * * * /usr/local/bin/healthcheck.sh
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"USER      fr-test\nEXISTS    true\nLINES     4\nJOBS      2\nBYTES     119\nSHA256    9703f4a065f38cb417e1cf8040dc24eb25332c0f919155869e2f2fc894e6bb77\nCONTENT   # nightly backup\nMAILTO=ops@example.com\n30 2 * * * /usr/local/bin/backup.sh\n*/15 * * * * /usr/local/bin/healthcheck.sh\n"
```

</TabItem>
</Tabs>

```bash
linuxctl get crontabs --output yaml
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
user: fr-test
exists: true
lines: 4
jobs: 2
bytes: 119
sha256: 9703f4a065f38cb417e1cf8040dc24eb25332c0f919155869e2f2fc894e6bb77
content: |
    # nightly backup
    MAILTO=ops@example.com
    30 2 * * * /usr/local/bin/backup.sh
    */15 * * * * /usr/local/bin/healthcheck.sh
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"user: fr-test\nexists: true\nlines: 4\njobs: 2\nbytes: 119\nsha256: 9703f4a065f38cb417e1cf8040dc24eb25332c0f919155869e2f2fc894e6bb77\ncontent: |\n    # nightly backup\n    MAILTO=ops@example.com\n    30 2 * * * /usr/local/bin/backup.sh\n    */15 * * * * /usr/local/bin/healthcheck.sh\n"
```

</TabItem>
</Tabs>

A write with a stale `if_match` is refused and nothing changes:
```bash
linuxctl update crontabs --content "# other" --if_match 0000000000000000000000000000000000000000000000000000000000000000
```
<Tabs>
<TabItem value="text" label="Text" default>

```text
the crontab changed since you read it (its sha256 is now 9703f4a065f38cb417e1cf8040dc24eb25332c0f919155869e2f2fc894e6bb77, you passed 0) - read it again
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"the crontab changed since you read it (its sha256 is now 9703f4a065f38cb417e1cf8040dc24eb25332c0f919155869e2f2fc894e6bb77, you passed 0) - read it again\n"
```

</TabItem>
</Tabs>

`linuxctl edit crontabs` works like `crontab -e`, in your `$VISUAL`, `$EDITOR` or `vi` (arguments are allowed: `EDITOR="code --wait"`). It reads the crontab and its hash, opens a private copy (mode 0600), and writes back only if you changed it:

```bash
EDITOR=vim linuxctl edit crontabs            # added one line, saved
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
Crontab of fr-test replaced: 3 lines, sha256 38e324f76ed654e162931ee1134501b30b8541e0e722031301e08e70e2a12173 (was bae7af7f9180bd04a29ad9a3ce2a2700389bb803accc3dcd804f624c91e90a4f)
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"Crontab of fr-test replaced: 3 lines, sha256 38e324f76ed654e162931ee1134501b30b8541e0e722031301e08e70e2a12173 (was bae7af7f9180bd04a29ad9a3ce2a2700389bb803accc3dcd804f624c91e90a4f)\n"
```

</TabItem>
</Tabs>

```bash
EDITOR=vim linuxctl edit crontabs            # closed without changes
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
No changes to the crontab of fr-test.
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"No changes to the crontab of fr-test.\n"
```

</TabItem>
</Tabs>

```bash
EDITOR=vim linuxctl edit crontabs            # someone else changed it while the editor was open
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
the crontab changed since you read it (its sha256 is now c35594bcd30d33a8c7b5b77c26186d6e3103b2f6ee4586449f4b51bab0208b91, you passed 38e324f76ed654e162931ee1134501b30b8541e0e722031301e08e70e2a12173) - read it again
Your edit was not saved; it is kept in /tmp/crontab-1234.txt (read the crontab again, merge, and update).
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"the crontab changed since you read it (its sha256 is now c35594bcd30d33a8c7b5b77c26186d6e3103b2f6ee4586449f4b51bab0208b91, you passed 38e324f76ed654e162931ee1134501b30b8541e0e722031301e08e70e2a12173) - read it again\nYour edit was not saved; it is kept in /tmp/crontab-1234.txt (read the crontab again, merge, and update).\n"
```

</TabItem>
</Tabs>

For another account add the name and `--privileged true`: `linuxctl edit crontabs test_user --privileged true`.

Another account's crontab, as a user whose `cron/manage` grant has `testuser: {view, edit}`, `unpriviliged: {view}` and `root: {view}`:
```bash
linuxctl get crontabs --privileged true          # accounts with a crontab that you may view
```
<Tabs>
<TabItem value="text" label="Text" default>

```text
USER             LINES  MODIFIED
testuser         2      2026-10-03T13:08:22Z
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"USER             LINES  MODIFIED\ntestuser         2      2026-10-03T13:08:22Z\n"
```

</TabItem>
</Tabs>
```bash
linuxctl update crontabs testuser --privileged true --content "$(cat testuser.cron)"
```
<Tabs>
<TabItem value="text" label="Text" default>

```text
Crontab of testuser replaced: 2 lines, sha256 c81476659b4f3988d850cb8ed1d4e3cd8b0fd8f3f136604b50eb2fb5ffee3bbb (was 0a12fac05663da5bf57a142703afa5b3249857f837a3cdbd64d0dcdb4b0117e3)
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"Crontab of testuser replaced: 2 lines, sha256 c81476659b4f3988d850cb8ed1d4e3cd8b0fd8f3f136604b50eb2fb5ffee3bbb (was 0a12fac05663da5bf57a142703afa5b3249857f837a3cdbd64d0dcdb4b0117e3)\n"
```

</TabItem>
</Tabs>

What is refused, and what the message says:
```bash
linuxctl update crontabs root --privileged true --content "* * * * * /bin/true"
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
user privileged may not edit root's crontab: the cron/manage grant gives root view only
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"user privileged may not edit root's crontab: the cron/manage grant gives root view only\n"
```

</TabItem>
</Tabs>

```bash
linuxctl update crontabs unpriviliged --privileged true --content "* * * * * /bin/true"
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
user privileged may not edit unpriviliged's crontab: the cron/manage grant gives unpriviliged view only
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"user privileged may not edit unpriviliged's crontab: the cron/manage grant gives unpriviliged view only\n"
```

</TabItem>
</Tabs>

```bash
linuxctl get crontabs testuser          # another account without --privileged true
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
another account's crontab needs privileged: true and a rule for testuser in your cron/manage grant (users: {testuser: {view: true}})
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"another account's crontab needs privileged: true and a rule for testuser in your cron/manage grant (users: {testuser: {view: true}})\n"
```

</TabItem>
</Tabs>

```bash
linuxctl get crontabs root --privileged true      # as a user with no rule for root
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
user testuser is not authorized to run cron/manage on another account: it needs `allowed: true` and a users: rule for root in your grant in mcp-sudo.yaml
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"user testuser is not authorized to run cron/manage on another account: it needs `allowed: true` and a users: rule for root in your grant in mcp-sudo.yaml\n"
```

</TabItem>
</Tabs>

### Call the tool through MCP

Send the following request through an open MCP session.

Open the SSE stream and POST to the endpoint it announces (see the [MCP API overview](../../overview)), with:

```json
{"jsonrpc": "2.0", "id": "1", "method": "tools/call",
 "params": {"name": "cron/manage", "arguments": {"user": "test_user", "privileged": true,
            "content": "*/5 * * * * /usr/local/bin/backup.sh\n", "if_match": "<sha256 you read>"}}}
```
