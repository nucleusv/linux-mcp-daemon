# system://time-sync

Reports synchronization in the worker's environment. The reader tries chrony, then an active systemd-timesyncd service. It reports the selected source and clock measurements when the provider supplies them. The worker performs read-only queries as the calling Linux account. A permission denial is reported in `note` and any readable measurements are kept.

See the [MCP reference](../../../../docs/website/docs/mcp-api/resources/Time%20Synchronization.md) for the public interface.
