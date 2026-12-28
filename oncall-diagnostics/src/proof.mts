import { isInodeAlert } from './disk.mts';
import { freePercent } from './timeline.mts';
import { logFilter, nodeMetrics, query, signals } from './monitoring.mts';
import type { Scope, Sources } from './monitoring.mts';

/** Prometheus samples use Unix seconds. VictoriaLogs timestamps use milliseconds. */
export type Point = [seconds: number, value: number];
type MatrixRow = { values: [number, string | number][] };
type AlertWindow = { started: string; name: string; severity: string };
export type Trace = {
  title: string;
  unit: string;
  metric: string;
  expression: string;
  points: Point[];
  firing?: number;
  threshold?: number;
  measured?: boolean;
  inodes?: boolean;
};
export type LogLine = { time: number; text: string };
export type Proof = {
  from: number;
  to: number;
  step: number;
  series: Trace[];
  logs?: LogLine[];
  scope: string;
  limit: number;
};

/**
 * Return at most 30 matching errors in chronological order. Preserve the
 * original message only if it matches a known prefix and an allowed signal.
 * @param text - One JSON object per line, with _time and _msg fields.
 */
export function projectedLogs(text: string): LogLine[] {
  const rows: LogLine[] = [];
  for (const line of text.trim().split('\n')) {
    if (!line) continue;
    const event: { _time: string; _msg: unknown } = JSON.parse(line);
    const time = Date.parse(event._time);
    if (!Number.isFinite(time) || typeof event._msg !== 'string') continue;
    const signal = signals(line)[0]?.signal;
    if (!signal) continue;
    // Preserve the original line only for a short, known error grammar. In
    // other formats keep the error fragment and discard arbitrary log fields.
    const prefix = event._msg.slice(0, -signal.length);
    const exact =
      event._msg.endsWith(signal) &&
      /^(?:ERROR |WARN |INFO )?(?:startup validation failed |open failed |read failed |write failed )?$/.test(
        prefix,
      );
    rows.push({ time, text: exact ? event._msg : '… ' + signal });
  }
  return rows.sort((a, b) => a.time - b.time).slice(0, 30);
}

/**
 * Convert one unambiguous Prometheus series to finite samples in the
 * inclusive query window. Multiple series may describe different mounts.
 */
export function points(result: MatrixRow[], from: number, to: number): Point[] {
  if (result.length !== 1) return [];
  const samples: Point[] = [];
  for (const [time, value] of result[0].values) {
    if (
      Number.isFinite(time) &&
      time >= from &&
      time <= to &&
      value !== '' &&
      Number.isFinite(Number(value))
    ) {
      samples.push([time, Number(value)]);
    }
  }
  return samples;
}

/**
 * Build the incident charts and log excerpts for an approved target.
 * The standard window covers 30 minutes. Space alerts can include up to
 * two hours before the alert started, with an eight-hour cap overall.
 * The raw disk series preserves actual scrape times when available.
 * @param checked - ISO timestamp at which the investigation captured the state.
 * @returns Empty points for failed metric queries and no logs on a log query failure.
 */
export async function collectProof(
  config: Sources,
  scope: Scope,
  checked: string,
  job?: string,
  alert?: AlertWindow,
  workload?: readonly Omit<Trace, 'points'>[],
): Promise<Proof> {
  const to = Math.floor(Date.parse(checked) / 1000);
  const started = Date.parse(alert?.started ?? '') / 1000;
  const inodeAlert = isInodeAlert(alert?.name);
  const diskAlert = scope.disk && started > 0 && started <= to;
  const from = diskAlert
    ? Math.floor(Math.max(to - 8 * 3600, Math.min(to - 1800, started - 7200)))
    : to - 1800;
  const step = Math.max(15, Math.ceil((to - from) / 600));
  const limit = 30;
  if (!Number.isFinite(to)) throw Error('Invalid monitoring window');
  const proof: Proof = {
    from,
    to,
    step,
    limit,
    scope: scope.disk
      ? 'Kubernetes workloads on this node'
      : scope.namespace + '/' + (scope.pod || '*'),
    series: [],
  };
  async function trace(title: string, unit: string, metric: string, expr: string): Promise<Trace> {
    // Keep the exporter address out of shared links. A single mapped node
    // supplies all node-exporter measurements in this deployment.
    const expression = expr.replaceAll(',instance=' + JSON.stringify(scope.instance), '');
    try {
      const data = JSON.parse(
        await query(config.prometheus, '/api/v1/query_range', {
          query: expr,
          start: String(from),
          end: String(to),
          step: String(step),
          timeout: '4s',
        }),
      );
      return { title, unit, metric, expression, points: points(data.data.result, from, to) };
    } catch {
      return { title, unit, metric, expression, points: [] };
    }
  }
  async function diskSamples(alert: AlertWindow) {
    const selector =
      '{job="node-exporter",instance=' +
      JSON.stringify(scope.instance) +
      ',mountpoint=' +
      JSON.stringify(scope.mount) +
      '}';
    const span = '[' + (to - from) + 's]';
    async function raw(expr: string): Promise<Point[]> {
      const body = JSON.parse(
        await query(config.prometheus, '/api/v1/query', {
          query: expr + span,
          time: String(to),
          timeout: '4s',
        }),
      );
      return points(body.data.result, from, to);
    }
    const [avail, size, alarm] = await Promise.all([
      raw((inodeAlert?'node_filesystem_files_free':'node_filesystem_avail_bytes') + selector),
      raw((inodeAlert?'node_filesystem_files':'node_filesystem_size_bytes') + selector),
      raw(
        'ALERTS{alertstate="firing",alertname=' +
          JSON.stringify(alert.name) +
          ',severity=' +
          JSON.stringify(alert.severity) +
          ',instance=' +
          JSON.stringify(scope.instance) +
          ',mountpoint=' +
          JSON.stringify(scope.mount) +
          '}',
      ).catch(() => []),
    ]);
    return { free: freePercent(avail, size), avail, firing: alarm[0]?.[0] };
  }
  const rawDisk = diskAlert && alert ? diskSamples(alert).catch(() => undefined) : undefined;
  const node = nodeMetrics(scope.instance, scope.mount);
  const traces: Promise<Trace>[] = [];
  if (workload) {
    const series = await Promise.all(
      workload.map(({ title, unit, metric, expression }) => trace(title, unit, metric, expression)),
    );
    return { ...proof, series };
  }
  if (job && scope.pod) {
    const match =
      'namespace=' + JSON.stringify(scope.namespace) + ',job_name=' + JSON.stringify(job);
    const pod =
      'namespace=' + JSON.stringify(scope.namespace) + ',pod=' + JSON.stringify(scope.pod);
    traces.push(
      trace(
        'Failed pods in this Job',
        'pods',
        'kube_job_status_failed',
        'max(kube_job_status_failed{' + match + '})',
      ),
    );
    traces.push(
      trace(
        'Job marked as failed',
        'state',
        'kube_job_failed',
        'max(kube_job_failed{' + match + ',condition="true"})',
      ),
    );
    traces.push(
      trace(
        'Containers that stopped with an error',
        'containers',
        'kube_pod_container_status_terminated_reason',
        'sum(kube_pod_container_status_terminated_reason{' + pod + ',reason="Error"})',
      ),
    );
  }
  if (inodeAlert) {
    traces.push(
      trace(
        'Free inodes',
        '%',
        'node_filesystem_files_free / node_filesystem_files',
        '100 * ' + node.freeInodes + ' / ' + node.totalInodes,
      ),
    );
    traces.push(trace('Inodes available', 'inodes', 'node_filesystem_files_free', node.freeInodes));
  }
  if (scope.disk || !job) {
    traces.push(
      trace(
        'Free disk space',
        '%',
        'node_filesystem_avail_bytes / node_filesystem_size_bytes',
        node.availablePercent,
      ),
    );
    traces.push(
      trace(
        'Available space',
        'MiB',
        'node_filesystem_avail_bytes',
        '(' + node.availableBytes + ') / 1048576',
      ),
    );
  }
  traces.push(
    trace('CPU busy · 5 min average', '%', 'node_cpu_seconds_total', node.busyCpuPercent5m),
  );
  traces.push(
    trace(
      'Available memory',
      'GiB',
      'node_memory_MemAvailable_bytes',
      '(' + node.availableMemoryBytes + ') / 1073741824',
    ),
  );
  async function logRows(): Promise<LogLine[] | undefined> {
    // Node-wide searches only select disk errors. Never fetch all node logs.
    if (!scope.disk && !/^[a-z0-9][a-z0-9.-]{0,252}$/.test(scope.pod)) return;
    const match = scope.disk
      ? '_msg:ENOSPC OR _msg:EMFILE OR _msg:EROFS OR _msg:EIO'
      : '_msg:ENOENT OR _msg:ENOSPC OR _msg:EMFILE OR _msg:EACCES OR _msg:ECONNREFUSED OR _msg:ETIMEDOUT OR _msg:EROFS OR _msg:EIO OR _msg:OOMKilled';
    const body = await query(config.victoriaLogs, '/select/logsql/query', {
      query: logFilter(scope) + ' (' + match + ') | fields _time,_msg',
      start: String(from),
      end: String(to),
      limit: String(limit),
    });
    return projectedLogs(body).filter((r) => r.time >= from * 1000 && r.time < (to + 1) * 1000);
  }
  const [series, logs] = await Promise.all([Promise.all(traces), logRows().catch(() => undefined)]);
  const disk = await rawDisk;
  if (disk && disk.free.length > 1 && series[0]?.unit === '%') {
    Object.assign(series[0], { points: disk.free, measured: true, firing: disk.firing, inodes:inodeAlert });
    series[1].points = inodeAlert?disk.avail:disk.avail.map(([time, bytes]) => [time, bytes / 1048576]);
  }
  return { ...proof, series, logs };
}
