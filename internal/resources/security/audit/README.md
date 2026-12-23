# Linux Audit resources

The audit worker reads the running kernel through `auditctl -s` and `auditctl -l`. It runs a fixed command for each resource and returns an error if the read fails or exceeds the time or output limit. Each resource has its own grant in `mcp-sudo.yaml`.

See the MCP reference for [Linux Audit status](../../../../docs/website/docs/mcp-api/resources/Linux%20Audit%20Status.md) and [active rules](../../../../docs/website/docs/mcp-api/resources/Linux%20Audit%20Rules.md).
