# Linux MCP Daemon Test Suite

This directory contains end-to-end integration test scripts that verify the `mcpd` is functioning properly over HTTP/HTTPS.

## Prerequisites

Ensure the daemon is running locally or deployed.

## Tests

### `run_all.sh`
The master test runner. It executes all tests sequentially with clean, color-coded output. If any test fails, it halts the suite immediately.

**Usage:**
```bash
./run_all.sh
```

### `test_docs.sh`
Verifies that the Docusaurus statically compiled documentation is being successfully served on the `/docs/` route by the master daemon.

**Usage:**
```bash
./test_docs.sh
```

### `test_mcp.sh`
Verifies the complete end-to-end MCP workflow. This script:
1. Connects to the daemon's `/sse` stream.
2. Intercepts the `endpoint` URL.
3. Sends a JSON-RPC POST request to `/message` using `get_sudo_rules`.
4. Asserts that the daemon successfully parsed the JSON, spawned a worker, elevated privileges (if applicable), and streamed the result back over the active SSE connection.

**Usage:**
```bash
./test_mcp.sh
```

### `test_linuxctl.sh`
Verifies that the `linuxctl` CLI compiles cleanly and successfully connects to the daemon using its `ping` command and the Bearer token.

**Usage:**
```bash
./test_linuxctl.sh
```

You can optionally override environment variables:
```bash
DAEMON_URL="http://localhost:9091" TOKEN="my-test-token-123" ./test_mcp.sh
```

### `test_free.py`

Run `python3 tests/test_free.py` with Python 3, `MCP_SERVER`, `MCP_TOKEN` and the usual TLS settings for linuxctl. Set `LINUXCTL` to override the binary path. The test checks each response independently so concurrent activity between calls does not affect the result.

For the full disk regression check, set `EXPECTED_RESERVED_BYTES` to the difference between all free and user-available bytes on the target filesystem. On Linux run the following in the same mount namespace as the worker and use the resulting value on the client.

```sh
stat -f -c '%f %a %S' / | awk '{printf "%.0f\n", ($1 - $2) * $3}'
```


## Published v0.6.0 artifacts

On the Linux test host, save the AMD64 Debian package and `checksums.txt` from the [v0.6.0 release](https://github.com/nucleusv/linux-mcp-daemon/releases/tag/v0.6.0) in a dedicated directory. Run the package probe as a transient service with its own network namespace. Replace `TEST_USER` with an existing non-root Linux account.

```bash
sudo systemd-run --wait --pipe --collect --property=PrivateNetwork=yes \
  --property=RuntimeMaxSec=90 /usr/bin/python3 "$PWD/tests/release_smoke.py" service \
  /path/to/linux-mcp-daemon_0.6.0_amd64.deb /path/to/checksums.txt --user TEST_USER
python3 tests/release_smoke.py docker
```

The Debian probe checks the package checksum, extracts the binary to temporary storage and runs it under systemd. The Docker probe starts the published image by digest in a container with its own loopback interface. Both use a temporary account configuration and trust each daemon's generated HTTPS certificate. They check discovery, a resource read, disk and memory totals, and denial of requests without authorization. The script stops the daemons and removes their temporary configuration. You can remove the downloaded package and checksum file after the run.

## Permission matrix

On Linux, run:

```bash
go test ./cmd/mcpd -run '^TestPermission' -v
```

The tests compare explicit permission cases with the current MCP tool registry, check Docker template grants and revoke a tool and resource grant over both legacy SSE and Streamable HTTP. The worker re-executes the test binary, which records the prepared request and Linux user ID. Both transports use a temporary loopback HTTPS server. The test binary performs no real tool operations.

Run the same tests as root in a disposable Linux container to check both successful elevation and the drop to an ordinary user. The test binary is the only artifact that needs to be available inside the container. The container needs a non-root account named `nobody`. A run as an ordinary user covers the rules, denied requests and ordinary worker execution. It reports which positive elevated cases require the root fixture.
