# Project instructions

Use CodeGraph first when locating or understanding code in this repository if the root contains `.codegraph/`. Use `codegraph_explore` or `codegraph explore`.

After changing Go files or updating CodeGraph, run `codegraph index . && python3 scripts/check-codegraph-go.py` from the repository root. Resolve any missing Go files before relying on the index. Keep the `cmd/mcpd/` include in `codegraph.json`: CodeGraph 1.6.2 can skip that package when the ignored root binary `mcpd` exists. Do not commit the generated `.codegraph/` directory.

## Before tagging a release

Write a dedicated [GitHub release message](GUIDELINES.md#github-release-message) in `docs/release-notes/vX.Y.Z.md`. Check it against the previous tag and run `python3 scripts/check_release_notes.py vX.Y.Z` with the actual version before creating the tag.

## Writing and editing

Use these references when drafting or editing project text and documentation.

1. Apply the `documentation-and-adrs` skill, especially its Prose Review section. Verify commands, examples, constraints, and permission claims against the project sources.
2. Use the [Google Developer Documentation Style Guide](https://developers.google.com/style) for clear technical prose. Start with the reader's task. Use concrete examples, consistent terms, and expected results.
3. Use [Wikipedia’s Signs of AI writing](https://en.wikipedia.org/wiki/Wikipedia:Signs_of_AI_writing) for a final edit. Cut stock phrasing, unsupported claims, and repeated summaries. Treat the list as an editorial aid.

For MCP tool pages, follow the common structure in [MCP tool pages](GUIDELINES.md#mcp-tool-pages). For command and MCP request examples, follow the [recorded output requirements](GUIDELINES.md#recorded-command-output).
