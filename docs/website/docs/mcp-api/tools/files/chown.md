import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Chown

**Tool Name**: `files/chown`

Change a file's or directory's owner, group, or both.

Running the same change again has the same effect. To change permissions, use `files/chmod`, to check the result `files/list`. Never follows symbolic links: a path containing a symlink in any component is refused, and recursive changes skip symlinks and report them.

Changing the owner requires `privileged: true` (a grant, and a `paths:` entry for root). `owner` is `user`, `user:group`, `:group` or `user:` (the user's login group), with names or numeric ids; names are looked up in the host's /etc/passwd and /etc/group and an unknown one fails (`no such user`).

Returns `PATH: old -> new` as owner:group, or `unchanged`; a recursive run prints one line per changed entry then a summary with skipped symlinks and per-entry errors, and is not atomic.

**Symlinks are never followed** - same guarantee as [`files/chmod`](./chmod): the path is walked component by component with `openat(O_PATH|O_NOFOLLOW)`, any symlink in it is refused, and ownership changes on exactly the verified object (`fchownat(fd, "", AT_EMPTY_PATH)`). With `recursive`, symlinks inside the tree are skipped and reported.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `owner` | string | yes | user, user:group, :group, or user: (the user's login group); names or numeric ids |
| `path` | string | yes | Absolute path |
| `privileged` | boolean | no | Run as root - required to change ownership. Needs a grant for this tool in mcp-sudo.yaml and a `paths:` entry covering the path |
| `recursive` | boolean | no | Also apply to everything below a directory (symlinks are skipped, never followed) |

## Usage

<span id="example" />

### Apply the change recursively

```bash
linuxctl chown files /tmp/chown-demo/site nobody:nogroup --recursive true --privileged true
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
/tmp/chown-demo/site: root:root -> nobody:nogroup
/tmp/chown-demo/site/app.css: root:root -> nobody:nogroup
/tmp/chown-demo/site/index.html: root:root -> nobody:nogroup
changed 3, unchanged 0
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
        "text": "/tmp/chown-demo/site: root:root -> nobody:nogroup\n/tmp/chown-demo/site/app.css: root:root -> nobody:nogroup\n/tmp/chown-demo/site/index.html: root:root -> nobody:nogroup\nchanged 3, unchanged 0\n"
      }
    ]
  }
}
```

</TabItem>
</Tabs>

### Change only the group

```bash
linuxctl chown files /tmp/chown-demo/site/index.html :root --privileged true
```

<Tabs>
<TabItem value="text" label="Text" default>

```text
/tmp/chown-demo/site/index.html: nobody:nogroup -> nobody:root

$ linuxctl get files list /tmp/chown-demo/site --privileged true
total 8
-rw-r--r-- 1 nobody nogroup 1 Sep 23 23:42 app.css
-rw-r--r-- 1 nobody root    5 Sep 23 23:44 index.html
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"/tmp/chown-demo/site/index.html: nobody:nogroup -> nobody:root\n\n$ linuxctl get files list /tmp/chown-demo/site --privileged true\ntotal 8\n-rw-r--r-- 1 nobody nogroup 1 Sep 23 23:42 app.css\n-rw-r--r-- 1 nobody root    5 Sep 23 23:44 index.html\n"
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
  -d '{"jsonrpc": "2.0", "id": "1", "method": "tools/call", "params": {"name": "files/chown", "arguments": {"path": "/tmp/chown-demo/site", "owner": "nobody:nogroup", "recursive": true, "privileged": true}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
/tmp/chown-demo/site: root:root -> nobody:nogroup
/tmp/chown-demo/site/app.css: root:root -> nobody:nogroup
/tmp/chown-demo/site/index.html: root:root -> nobody:nogroup
changed 3, unchanged 0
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
        "text": "/tmp/chown-demo/site: root:root -> nobody:nogroup\n/tmp/chown-demo/site/app.css: root:root -> nobody:nogroup\n/tmp/chown-demo/site/index.html: root:root -> nobody:nogroup\nchanged 3, unchanged 0\n"
      }
    ]
  }
}
```

</TabItem>
</Tabs>
