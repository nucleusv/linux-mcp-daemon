# Install OnCall Diagnostics

Use this guide with the [public example](../README.md). The manifests use example addresses. Make a private deployment copy of `oncall-diagnostics/` before editing. Run the commands below from the directory containing that copy. The worker accepts one trusted node and one OnCall integration.

From the **public template** directory, check the indexed files before copying them. This command reads the Git index, so stage only the public examples you intend to publish.

```sh
cd oncall-diagnostics
node scripts/check-public.mts
cd ..
```

**Keep the configured copy private.** The checker can flag your own hostnames, IP addresses and identifiers after you replace the examples. This is expected. Never publish filled-in files, credentials or a rendered private manifest to the public branch.

## 1. Map the monitored host

Start with [topology.json](../config/topology.json). `192.0.2.20` and `192.0.2.44` are documentation addresses in TEST-NET-1. Use your own values.

| Field | Replace it with | How to check |
| --- | --- | --- |
| `version` and `cluster` | Keep schema version `1`. Set `cluster` to a description of your environment. | The node name, exporter and service map determine the target. |
| `nodes.node01` | Rename `node01` to the exact Kubernetes node name. Keep one entry. | Compare with the `node` label on a real alert and the node inventory. |
| `ip` | Host interface reachable from the worker network. | Check the route from the cluster to the host. Pod loopback points at the pod itself. |
| `mcp_endpoint` | `https://<host-ip>:<mcpd-port>/mcp` | Match the IP to `ip`. Verify the certificate’s IP subject alternative name and the CA in `mcp-ca.pem`. |
| `mcp_scope` | Keep `kubernetes` for this deployment. | Verify the listener accepts the worker’s source network and requires bearer authentication. |
| `exporters` | Exact Prometheus target labels, including ports. | Run `up{job="node-exporter"}` in Grafana Explore and copy the `instance` values for this node. A target can be an exporter pod. |
| `services` | Kubernetes namespaces and the service labels allowed in each. | Match actual `namespace` and `service` labels. Include the metrics service for Job alerts. |
| `mounts` | Filesystems the worker may inspect. | Compare with the `mountpoint` label on `node_filesystem_avail_bytes`. Each path also needs a read grant in the MCP daemon. |

A metrics instance identifies a scrape target. It cannot select a new MCP endpoint. The worker validates the node map before it starts. A webhook cannot add a mount or supply an alternate host.

## 2. Set the API URLs and model

Fill in [worker.json](../config/worker.json).

| Field | Value |
| --- | --- |
| `integrationId` | Replace `REPLACE_WITH_ONCALL_INTEGRATION_ID` with the integration ID of the group you will investigate. A short incident number and a webhook ID identify different resources. |
| `oncallApi` | Base URL of the OnCall engine reachable from the worker. Include the API version and final slash. Confirm the account can read groups and create resolution notes. |
| `reportOrigin` | Public HTTPS origin of the report website. Use just the scheme, host and optional port. |
| `model` | Replace `REPLACE_WITH_MODEL_ID` with a model ID that your project can use with the Responses API and structured outputs. |
| `reasoningEffort` and `maxOutputTokens` | Keep the sample values for the first test if the model supports them. They apply per response. The worker enforces its own MCP budget. |

[agent.md](../config/agent.md) contains the general investigation instructions. [runbooks.json](../config/runbooks.json) adds instructions for matching alert names. Review access rules and the evidence sent to OpenAI before using live data.

Configure the data sources in [monitoring.json](../config/monitoring.json).

| Field | What to verify |
| --- | --- |
| `prometheus` | Internal service URL and port. The worker queries `/api/v1/query` and `/api/v1/query_range`. |
| `victoriaLogs` | Internal query URL and port. The log collector must supply the fields used by [monitoring.mts](../src/monitoring.mts). |
| `grafanaService` | Service URL for the report reader. In `http://grafana.monitoring.svc.cluster.local`, `grafana` is the Service and `monitoring` is its namespace. Include the Service port if it differs from the scheme’s default. |
| `grafanaPublicUrl` | Grafana’s HTTPS browser origin. The reader uses it for sign-in redirects. The worker uses it for Grafana links. |
| `dashboard` | Path of the Node Exporter dashboard starting with `/d/`. Check its UID, instance variable and data source. |

Open a known alert group while signed in to Grafana. Confirm Grafana can return it from the OnCall plugin for that user. The reader uses the user’s session for the catalog and group permissions. Leave tokens and passwords out of these JSON files.

## 3. Match the manifests to the cluster

| File | Check before deploying |
| --- | --- |
| [storage.yaml](../k8s/storage.yaml) | Replace `node01` with the hostname label of the archive node. Replace `/var/lib/oncall-diagnostics/reports` with a prepared directory on that node. Verify UID and GID `1001` can write there. Size the PV and PVC for the archive. |
| [web.yaml](../k8s/web.yaml) | Replace `grafana.example.com` and `oncall-diagnostics.example.com` in host rules. Set `REPORT_ORIGIN` to the exact `reportOrigin`. Keep the Grafana bridge at `/oncall-reports/`. The reader obtains `GRAFANA_CONFIG` from the monitoring ConfigMap. |
| [worker.yaml](../k8s/worker.yaml) | Use the same report hostname for the POST route. Check the Traefik pod and namespace labels in the NetworkPolicy, and the `websecure` entry point and `letsencrypt` resolver in both route files. |
| [kustomization.yaml](../kustomization.yaml) | The sample uses the `oncall` namespace. If you choose a different name, update the resources, PV claim reference, service DNS names and Secret locations together. |
| [Renderer](../renderer/) | Optional. The main Kustomization excludes it. If you need PNG exports, review the image tag, namespace labels, callback address, shared token and network policy in the [renderer instructions](../README.md#optional-grafana-image-renderer). |

Check the active Kubernetes context, node inventory, namespaces and Service ports.

```sh
kubectl config current-context
kubectl get nodes -L kubernetes.io/hostname
kubectl get namespace oncall
kubectl -n monitoring get services
```

Provision the [three referenced Secrets](../README.md#provide-credentials) in the worker namespace using your secret manager. Verify their names and key counts. The command below lists metadata without printing Secret values.

```sh
kubectl -n oncall get secret oncall-diagnostics-auth oncall-diagnostics-openai oncall-diagnostics-gateway
```

## 4. Validate and deploy

Run tests with Node.js 24 or newer. Check that the examples below are gone from your private configuration. The search prints only filenames. Review any matches before applying.

```sh
node --test oncall-diagnostics/test/*.mts
rg -l 'REPLACE_WITH_|example\.com|192\.0\.2\.|node01' oncall-diagnostics/config oncall-diagnostics/k8s
kubectl kustomize oncall-diagnostics
kubectl apply --dry-run=server -k oncall-diagnostics
```

Review the rendered ConfigMaps before sharing output. They can contain node and service details. Verify that the reader mounts the report claim read-only and has no worker Secret. After reviewing the target cluster, apply the same directory.

```sh
kubectl apply -k oncall-diagnostics
kubectl -n oncall get pvc oncall-reports
kubectl -n oncall rollout status deployment/oncall-reports
kubectl -n oncall rollout status deployment/oncall-diagnostics
```

Expect a bound claim and two ready deployments. If a pod stays pending, verify PV affinity and the hostname label. A ready worker can still have an invalid API token or an unreachable MCP endpoint.

## 5. Verify one full investigation

1. [Configure the outgoing webhook](../README.md#connect-grafana-oncall). Replace the URL’s example host with `reportOrigin`. Select a group owned by the configured integration.
2. Trigger the webhook once. Check its HTTP response and the start note. A `202` means the worker accepted the delivery.
3. Open the final note. Its two links should point to the incident history and this run’s HTML report. Verify that Grafana links open the public Grafana hostname and display the intended time range.
4. Check the report’s measurements and the English and Russian views. Use the daily and global links. A user who cannot open the group in Grafana should not see the report.
5. Run the webhook again on the same group. Confirm that the history shows both reports and the first HTML link still opens the original findings.

### Check the clock and the evidence links

1. Compare the report’s measurement time with the source timestamp in UTC. The report and daily catalog use `Europe/Moscow` (MSK, UTC+3). A measurement at `21:42:20Z` on December 27 belongs to December 28 at `00:42:20 MSK`. The stored UTC timestamp stays the same.
2. Open a chart’s Grafana Explore link. Compare the expression, data source and time window with the chart. Check that `from` and `to` are absolute Unix timestamps in milliseconds. The same values appear in the Explore pane’s `range`. Reopening the link later should show the same window.
3. Compare the cause with a measured error, file path or count. The [editor](../src/editor.mts) checks both language versions and may request one rewrite using the existing measurements. Review its result against the chart or log sample. For example, a high directory entry count alone cannot identify the process that created the files.

Run the focused tests from the repository root. They cover the Moscow day boundary, archived Grafana links, a single editorial revision and the measured inode fallback.

```sh
node --test oncall-diagnostics/test/display.test.mts oncall-diagnostics/test/editor.test.mts
```

For a controlled workload failure, use the [end-to-end test procedure](replay.md#check-the-full-path). An operator owns the test setup and cleanup.
