"""Compare the local CodeGraph index with Go sources in the working tree."""

import json
import os
from pathlib import Path
import subprocess
import sys


root = Path(__file__).resolve().parents[1]
git_paths = subprocess.check_output(
    ["git", "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", "*.go"],
    cwd=root,
)
expected = {
    os.fsdecode(path)
    for path in git_paths.split(b"\0")
    if path and (root / os.fsdecode(path)).is_file()
}
rows = json.loads(subprocess.check_output(
    ["codegraph", "files", "--format", "flat", "--json"], cwd=root
))
indexed = {row["path"] for row in rows if row["path"].endswith(".go")}

for path in sorted(expected - indexed):
    print(f"Missing from CodeGraph: {path}", file=sys.stderr)
for path in sorted(indexed - expected):
    print(f"Unexpected in CodeGraph: {path}", file=sys.stderr)
if not expected or expected != indexed:
    sys.exit("CodeGraph Go coverage check failed.")
print(f"CodeGraph covers all {len(expected)} Go files in "
      f"{len({Path(path).parent for path in expected})} directories.")
