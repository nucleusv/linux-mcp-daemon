# Process File Descriptor Usage

**URI Template**: `process://{pid}/fd-usage`

Use the PID of the process that is running out of file descriptors.

```bash
linuxctl get processes fd-usage 1234
```

The result contains `pid`, `open_fd_count`, `nofile_soft` and `nofile_hard`. The limits are strings, such as `"1024"` or `"unlimited"`. The count includes sockets and pipes. Descriptor names and targets are omitted. The count can change while the process runs.

For a systemd service, use its worker PID or look up the main PID with `systemctl show --property=MainPID --value nginx.service`. These limits belong to the running PID. Running `ulimit -n` in a shell shows that shell's limit.

The worker must be able to read the PID's descriptor directory and limits in procfs. An exited process or a denied read returns an error. Existing process resource grants control elevated reads.

To read the same data over MCP, call `resources/read` with `{"uri":"process://1234/fd-usage"}`.
