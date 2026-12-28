import assert from 'node:assert/strict';
import { test } from 'node:test';
import { fileExcerpt, workloadExcerpt } from '../src/configuration.mts';
import { render } from '../src/archive.mts';
import { page } from '../src/language.mts';

const rule = {
  alert: 'UnitFailed',
  unit: 'example.service',
  path: '/etc/example.service',
  setting: 'LimitNOFILE',
};
const alert = { alertname: rule.alert, name: rule.unit, job: 'node-exporter' };
const quota = {
  kind: 'ResourceQuota',
  namespace: 'lab',
  name: 'budget',
  resource: 'limits.memory',
  samples: [
    { measurement: 'hard', value: 109051904 },
    { measurement: 'used', value: 100 },
  ],
};

test('show the file location and hide commands, tokens and untrusted paths', async () => {
  const result = await fileExcerpt([rule], [alert], async (args) => {
    assert.deepEqual(args, { path: rule.path, start_line: 1, end_line: 200 });
    return '[Service]\nExecStart=/bin/example\nLimitNOFILE=4096\nEnvironment=TOKEN=private\nMemoryMax=512M\n';
  });
  assert.deepEqual(result, {
    excerpt: {
      source: rule.path + ':3',
      code: '...\n1  [Service]\n...\n3  LimitNOFILE=4096\n...\n5  MemoryMax=512M\n...',
    },
    line: 'LimitNOFILE=4096',
  });
  const denied = async () => assert.fail('Attempted an unrelated file read');
  let calls = 0;
  const read = async () => {
    calls++;
    return denied();
  };
  for (const path of [
    '/etc/../etc/test.conf',
    '/etc/token.ini',
    '/tmp/server.xml',
    '/etc/.hidden.conf',
  ])
    assert.equal(await fileExcerpt([{ ...rule, path }], [alert], read), undefined);
  assert.equal(
    await fileExcerpt([rule], [alert, { ...alert, name: 'other.service' }], read),
    undefined,
  );
  assert.equal(calls, 0);
  for (const line of [
    'LimitNOFILE=8 # credentials',
    'LimitNOFILE=4\nLimitNOFILE=6',
    'LimitNOFILE=1\n\x00',
  ])
    assert.deepEqual(await fileExcerpt([rule], [alert], async () => line), {});
  assert.deepEqual(
    await fileExcerpt([rule], [alert], async () => {
      throw Error('denied');
    }),
    {},
  );
});

test('preserve XML as escaped code in both languages and order the translated steps', async () => {
  const result = await fileExcerpt(
    [{ ...rule, path: '/etc/example.xml', setting: 'maxThreads' }],
    [alert],
    async () => '<server>\n  <maxThreads>32</maxThreads>\n<password>hidden</password>\n</server>',
  );
  assert.ok(result?.excerpt);
  const action = 'Read the setting.\nCheck the log.';
  const html = render(
    'IABCDE1234',
    'aaaaaaaaaaaaaaaaaa',
    { name: 'UnitFailed', excerpt: result.excerpt },
    {
      finding: 'Unit failed',
      cause: 'Unconfirmed',
      evidence: [],
      options: [],
      action,
      verification: 'Check startup.',
    },
    [],
  );
  for (const language of ['en', 'ru'] as const) {
    const body = page(
      html,
      language,
      new Map([[action, 'Сверьте настройку.\nПосмотрите журнал.']]),
    );
    assert.match(body, /\/etc\/example.xml:2/);
    assert.match(body, /2\s+&lt;maxThreads&gt;32&lt;\/maxThreads&gt;/);
    assert.doesNotMatch(body, /hidden\s*(&lt;|<)\/password|<maxThreads>|<password>/);
    assert.ok(
      body.includes(
        language === 'ru' ? 'Настройки на момент проверки' : 'Configuration at check time',
      ),
    );
    assert.ok(
      body.includes(language === 'ru' ? '<li>Посмотрите журнал.</li>' : '<li>Check the log.</li>'),
    );
  }
});

test('select only the verified quota fields from the exact object', async () => {
  const result = await workloadExcerpt(quota, async (namespace, name) => ({
    apiVersion: 'v1',
    kind: quota.kind,
    metadata: { namespace, name, annotations: { key: 'private' } },
    spec: { hard: { 'limits.memory': '104Mi', 'requests.memory': '50Mi', pods: '4' } },
  }));
  assert.match(
    result!.code,
    /spec:\n  hard:\n    limits.memory: "104Mi"\n    requests.memory: "50Mi"/,
  );
  assert.doesNotMatch(result!.code, /private|pods|status:/);
  assert.match(result!.source, /lab\/budget/);
});

test('distinguish the measured quota from a manifest and skip missing data', async () => {
  for (const get of [
    async () => {
      throw Error('Forbidden');
    },
    async () => ({ metadata: { name: 'other' } }),
  ]) {
    const result = await workloadExcerpt(quota, get);
    assert.equal(result?.measured, true);
    assert.match(result!.code, /status:\n  hard:\n    limits.memory: "104Mi"/);
    assert.doesNotMatch(result!.code, /spec:/);
    assert.equal(await workloadExcerpt({ ...quota, samples: [] }, get), undefined);
  }
});

test('report Deployment identity and omit arbitrary environment variables', async () => {
  const scope = { ...quota, kind: 'Deployment' };
  const read = async () => ({
    kind: 'Deployment',
    apiVersion: 'apps/v1',
    metadata: { namespace: scope.namespace, name: scope.name },
    spec: {
      replicas: 1,
      progressDeadlineSeconds: 45,
      template: {
        spec: {
          serviceAccountName: 'missing-account',
          containers: [{ env: [{ name: 'TOKEN', value: 'hidden' }] }],
        },
      },
    },
  });
  const result = await workloadExcerpt(scope, read);
  assert.match(result!.code, /serviceAccountName: "missing-account"/);
  assert.doesNotMatch(result!.code, /hidden|TOKEN/);
  assert.equal(await workloadExcerpt({ ...scope, namespace: 'other' }, read), undefined);
});
