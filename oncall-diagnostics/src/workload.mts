import { query } from './monitoring.mts';
import type { Sources } from './monitoring.mts';

/** The allowlist comes from local topology. Alert labels only select objects within it. */
export type WorkloadScope = {
  alert: string;
  namespace: string;
  labels: Record<string, unknown>;
  allowedNamespaces: readonly string[];
};

type Chart = { title: string; unit: string; metric: string; expression: string };
type Selection = {
  kind: string;
  name: string;
  fields: Record<string, string>;
  traces: Chart[];
  limitation: string;
  pod?: string;
  container?: string;
  owner?: string;
  resource?: string;
};

/** Accept literal DNS labels only. Dotted Kubernetes object names can span 253 characters. */
function resource(value: unknown, dotted = true): string {
  const dns = /^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$/;
  if (
    typeof value !== 'string' ||
    value.length > (dotted ? 253 : 63) ||
    !value.split('.').every((part) => dns.test(part))
  )
    throw Error('Invalid Kubernetes resource');
  return value;
}

/**
 * Build exact selectors for the affected object. A kube-state-metrics pod label on
 * a controller series identifies the exporter, so resolve its workload pods by owner.
 * @throws If any required selector is missing, malformed or outside the allowlist.
 */
export function workloadPlan(scope: WorkloadScope): Selection {
  const { alert, namespace, labels, allowedNamespaces } = scope;
  resource(namespace, false);
  if (
    !allowedNamespaces.includes(namespace) ||
    labels.namespace !== namespace ||
    labels.alertname !== alert ||
    namespace === 'unknown'
  ) {
    throw Error('Unapproved workload');
  }
  const ns = 'namespace="' + namespace + '"';
  const cluster = labels.cluster;
  if (
    cluster != null &&
    (typeof cluster !== 'string' || !/^[A-Za-z0-9_.-]{1,100}$/.test(cluster))
  ) {
    throw Error('Invalid cluster');
  }
  const scopeLabel = ns + (cluster ? ',cluster="' + cluster + '"' : '');
  const state = scopeLabel + ',job="kube-state-metrics"';
  const fields: Record<string, string> = {};
  const traces: Chart[] = [];
  function measure(
    key: string,
    metric: string,
    expression: string,
    title?: string,
    unit = 'count',
  ) {
    fields[key] = expression;
    if (title) traces.push({ title, unit, metric, expression });
  }
  const result = (kind: string, name: string, limitation: string) => ({
    kind,
    name,
    limitation,
    fields,
    traces,
  });
  if (alert === 'TargetDown') {
    const service = resource(labels.service);
    if (typeof labels.job !== 'string' || !/^[A-Za-z0-9_.:/-]{1,160}$/.test(labels.job)) {
      throw Error('Missing scrape job');
    }
    const up = 'up{' + scopeLabel + ',service="' + service + '",job="' + labels.job + '"}';
    measure(
      'failedPercent',
      'up',
      '100 * sum(1 - ' + up + ') / count(' + up + ')',
      'Targets failing scrapes',
      '%',
    );
    measure('targets', 'up', 'count(' + up + ')', 'Discovered targets', 'targets');
    measure('failed', 'up', 'sum(1 - ' + up + ')', 'Failed scrapes', 'targets');
    measure('lowestSuccess15m', 'up', 'min(min_over_time(' + up + '[15m]))');
    return {
      ...result(
        'Service',
        service,
        'A failed scrape does not identify the network fault or prove an application outage. Check the target error, service endpoints, port and network policy.',
      ),
      owner: up,
    };
  }
  if (alert === 'KubeQuotaAlmostFull' || alert === 'KubeQuotaFullyUsed') {
    const quota = resource(labels.resourcequota);
    const key = labels.resource;
    if (
      typeof key !== 'string' ||
      !/^[a-z0-9][a-z0-9.-]{0,62}(?:\/[a-z0-9][a-z0-9_.-]{0,62})?$/.test(key)
    ) {
      throw Error('Missing quota resource');
    }
    const metric = 'kube_resourcequota';
    const base =
      metric + '{' + state + ',resourcequota="' + quota + '",resource="' + key + '",type=';
    const used = 'max(' + base + '"used"})';
    const hard = 'max(' + base + '"hard"})';
    const unit = /memory|storage/.test(key) ? 'bytes' : key.endsWith('cpu') ? 'cores' : 'count';
    measure('usedPercent', metric, '100 * ' + used + ' / (' + hard + ' > 0)', 'Quota used', '%');
    measure('used', metric, used, 'Quota in use', unit);
    measure('hard', metric, hard, 'Quota limit', unit);
    return {
      ...result(
        'ResourceQuota',
        quota,
        'Quota usage reflects reservations in this namespace. Check admission errors before claiming a request failed. Compare the resource with the quota before proposing a change.',
      ),
      resource: key,
    };
  }
  if (
    ['KubePdbNotEnoughHealthyPods', 'KubePodDisruptionBudgetNotEnoughHealthyPods'].includes(alert)
  ) {
    const name = resource(labels.poddisruptionbudget);
    for (const [key, suffix, title] of [
      ['currentHealthy', 'current_healthy', 'Healthy pods'],
      ['desiredHealthy', 'desired_healthy', 'Required healthy pods'],
      ['allowedDisruptions', 'pod_disruptions_allowed', 'Allowed disruptions'],
      ['expectedPods', 'expected_pods', 'Expected pods'],
    ]) {
      const metric = 'kube_poddisruptionbudget_status_' + suffix;
      measure(
        key,
        metric,
        'max(' + metric + '{' + state + ',poddisruptionbudget="' + name + '"})',
        key === 'expectedPods' ? undefined : title,
        'pods',
      );
    }
    return result(
      'PodDisruptionBudget',
      name,
      'The budget reports aggregate health only. Check its selector and matching pod conditions. A health deficit alone cannot identify a pod or prove an eviction failed.',
    );
  }

  let pod: string | undefined;
  let container: string | undefined;
  let owner: string | undefined;
  let kind: string;
  let name: string;
  let limitation: string;
  const podAlert = [
    'CPUThrottlingHigh',
    'KubePodCrashLooping',
    'KubePodNotReady',
    'KubeContainerWaiting',
  ].includes(alert);
  if (podAlert) {
    name = pod = resource(labels.pod);
    kind = 'Pod';
    if (
      alert === 'CPUThrottlingHigh' ||
      alert === 'KubeContainerWaiting' ||
      (alert === 'KubePodCrashLooping' && labels.container)
    ) {
      container = resource(labels.container, false);
    }
    limitation =
      'A readiness gauge cannot identify a failing probe or its configuration. Check the latest container state, restart delta and scoped log counts before attributing an outage.';
  } else if (alert === 'KubeJobFailed') {
    name = resource(labels.job_name);
    kind = 'Job';
    const match = state + ',job_name="' + name + '"';
    measure(
      'failedCondition',
      'kube_job_failed',
      'max(kube_job_failed{' + match + ',condition="true"})',
      'Job failure condition',
      'state',
    );
    measure(
      'failedPods',
      'kube_job_status_failed',
      'max(kube_job_status_failed{' + match + '})',
      'Failed pods',
      'pods',
    );
    limitation =
      'A Job failure alone does not prove an out-of-memory kill. Prefer an observed OOMKilled reason on an owned pod over a guess based on exit code 137 or an application log.';
  } else if (alert === 'KubeDeploymentRolloutStuck' || alert === 'KubeDeploymentReplicasMismatch') {
    name = resource(labels.deployment);
    kind = 'Deployment';
    const match = state + ',deployment="' + name + '"';
    measure(
      'desired',
      'kube_deployment_spec_replicas',
      'max(kube_deployment_spec_replicas{' + match + '})',
      'Desired replicas',
      'pods',
    );
    measure(
      'available',
      'kube_deployment_status_replicas_available',
      'max(kube_deployment_status_replicas_available{' + match + '})',
      'Available replicas',
      'pods',
    );
    measure(
      'updated',
      'kube_deployment_status_replicas_updated',
      'max(kube_deployment_status_replicas_updated{' + match + '})',
      'Updated replicas',
      'pods',
    );
    measure(
      'progressingFalse',
      'kube_deployment_status_condition',
      'max(kube_deployment_status_condition{' + match + ',condition="Progressing",status="false"})',
    );
    measure(
      'replicaFailure',
      'kube_deployment_status_condition',
      'max(kube_deployment_status_condition{' +
        match +
        ',condition="ReplicaFailure",status="true"})',
    );
    limitation =
      'If the controller cannot create a pod, inspect ReplicaSet creation events and the admission response. Metrics alone do not identify a missing account, quota or permission.';
  } else if (
    alert === 'KubeStatefulSetReplicasMismatch' ||
    alert === 'KubeStatefulSetRolloutStuck'
  ) {
    name = resource(labels.statefulset);
    kind = 'StatefulSet';
    const match = state + ',statefulset="' + name + '"';
    measure(
      'desired',
      'kube_statefulset_replicas',
      'max(kube_statefulset_replicas{' + match + '})',
      'Desired replicas',
      'pods',
    );
    measure(
      'ready',
      'kube_statefulset_status_replicas_ready',
      'max(kube_statefulset_status_replicas_ready{' + match + '})',
      'Ready replicas',
      'pods',
    );
    measure(
      'updated',
      'kube_statefulset_status_replicas_updated',
      'max(kube_statefulset_status_replicas_updated{' + match + '})',
      'Updated replicas',
      'pods',
    );
    measure(
      'updatesChanged10m',
      'kube_statefulset_status_replicas_updated',
      'max(changes(kube_statefulset_status_replicas_updated{' + match + '}[10m]))',
    );
    limitation =
      'A replica gap shows fewer ready pods than requested. Check the affected ordinal and its termination state. Missing readiness does not prove a storage error.';
  } else if (
    [
      'KubeDaemonSetRolloutStuck',
      'KubeDaemonSetNotScheduled',
      'KubeDaemonSetMisScheduled',
    ].includes(alert)
  ) {
    name = resource(labels.daemonset);
    kind = 'DaemonSet';
    const match = state + ',daemonset="' + name + '"';
    for (const [key, suffix, title] of [
      ['desired', 'desired_number_scheduled', 'Desired daemon pods'],
      ['available', 'number_available', 'Available daemon pods'],
      ['updated', 'updated_number_scheduled', 'Updated daemon pods'],
      ['scheduled', 'current_number_scheduled', ''],
      ['misscheduled', 'number_misscheduled', ''],
      ['ready', 'number_ready', ''],
    ]) {
      const metric = 'kube_daemonset_status_' + suffix;
      measure(key, metric, 'max(' + metric + '{' + match + '})', title, 'pods');
    }
    limitation =
      'Compare scheduling, update and availability counts. An updated pod can still be unready. Check pod conditions and probe events before naming an application fault.';
  } else throw Error('Unsupported alert');

  if (!pod) {
    const owned = (kind: string, matcher: string) =>
      'kube_pod_owner{' +
      state +
      ',owner_is_controller="true",owner_kind="' +
      kind +
      '",' +
      matcher +
      '}';
    if (kind === 'Deployment') {
      // A Deployment owns ReplicaSets, which in turn own pods. A prefix match
      // also picks up unrelated deployments that happen to share that prefix.
      const replicas =
        'kube_replicaset_owner{' + state + ',owner_kind="Deployment",owner_name="' + name + '"}';
      const mapped =
        'label_replace(' +
        owned('ReplicaSet', 'owner_name!=""') +
        ', "replicaset", "$1", "owner_name", "(.+)")';
      owner = '(' + mapped + ' and on (namespace,replicaset) ' + replicas + ')';
      measure('ownedReplicaSets', 'kube_replicaset_owner', 'count(' + replicas + ')');
    } else {
      owner = owned(kind, 'owner_name="' + name + '"');
    }
    measure('ownedPods', 'kube_pod_owner', 'count(max by (pod) (' + owner + '))');
  }

  const match =
    (pod ? ',pod="' + pod + '"' : '') + (container ? ',container="' + container + '"' : '');
  const scoped = (expr: string) =>
    owner ? '(' + expr + ' and on(namespace,pod) ' + owner + ')' : expr;
  const gauge = (metric: string, extra = '') => scoped(metric + '{' + state + match + extra + '}');
  const activity = (metric: string, extra = '') =>
    metric +
    '{' +
    scopeLabel +
    ',job="kubelet",metrics_path="/metrics/cadvisor"' +
    match +
    extra +
    '}';
  if (alert === 'CPUThrottlingHigh') {
    const counter = (metric: string) => 'max(increase(' + activity(metric) + '[5m]))';
    const all = counter('container_cpu_cfs_periods_total');
    const blocked = counter('container_cpu_cfs_throttled_periods_total');
    measure(
      'throttledPercent5m',
      'container_cpu_cfs_throttled_periods_total',
      '100 * ' + blocked + ' / (' + all + ' > 0)',
      'Throttled periods · 5 min',
      '%',
    );
    measure(
      'usageCores5m',
      'container_cpu_usage_seconds_total',
      'max(rate(' + activity('container_cpu_usage_seconds_total') + '[5m]))',
      'CPU used · 5 min',
      'cores',
    );
    measure(
      'limitCores',
      'kube_pod_container_resource_limits',
      'max(' + gauge('kube_pod_container_resource_limits', ',resource="cpu",unit="core"') + ')',
      'CPU limit',
      'cores',
    );
    measure(
      'throttledSeconds5m',
      'container_cpu_cfs_throttled_seconds_total',
      counter('container_cpu_cfs_throttled_seconds_total'),
    );
    limitation =
      'The ratio counts scheduling periods with any throttling. It does not measure lost CPU time or latency. Compare CPU demand with the limit and request latency before changing the workload.';
  } else if (pod) {
    measure(
      'ready',
      'kube_pod_status_ready',
      'max(' + gauge('kube_pod_status_ready', ',condition="true"') + ')',
      'Pod ready',
      'state',
    );
    measure(
      'scheduled',
      'kube_pod_status_scheduled',
      'max(' + gauge('kube_pod_status_scheduled', ',condition="true"') + ')',
    );
    measure(
      'running',
      'kube_pod_status_phase',
      'max(' + gauge('kube_pod_status_phase', ',phase="Running"') + ')',
      'Pod running',
      'state',
    );
    measure(
      'pending',
      'kube_pod_status_phase',
      'max(' + gauge('kube_pod_status_phase', ',phase="Pending"') + ')',
    );
  }
  if (kind === 'Job' || pod) {
    const memory = gauge('kube_pod_container_resource_limits', ',resource="memory",unit="byte"');
    measure(
      'memoryLimitBytes',
      'kube_pod_container_resource_limits',
      'max(' + memory + ')',
      kind === 'Job' ? 'Largest container memory limit' : undefined,
      'bytes',
    );
    const used = activity('container_memory_working_set_bytes', ',container!="",container!="POD"');
    measure(
      'peakWorkingSetBytes15m',
      'container_memory_working_set_bytes',
      'max(' + scoped('max_over_time(' + used + '[15m])') + ')',
    );
    measure(
      'oomEvents15m',
      'container_oom_events_total',
      'max(' +
        scoped('increase(' + activity('container_oom_events_total', ',container!=""') + '[15m])') +
        ')',
    );
  }
  const restart = 'kube_pod_container_status_restarts_total';
  measure(
    'maxRestarts15m',
    restart,
    'max(' + scoped('increase(' + restart + '{' + state + match + '}[15m])') + ')',
    pod && alert !== 'CPUThrottlingHigh' ? 'Largest restart increase · 15 min' : undefined,
    'restarts',
  );
  measure('maxRestarts', restart, 'max(' + gauge(restart) + ')');
  measure(
    'lowestContainerReady',
    'kube_pod_container_status_ready',
    'min(' + gauge('kube_pod_container_status_ready') + ')',
  );
  measure(
    'lastExitCode',
    'kube_pod_container_status_last_terminated_exitcode',
    gauge('kube_pod_container_status_last_terminated_exitcode'),
  );
  for (const [key, metric] of [
    ['waiting', 'kube_pod_container_status_waiting_reason'],
    ['terminated', 'kube_pod_container_status_terminated_reason'],
    ['lastTermination', 'kube_pod_container_status_last_terminated_reason'],
    ['unschedulable', 'kube_pod_status_unschedulable'],
  ]) {
    measure(key, metric, gauge(metric) + ' == 1');
  }
  return { ...result(kind, name, limitation), owner, pod, container };
}

type Sample = {
  measurement: string;
  value: number;
  pod?: string;
  container?: string;
  reason?: string;
};
const knownReasons = new Set([
  'OOMKilled',
  'Completed',
  'Error',
  'ContainerCannotRun',
  'CrashLoopBackOff',
  'ContainerCreating',
  'ImagePullBackOff',
  'ErrImagePull',
  'CreateContainerConfigError',
  'CreateContainerError',
  'RunContainerError',
  'InvalidImageName',
  'DeadlineExceeded',
  'Evicted',
  'PodInitializing',
  'BackOff',
]);

/**
 * Read the current Kubernetes object status and its selected counters together.
 * Drop raw metric labels, addresses and free-form reasons from the model input.
 */
async function current(config: Sources, plan: Selection, at: number) {
  const selectors = Object.entries(plan.fields).map(
    ([key, expr]) => 'label_replace((' + expr + '),"measurement","' + key + '","","")',
  );
  // Limit the names returned for scoped log lookups. The aggregate counters
  // above still cover the entire controller, including pods outside this sample.
  if (plan.owner) {
    selectors.push(
      'label_replace(topk(6,max by(pod) (' + plan.owner + ')),"measurement","selectedPod","","")',
    );
  }
  const data = JSON.parse(
    await query(config.prometheus, '/api/v1/query', {
      query: selectors.join(' or '),
      time: String(at),
      timeout: '4s',
    }),
  );
  if (
    data.status !== 'success' ||
    data.data?.resultType !== 'vector' ||
    !Array.isArray(data.data.result)
  )
    throw Error('Invalid measurements');
  const samples: Sample[] = [];
  const pods = new Set<string>();
  if (plan.pod) pods.add(plan.pod);
  for (const row of data.data.result) {
    const { measurement, pod, container, reason } = row.metric;
    const value = Number(row.value?.[1]);
    if (!Number.isFinite(value) || typeof row.value?.[1] !== 'string' || !row.value[1].trim())
      continue;
    if (measurement === 'selectedPod') {
      if (plan.owner && pod && pods.size < 6) pods.add(resource(pod));
      continue;
    }
    if (
      typeof measurement !== 'string' ||
      !Object.hasOwn(plan.fields, measurement) ||
      samples.length >= 40
    )
      continue;
    const sample: Sample = { measurement, value: Number(value.toFixed(5)) };
    if (pod && plan.kind !== 'Service') sample.pod = resource(pod);
    if (container && plan.kind !== 'Service') sample.container = resource(container, false);
    if (knownReasons.has(reason)) sample.reason = reason;
    samples.push(sample);
  }
  return { samples, pods: [...pods] };
}

/**
 * Extract typed application claims from a bounded sample. Ignore any unrecognized
 * text, paths, addresses or other fields. Cluster measurements remain independent.
 */
export function resourceSamples(text: string, kind: 'memory' | 'cpu') {
  const samples: Array<
    { requestedMiB: number; limitMiB: number } | { periods: number; throttledPeriods: number }
  > = [];
  for (const row of text.trim().split('\n').slice(0, 5)) {
    if (!row) continue;
    const message: unknown = JSON.parse(row)._msg;
    if (typeof message !== 'string' || message.length > 512) continue;
    if (kind === 'memory') {
      const sizes = message.match(
        /\b(\d{1,8}) MiB (?:buffer|allocation|request) in (?:a )?(\d{1,8}) MiB cgroup$/i,
      );
      if (sizes && Number(sizes[2]) > 0)
        samples.push({ requestedMiB: Number(sizes[1]), limitMiB: Number(sizes[2]) });
    } else {
      const periods = message.match(/\bnr_periods=(\d{1,13})\b/);
      const blocked = message.match(/\bnr_throttled=(\d{1,13})\b/);
      if (periods && blocked && Number(periods[1]) >= Number(blocked[1])) {
        samples.push({ periods: Number(periods[1]), throttledPeriods: Number(blocked[1]) });
      }
    }
  }
  return samples;
}

/** Fetch only named event counts from a verified pod set. Raw log lines never leave VictoriaLogs. */
async function logs(
  config: Sources,
  namespace: string,
  pods: string[],
  at: number,
  container?: string,
  signal?: 'memory' | 'cpu',
) {
  const podSelector = pods.map((p) => 'kubernetes.pod_name:=' + JSON.stringify(p)).join(' OR ');
  const filter =
    'kubernetes.pod_namespace:=' +
    JSON.stringify(namespace) +
    ' (' +
    podSelector +
    ')' +
    (container ? ' kubernetes.container_name:=' + JSON.stringify(container) : '');
  // Read only counters for named errors. No caller-controlled expression is
  // added to this fixed projection.
  const stats = {
    errors: ['error', 'failed'],
    outOfMemory: ['OOMKilled', 'out of memory'],
    readiness: ['readiness probe failed', 'readiness check'],
    refused: ['ECONNREFUSED', 'connection refused'],
    missing: ['ENOENT', 'no such file or directory'],
    denied: ['EACCES', 'permission denied'],
    quota: ['exceeded quota'],
    throttling: ['nr_throttled', 'CPU throttling'],
  };
  const counters = Object.entries(stats).map(
    ([key, terms]) =>
      'count() if (' +
      terms.map((term) => '_msg:i(' + JSON.stringify(term) + ')').join(' OR ') +
      ') as ' +
      key,
  );
  const range = { start: String(at - 1800), end: String(at) };
  const totals = query(config.victoriaLogs, '/select/logsql/query', {
    ...range,
    query: filter + ' | stats count() as events, ' + counters.join(', '),
    limit: '1',
  });
  // Project only bounded numeric values. A memory request described by the
  // application does not establish the runtime's termination reason.
  const extra = signal
    ? query(config.victoriaLogs, '/select/logsql/query', {
        ...range,
        query:
          filter +
          (signal === 'memory' ? ' _msg:i("MiB") _msg:i("cgroup")' : ' _msg:i("nr_throttled")') +
          ' | fields _msg',
        limit: '5',
      })
        .then((text) => resourceSamples(text, signal))
        .catch(() => undefined)
    : undefined;
  const [text, measurements] = await Promise.all([totals, extra]);
  const row = JSON.parse(text);
  const counts: Record<string, number> = {};
  for (const field of ['events', ...Object.keys(stats)]) {
    const raw = row[field];
    const n = Number(raw);
    if (
      (typeof raw !== 'string' && typeof raw !== 'number') ||
      (typeof raw === 'string' && !/^\d+$/.test(raw)) ||
      !Number.isSafeInteger(n) ||
      n < 0
    )
      throw Error('Invalid log count');
    counts[field] = n;
  }
  return {
    pods,
    container,
    unavailable: undefined,
    windowMinutes: 30,
    counts,
    reportedByApplication: measurements?.length ? measurements : undefined,
    limitation:
      'Counts cover matching application log lines only. Missing or empty logs do not exclude a probe failure or an out-of-memory kill.',
  };
}

/**
 * Read kube-state-metrics and cAdvisor through Prometheus, then conditionally
 * read scoped VictoriaLogs counts. The worker issues no writes or host commands.
 * Each target needs one instant query and up to two scoped log queries, without retries.
 * @returns Independent observations. Unknown data is never represented as zero.
 */
export async function investigateWorkload(
  config: Sources,
  scope: WorkloadScope,
  withLogs = true,
) {
  let plan: Selection;
  try {
    plan = workloadPlan(scope);
  } catch {
    return {
      workloadState: { unavailable: true as const },
      workloadLogs: { unavailable: true as const },
      traces: [],
    };
  }
  const at = Math.floor(Date.now() / 1000);
  const { traces, kind, name, limitation } = plan;
  const now = await current(config, plan, at).catch(() => undefined);
  const pods = now?.pods ?? (plan.pod ? [plan.pod] : []);
  const workloadLogs = withLogs && pods.length
    ? await logs(
        config,
        scope.namespace,
        pods,
        at,
        plan.container,
        scope.alert === 'CPUThrottlingHigh'
          ? 'cpu'
          : kind === 'Job' || scope.alert === 'KubePodCrashLooping'
            ? 'memory'
            : undefined,
      ).catch(() => ({
        unavailable: true as const,
      }))
    : {
        unavailable: true as const,
        reason: withLogs
          ? 'No exact workload pod could be selected. Namespace-wide logs were skipped.'
          : 'The group needed the check budget for per-object measurements. Logs were skipped.',
      };
  const workloadState = {
    kind,
    name,
    limitation,
    namespace: scope.namespace,
    at,
    resource: plan.resource,
    container: plan.container,
    samples: now?.samples ?? [],
    unavailable: now?.samples.length ? undefined : true,
  };
  return { workloadState, workloadLogs, traces };
}

/**
 * Validate the entire group before contacting a source. Scope a check to each
 * distinct object, including containers in a shared pod and quota dimensions.
 * A group can spend six diagnostic reads. One metrics query per object takes
 * precedence over the two optional, narrowly filtered log reads.
 */
export async function investigateGroup(
  config: Sources,
  scope: WorkloadScope,
  members: readonly Record<string, unknown>[],
) {
  const resources = new Map<string, WorkloadScope>();
  for (const labels of members) {
    const selected = { ...scope, labels };
    const plan = workloadPlan(selected);
    const key = JSON.stringify([plan.kind, plan.name, plan.container, plan.resource]);
    resources.set(key, selected);
  }
  const budget = 6;
  const chosen = [...resources.values()].slice(0, budget);
  const results = await Promise.all(
    chosen.map((target) => investigateWorkload(config, target, resources.size <= 2)),
  );
  return {
    members: results.map(({ workloadState, workloadLogs }) => ({ workloadState, workloadLogs })),
    omitted: resources.size - chosen.length,
    // Keep this chart budget independent of the number of incoming alerts.
    traces: results.flatMap(({ traces }) => traces.slice(0, Math.ceil(3 / results.length))).slice(0, 3),
  };
}
