# Time Synchronization

**URI**: `system://time-sync`

```bash
linuxctl get system time-sync
```

Read the current clock synchronization state from chrony or systemd-timesyncd. The result includes the provider, state and selected source when available. The call reads the provider's status without requesting a new measurement.

For chrony, `offset_seconds` gives the clock adjustment in progress. A positive value means the system clock is fast and a negative value means it is slow. `last_offset_seconds` comes from the last clock update. `last_update` and `sample_age_seconds` tell you how recent that measurement is. `source_reach_octal` is the selected source's reachability register. The value `"377"` means that all eight recent transmissions received a valid reply. A chrony instance using its internal clock reference reports `local-only`.

For systemd-timesyncd, the resource reads the server name and the current clock synchronization state. If the synchronization marker is visible, its modification time supplies `last_update`.

The resource runs with the calling Linux account's permissions. If no supported provider responds, it reports `unknown`. If access to a reading is denied, `note` identifies the denial and the response keeps any readable fields. In Docker, the provider must be visible to the worker inside the container.

To read it over MCP, call `resources/read` with `{"uri":"system://time-sync"}`.

For provider-specific details, see [chronyc tracking and sources](https://chrony-project.org/doc/4.6/chronyc.html) and [systemd-timesyncd](https://www.freedesktop.org/software/systemd/man/latest/systemd-timesyncd.service.html).
