"""Run read-only HTTPS checks against published Linux MCPd artifacts."""

import argparse
import hashlib
import json
import math
import os
from pathlib import Path
import re
import subprocess
import tempfile
import time

VERSION = "0.6.0"
IMAGE = "ghcr.io/nucleusv/linux-mcp-daemon@sha256:4de339e6a08ea8731d3c5447b913a5cb644a2f96f0cdf926e8486753f0968a61"
PORT = 19091
DAEMON_CONFIG = f"""server:
  tls:
    enabled: true
    port: {PORT}
    cert_file: tls/mcpd.crt
    key_file: tls/mcpd.key
    generate: true
  http:
    enabled: false
worker:
  containerized: false
logging:
  level: error
  access_log: false
"""


def run(command, **options):
    return subprocess.check_output(command, text=True, timeout=30, **options).strip()


def create_token(run_command, linuxctl, config, user):
    run_command(["tee", f"{config}/daemon.yaml"], input=DAEMON_CONFIG)
    run_command(["tee", f"{config}/mcp-sudo.yaml"], input="users: {}\n")
    output = run_command([linuxctl, "create", "mcpd", "user", user, "--config-path", config, "--no-reload"])
    match = re.search(r"Token[^\n]*\n\s+([0-9a-f]+)", output)
    if match is None:
        raise RuntimeError("linuxctl did not emit a test token")
    return match[1]


def checks(run_command, config, token):
    def exchange(method, params=None, authorized=True):
        req = json.dumps({"jsonrpc": "2.0", "id": 1, "method": method, "params": params or {}})
        # Keep the disposable bearer token out of the process arguments and output.
        curl_config = "data-binary = " + json.dumps(req) + "\n"
        if authorized:
            curl_config += "header = " + json.dumps(f"Authorization: Bearer {token}") + "\n"
        raw = run_command([
            "curl", "-sS", "--max-time", "5", "--cacert", f"{config}/tls/mcpd.crt",
            "-H", "Content-Type: application/json", "-H", "Accept: application/json, text/event-stream",
            "--write-out", "\n%{http_code}", "--config", "-", f"https://localhost:{PORT}/mcp",
        ], input=curl_config, stderr=subprocess.PIPE)
        payload, code = raw.rsplit("\n", 1)
        return int(code), payload

    for attempt in range(30):
        try:
            code, payload = exchange("initialize", {"protocolVersion": "2025-06-18", "capabilities": {},
                                                      "clientInfo": {"name": "release-smoke", "version": "1"}})
            if code == 200:
                break
        except subprocess.CalledProcessError:
            if attempt == 29:
                raise RuntimeError("test daemon did not accept HTTPS") from None
        time.sleep(0.25)
    else:
        raise RuntimeError(f"initialize returned HTTP {code}")

    assert json.loads(payload)["result"]["serverInfo"]["version"].lstrip("v") == VERSION

    def rpc(method, **params):
        status, payload = exchange(method, params)
        assert status == 200, (method, status)
        return json.loads(payload)["result"]

    assert exchange("tools/list", authorized=False)[0] == 401
    tools = {tool["name"] for tool in rpc("tools/list")["tools"]}
    assert {"disks/free", "memory/usage"} <= tools
    resources = {resource["uri"] for resource in rpc("resources/list")["resources"]}
    assert "os://uname" in resources
    uname = rpc("resources/read", uri="os://uname")["contents"][0]["text"]
    assert run_command(["uname", "-r"]) in uname

    def tool(name, **args):
        reply = rpc("tools/call", name=name, arguments=args)
        assert not reply.get("isError"), name
        return json.loads(reply["content"][0]["text"])

    disk = tool("disks/free", path=config, output_format="json")
    df_line = run_command(["df", "-B1", "--output=size,used,avail", config]).splitlines()[-1]
    total, used, available = (int(item) for item in df_line.split())
    assert disk["total_bytes"] == total
    assert disk["total_bytes"] == disk["used_bytes"] + disk["free_bytes"] + (total - used - available)
    assert abs(disk["used_bytes"] - used) <= 8 * 1024 * 1024
    usable = disk["used_bytes"] + disk["free_bytes"]
    assert math.isclose(disk["use_percent"], 100 * disk["used_bytes"] / usable if usable else 0)

    ram = tool("memory/usage", output_format="json")
    mem = run_command(["free", "-b"]).splitlines()[1].split()
    assert ram["total"] == int(mem[1])
    assert ram["used"] == ram["total"] - ram["available"]
    assert abs(ram["used"] - int(mem[2])) <= 64 * 1024 * 1024
    denied = rpc("tools/call", name="disks/free", arguments={"path": "/", "privileged": True})
    assert denied.get("isError")
    print(f"PASS v{VERSION}: pinned HTTPS, discovery ({len(tools)} tools), uname, df/free, authentication and grant denial")


def service(package, sums, user):
    if os.readlink("/proc/self/ns/net") == os.readlink("/proc/1/ns/net"):
        raise RuntimeError("run service mode inside a private network namespace")
    expected = next(line.split()[0] for line in sums.read_text().splitlines() if line.split()[-1] == package.name)
    with package.open("rb") as package_file:
        digest = hashlib.file_digest(package_file, "sha256").hexdigest()
    assert digest == expected, "package checksum mismatch"
    print(f"Debian package SHA-256: {digest}", flush=True)

    with tempfile.TemporaryDirectory(prefix="mcpd-release-service-") as work:
        Path(work).chmod(0o755) # Allow the daemon's unprivileged worker to execute the staged binary.
        staging = Path(work) / "package"
        config = Path(work) / "configs"
        config.mkdir(mode=0o700)
        run(["dpkg-deb", "-x", str(package), str(staging)])
        mcpd = str(staging / "usr/bin/mcpd")
        linuxctl = str(staging / "usr/bin/linuxctl")
        assert VERSION in run([mcpd, "--version"])
        token = create_token(run, linuxctl, str(config), user)
        daemon = subprocess.Popen([mcpd, "--config-dir", str(config)], stdout=subprocess.DEVNULL)
        try:
            checks(run, str(config), token)
        finally:
            daemon.terminate()
            daemon.wait(timeout=10)


def docker():
    config = "/tmp/release-smoke"
    cid = run(["docker", "run", "-d", "--rm", "--network", "none", "--memory", "256m",
               "--cpus", "1", "--pids-limit", "64", IMAGE, "sleep", "120"])
    try:
        def inside(command, **options):
            return run(["docker", "exec", "-i", cid, *command], **options)

        inside(["mkdir", "-m", "0700", config])
        assert VERSION in inside(["/usr/local/bin/mcpd", "--version"])
        print(f"OCI image: {IMAGE}", flush=True)
        token = create_token(inside, "/usr/local/bin/linuxctl", config, "testuser")
        run(["docker", "exec", "-d", cid, "/usr/local/bin/mcpd", "--config-dir", config])
        checks(inside, config, token)
    finally:
        run(["docker", "stop", "-t", "1", cid])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="mode", required=True)
    commands.add_parser("docker")
    installed = commands.add_parser("service")
    installed.add_argument("package", type=Path)
    installed.add_argument("checksums", type=Path)
    installed.add_argument("--user", required=True, help="existing non-root test account")
    args = parser.parse_args()
    if args.mode == "service":
        service(args.package, args.checksums, args.user)
    else:
        docker()


if __name__ == "__main__":
    main()
