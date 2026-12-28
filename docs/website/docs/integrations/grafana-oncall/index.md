---
sidebar_position: 1
sidebar_label: Grafana OnCall
slug: /integrations/grafana-oncall
description: Connect Grafana OnCall to MCPd, trigger a diagnostic webhook, and open the report from an alert group.
---

# Grafana OnCall

:::warning[Demo only]
This example shows how to connect Grafana OnCall to a Node.js webhook, investigate an alert with read-only MCP checks and use OpenAI to draft a report. Use it in an isolated test environment with sample data.
:::

Start an investigation from an alert group in Grafana OnCall. The worker checks the affected host, records the evidence and posts a link to a bilingual HTML report in the same group.

[Install and verify](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/docs/install.md) · [Run an investigation](#run-an-investigation) · [Configure the worker](#configure-the-worker) · [Deploy on Kubernetes](#deploy-on-kubernetes) · [Test a diagnosis](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/docs/replay.md) · [Developer and AI agent guide](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/AGENTS.md)

![Grafana OnCall triggers the worker. OpenAI selects follow-up checks and drafts the report. The worker runs the checks, saves the report and posts links in OnCall.](../images/flow.svg)

## How the worker and model investigate an alert

1. **Start the investigation (1–4).** The worker verifies the webhook, fetches the alert group and posts a start note. It uses the alert labels and runbook to collect the first measurements.
2. **Choose follow-up checks (5–7).** The worker sends the evidence and a list of allowed checks to the OpenAI Responses API. The model can select checks by name or return an empty list. The worker validates each selection and runs the checks. For host alerts, it can send the results back for a second round of checks. It queries Prometheus for metrics and VictoriaLogs for logs. For Kubernetes, it asks MCPD to run a read-only `kubectl get` command on the host.
3. **Analyze the results (8–9).** The worker asks the model to write a report from the collected evidence. Some alerts, such as low disk space, follow a fixed runbook and go straight from step 4 to step 8. The model explains the likely cause, cites the evidence and suggests actions and recovery checks in English and Russian.
4. **Publish the report (10–11).** The worker validates the draft, renders the HTML and saves it on the shared volume. It posts links to the report and incident history in the alert group.

The [Grafana](https://github.com/grafana/grafana/blob/main/public/img/grafana_icon.svg) and [OpenAI](https://github.com/simple-icons/simple-icons/blob/13.21.0/icons/openai.svg) marks identify the services used in this demo.

**The operator decides what to change.** The worker reads host and monitoring data. It writes its own archive and resolution notes. It leaves service changes, file cleanup, acknowledgments and resolution to the operator. Use a dedicated MCP credential with read-only grants so the daemon enforces this boundary too.

[Browse test reports](./test-reports/index.mdx)

## How the browser opens a report

The Node.js worker receives the outgoing webhook. A separate Node.js reader serves the HTML archive. The numbered arrows show the usual investigation path (1–11) and the browser requests that follow (12–14).

1. **Open the link (12).** The reader redirects the browser to an access check on the Grafana host. The browser sends its Grafana session cookie only to that host.
2. **Check group access (13).** The reader forwards only the `grafana_session` cookie to the internal Grafana service. Once Grafana confirms access, the browser submits a single-use ticket to the report host. The ticket expires after 15 seconds.
3. **Read the report (14).** The reader consumes the ticket and sets its own `__Host-oncall-report` cookie for two minutes. It keeps the access grant in memory and reads the HTML from the shared volume. A new session requires another access check.

## Run an investigation

### 1. Open the alert group

In Grafana, go to **OnCall → Alert groups**. Open the group and check that the alert names the resource you want to investigate.

![Grafana OnCall navigation with Alert groups selected](../images/alert-groups.jpg)

### 2. Open the webhook menu

In the alert group, choose **Actions → Trigger webhook**. The controls next to **Actions** depend on the group’s current state.

**Resolved.** The demo group below shows **Unresolve** next to **Actions**. Leave the group resolved to investigate the earlier alert. Open **Actions** and select **Trigger webhook**.

![Resolved demo group with the Actions menu open at Trigger webhook and the Timeline on the right](../images/alert-actions-wide.jpg)

**Firing.** The toolbar offers **Silence for**, **Acknowledge** and **Resolve**. To start the same investigation while the alert is active, open **Actions** beside **Resolve** and choose **Trigger webhook**. Those other controls change how OnCall handles the alert.

![Firing alert group with Silence for, Acknowledge, Resolve and Actions in the toolbar](../images/firing-controls.jpg)

### 3. Start the investigation

Choose **Investigate root cause via MCP** and click **Trigger webhook**. The [example configuration](#connect-grafana-oncall) uses this name for the outgoing webhook. If the list is empty, check the webhook’s integration filter and team access.

![Grafana OnCall dialog with Investigate root cause via MCP selected and the Trigger webhook button enabled](../images/investigate.jpg)

### 4. Follow the run in Timeline

Select **Resolution notes only**. The worker posts **Investigation started** when it accepts the request. Keep the run ID to match the result if someone investigates the same incident again.

![Timeline filtered to resolution notes, showing the investigation start message](../images/resolution-notes.jpg)

### 5. Open the report

Find **Investigation report** with the same run ID. The final note links to the [incident history](#find-an-incident-or-compare-runs) and the HTML report for this run. Older notes may show only the report link.

![Investigation report note in Grafana OnCall](../images/report-note.jpg)

_Screenshots show a test alert. The crops omit run IDs and private report URLs._

Choose **English** or **Русский**. Check the proposed cause against the measurements and logs before making changes. If the report cannot confirm the cause, start with the next check it recommends.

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

[service.mts](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/src/service.mts) authenticates the webhook and fetches the group from OnCall. It verifies the integration, matches alert labels to one trusted node and checks the service and mount map. A Node Exporter instance can be a pod address. The worker connects to the configured HTTPS endpoint for the node. A failed Kubernetes Job can identify the metrics exporter, so the worker looks up the Job’s pod and node first.

| Source | What the worker reads |
| --- | --- |
| [Linux MCP daemon](../../intro.md) | Load, CPU, paging, memory, I/O, top processes, disk usage and selected journal counters. A disk scan stays on the approved filesystem. |
| [Prometheus](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/src/monitoring.mts) | Node Exporter metrics, Kubernetes workload identity and measurements near the start of the alert. |
| [VictoriaLogs](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/src/monitoring.mts) | Error counts and selected error codes and paths for the relevant workload. |
| [Grafana](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/src/archive.mts) | Links to the underlying measurements. The worker draws charts from stored samples, so the report can show the evidence later. |

The Node.js worker calls the OpenAI Responses API directly. It sends selected alert fields, a list of available checks and compact evidence. The model can ask for named checks in up to two rounds. The worker validates each request and runs the checks itself. **Six MCP attempts** are available per run, including failed checks.

### How the report editor checks a draft

The [editor](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/src/editor.mts) checks the English and Russian sections before publication. It checks for missing evidence, a specific cause, steps the operator can take and a result the operator can verify. For example, if the log shows the same file error repeatedly, a diagnosis that says only “the Job failed” omits the operation and path.

The worker can ask for **one revision** within the existing time and model request limits. The editor receives the draft and measurements already collected. It cannot request another MCP check. The worker reviews the revised text before accepting it. For inode alerts with valid counters, it can calculate the gap to the runbook’s target and generate a bilingual report locally. The operator still needs to verify any proposed cause against the measurements.

The report uses example node and IP labels. Measurements can still include resource names, file paths and error details. Check which data your organization permits in model requests and reports.

## Describe the monitored environment

The worker reads node addresses, MCP endpoints and exporter labels from `config/topology.json`. It reads monitoring endpoints from `config/monitoring.json` and the investigation instructions from `config/agent.md`. Keep credentials in Kubernetes Secrets. Use the same node name in the topology, alert labels and volume affinity.

For example, if a node exporter pod reports low disk space, the map tells the agent to check the host mount. Prometheus provides the earlier samples. MCPD checks the mount as it looks now. The worker uses its private target map and monitoring configuration to connect to those services.

### Sample alert labels

This is a single-node example. The exporter runs in a pod. Its address differs from the Linux host address. Match the node, exporter and mount with the same entry in the private topology.

```json
{
  "alertname": "NodeFilesystemSpaceFillingUp",
  "job": "node-exporter",
  "node": "node01",
  "instance": "192.0.2.44:9100",
  "mountpoint": "/mnt/data"
}
```

### How the agent selects checks

The worker resolves the alert against the configured node and its exporters. The example below uses documentation addresses. The worker contacts each source inside the deployment. The model receives the evidence and names of allowed checks.

```text
node01  192.0.2.20  (one K3s node)
  Linux host
    MCPD  https://192.0.2.20:9091/mcp
      /usr/local/bin/kubectl  ->  read-only K3s context
  kube-system
    ServiceLB  ->  Traefik on 443  ->  webhook or report reader
  oncall
    Grafana OnCall  ->  diagnostics worker  ->  OpenAI Responses API
    diagnostics worker  ->  report volume  ->  report reader
  monitoring
    Node Exporter pod  192.0.2.44:9100  <-  Prometheus scrapes /metrics
    Log collector  ->  VictoriaLogs
    Grafana  ->  Prometheus and VictoriaLogs
```

Node Exporter reads the Linux host's counters. Its pod address can change. Match the alert's `instance` to `exporters` in the private configuration before contacting MCPD. The worker uses **192.0.2.20** for the host and **192.0.2.44:9100** for the scrape target in this example.

For a pod readiness alert, the worker checks the affected workload in Prometheus, searches VictoriaLogs for that pod and asks MCPD for Warning events and pod status. It offers the model additional views only when the resource supports them. The worker validates the view, binds the namespace, and calls `system/execute` with a fixed `kubectl get` argument list. Each run permits at most six MCP attempts, including failures. The worker can offer a quota check for a quota alert or a ReplicaSet check for a Deployment. A Job investigation uses the Warning events view.

The worker sends a separate request for a structured English and Russian report. The model supplies the findings, evidence, cause, next steps and recovery checks. The worker validates both versions, draws charts from the measurements, saves the HTML on the reports volume and posts the links in OnCall.

## Configure the worker

Work in a private deployment copy. The example hosts use `example.com` and documentation addresses. Keep live topology, credentials, report files and cluster access files out of public commits.

[Kustomize](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/kustomization.yaml) builds four ConfigMaps. The two code maps, `oncall-diagnostics-source` and `oncall-reports`, mount the worker and reader modules at `/app`. The worker reads `oncall-diagnostics-settings` from `/config`.

| Settings file | What to set |
| --- | --- |
| [worker.json](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/config/worker.json) | Set `integrationId` to the integration that owns the alert groups. Set `oncallApi` to the internal API base including the trailing slash. Set `reportOrigin` to the HTTPS report origin. Replace `model` with a model ID available to your project. The worker requests `medium` reasoning and up to 5,700 output tokens per response. |
| [agent.md](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/config/agent.md) | Defines the senior SRE role, read-only rules, evidence requirements and English and Russian report format. |
| [runbooks.json](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/config/runbooks.json) | Maps alert names to additional instructions. For example, the filesystem runbook asks for measured paths, the gap in bytes and verification after cleanup. A runbook cannot grant access to a new MCP tool. |
| [topology.json](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/config/topology.json) | Set the Kubernetes node name, IP, HTTPS MCP endpoint, exporter targets, services by namespace and permitted mounts. Configure one node per worker. Recheck exporter targets after a rollout. |
| [monitoring.json](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/config/monitoring.json) | Set the internal Prometheus and VictoriaLogs URLs, public Grafana origin and dashboard path. The sample expects the worker to reach the query endpoints over the cluster network. |

The worker also enforces the check budget and validates model output in [service.mts](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/src/service.mts). Changing the prompt alone cannot increase the budget. Choose a model that supports the configured reasoning effort and structured output. The model receives the results through the worker.

### Choose the node and exporter

`192.0.2.20` belongs to `192.0.2.0/24` (TEST-NET-1), a [range reserved for documentation](https://www.rfc-editor.org/rfc/rfc5737#section-3). The example addresses describe two different roles. Replace both in a private copy of [topology.json](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/config/topology.json).

- Replace `node01` with the Kubernetes node name. Match the hostname in [storage.yaml](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/k8s/storage.yaml) to the node holding the archive.
- Set `ip` to the host address reachable from the worker. Use the same IP in `mcp_endpoint`, with the daemon’s HTTPS port and `/mcp` path. The certificate must cover this IP. A pod’s loopback address points back to the pod.
- Set `exporters` to the exact `instance` labels of this node’s Node Exporter targets in Prometheus. The example `192.0.2.44:9100` is a scrape target. An exporter pod can have a different IP from its host.
- Match `services` to the service names in each namespace. Limit `mounts` to paths the daemon can inspect on this node.

### Use the correct Grafana address

| Field in [monitoring.json](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/config/monitoring.json) | Example | Who connects |
| --- | --- | --- |
| `grafanaService` | `http://grafana.monitoring.svc.cluster.local` | The report reader calls the OnCall plugin through this Kubernetes Service to check the signed-in user’s access. |
| `grafanaPublicUrl` | `https://grafana.example.com` | The browser follows sign-in redirects, alert group links, dashboard links and Grafana Explore links here. |

The `oncall-diagnostics-monitoring` ConfigMap contains just `monitoring.json`. The worker reads this file from `/config`. The reader gets the same JSON through `GRAFANA_CONFIG` in [web.yaml](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/k8s/web.yaml). It has no worker credentials. Kubernetes selects whole ConfigMap entries, so the reader parses the two fields at startup. Keep this file free of credentials.

Earlier configurations can still use `grafana` for the public origin. Existing reader deployments can supply `GRAFANA_ORIGIN` and `GRAFANA_SERVICE` as fallbacks. A service address must be configured separately. Restart reader pods after changing the ConfigMap if you deploy without Kustomize’s name hashes.

### Provide credentials

Create the following Kubernetes Secrets in `oncall` through your secret manager. The manifests reference them by name. The reader uses a Grafana session to check group access and mounts the report volume read-only.

| Secret | Required keys |
| --- | --- |
| `oncall-diagnostics-auth` | `webhook.token` (the webhook password), `oncall.token` (the complete OnCall Authorization header value), `mcp.token` (raw bearer token) and `mcp-ca.pem` (CA certificate). |
| `oncall-diagnostics-gateway` | `users` with an htpasswd entry for `oncall`. Use the same password as `webhook.token`. |
| `oncall-diagnostics-openai` | `OPENAI_API_KEY` for Responses API requests. |

Use an OnCall API account that can read the group and create resolution notes. Restrict the MCP daemon to the intended network, paths and tools. The worker asks for privileged disk usage on approved paths. Grant only the read-only operations required for those paths. Check the report for missing measurements when the daemon denies a request.

### Investigate Kubernetes workloads

In a private copy of the topology, set `workloadNamespaces` on a node that owns the workloads. For example, `"workloadNamespaces": ["orders"]` lets the worker investigate supported Kubernetes alerts in `orders`. An empty list disables this path. Use one trusted cluster per worker. A namespace by itself cannot identify a node in a multi-node cluster.

Keep the allowed namespaces in `kubectl.namespaces` and `workloadNamespaces` in sync with the read-only grants. The worker selects the affected resource before querying Prometheus. For a Deployment it follows ReplicaSet ownership. For a pod it filters on the exact pod and container. It skips a namespace-wide log search if it cannot identify the workload. A grouped alert can include several failures. The worker checks at most six distinct resources and reports how many it skipped. For one or two resources it also looks for matching log signals. Larger groups use the available reads for metrics first.

For example, when a pod exits with code 137, compare the termination reason, the container limit and its last logs. A confirmed `OOMKilled` status applies to that container. A quota alert describes reservations. Neither measurement alone establishes memory pressure on the host.

### Show the setting behind an alert

For a quota alert, the report identifies the namespace, quota and resource. If only Prometheus is available, the report labels the enforced limit as a measurement. To include fields from a live ResourceQuota or Deployment, configure `workloadNamespaces` first. Mount a projected service account token and the Kubernetes CA as `token` and `ca.crt` under `/var/run/oncall-config/` in the worker. Allow HTTPS to the Kubernetes API. Grant only `get` for the named `resourcequotas` or `deployments.apps` in the selected namespace. The default deployment has no API token. The worker selects fields from the object at check time. The object may have changed since the alert fired.

For a Linux unit, add a `configuration` array to its node in your private topology. Each entry matches the alert name and the node exporter’s `name` label. For example, the following rule checks a file maintained by the operator.

```json
{
  "configuration": [
    {
      "alert": "ExampleUnitFailed",
      "unit": "example.service",
      "path": "/etc/systemd/system/example.service",
      "setting": "LimitNOFILE"
    }
  ]
}
```

Use the exact exporter job `node-exporter`. The MCP identity needs `files/read` for the selected file. The worker reads up to 200 lines and counts the attempt against the six checks. The report includes the full path, line number and up to two lines on either side. An ellipsis marks omitted content. A missing or repeated setting yields no excerpt.

For XML, select an approved numeric setting such as `maxThreads` in a file such as `/etc/example/server.xml`. Put the element `<maxThreads>32</maxThreads>` or the attribute `maxThreads="32"` on its own line. The [extractor](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/src/configuration.mts) lists supported settings. The model sees only the matched directive from the file. The report keeps selected context and omits other values and comments. Confirm which file the service loaded before changing a setting.

## Deploy on Kubernetes

Follow the [installation guide](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/docs/install.md) to replace the example IPs, hostnames, IDs and cluster paths, then verify one investigation.

Use Node.js 24 and `kubectl` with Kustomize. The manifests assume an existing `oncall` namespace, Grafana with the OnCall plugin, Traefik with the listed CRDs, and a TLS resolver. Check your cluster context and DNS records before deploying.

1. In [storage.yaml](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/k8s/storage.yaml), select the monitored node and an existing local directory writable by UID and GID `1001`. The worker writes the HTML files and indexes. The reader uses the same claim. The volume has a `Retain` policy. Back up the directory separately because a local volume depends on its node.
2. Set both public hostnames in [web.yaml](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/k8s/web.yaml) and the report hostname in [worker.yaml](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/k8s/worker.yaml). Match them to `grafanaPublicUrl` and `reportOrigin`. Both public hostnames need valid TLS certificates. Route `/oncall-reports/` on the Grafana host to the reader.
3. Verify the Traefik namespace and pod labels, certificate resolver and network policies. Allow the worker to reach OnCall, the MCP daemon, monitoring services and OpenAI. The reader needs access to Grafana.

Run the tests and render the manifests from the repository root.

```sh
node --test oncall-diagnostics/test/*.mts
kubectl kustomize oncall-diagnostics
```

Review the rendered hosts, ConfigMap mounts and volume affinity. Apply the reviewed configuration to the selected cluster with `kubectl apply -k oncall-diagnostics`. Wait for both `oncall-diagnostics` and `oncall-reports` to become ready in `oncall`. Rebuild and apply the manifests after changing the settings or code.

### Connect Grafana OnCall

Open **OnCall → Outgoing webhooks**. Add a webhook for the integration in `worker.json`.

Under **Trigger Type**, select **Manual or Escalation Step**. This lets the operator start a run from the alert group. For an automatic run, add the same webhook to the test escalation chain and assign that chain to the test route. Use one trigger per test so you can match each report to the action that started it.

![Grafana OnCall Trigger Type menu with Manual or Escalation Step selected](../images/trigger-setting.png)

Use these settings for the manual investigation shown in the screenshots.

| Field | Example setting |
| --- | --- |
| Name | `Investigate root cause via MCP` |
| Trigger Type | Manual or Escalation Step |
| Method | `POST` |
| URL | `https://oncall-diagnostics.example.com/internal/oncall-diagnostics/v1/collect` |
| Authentication | HTTP Basic, username `oncall` and the password from `webhook.token` |
| Body | Send the complete JSON event with the integration, group, event time and alert payload. |

[webhook.mts](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/src/webhook.mts) accepts `alert_group.id` or `alert_group_id` and requires a matching integration ID. Keep all grouped alerts in `alert_payload`. The worker can fetch the last payload from OnCall when the event omits it. The [webhook tests](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/test/webhook.test.mts) include a complete example.

## Troubleshoot a run

| Symptom | Check |
| --- | --- |
| No start note | Check the delivery status. `401` indicates an authentication failure. A mismatched integration can produce `403`. The worker handles one investigation at a time. Retry a different event after `429`. |
| HTTP `202` but no report link | Check the worker log for the group and run ID. Acceptance precedes the group lookup, note creation and file writes. Verify the API account and volume permissions. |
| No node measurements | Compare the group labels with the configured exporter, namespace, service and mount. Check the MCP CA and read grants. |
| The report does not open | Sign in on the Grafana host. Check access to the alert group and both Traefik routes. The report reader verifies group access through the Grafana plugin. |

For an end-to-end check, follow the [test guide](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/docs/replay.md). It separates offline model evaluation from a live test that passes through Prometheus, Alertmanager and OnCall.

### Optional Grafana image renderer

The [renderer](https://github.com/nucleusv/linux-mcp-daemon/tree/main/oncall-diagnostics/renderer/) runs separately in `infra`. Grafana calls it over a ClusterIP service. The report charts use the worker’s own SVG renderer. To export Grafana panels as PNG, build [the image](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/renderer/Dockerfile) with the exact tag in [renderer.yaml](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/renderer/renderer.yaml) and load it on every eligible node. The example uses `imagePullPolicy: Never`.

Provide the same `grafana-renderer-auth` Secret with key `token` in `monitoring` and `infra`. Apply [browser.yaml](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/renderer/browser.yaml) before [renderer.yaml](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/renderer/renderer.yaml) and merge [grafana-values.yaml](https://github.com/nucleusv/linux-mcp-daemon/blob/main/oncall-diagnostics/renderer/grafana-values.yaml) into Grafana’s Helm settings. Check the callback hostname and network policy. Export a panel over a fixed interval and verify the image shows the title, values and timestamps.
