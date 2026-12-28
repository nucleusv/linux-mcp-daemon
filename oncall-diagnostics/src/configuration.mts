import { readFileSync } from 'node:fs';
import { request } from 'node:https';

export type FileRule = { alert: string; unit: string; path: string; setting: string };
export type Excerpt = { source: string; code: string; measured?: boolean };
type Workload = {
  kind: string;
  name: string;
  namespace: string;
  resource?: string;
  samples: readonly { measurement: string; value: number }[];
};
type ReadLines = (args: { path: string; start_line: number; end_line: number }) => Promise<string>;

// These settings contain quantities or policy names. Never copy arbitrary strings,
// XML attributes, shell commands or comments into a permanent report.
const directives = new Set([
  'LimitNOFILE',
  'MemoryMax',
  'TasksMax',
  'CPUQuota',
  'RestartSec',
  'TimeoutStartSec',
  'TimeoutStopSec',
  'max_connections',
  'worker_connections',
  'MaxRequestWorkers',
  'maxThreads',
  'connectionTimeout',
  'maxConnections',
  'maxTotal',
  'maxIdle',
  'timeout',
]);

function safeSetting(line: string) {
  const match =
    /^\s*(?:([A-Za-z_]+)\s*(?:=\s*|\s+)\d{1,15}(?:[KMGT]i?B?|%|ms|s|min)?;?|<([A-Za-z_]+)>\d{1,15}<\/\2>|([A-Za-z_]+)="\d{1,15}"(?:\s*\/?>)?)\s*$/.exec(
      line,
    );
  return match && [match[1], match[2], match[3]].find((key) => directives.has(key));
}

/** The inventory owns the path. All alerts must identify the same local unit. */
export async function fileExcerpt(
  rules: FileRule[],
  alerts: Record<string, unknown>[],
  read: ReadLines,
) {
  if (!alerts.length || !Array.isArray(rules)) return;
  const rule = rules.find(
    (r) =>
      r &&
      typeof r.alert === 'string' &&
      typeof r.unit === 'string' &&
      /^[\w@.-]+\.service$/.test(r.unit) &&
      alerts.every(
        (a) => a.alertname === r.alert && a.name === r.unit && a.job === 'node-exporter',
      ),
  );
  if (
    !rule ||
    typeof rule.setting !== 'string' ||
    !directives.has(rule.setting) ||
    typeof rule.path !== 'string' ||
    !/^\/(?:etc|opt)\/(?:[A-Za-z0-9_@-][\w.@-]*\/)*[A-Za-z0-9_@-][\w.@-]*\.(?:conf|service|xml|ini|cnf)$/.test(
      rule.path,
    ) ||
    /secret|password|shadow|token|credential|passwd|private/i.test(rule.path) ||
    rule.path.length > 220
  )
    return;
  try {
    const raw = await read({ path: rule.path, start_line: 1, end_line: 200 });
    if (raw.length > 32768 || /[\x00-\x08\x0b\x0c\x0e-\x1f]/.test(raw)) return {};
    const lines = raw.replace(/\n$/, '').split('\n');
    if (lines.length > 200 || lines.some((line) => line.length > 512)) return {};
    const matches = lines.flatMap((line, i) => (safeSetting(line) === rule.setting ? [i] : []));
    if (matches.length !== 1) return {};
    const i = matches[0];
    const excerpt = lines.slice(Math.max(0, i - 2), i + 3).map((line, j) => {
      const n = Math.max(0, i - 2) + j + 1;
      return safeSetting(line) || /^\s*\[(?:Service|Unit|Socket|Install)\]\s*$/.test(line)
        ? n + '  ' + line
        : '...';
    });
    return {
      excerpt: {
        source: rule.path + ':' + (i + 1),
        code: ['...', ...excerpt, '...']
          .filter((s, j, a) => s !== '...' || a[j - 1] !== s)
          .join('\n'),
      },
      line: lines[i].trim(),
    };
  } catch {
    return {};
  }
}

/** Read one namespace-scoped object with a separately mounted, opt-in identity. */
function readObject(namespace: string, name: string, kind: string): Promise<unknown> {
  const dir = '/var/run/oncall-config/';
  const ca = readFileSync(dir + 'ca.crt');
  const token = readFileSync(dir + 'token', 'utf8').trim();
  return new Promise((resolve, reject) => {
    const req = request(
      {
        hostname: 'kubernetes.default.svc',
        ca,
        method: 'GET',
        path:
          kind === 'Deployment'
            ? '/apis/apps/v1/namespaces/' + namespace + '/deployments/' + name
            : '/api/v1/namespaces/' + namespace + '/resourcequotas/' + name,
        headers: { Authorization: 'Bearer ' + token },
        signal: AbortSignal.timeout(3500),
      },
      (res) => {
        let body = '';
        res.setEncoding('utf8');
        res.on('error', reject);
        res.on('data', (chunk) => {
          body += chunk;
          if (body.length > 65536) req.destroy(Error('Object too large'));
        });
        res.on('end', () => {
          try {
            if (res.statusCode !== 200) throw Error('Object unavailable');
            resolve(JSON.parse(body));
          } catch (error) {
            reject(error);
          }
        });
      },
    );
    req.on('error', reject);
    req.end();
  });
}

/** Only copy selected API fields. Distinguish the enforced quota observed in Prometheus. */
export async function workloadExcerpt(q: Workload, get = readObject): Promise<Excerpt | undefined> {
  const { namespace, name, resource } = q;
  const id = /^[a-z0-9][a-z0-9.-]{0,252}$/;
  if (
    typeof namespace !== 'string' ||
    typeof name !== 'string' ||
    !id.test(namespace) ||
    !id.test(name) ||
    namespace.length > 63
  )
    return;
  if (q.kind === 'Deployment') {
    try {
      const obj = (await get(namespace, name, q.kind)) as {
        apiVersion: string;
        kind: string;
        metadata: { namespace: string; name: string };
        spec: {
          replicas: number;
          progressDeadlineSeconds?: number;
          template: { spec: { serviceAccountName?: string } };
        };
      };
      if (
        obj.apiVersion !== 'apps/v1' ||
        obj.kind !== q.kind ||
        obj.metadata.namespace !== namespace ||
        obj.metadata.name !== name
      )
        return;
      const { replicas, progressDeadlineSeconds, template } = obj.spec;
      if (!Number.isSafeInteger(replicas) || replicas < 0) return;
      const code = [
        'apiVersion: apps/v1',
        'kind: Deployment',
        'metadata:',
        '  name: ' + JSON.stringify(name),
        '  namespace: ' + JSON.stringify(namespace),
        'spec:',
        '  replicas: ' + replicas,
      ];
      if (progressDeadlineSeconds !== undefined && Number.isSafeInteger(progressDeadlineSeconds))
        code.push('  progressDeadlineSeconds: ' + progressDeadlineSeconds);
      const sa = template?.spec?.serviceAccountName;
      if (typeof sa === 'string' && id.test(sa))
        code.push('  template:', '    spec:', '      serviceAccountName: ' + JSON.stringify(sa));
      return {
        source: 'Kubernetes API · Deployment ' + namespace + '/' + name,
        code: code.join('\n'),
      };
    } catch {
      return;
    }
  }
  if (
    q.kind !== 'ResourceQuota' ||
    typeof resource !== 'string' ||
    !/^[a-z0-9][a-z0-9.-]{0,62}(?:\/[a-z0-9][a-z0-9_.-]{0,62})?$/.test(resource)
  )
    return;
  const header = [
    'apiVersion: v1',
    'kind: ResourceQuota',
    'metadata:',
    '  name: ' + JSON.stringify(name),
    '  namespace: ' + JSON.stringify(namespace),
  ];
  try {
    const obj = (await get(namespace, name, q.kind)) as {
      kind: string;
      apiVersion: string;
      metadata: { name: string; namespace: string };
      spec: { hard: Record<string, string> };
    };
    if (
      obj.kind === q.kind &&
      obj.apiVersion === 'v1' &&
      obj.metadata.name === name &&
      obj.metadata.namespace === namespace &&
      Object.hasOwn(obj.spec.hard, resource)
    ) {
      const keys = ['limits.memory', 'requests.memory'].includes(resource)
        ? ['limits.memory', 'requests.memory']
        : [resource];
      const fields = keys
        .filter((k) => Object.hasOwn(obj.spec.hard, k))
        .map((key) => {
          const value = obj.spec.hard[key];
          if (typeof value !== 'string' || !/^\d{1,20}(?:\.\d+)?(?:[numkKMGTPE]i?)?$/.test(value))
            throw Error('Unsupported quantity');
          return '    ' + key + ': ' + JSON.stringify(value);
        });
      return {
        source: 'Kubernetes API · ResourceQuota ' + namespace + '/' + name,
        code: [...header, 'spec:', '  hard:', ...fields].join('\n'),
      };
    }
  } catch {
    /* The API is optional. Preserve the metric's actual provenance. */
  }
  const hard = q.samples.find((s) => s.measurement === 'hard')?.value;
  if (hard == null || !Number.isFinite(hard) || hard < 0) return;
  const value =
    /(?:^|\.)(?:memory|storage|ephemeral-storage)$/.test(resource) && hard % 1048576 === 0
      ? hard / 1048576 + 'Mi'
      : String(hard);
  return {
    source: 'Prometheus · kube_resourcequota{type="hard"}',
    code: [...header, 'status:', '  hard:', '    ' + resource + ': ' + JSON.stringify(value)].join(
      '\n',
    ),
    measured: true,
  };
}
