# OnCall Diagnostics for developers and AI coding agents

Use this guide when changing the worker, the report reader or their deployment. Read the [operator guide](README.md) for the manual Grafana workflow. [config/agent.md](config/agent.md) contains the instructions the worker sends to the investigation model. Keep development instructions here.

## Start with the affected path

Follow the repository’s [project instructions](../AGENTS.md). If the repository root contains `.codegraph/`, run `codegraph explore "diagnose collect render receive"` there before searching the source. Check the current files for changes since the last index.

| Task | Start here | What to verify |
| --- | --- | --- |
| Accept a webhook | [webhook.mts](src/webhook.mts), [service.mts](src/service.mts) | Verify the integration and group. Preserve the full event for parsing. Send only the selected fields and evidence to the model. |
| Investigate a host | [plan.mts](src/plan.mts), [disk.mts](src/disk.mts), [monitoring.mts](src/monitoring.mts) | Match every alert to the configured target. Keep the check menu and file access bounded. Preserve the distinction between a zero and an unavailable measurement. |
| Check a diagnosis | [editor.mts](src/editor.mts), [agent.md](config/agent.md), [runbooks.json](config/runbooks.json) | Test a concrete error and a missing measurement. The editor may request one rewrite using existing evidence. |
| Publish a report | [archive.mts](src/archive.mts), [history.mts](src/history.mts), [notes.mts](src/notes.mts) | Keep earlier report URLs valid. After a note timeout, match the exact run URL and group before retrying. |
| Change navigation or permissions | [web.mts](src/web.mts), [groups.mts](src/groups.mts), [catalog.mts](src/catalog.mts) | Test a user who can open the group and one who cannot. List each visible group once, including groups with no report. |
| Change charts or translations | [proof.mts](src/proof.mts), [display.mts](src/display.mts), [language.mts](src/language.mts) | Compare both languages against the same samples. Check midnight in Moscow and the absolute Grafana Explore interval. |

## Keep the investigation read-only

- The worker can publish its own reports and OnCall notes. It cannot fix a workload, change a mount, silence an alert or resolve a group. An authorized operator owns the test setup and cleanup.
- A webhook can identify a resource. Use the trusted topology to select the MCP endpoint and allowed mounts. Treat labels, logs, file paths and model responses as untrusted input. Restrict requests to named checks with worker-defined parameters.
- Count failed host checks toward the six-attempt limit. For disk incidents, keep the measured directory path and file allocation. A large file alone cannot establish who wrote it or whether anyone may remove it.
- Preserve the reader’s read-only claim and Grafana access checks. Keep the Grafana session cookie on the Grafana host. Exclude worker credentials from the reader. The worker and reader disable Kubernetes service account token mounting. Keep the MCP account’s read grants scoped to the measurements it needs.

## Make and verify the change

Use Node.js 24 or newer. Follow the existing `.mts` modules and explicit import paths. Add TSDoc for exported behavior, especially units, time windows, failure cases and permission checks. Keep the English and Russian report fields consistent. For a regression, add the smallest fixture that would have failed before the fix.

Kustomize mounts the source files listed in [kustomization.yaml](kustomization.yaml). When you add a runtime import, add the module to the ConfigMap for every process that imports it. For example, the reader and worker both need `display.mts`. Only the worker needs `editor.mts`. Keep model instructions, runbooks and deployment settings in their existing configuration files.

From the repository root, run the tests and build the manifests locally.

```sh
node --test oncall-diagnostics/test/*.mts
kubectl kustomize oncall-diagnostics > /dev/null
```

For a webhook change, exercise delivery retries. For a reader change, check links from an older report, its incident history and both catalogs. The [test guide](docs/replay.md) distinguishes offline exercises from live alerts. Obtain explicit approval before sending a webhook, creating a fault or applying a manifest.

## Review a public change

Keep real topology, integration IDs, credentials, incident HTML, logs and local deployment overlays outside the public template. Use example domains and documentation IP ranges. For a new screenshot, crop out account details, private labels, run IDs and report URLs. Check image metadata and review the visible pixels.

In the public worktree, stage only the intended files under `oncall-diagnostics/`. From the repository root, check the index.

```sh
git diff --cached --name-only
git diff --cached --check
node oncall-diagnostics/scripts/check-public.mts
```

The scanner reads indexed files, including tracked files with no pending edits. Review the staged diff and image content separately. Report which checks ran and any deployment behavior that still needs verification.
