import { test } from 'node:test';
import assert from 'node:assert/strict';
import { investigateGroup, workloadPlan, investigateWorkload, resourceSamples } from '../src/workload.mts';
import type { Sources } from '../src/monitoring.mts';

const ns = 'test-environment';
const config: Sources = {
  prometheus: 'https://prometheus.example.org',
  victoriaLogs: 'https://logs.example.org',
  grafana: 'https://grafana.example.org',
  dashboard: '/d/nodes',
};
function scope(alert: string, labels: Record<string, unknown>) {
  return {
    alert,
    namespace: ns,
    allowedNamespaces: [ns],
    labels: { alertname: alert, namespace: ns, ...labels },
  };
}
const exporter = {
  pod: 'monitoring-exporter',
  container: 'kube-state-metrics',
  service: 'monitoring',
};
type Sample = { metric: Record<string, string>; value: [number, string] };
function sample(measurement: string, value: string, labels: Record<string, string> = {}): Sample {
  return { metric: { measurement, ...labels }, value: [12345678, value] };
}

const scenarios: Array<[string, Record<string, string>, string, string]> = [
  [
    'CPUThrottlingHigh',
    { pod: 'api-0', container: 'api' },
    'Pod',
    'container_cpu_cfs_throttled_periods_total',
  ],
  [
    'KubePodCrashLooping',
    { pod: 'api-0', container: 'api' },
    'Pod',
    'kube_pod_container_status_restarts_total',
  ],
  ['KubePodNotReady', { pod: 'api-0' }, 'Pod', 'kube_pod_status_ready'],
  [
    'KubeContainerWaiting',
    { pod: 'api-0', container: 'api' },
    'Pod',
    'kube_pod_container_status_waiting_reason',
  ],
  ['KubeJobFailed', { job_name: 'worker' }, 'Job', 'kube_job_failed'],
  [
    'KubeDeploymentRolloutStuck',
    { deployment: 'api' },
    'Deployment',
    'kube_deployment_status_condition',
  ],
  ['KubeDeploymentReplicasMismatch', { deployment: 'api' }, 'Deployment', 'kube_replicaset_owner'],
  [
    'KubeStatefulSetReplicasMismatch',
    { statefulset: 'db' },
    'StatefulSet',
    'kube_statefulset_status_replicas_ready',
  ],
  [
    'KubeDaemonSetRolloutStuck',
    { daemonset: 'agent' },
    'DaemonSet',
    'kube_daemonset_status_number_available',
  ],
  [
    'KubePdbNotEnoughHealthyPods',
    { poddisruptionbudget: 'guard' },
    'PodDisruptionBudget',
    'kube_poddisruptionbudget_status_current_healthy',
  ],
  [
    'KubeQuotaAlmostFull',
    { resourcequota: 'cap', resource: 'requests.memory' },
    'ResourceQuota',
    'kube_resourcequota',
  ],
  [
    'KubeQuotaFullyUsed',
    { resourcequota: 'cap', resource: 'limits.memory' },
    'ResourceQuota',
    'kube_resourcequota',
  ],
  ['TargetDown', { service: 'metrics', job: 'metrics' }, 'Service', 'up{'],
];

test('build one to three scoped Prometheus charts for each supported alert family', () => {
  for (const [name, labels, kind, metric] of scenarios) {
    const plan = workloadPlan(scope(name, { ...exporter, ...labels }));
    assert.equal(plan.kind, kind, name);
    assert.ok(plan.traces.length >= 1 && plan.traces.length <= 3, name);
    assert.ok(
      Object.values(plan.fields).some((expr) => expr.includes(metric)),
      name,
    );
    for (const expr of Object.values(plan.fields)) {
      assert.ok(expr.includes('namespace="test-environment"'), name);
      assert.ok(!expr.includes('monitoring-exporter'), name);
      assert.ok(!expr.includes('container="kube-state-metrics"'), name);
      assert.doesNotMatch(expr, /namespace=~/);
    }
    for (const trace of plan.traces)
      assert.ok(Object.values(plan.fields).includes(trace.expression));
  }
});

test('reject unknown namespaces, inconsistent labels and query injection before reading any source', async (t) => {
  const http = t.mock.method(globalThis, 'fetch', async () => assert.fail('Unexpected request'));
  const approved = scope('KubePodNotReady', { pod: 'test' });
  for (const input of [
    { ...approved, allowedNamespaces: [] },
    { ...approved, labels: { ...approved.labels, namespace: 'elsewhere' } },
    { ...approved, labels: { ...approved.labels, alertname: 'TargetDown' } },
    scope('UnknownAlert', { pod: 'pod' }),
    scope('KubePodNotReady', { pod: 'x"} or up{job="y' }),
    scope('KubeQuotaFullyUsed', { resourcequota: 'quota', resource: 'memory"} or up' }),
    scope('TargetDown', { job: 'metrics.*', service: 'demo' }),
    scope('KubeJobFailed', { ...exporter }),
    scope('CPUThrottlingHigh', { pod: 'demo' }),
  ]) {
    const result = await investigateWorkload(config, input);
    assert.deepEqual(result.traces, []);
    assert.equal(result.workloadState.unavailable, true);
  }
  assert.equal(http.mock.callCount(), 0);
});

test('correlate Job termination with the owner pod only, keep raw logs and exporter labels private', async (t) => {
  const calls: URL[] = [];
  t.mock.method(globalThis, 'fetch', async (input: URL) => {
    calls.push(input);
    if (input.hostname === 'prometheus.example.org') {
      return Response.json({
        status: 'success',
        data: {
          resultType: 'vector',
          result: [
            sample('selectedPod', '1', { pod: 'worker-02' }),
            sample('failedPods', '1'),
            sample('terminated', '1', {
              pod: 'worker-02',
              container: 'worker',
              reason: 'OOMKilled',
              address: 'untrusted',
            }),
            sample('ignoredMeasurement', '1', { password: 'test' }),
            sample('maxRestarts', 'NaN'),
          ],
        },
      });
    }
    return Response.json({
      events: '3',
      errors: '1',
      outOfMemory: '1',
      readiness: '0',
      refused: '0',
      missing: '0',
      denied: '0',
      quota: '0',
      throttling: '0',
      _msg: 'untrusted payload',
      _stream: 'private metadata',
    });
  });
  const result = await investigateWorkload(
    config,
    scope('KubeJobFailed', { ...exporter, job_name: 'worker' }),
  );
  assert.equal(calls.length, 3);
  assert.ok('samples' in result.workloadState);
  assert.ok('counts' in result.workloadLogs);
  const prom = calls[0].searchParams.get('query')!;
  assert.ok(prom.includes('owner_kind="Job",owner_name="worker"'));
  assert.ok(prom.includes('kube_pod_container_status_terminated_reason'));
  const logs = calls[1].searchParams.get('query')!;
  assert.ok(logs.includes('kubernetes.pod_name:="worker-02"'));
  assert.ok(logs.includes('kubernetes.pod_namespace:="test-environment"'));
  assert.ok(logs.includes('| stats count()'));
  assert.doesNotMatch(
    JSON.stringify(result),
    /private metadata|untrusted|ignoredMeasurement|monitoring-exporter/,
  );
  assert.deepEqual(
    result.workloadState.samples?.map((x) => x.measurement),
    ['failedPods', 'terminated'],
  );
  assert.equal(result.workloadState.samples?.[1]?.reason, 'OOMKilled');
  assert.equal(result.workloadLogs.counts?.outOfMemory, 1);
});

test('skip broad logs when no owner match exists and retain uncertainty for scrape and readiness failures', async (t) => {
  const http = t.mock.method(globalThis, 'fetch', async () =>
    Response.json({ status: 'success', data: { resultType: 'vector', result: [] } }),
  );
  for (const [name, labels] of scenarios.filter(([, _, kind]) => kind !== 'Pod')) {
    const obs = await investigateWorkload(config, scope(name, { ...exporter, ...labels }));
    assert.equal(obs.workloadState.unavailable, true);
    assert.equal(obs.workloadLogs.unavailable, true);
  }
  assert.equal(http.mock.callCount(), scenarios.filter(([, _, kind]) => kind !== 'Pod').length);
  assert.match(
    workloadPlan(scope('TargetDown', { service: 'metrics', job: 'metrics' })).limitation,
    /scrape/i,
  );
  assert.match(workloadPlan(scope('KubePodNotReady', { pod: 'api-0' })).limitation, /readiness/i);
});

test('Deployment selects pods through ReplicaSets without broad name matching', () => {
  const plan = workloadPlan(
    scope('KubeDeploymentRolloutStuck', { deployment: 'api', ...exporter }),
  );
  assert.ok(plan.owner?.includes('owner_kind="ReplicaSet"'));
  assert.ok(plan.owner?.includes('owner_kind="Deployment",owner_name="api"'));
  assert.ok(!plan.owner?.includes('pod=~'));
});

test('retain successful pod log counts when a Prometheus query fails', async (t) => {
  const calls: URL[] = [];
  t.mock.method(globalThis, 'fetch', async (input: URL) => {
    calls.push(input);
    if (input.hostname === 'prometheus.example.org') return new Response(null, { status: 503 });
    return Response.json({
      events: '0',
      errors: '0',
      outOfMemory: '0',
      readiness: '0',
      refused: '0',
      missing: '0',
      denied: '0',
      quota: '0',
      throttling: '0',
    });
  });
  const result = await investigateWorkload(config, scope('KubePodNotReady', { pod: 'api-0' }));
  assert.equal(result.workloadState.unavailable, true);
  assert.ok('counts' in result.workloadLogs);
  assert.equal(result.workloadLogs.counts?.events, 0);
  assert.equal(calls.length, 2);
});

test('keep only bounded memory and CPU counters in application log samples', () => {
  const text = [
    {
      _msg: 'Untrusted prefix with URL: one 48 MiB buffer in a 32 MiB cgroup',
      extra: 'do not forward',
    },
    { _msg: 'one 512 MiB buffer in a 2400 MiB cgroup, user-supplied suffix' },
    { _msg: 'nr_throttled=7 nr_periods=19', ip: 'private' },
    { _msg: 'nr_periods=4 nr_throttled=99' },
    { _msg: 'secret label' },
    { _msg: 'one 111 MiB buffer in a 333 MiB cgroup' },
  ]
    .map((row) => JSON.stringify(row))
    .join('\n');
  assert.deepEqual(resourceSamples(text, 'memory'), [{ requestedMiB: 48, limitMiB: 32 }]);
  assert.deepEqual(resourceSamples(text, 'cpu'), [{ periods: 19, throttledPeriods: 7 }]);
});

test('a grouped alert checks both pods, deduplicates and limits cross-object reads', async (t) => {
  const requests: string[] = [];
  t.mock.method(globalThis, 'fetch', async (url: URL) => {
    requests.push(url.searchParams.get('query') ?? '');
    return Response.json({ data: { result: [] } });
  });
  const base = scope('KubePodNotReady', { pod: 'sample-a' });
  const other = { ...base.labels, pod: 'sample-b' };
  const pair = await investigateGroup(config, base, [base.labels, other, other]);
  assert.equal(pair.members.length, 2);
  assert.equal(pair.omitted, 0);
  assert.ok(pair.traces.length <= 3);
  assert.ok(requests.some((s) => s.includes('sample-a')));
  assert.ok(requests.some((s) => s.includes('sample-b')));
  assert.ok(requests.length <= 6);
  requests.length = 0;
  await assert.rejects(investigateGroup(config, base, [base.labels, { ...other, namespace: 'other' }]));
  assert.equal(requests.length, 0);
  const large = Array.from({ length: 8 }, (_, i) => ({ ...other, pod: 'sample-' + i }));
  const result = await investigateGroup(config, base, large);
  assert.equal(result.members.length, 6);
  assert.equal(result.omitted, 2);
  assert.equal(requests.length, 6);
});
