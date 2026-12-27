# OnCall Diagnostics

Open a Grafana OnCall alert group and choose **Actions → Investigate root cause via MCP**. The worker posts a start note, checks the affected host and posts a link to an HTML report. The report shows what failed, which measurements explain it and how to check whether a proposed fix worked.

[Install and verify](docs/install.md) · [Run an investigation](#run-an-investigation) · [Configure the worker](#configure-the-worker) · [Deploy on Kubernetes](#deploy-on-kubernetes) · [Test a diagnosis](docs/replay.md)

![Investigation flow from Grafana OnCall to read-only host checks, OpenAI analysis, the HTML archive and two resolution notes](docs/flow.svg)

**The operator decides what to change.** The worker reads host and monitoring data. It writes its own archive and resolution notes. It leaves service changes, file cleanup, acknowledgments and resolution to the operator. Use a dedicated MCP credential with read-only grants so the daemon enforces this boundary too.

## Run an investigation

1. In Grafana, open **OnCall → Alert groups**. Select the group and check the affected resource.
2. Under **Actions**, choose **Investigate root cause via MCP**. This is the manual outgoing webhook configured [below](#connect-grafana-oncall).
3. Open **Timeline → Resolution notes only**. Match the start note and final note by their run ID. A completed run adds one final note with two links. **Incident history** opens the same page after each run. **Investigation report** opens the HTML findings for that specific run.
4. Choose **English** or **Русский**. Compare the finding with the measurements. If the report says the cause is unconfirmed, look for the missing check before acting.

For example, a `NodeFilesystemSpaceFillingUp` alert might report 13.7% free space on `/mnt/data`. For a mount on the allowlist, the worker checks free space, follows the largest measured directories, and lists the largest files it can measure. A file that occupies most of the mount explains where space went. Its size alone cannot identify the writer or prove the file is safe to remove.

An inode alert means the filesystem is running low on entries for new files. It can still have plenty of free bytes. For a filesystem with up to 10,000 inodes, the worker can count sampled files by directory. It sends directory counts to the model and drops individual file names from this scan. On larger filesystems it skips the scan to limit I/O. Hard links can make the file count differ from the number of used inodes.

### Find an incident or compare runs

Each alert group appears once in **All investigations**, including groups with no report. Open its incident page to compare runs or return to Grafana OnCall.

The reader requests `/api/plugins/grafana-oncall-app/resources/alertgroups/` with your Grafana session. It uses your group permissions to decide which reports you can open. The reader needs no extra Grafana service account.

| Page | Example path | What it shows |
| --- | --- | --- |
| All investigations | `/index.html` | One entry per accessible incident across all dates. |
| All investigations for the day | `/day/2026-12-27/index.html` | One entry per group that started or had a run on that Moscow calendar date. Reports on this page are limited to that day. |
| Incident history | `/incident/4/index.html` | All runs for incident #4 across dates and a link to the alert group in Grafana. |
| Date folder for one group | `/4-27.12.2026/index.html` | The latest conclusion in that folder and links to each run. A new run updates the conclusion and keeps every earlier report. |

For example, if incident #4 has two runs on December 27 and another on December 28, it appears once in the archive and once on each day. Its incident page links to all three reports.

The worker uses the OnCall group ID and event time to identify a run. If the time is missing, it hashes the group ID and event body. To show a short number, place a verified mapping in `/reports/.numbers/`. For example, the file `4` contains `ITEST1234` and the file `ITEST1234` contains `4`. Both entries must agree. The full ID controls access even when the URL uses a number. Archived folder and file names keep their original Moscow clock for link compatibility.

### Compare the report with Grafana

The catalog, report timestamps and chart labels use **Europe/Moscow (MSK, UTC+3)**. The reader selects the calendar day in Moscow. For example, the UTC timestamp `2026-12-27T21:42:20Z` appears as `00:42:20 MSK` on December 28. The worker keeps measurement timestamps in UTC. It preserves the time strings in raw log and code blocks.

Choose **Open in Grafana** under a chart. Grafana Explore opens the original query with absolute `from` and `to` timestamps in Unix milliseconds and the time zone `Europe/Moscow`. Opening the link later keeps the same interval. The HTML chart keeps the recorded samples even when Prometheus has aged them out.

## How the worker investigates

[service.mts](src/service.mts) authenticates the webhook and fetches the group from OnCall. It verifies the integration, matches alert labels to one trusted node and checks the service and mount map. A Node Exporter instance can be a pod address. The worker connects to the configured HTTPS endpoint for the node. A failed Kubernetes Job can identify the metrics exporter, so the worker looks up the Job’s pod and node first.

| Source | What the worker reads |
| --- | --- |
| [Linux MCP daemon](../README.md) | Load, CPU, paging, memory, I/O, top processes, disk usage and selected journal counters. A disk scan stays on the approved filesystem. |
| [Prometheus](src/monitoring.mts) | Node Exporter metrics, Kubernetes workload identity and measurements near the start of the alert. |
| [VictoriaLogs](src/monitoring.mts) | Error counts and selected error codes and paths for the relevant workload. |
| [Grafana](src/archive.mts) | Links to the underlying measurements. The worker draws charts from stored samples, so the report can show the evidence later. |

The Node.js worker calls the OpenAI Responses API directly. It sends selected alert fields, a list of available checks and compact evidence. The model can ask for named checks in up to two rounds. The worker validates each request and runs the checks itself. **Six MCP attempts** are available per run, including failed checks.

### How the report editor checks a draft

The [editor](src/editor.mts) checks the English and Russian sections before publication. It checks for missing evidence, a specific cause, steps the operator can take and a result the operator can verify. For example, if the log shows the same file error repeatedly, a diagnosis that says only “the Job failed” omits the operation and path.

The worker can ask for **one revision** within the existing time and model request limits. The editor receives the draft and measurements already collected. It cannot request another MCP check. The worker reviews the revised text before accepting it. For inode alerts with valid counters, it can calculate the gap to the runbook’s target and generate a bilingual report locally. The operator still needs to verify any proposed cause against the measurements.

The report uses example node and IP labels. Measurements can still include resource names, file paths and error details. Check which data your organization permits in model requests and reports.

## Configure the worker

Work in a private deployment copy. The example hosts use `example.com` and documentation addresses. Keep live topology, credentials, report files and cluster access files out of public commits.

[Kustomize](kustomization.yaml) builds four ConfigMaps. The two code maps, `oncall-diagnostics-source` and `oncall-reports`, mount the worker and reader modules at `/app`. The worker reads `oncall-diagnostics-settings` from `/config`.

| Settings file | What to set |
| --- | --- |
| [worker.json](config/worker.json) | Set `integrationId` to the integration that owns the alert groups. Set `oncallApi` to the internal API base including the trailing slash. Set `reportOrigin` to the HTTPS report origin. Replace `model` with a model ID available to your project. The worker requests `medium` reasoning and up to 5,700 output tokens per response. |
| [agent.md](config/agent.md) | Defines the senior SRE role, read-only rules, evidence requirements and English and Russian report format. |
| [runbooks.json](config/runbooks.json) | Maps alert names to additional instructions. For example, the filesystem runbook asks for measured paths, the gap in bytes and verification after cleanup. A runbook cannot grant access to a new MCP tool. |
| [topology.json](config/topology.json) | Set the Kubernetes node name, IP, HTTPS MCP endpoint, exporter targets, services by namespace and permitted mounts. Configure one node per worker. Recheck exporter targets after a rollout. |
| [monitoring.json](config/monitoring.json) | Set the internal Prometheus and VictoriaLogs URLs, public Grafana origin and dashboard path. The sample expects the worker to reach the query endpoints over the cluster network. |

The worker also enforces the check budget and validates model output in [service.mts](src/service.mts). Changing the prompt alone cannot increase the budget. Choose a model that supports the configured reasoning effort and structured output. The model receives the results through the worker.

### Choose the node and exporter

`192.0.2.20` belongs to `192.0.2.0/24` (TEST-NET-1), a [range reserved for documentation](https://www.rfc-editor.org/rfc/rfc5737#section-3). The example addresses describe two different roles. Replace both in a private copy of [topology.json](config/topology.json).

- Replace `node01` with the Kubernetes node name. Match the hostname in [storage.yaml](k8s/storage.yaml) to the node holding the archive.
- Set `ip` to the host address reachable from the worker. Use the same IP in `mcp_endpoint`, with the daemon’s HTTPS port and `/mcp` path. The certificate must cover this IP. A pod’s loopback address points back to the pod.
- Set `exporters` to the exact `instance` labels of this node’s Node Exporter targets in Prometheus. The example `192.0.2.44:9100` is a scrape target. An exporter pod can have a different IP from its host.
- Match `services` to the service names in each namespace. Limit `mounts` to paths the daemon can inspect on this node.

### Use the correct Grafana address

| Field in [monitoring.json](config/monitoring.json) | Example | Who connects |
| --- | --- | --- |
| `grafanaService` | `http://grafana.monitoring.svc.cluster.local` | The report reader calls the OnCall plugin through this Kubernetes Service to check the signed-in user’s access. |
| `grafanaPublicUrl` | `https://grafana.example.com` | The browser follows sign-in redirects, alert group links, dashboard links and Grafana Explore links here. |

The `oncall-diagnostics-monitoring` ConfigMap contains just `monitoring.json`. The worker reads this file from `/config`. The reader gets the same JSON through `GRAFANA_CONFIG` in [web.yaml](k8s/web.yaml). It has no worker credentials. Kubernetes selects whole ConfigMap entries, so the reader parses the two fields at startup. Keep this file free of credentials.

Earlier configurations can still use `grafana` for the public origin. Existing reader deployments can supply `GRAFANA_ORIGIN` and `GRAFANA_SERVICE` as fallbacks. A service address must be configured separately. Restart reader pods after changing the ConfigMap if you deploy without Kustomize’s name hashes.

### Provide credentials

Create the following Kubernetes Secrets in `oncall` through your secret manager. The manifests reference them by name. The reader uses a Grafana session to check group access and mounts the report volume read-only.

| Secret | Required keys |
| --- | --- |
| `oncall-diagnostics-auth` | `webhook.token` (the webhook password), `oncall.token` (the complete OnCall Authorization header value), `mcp.token` (raw bearer token) and `mcp-ca.pem` (CA certificate). |
| `oncall-diagnostics-gateway` | `users` with an htpasswd entry for `oncall`. Use the same password as `webhook.token`. |
| `oncall-diagnostics-openai` | `OPENAI_API_KEY` for Responses API requests. |

Use an OnCall API account that can read the group and create resolution notes. Restrict the MCP daemon to the intended network, paths and tools. The worker asks for privileged disk usage on approved paths. Grant only the read-only operations required for those paths. Check the report for missing measurements when the daemon denies a request.

## Deploy on Kubernetes

Follow the [installation guide](docs/install.md) to replace the example IPs, hostnames, IDs and cluster paths, then verify one investigation.

Use Node.js 24 and `kubectl` with Kustomize. The manifests assume an existing `oncall` namespace, Grafana with the OnCall plugin, Traefik with the listed CRDs, and a TLS resolver. Check your cluster context and DNS records before deploying.

1. In [storage.yaml](k8s/storage.yaml), select the monitored node and an existing local directory writable by UID and GID `1001`. The worker writes the HTML files and indexes. The reader uses the same claim. The volume has a `Retain` policy. Back up the directory separately because a local volume depends on its node.
2. Set both public hostnames in [web.yaml](k8s/web.yaml) and the report hostname in [worker.yaml](k8s/worker.yaml). Match them to `grafanaPublicUrl` and `reportOrigin`. Both public hostnames need valid TLS certificates. Route `/oncall-reports/` on the Grafana host to the reader.
3. Verify the Traefik namespace and pod labels, certificate resolver and network policies. Allow the worker to reach OnCall, the MCP daemon, monitoring services and OpenAI. The reader needs access to Grafana.

Run the tests and render the manifests from the repository root.

```sh
node --test oncall-diagnostics/test/*.mts
kubectl kustomize oncall-diagnostics
```

Review the rendered hosts, ConfigMap mounts and volume affinity. Apply the reviewed configuration to the selected cluster with `kubectl apply -k oncall-diagnostics`. Wait for both `oncall-diagnostics` and `oncall-reports` to become ready in `oncall`. Rebuild and apply the manifests after changing the settings or code.

### Connect Grafana OnCall

Open **OnCall → Outgoing webhooks**. Add a webhook for the integration in `worker.json`.

| Field | Example setting |
| --- | --- |
| Name | `Investigate root cause via MCP` |
| Trigger | Manual trigger for an alert group |
| Method | `POST` |
| URL | `https://oncall-diagnostics.example.com/internal/oncall-diagnostics/v1/collect` |
| Authentication | HTTP Basic, username `oncall` and the password from `webhook.token` |
| Body | Send the complete JSON event with the integration, group, event time and alert payload. |

[webhook.mts](src/webhook.mts) accepts `alert_group.id` or `alert_group_id` and requires a matching integration ID. Keep all grouped alerts in `alert_payload`. The worker can fetch the last payload from OnCall when the event omits it. The [webhook tests](test/webhook.test.mts) include a complete example.

## Troubleshoot a run

| Symptom | Check |
| --- | --- |
| No start note | Check the delivery status. `401` indicates an authentication failure. A mismatched integration can produce `403`. The worker handles one investigation at a time. Retry a different event after `429`. |
| HTTP `202` but no report link | Check the worker log for the group and run ID. Acceptance precedes the group lookup, note creation and file writes. Verify the API account and volume permissions. |
| No node measurements | Compare the group labels with the configured exporter, namespace, service and mount. Check the MCP CA and read grants. |
| The report does not open | Sign in on the Grafana host. Check access to the alert group and both Traefik routes. The report reader verifies group access through the Grafana plugin. |

For an end-to-end check, follow the [test guide](docs/replay.md). It separates offline model evaluation from a live test that passes through Prometheus, Alertmanager and OnCall.

### Optional Grafana image renderer

The [renderer](renderer/) runs separately in `infra`. Grafana calls it over a ClusterIP service. The report charts use the worker’s own SVG renderer. To export Grafana panels as PNG, build [the image](renderer/Dockerfile) with the exact tag in [renderer.yaml](renderer/renderer.yaml) and load it on every eligible node. The example uses `imagePullPolicy: Never`.

Provide the same `grafana-renderer-auth` Secret with key `token` in `monitoring` and `infra`. Apply [browser.yaml](renderer/browser.yaml) before [renderer.yaml](renderer/renderer.yaml) and merge [grafana-values.yaml](renderer/grafana-values.yaml) into Grafana’s Helm settings. Check the callback hostname and network policy. Export a panel over a fixed interval and verify the image shows the title, values and timestamps.
