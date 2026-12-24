"""Check the GitHub release message against the previous MCP catalog before tagging."""

import argparse
from pathlib import Path
import re
import subprocess
import sys


CATALOG = Path("cmd/linuxctl/testdata/catalog.tsv")


def identifiers(catalog):
    return {row.split("\t")[1] for row in catalog.splitlines()[1:] if row.strip()}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("tag", help="Release to publish, for example v0.7.0")
    parser.add_argument("--previous", help="Previous tag, defaults to the closest earlier release")
    args = parser.parse_args()
    if not re.fullmatch(r"v[0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z.-]+)?", args.tag):
        parser.error("Expected a version tag such as v0.7.0 or v0.7.0-rc.1")
    path = Path("docs/release-notes") / f"{args.tag}.md"
    if not path.is_file() or not path.read_text().strip():
        sys.exit(f"Write the GitHub release message in {path} before tagging.")
    message = path.read_text()
    if not re.search(r"^## .+", message, re.MULTILINE) or args.tag not in message:
        sys.exit(f"{path} needs a heading and the release tag {args.tag}.")
    previous = args.previous or subprocess.check_output(
        ["git", "describe", "--tags", "--abbrev=0", "--match", "v[0-9]*", "HEAD^"],
        text=True,
    ).strip()
    base = subprocess.check_output(["git", "show", f"{previous}:{CATALOG}"], text=True)
    added = identifiers(CATALOG.read_text()) - identifiers(base)
    missing = sorted(name for name in added if f"`{name}`" not in message)
    if missing:
        sys.exit(f"{path} is missing new MCP identifiers since {previous}: " + ", ".join(missing))
    print(f"{path} covers all {len(added)} new MCP identifiers since {previous}.")


if __name__ == "__main__":
    main()
