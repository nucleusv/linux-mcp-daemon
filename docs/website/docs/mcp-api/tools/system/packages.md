import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Packages

**Tool Name**: `system/packages`

List installed packages or check whether the local package indexes offer newer versions. The installed view is the default. It reads the dpkg database on Debian and Ubuntu and the apk database on Alpine. An RPM-based system returns an error.

The whole list is returned with no cap (hundreds of entries), so filter with `name`: an exact name or a glob (`openssh-*`, `*ssl*`). Only packages with status installed are listed.

Text has a header `N packages installed (dpkg)` and a NAME VERSION ARCH table; `output_format: json` returns an array of objects (name, version, architecture), `[]` when none; there are no description or size fields. For OS and kernel version use `system/os-release`.

When `mcpd` runs with `worker.containerized: true`, use `privileged: true` with a matching grant to query the host's installed packages or cached indexes. [Daemon configuration](../../../configuration/daemon.md), [Sudo privileges](../../../configuration/mcp-sudo.md).

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `view` | string | no | `installed` (default) or `upgradable` |
| `name` | string | no | Only packages whose name matches this glob or exact name (e.g. 'openssh-*', '*ssl*', 'curl') |
| `output_format` | string | no | Use json for structured output (yaml, table and wide return the same JSON); default is text |
| `privileged` | boolean | no | Run as root. Needs a grant for this tool in mcp-sudo.yaml, otherwise refused |

## Usage

### Check for available updates

```bash
linuxctl get system packages --view upgradable
```

Output from an Ubuntu 26.04.1 VPS, with the first five package rows shown.

<Tabs>
<TabItem value="text" label="Text" default>

```text
49 packages upgradable (apt, cached metadata)
Oldest local package index: 21267227s old
PACKAGE                      INSTALLED               CANDIDATE                     ARCH   REPOSITORY
apt                          3.2.1ubuntu0.1          3.2.2ubuntu0.1                amd64  resolute-updates
base-files                   14ubuntu6.2             14ubuntu6.3                   amd64  resolute-updates
bpftool                      7.7.0+7.0.0-48.48       7.7.0+7.0.0-56.56             amd64  resolute-updates
dirmngr                      2.4.8-4ubuntu3.1        2.4.8-4ubuntu3.2              amd64  resolute-updates
distro-info                  1.15                    1.15ubuntu0.1                 amd64  resolute-updates
```

</TabItem>
<TabItem value="json" label="JSON">

The JSON tab shows the recorded text encoded with `jq -Rs .`.

```text
"49 packages upgradable (apt, cached metadata)\nOldest local package index: 21267227s old\nPACKAGE                      INSTALLED               CANDIDATE                     ARCH   REPOSITORY\napt                          3.2.1ubuntu0.1          3.2.2ubuntu0.1                amd64  resolute-updates\nbase-files                   14ubuntu6.2             14ubuntu6.3                   amd64  resolute-updates\nbpftool                      7.7.0+7.0.0-48.48       7.7.0+7.0.0-56.56             amd64  resolute-updates\ndirmngr                      2.4.8-4ubuntu3.1        2.4.8-4ubuntu3.2              amd64  resolute-updates\ndistro-info                  1.15                    1.15ubuntu0.1                 amd64  resolute-updates\n"
```

</TabItem>
</Tabs>

APT found a candidate of `3.2.2ubuntu0.1` for the installed `apt` version `3.2.1ubuntu0.1`. The oldest local index was about 246 days old when this output was captured. The table reports candidates from that cache.

The `upgradable` view reads cached APT indexes on Debian and Ubuntu or cached APK indexes on Alpine. It leaves the indexes and installed packages untouched. The result reflects what was available when the local indexes were downloaded. Missing or unreadable indexes return an error. An empty list means the available cache shows no matching updates. [APT list and update](https://manpages.debian.org/bookworm/apt/apt.8.en.html), [APK offline mode](https://man.archlinux.org/man/apk.8.en#GLOBAL_OPTIONS), [APK list](https://man.archlinux.org/man/apk-list.8.en).

Text output lists the package, installed version, candidate version, architecture and repository when reported. The APT repository field shows the candidate's suite label. Alpine may omit the repository. Select JSON with `-o json` to get an object with `manager`, `packages` and, when known, `cache_age_seconds`. APT reports the age of the oldest local package index used for the check.

To check one package, pass its name. For a package family, pass a quoted glob such as `'libcurl*'`.

```bash
linuxctl get system packages --view upgradable --name apt -o json
```

Output from the same VPS.

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
manager: apt
cache_age_seconds: 21267250
packages:
- package: apt
  architecture: amd64
  installed_version: 3.2.1ubuntu0.1
  candidate_version: 3.2.2ubuntu0.1
  repository: resolute-updates
  cache_age_seconds: 21267250
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "manager": "apt",
  "cache_age_seconds": 21267250,
  "packages": [
    {
      "package": "apt",
      "architecture": "amd64",
      "installed_version": "3.2.1ubuntu0.1",
      "candidate_version": "3.2.2ubuntu0.1",
      "repository": "resolute-updates",
      "cache_age_seconds": 21267250
    }
  ]
}
```

</TabItem>
</Tabs>

To call the upgradable view through MCP, use `tools/call` with these parameters.

```json
{"name":"system/packages","arguments":{"view":"upgradable","output_format":"json"}}
```

### List installed packages

```bash
linuxctl get system packages
```

Output (Ubuntu 24.04 VPS, first 25 lines):

<Tabs>
<TabItem value="text" label="Text" default>

```text
756 packages installed (dpkg)
NAME                                   VERSION                                  ARCH
adduser                                3.137ubuntu1                             all
adwaita-icon-theme                     46.0-1                                   all
amd64-microcode                        3.20251202.1ubuntu0.24.04.1              amd64
apparmor                               4.0.0-beta3-0ubuntu3                     amd64
apport                                 2.28.1-0ubuntu3.8                        all
apport-core-dump-handler               2.28.1-0ubuntu3.8                        all
apport-symptoms                        0.25                                     all
appstream                              1.0.2-1build6                            amd64
apt                                    2.7.14build2                             amd64
apt-utils                              2.7.14build2                             amd64
at-spi2-common                         2.52.0-1build1                           all
at-spi2-core                           2.52.0-1build1                           amd64
atop                                   2.10.0-2ubuntu2                          amd64
base-files                             13ubuntu10                               amd64
base-passwd                            3.6.3build1                              amd64
bash                                   5.2.21-2ubuntu4                          amd64
bash-completion                        1:2.11-8                                 all
bc                                     1.07.1-3ubuntu4                          amd64
bcache-tools                           1.0.8-5build1                            amd64
bind9-dnsutils                         1:9.18.39-0ubuntu0.24.04.7               amd64
bind9-host                             1:9.18.39-0ubuntu0.24.04.7               amd64
bind9-libs                             1:9.18.39-0ubuntu0.24.04.7               amd64
bolt                                   0.9.7-1                                  amd64
...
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
        "text": "756 packages installed (dpkg)\nNAME                                   VERSION                                  ARCH\nadduser                                3.137ubuntu1                             all\nadwaita-icon-theme                     46.0-1                                   all\namd64-microcode                        3.20251202.1ubuntu0.24.04.1              amd64\napparmor                               4.0.0-beta3-0ubuntu3                     amd64\napport                                 2.28.1-0ubuntu3.8                        all\napport-core-dump-handler               2.28.1-0ubuntu3.8                        all\napport-symptoms                        0.25                                     all\nappstream                              1.0.2-1build6                            amd64\napt                                    2.7.14build2                             amd64\napt-utils                              2.7.14build2                             amd64\nat-spi2-common                         2.52.0-1build1                           all\nat-spi2-core                           2.52.0-1build1                           amd64\natop                                   2.10.0-2ubuntu2                          amd64\nbase-files                             13ubuntu10                               amd64\nbase-passwd                            3.6.3build1                              amd64\nbash                                   5.2.21-2ubuntu4                          amd64\nbash-completion                        1:2.11-8                                 all\nbc                                     1.07.1-3ubuntu4                          amd64\nbcache-tools                           1.0.8-5build1                            amd64\nbind9-dnsutils                         1:9.18.39-0ubuntu0.24.04.7               amd64\nbind9-host                             1:9.18.39-0ubuntu0.24.04.7               amd64\nbind9-libs                             1:9.18.39-0ubuntu0.24.04.7               amd64\nbolt                                   0.9.7-1                                  amd64\n..."
      }
    ]
  }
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
  -d '{"jsonrpc": "2.0", "id": "1", "method": "tools/call", "params": {"name": "system/packages", "arguments": {}}}'

# 3. The result arrives on the SSE stream opened in step 1
```

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
756 packages installed (dpkg)
NAME                                   VERSION                                  ARCH
adduser                                3.137ubuntu1                             all
adwaita-icon-theme                     46.0-1                                   all
amd64-microcode                        3.20251202.1ubuntu0.24.04.1              amd64
apparmor                               4.0.0-beta3-0ubuntu3                     amd64
apport                                 2.28.1-0ubuntu3.8                        all
apport-core-dump-handler               2.28.1-0ubuntu3.8                        all
apport-symptoms                        0.25                                     all
appstream                              1.0.2-1build6                            amd64
apt                                    2.7.14build2                             amd64
apt-utils                              2.7.14build2                             amd64
at-spi2-common                         2.52.0-1build1                           all
at-spi2-core                           2.52.0-1build1                           amd64
atop                                   2.10.0-2ubuntu2                          amd64
base-files                             13ubuntu10                               amd64
base-passwd                            3.6.3build1                              amd64
bash                                   5.2.21-2ubuntu4                          amd64
bash-completion                        1:2.11-8                                 all
bc                                     1.07.1-3ubuntu4                          amd64
bcache-tools                           1.0.8-5build1                            amd64
bind9-dnsutils                         1:9.18.39-0ubuntu0.24.04.7               amd64
bind9-host                             1:9.18.39-0ubuntu0.24.04.7               amd64
bind9-libs                             1:9.18.39-0ubuntu0.24.04.7               amd64
bolt                                   0.9.7-1                                  amd64
...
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
        "text": "756 packages installed (dpkg)\nNAME                                   VERSION                                  ARCH\nadduser                                3.137ubuntu1                             all\nadwaita-icon-theme                     46.0-1                                   all\namd64-microcode                        3.20251202.1ubuntu0.24.04.1              amd64\napparmor                               4.0.0-beta3-0ubuntu3                     amd64\napport                                 2.28.1-0ubuntu3.8                        all\napport-core-dump-handler               2.28.1-0ubuntu3.8                        all\napport-symptoms                        0.25                                     all\nappstream                              1.0.2-1build6                            amd64\napt                                    2.7.14build2                             amd64\napt-utils                              2.7.14build2                             amd64\nat-spi2-common                         2.52.0-1build1                           all\nat-spi2-core                           2.52.0-1build1                           amd64\natop                                   2.10.0-2ubuntu2                          amd64\nbase-files                             13ubuntu10                               amd64\nbase-passwd                            3.6.3build1                              amd64\nbash                                   5.2.21-2ubuntu4                          amd64\nbash-completion                        1:2.11-8                                 all\nbc                                     1.07.1-3ubuntu4                          amd64\nbcache-tools                           1.0.8-5build1                            amd64\nbind9-dnsutils                         1:9.18.39-0ubuntu0.24.04.7               amd64\nbind9-host                             1:9.18.39-0ubuntu0.24.04.7               amd64\nbind9-libs                             1:9.18.39-0ubuntu0.24.04.7               amd64\nbolt                                   0.9.7-1                                  amd64\n..."
      }
    ]
  }
}
```

</TabItem>
</Tabs>
