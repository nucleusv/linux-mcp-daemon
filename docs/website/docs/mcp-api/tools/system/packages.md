# Packages

**Tool Name**: `system/packages`

List installed packages or check whether the local package indexes offer newer versions. The installed view is the default. It reads the dpkg database on Debian and Ubuntu and the apk database on Alpine. An RPM-based system returns an error.

The installed view lists every installed package by default. Use `name` to filter by an exact name or glob such as `openssh-*` or `*ssl*`. Text output shows the name, version and architecture. JSON returns an array of packages or `[]` when nothing matches. For OS and kernel versions, use `system/os-release`.

When `mcpd` runs with `worker.containerized: true`, use `privileged: true` with a matching grant to query the host's installed packages or cached indexes. [Daemon configuration](../../../configuration/daemon.md), [Sudo privileges](../../../configuration/mcp-sudo.md).

## Check for available updates

```bash
linuxctl get system packages --view upgradable
```

The `upgradable` view reads cached APT indexes on Debian and Ubuntu or cached APK indexes on Alpine. It leaves the indexes and installed packages untouched. The result reflects what was available when the local indexes were downloaded. Missing or unreadable indexes return an error. An empty list means the available cache shows no matching updates. [APT list and update](https://manpages.debian.org/bookworm/apt/apt.8.en.html), [APK offline mode](https://man.archlinux.org/man/apk.8.en#GLOBAL_OPTIONS), [APK list](https://man.archlinux.org/man/apk-list.8.en).

Text output lists the package, installed version, candidate version, architecture and repository when reported. The APT repository field shows the candidate's suite label. Alpine may omit the repository. Select JSON with `-o json` to get an object with `manager`, `packages` and, when known, `cache_age_seconds`. APT reports the age of the oldest local package index used for the check.

To check a family of packages, pass a quoted glob so the local shell leaves it intact.

```bash
linuxctl get system packages --view upgradable --name 'libcurl*' -o json
```

Example APT response showing one candidate and a cache one hour old

```json
{
  "manager": "apt",
  "cache_age_seconds": 3600,
  "packages": [
    {
      "package": "libcurl4t64",
      "architecture": "amd64",
      "installed_version": "8.5.0-2ubuntu10.2",
      "candidate_version": "8.5.0-2ubuntu10.3",
      "repository": "noble-updates,noble-security",
      "cache_age_seconds": 3600
    }
  ]
}
```

To call the upgradable view through MCP, use `tools/call` with these parameters.

```json
{"name":"system/packages","arguments":{"view":"upgradable","output_format":"json"}}
```

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `view` | string | no | `installed` (default) or `upgradable` |
| `name` | string | no | Only packages whose name matches this glob or exact name (e.g. 'openssh-*', '*ssl*', 'curl') |
| `output_format` | string | no | Use json for structured output (yaml, table and wide return the same JSON); default is text |
| `privileged` | boolean | no | Run as root. Needs a grant for this tool in mcp-sudo.yaml, otherwise refused |

## Example

Use the `linuxctl` command or send the JSON-RPC example through a legacy SSE session. To open the session and find its POST URL, see [MCP API Overview](../../overview#legacy-sse).

<details>
<summary><b>linuxctl</b></summary>

```bash
linuxctl get system packages
```

Output (Ubuntu 24.04 VPS, first 25 lines):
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

</details>

<details>
<summary><b>curl (raw MCP JSON-RPC)</b></summary>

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

Response:
```json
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

</details>

