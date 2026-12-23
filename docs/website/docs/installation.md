---
sidebar_position: 2.5
sidebar_label: 'Installation'
---

# Installation

Install `mcpd` on the Linux host you want to inspect. Install `linuxctl` on that host or on your workstation to test the connection and run commands.

| Where you are installing | Use |
|---|---|
| Linux with systemd | [Install script](#linux-with-systemd-recommended) or [a DEB or RPM package](#packages-deb-rpm) |
| Linux with Docker | [Container image](#container-image) |
| macOS workstation | [Install linuxctl](#macos-the-cli) |
| Linux process started by an MCP client, including over SSH | [Stdio mode](./configuration/stdio-mode) |

[GitHub Releases](https://github.com/nucleusv/linux-mcp-daemon/releases) provides Linux amd64 and arm64 archives, macOS CLI archives, and `checksums.txt`. The container image is `ghcr.io/nucleusv/linux-mcp-daemon`. Check installed versions with `mcpd --version` and `linuxctl --version`.

## Linux with systemd (recommended)

On Linux amd64 or arm64 with systemd, run the installer with `sudo`. It needs `curl` and the system CA certificates. On a minimal Debian or Ubuntu image, root can install these with `apt update && apt install -y curl ca-certificates` and run the script with `bash`.

```bash
curl -fsSL https://raw.githubusercontent.com/nucleusv/linux-mcp-daemon/main/scripts/install.sh | sudo bash
```

The installer checks the release archive against `checksums.txt` and stops if the checksum differs. It puts the binaries in `/usr/local/bin`, installs the man pages, and starts the systemd service. On a fresh install it creates the config files under `/etc/mcpd/configs` and creates the `mcp` user with a grant to reload the configuration.

Save the token shown at the end of the install. The installer prints it once and stores a salted hash. Follow the commands printed under **Try it**.

```text
==> Installed. mcpd listens on https port 9091 on all interfaces.

  MCP user:  mcp
  Token:     4c1f...e9a2
             (shown once - only a salted hash is stored; save it now)

  Try it:
    export MCP_SERVER=https://127.0.0.1:9091
    export MCP_TLS_FINGERPRINT=sha256:4527...0175   # trusts mcpd's self-signed certificate
    export MCP_TOKEN=4c1f...e9a2
    linuxctl get system os-release
```

The last command should print the server's OS information. Run these checks as your ordinary user. `linuxctl` authenticates over HTTPS.

The installer enables TLS and leaves plain HTTP off. mcpd generates its certificate under `/etc/mcpd/configs/tls/`. Use the printed fingerprint to trust it. To look up the fingerprint later, run `linuxctl describe mcpd tls` on the server. See [Daemon configuration](./configuration/daemon) for certificate and port settings.

On a host without systemd, the installer prints how to start mcpd in the foreground. Run `cd /etc/mcpd && sudo /usr/local/bin/mcpd`, then run the client check from another terminal. After an upgrade, restart the process yourself. If it is still running during uninstall, the installer reports it.

### Options

Pass installer options after `bash -s --`.

```bash
curl -fsSL https://raw.githubusercontent.com/nucleusv/linux-mcp-daemon/main/scripts/install.sh | sudo bash -s -- --version vX.Y.Z --user alice
```

You can also set installer variables after `sudo` so they reach the script.

```bash
curl -fsSL https://raw.githubusercontent.com/nucleusv/linux-mcp-daemon/main/scripts/install.sh | sudo MCPD_VERSION=vX.Y.Z MCPD_USER=alice bash
```

| Option | Env | Meaning |
|---|---|---|
| `--version vX.Y.Z` | `MCPD_VERSION` | Install this release instead of the latest |
| `--user NAME` | `MCPD_USER` | Name of the first MCP user (default `mcp`; `""` to create none) |
| `--no-start` | | Install and enable the service, but don't start it (`sudo systemctl start mcpd` later) |
| `--archive FILE` | | Install from a downloaded release archive (offline hosts - see below) |
| `--uninstall` | | Stop and remove mcpd; keeps `/etc/mcpd` |
| `--uninstall --purge` | | Also delete `/etc/mcpd` |
| `--bin-dir DIR` | | macOS only: where to install `linuxctl` |

### Offline hosts

On a machine with internet access, download the archive for your architecture, the checksum file, and the installer. This example uses Linux amd64.

```bash
V=0.6.0 ARCH=amd64
curl -fsSLO https://github.com/nucleusv/linux-mcp-daemon/releases/download/v$V/linux-mcp-daemon_${V}_linux_${ARCH}.tar.gz
curl -fsSLO https://github.com/nucleusv/linux-mcp-daemon/releases/download/v$V/checksums.txt
curl -fsSLO https://raw.githubusercontent.com/nucleusv/linux-mcp-daemon/main/scripts/install.sh
```

Copy all three files into one directory on the offline host. Run the installer with the archive as input.

```bash
sudo bash install.sh --archive linux-mcp-daemon_0.6.0_linux_amd64.tar.gz
```

Keep `checksums.txt` next to the archive so the installer can verify it. A checksum mismatch stops the install. A missing checksum file produces a warning.

### Upgrading

Run the install command again to upgrade. Use `--version` to choose a release. The installer keeps your configuration files and users. It replaces the binaries and restarts the service if `mcpd` changed.

**Upgrading from v0.1.0.** Existing tokens keep working, and two things differ from a fresh install:

- Users stay in `daemon.yaml` (mcpd logs a warning) until the next `linuxctl create|update|delete mcpd user` moves them to `users.yaml` - nothing to do by hand.
- No user may apply config changes (`daemon/reload-config`) yet, so new users would only work after a restart. The installer says so; grant it once to your first user and restart mcpd this one time:

  ```bash
  sudo -E /usr/local/bin/linuxctl edit mcpd config sudo --config-path /etc/mcpd/configs
  ```

  It opens the file in `$VISUAL` or `$EDITOR` (default `vi`) - `sudo -E` passes yours through; plain `sudo` drops it. Under your user (`mcp`), replace `tools: {}` with

  ```yaml
        tools:
          daemon/reload-config:
            allowed: true
  ```

  save, and run `sudo systemctl restart mcpd`. (On save `linuxctl` tries to apply the change and reports `Not applied: user mcp is not authorized to run daemon/reload-config` - expected, the restart applies it.) From then on, [adding users](#adding-more-users) needs no restart.

### Adding more users

Create a Linux account with the same name as the new MCP user. This example uses the existing operator token to apply the change. Set the two placeholder values before running the commands.

```bash
export MCP_SERVER=https://127.0.0.1:9091
export MCP_TLS_FINGERPRINT="<fingerprint>"
export MCP_TOKEN="<operator-token>"
sudo useradd --system --shell /usr/sbin/nologin alice
sudo -E /usr/local/bin/linuxctl create mcpd user alice --config-path /etc/mcpd/configs   # prints alice's token once
```

The output ends with the reload:

```text
Asking mcpd at https://127.0.0.1:9091 to reload its config...
Reloaded configs/daemon.yaml, configs/users.yaml and configs/mcp-sudo.yaml.
Changes:
  user alice: added
```

`linuxctl` uses the operator token to ask the running daemon to reload. After a successful reload, Alice can connect with her own token. If the operator has no reload grant, follow [Upgrading](#upgrading).

Use the full path to `linuxctl` with `sudo` on systems where it does not search `/usr/local/bin`. To grant Alice specific root operations, use [Sudo Privileges](./configuration/mcp-sudo). For token rotation and account removal, see [Daemon User Administration](./linuxctl/mcpd-admin).

### Uninstalling

```bash
curl -fsSL https://raw.githubusercontent.com/nucleusv/linux-mcp-daemon/main/scripts/install.sh | sudo bash -s -- --uninstall           # keeps /etc/mcpd
curl -fsSL https://raw.githubusercontent.com/nucleusv/linux-mcp-daemon/main/scripts/install.sh | sudo bash -s -- --uninstall --purge   # also deletes /etc/mcpd
```

This removes the service, the binaries and the man pages. Reinstalling after a plain `--uninstall` reuses the kept configs, so the existing users and tokens keep working (and no new token is printed). With `--archive` (offline hosts), uninstall with the same local copy: `sudo bash install.sh --uninstall`. **The OS accounts** created for MCP users (`mcp`, plus any you added) are left in place either way - remove them with `sudo userdel -r mcp`.

### Optional system tools

A few tools call standard programs: `disks/health` (`smartctl`), `network/trace-path` (`traceroute`), `logs/journal-control` (`journalctl`), `logs/dmesg` (`dmesg`), `logs/logins` (`last`, `lastb`), `files/find` (`find`) and `cron/manage` (`crontab`). Most systems already have all but the first two. The installer warns about missing ones; on Debian/Ubuntu:

```bash
sudo apt install smartmontools traceroute
```

On RHEL/Fedora: `sudo dnf install smartmontools traceroute`.

## Packages (.deb, .rpm)

Use a DEB or RPM package when you want to manage updates through the package manager. The packages install `mcpd` and `linuxctl` in `/usr/bin` and include a systemd unit and man pages. Choose an archive for your distribution and architecture.

**Debian / Ubuntu:**

```bash
V=0.6.0 ARCH=amd64    # or arm64
curl -fsSLO https://github.com/nucleusv/linux-mcp-daemon/releases/download/v$V/linux-mcp-daemon_${V}_${ARCH}.deb
sudo apt install ./linux-mcp-daemon_${V}_${ARCH}.deb
```

**RHEL / Rocky / Alma / Fedora:**

```bash
V=0.6.0 ARCH=x86_64   # or aarch64
curl -fsSLO https://github.com/nucleusv/linux-mcp-daemon/releases/download/v$V/linux-mcp-daemon-${V}-1.${ARCH}.rpm
sudo dnf install ./linux-mcp-daemon-${V}-1.${ARCH}.rpm
```

To verify the download first, fetch the release's `checksums.txt` next to it and run `sha256sum --ignore-missing -c checksums.txt`.

The package creates `/etc/mcpd/configs` and enables the service. It leaves the service stopped until you create a user. On a fresh install, run the commands printed by the package as root.

```bash
useradd --system --create-home --shell /usr/sbin/nologin mcp
linuxctl create mcpd user mcp --grant daemon/reload-config --config-path /etc/mcpd/configs
systemctl start mcpd
```

Save the token from the second command. Once mcpd has started, run `sudo linuxctl describe mcpd tls --config-path /etc/mcpd/configs` to get the certificate fingerprint. Then follow the [systemd connection check](#linux-with-systemd-recommended).

| Task | What to do |
|---|---|
| Upgrade | Install the newer package. It keeps the existing configuration and restarts a running service on the new binary. |
| Remove | Use `sudo apt remove linux-mcp-daemon` or `sudo dnf remove linux-mcp-daemon`. The config and Linux accounts stay in place. Debian's purge operation also removes the config directory. |
| Switch from the script installation | Run the script's `--uninstall` first so the package uses its own systemd unit. The existing configuration and tokens stay in place. |
| Run without systemd | Start the daemon with `cd /etc/mcpd && mcpd --config-dir /etc/mcpd/configs`. |

## Container image

Run these commands on the Linux host with Docker. They create a writable configuration directory, add an MCP user, and start the container. Use a new configuration directory or back up an existing one before copying the defaults.

```bash
IMAGE=ghcr.io/nucleusv/linux-mcp-daemon:latest   # or a fixed version, e.g. :0.6.0

# 1. Seed a configs directory on the host from the image's clean defaults
sudo mkdir -p /etc/mcpd/configs
sudo docker run --rm -v /etc/mcpd/configs:/out --entrypoint cp $IMAGE -r /etc/mcpd/configs/. /out/
sudo chmod 600 /etc/mcpd/configs/*.yaml    # they will hold token hashes

# 2. Create a user and print its token (once) - save it. It may also apply
#    config changes later (daemon/reload-config); mcpd isn't running yet.
sudo docker run --rm -v /etc/mcpd/configs:/etc/mcpd/configs $IMAGE \
  linuxctl create mcpd user privileged --grant daemon/reload-config --no-reload

# 3. Run, administering the real host
sudo docker run -d --name mcpd --restart unless-stopped \
  --network host --pid host --privileged \
  --mount type=bind,source=/,target=/host,readonly,bind-propagation=rslave \
  -v /etc/mcpd/configs:/etc/mcpd/configs \
  $IMAGE
```

The container and host share `/etc/mcpd/configs`. Keep this mount writable so mcpd can create its certificate and update user records. Older images used `/root/configs`. That mount path still works with newer images.

Step 2 prints instructions for systemd as well. The account already exists in the image, so continue with step 3. To check the connection from inside the running container, use the token printed in step 2.

```bash
sudo docker exec -e MCP_TOKEN="<token>" mcpd linuxctl get system os-release
```

The command should print the container's OS information. To connect from another machine, use the host's HTTPS address on port 9091. Get the fingerprint from `sudo docker exec mcpd linuxctl describe mcpd tls`.

### Give a containerized daemon access to the host

The run command above enables host access for approved privileged calls. Ordinary calls use the container filesystem. A call with `privileged: true` needs a grant in `mcp-sudo.yaml` before its worker can reach the host. See [Host filesystem access](./configuration/mcp-sudo#host-filesystem-access-containers).

The account named `privileged` initially has only the config reload grant. To let it query the host OS, add this tool alongside its existing reload grant.

```yaml
          system/os-release:
            allowed: true
```

Reload the configuration and test with the same token.

```bash
sudo docker exec -e MCP_TOKEN="<token>" mcpd linuxctl reload daemon
sudo docker exec -e MCP_TOKEN="<token>" mcpd linuxctl get system os-release --privileged true
```

The second command should report the host's OS. If the reload fails validation, correct the file and try again. The daemon keeps using the active configuration in the meantime.

### Add a user or enable Docker tools

Use a name that exists as an OS account inside the image. The image includes `testuser`, `unpriviliged` (spelled that way), and `privileged`. For another name, build a derived image with that Linux account. To add an MCP user to the running daemon, use an operator token with the reload grant.

```bash
sudo docker exec -e MCP_TOKEN="<operator-token>" mcpd linuxctl create mcpd user testuser
```

If the agent needs to manage Docker, mount the Engine socket with `-v /var/run/docker.sock:/var/run/docker.sock` and add separate grants for the Docker tools it needs. Access to this socket can give the container control of the host. Use a narrow [`containers:` list](./configuration/mcp-sudo#limiting-containers-containers) for tools that act on a specific container.

## macOS: the CLI

On macOS, install `linuxctl` to connect to a Linux server. The installer verifies the macOS archive and needs no `sudo` if you own the target directory.

```bash
curl -fsSL https://raw.githubusercontent.com/nucleusv/linux-mcp-daemon/main/scripts/install.sh | bash -s -- --bin-dir ~/.local/bin
export PATH="$HOME/.local/bin:$PATH"     # ~/.local/bin isn't on macOS's default PATH
export MCP_SERVER=https://your-server:9091
export MCP_TLS_FINGERPRINT="<fingerprint>"
export MCP_TOKEN="<token>"
linuxctl get system os-release
```

To keep the PATH change after closing the terminal, add the `export PATH` line to `~/.zshrc`. If you omit `--bin-dir`, the installer uses `/usr/local/bin`. Apple Silicon and Intel archives are also available on the [release page](https://github.com/nucleusv/linux-mcp-daemon/releases).

To remove a CLI installed under `~/.local/bin`, run the same installer with `--uninstall --bin-dir ~/.local/bin`. See [Autocompletion](./linuxctl/autocompletion) for shell completions.

## Before exposing mcpd

1. Check which machines can reach port 9091. mcpd listens on all interfaces by default. Use your firewall or network policy to limit access.
2. Keep TLS enabled and configure clients to trust the server's certificate. Plain HTTP sends bearer tokens in clear text.
3. Give each agent a dedicated non-root Linux account and its own token. Review [Permissions and Risks](./configuration/permissions-and-risks) before adding root grants.

## Connecting an AI agent

Use [AI Agent Configuration](./ai-agent-configuration) to choose an endpoint and configure Codex, Claude Code, or another MCP client.
