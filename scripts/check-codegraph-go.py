"""Compare the local CodeGraph index with Go sources and the OnCall Diagnostics modules and manifests in the working tree."""

import json
import os
from pathlib import Path
import subprocess
import sys


root = Path(__file__).resolve().parents[1]


def sources(*patterns):
    paths = subprocess.check_output(
        ["git", "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", *patterns],
        cwd=root,
    )
    return {os.fsdecode(p) for p in paths.split(b"\0") if p and (root / os.fsdecode(p)).is_file()}


expected = sources("*.go")
oncall = sources("oncall-diagnostics/*.mts", "oncall-diagnostics/*.yaml")
rows = json.loads(subprocess.check_output(
    ["codegraph", "files", "--format", "flat", "--json"], cwd=root
))
indexed = {row["path"] for row in rows if row["path"].endswith(".go")}

missing = oncall - {row["path"] for row in rows}
for path in sorted(missing):
    print(f"Missing from CodeGraph: {path}", file=sys.stderr)
if not oncall or missing:
    sys.exit("CodeGraph OnCall Diagnostics coverage check failed.")
print(f"CodeGraph covers {len(oncall)} OnCall Diagnostics modules and manifests.")

for path in sorted(expected - indexed):
    print(f"Missing from CodeGraph: {path}", file=sys.stderr)
for path in sorted(indexed - expected):
    print(f"Unexpected in CodeGraph: {path}", file=sys.stderr)
if not expected or expected != indexed:
    sys.exit("CodeGraph Go coverage check failed.")
print(f"CodeGraph covers all {len(expected)} Go files in "
      f"{len({Path(path).parent for path in expected})} directories.")
