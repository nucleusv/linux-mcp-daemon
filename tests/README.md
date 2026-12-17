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
