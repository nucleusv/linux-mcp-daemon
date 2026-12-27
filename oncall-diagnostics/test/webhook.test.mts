import { test } from 'node:test';
import assert from 'node:assert/strict';
import { decode, alertData, receive } from '../src/webhook.mts';
import { trustedMount, summarizeUsage } from '../src/disk.mts';
import { render } from '../src/archive.mts';
import { IncomingMessage } from 'node:http';
import { Socket } from 'node:net';

function request(chunks: Buffer[]) {
  const req = new IncomingMessage(new Socket());
  for (const chunk of chunks) req.push(chunk);
  req.push(null);
  return req;
}

const id = 'ITEST1234';
const token = Buffer.from('Bearer test');
const original = {
  event: { type: 'manual', time: '2026-12-27T09:30:00Z' },
  integration: { id: 'test' },
  alert_group: { id, integration_id: 'test' },
  alert_group_id: id,
  alert_payload: {
    groupLabels: { alertname: 'NodeFilesystemSpaceFillingUp' },
    commonLabels: { mountpoint: '/mnt/data' },
    alerts: [
      { labels: { instance: 'exporter:9100' }, annotations: { summary: 'Disk < 15% & Привет' } },
    ],
    future: { values: [false, 1, null, 'extra'] },
  },
  responses: { arbitrary: { nested: 'preserved' } },
};

test('parse a full OnCall delivery even if a UTF-8 character spans chunks', async () => {
  const body = Buffer.from(JSON.stringify(original));
  const i = body.indexOf('П') + 1;
  const req = request([body.subarray(0, i), body.subarray(i)]);
  req.headers = { authorization: 'Bearer test' };
  const result = await receive(req, token, 'test');
  assert.deepEqual(result.event, original);
  assert.equal(result.id, id);
  assert.equal(result.tag, decode(original, 'test').tag);
  assert.notEqual(
    result.tag,
    decode({ ...original, event: { time: '2026-12-27T09:31:00Z' } }, 'test').tag,
  );
  const data = alertData(result.event, {});
  assert.ok(data);
  assert.deepEqual(data.payload, original.alert_payload);
  assert.equal(data.labels.mountpoint, '/mnt/data');
  assert.equal(data.labels.instance, 'exporter:9100');
});

test('reject conflicting identifiers, cross-integration events and malformed input', async () => {
  assert.throws(() => decode({ ...original, integration_id: 'other' }, 'test'), { status: 403 });
  assert.throws(() => decode({ ...original, alert_group_id: 'IBADGROUP' }, 'test'), {
    status: 400,
  });
  assert.throws(() => decode({ ...original, alert_group_id: '../../' }, 'test'), { status: 400 });
  for (const [body, status] of [
    ['{', 400],
    ['x'.repeat(4194305), 413],
  ] as const) {
    const req = request([Buffer.from(body)]);
    req.headers = { authorization: 'Bearer test' };
    await assert.rejects(receive(req, token, 'test'), { status });
  }
  const req = request([]);
  req.headers = {};
  await assert.rejects(receive(req, token, 'test'), { status: 401 });
});

test('handle the previous template and fall back only when payload is absent', () => {
  const simple = { alert_group_id: id, integration_id: 'test', event_time: original.event.time };
  const { event, tag } = decode(simple, 'test');
  assert.equal(tag, decode(original, 'test').tag);
  assert.equal(alertData(event, original.alert_payload)?.labels.mountpoint, '/mnt/data');
  assert.equal(
    alertData({ ...event, alert_payload: JSON.stringify(original.alert_payload) }, {})?.labels
      .mountpoint,
    '/mnt/data',
  );
});

test('only drill into a measured direct child of an approved mount', () => {
  const target = { mounts: ['/', '/mnt/data'] };
  assert.equal(trustedMount([{ mountpoint: '/' }], target), '/');
  assert.throws(() => trustedMount([{ mountpoint: '/mnt/data/../../etc' }], target));
  assert.throws(() => trustedMount([{ mountpoint: '/' }, { mountpoint: '/mnt/data' }], target));
  const sample = summarizeUsage('/mnt/data', {
    total_size: 1000,
    directory_sizes: {
      '/mnt/data': 1000,
      '/mnt/data/a': 800,
      '/mnt/data/b': 50,
      '/mnt/data/../x': 9999,
      '/etc': 900,
    },
  });
  assert.equal(sample.next, '/mnt/data/a');
  assert.equal(sample.directBytes, 150);
});

test('escape model text and link only the requested group', () => {
  const html = render(
    id,
    '0123456789abcdefab',
    { name: '<script>' },
    {
      finding: '<img onerror=x>',
      evidence: ['A & B'],
      cause: 'Unknown',
      options: ['Check'],
      action: 'Review',
      verification: 'Repeat',
    },
    ['disk'],
    'https://grafana.example.test',
  );
  assert.ok(html.includes('https://grafana.example.test/a/grafana-oncall-app/alert-groups/' + id));
  assert(!html.includes('<script>') && !html.includes('<img'));
  assert(
    html.includes('A &amp; B') &&
      html.includes('/alert-groups/' + id) &&
      html.includes('href="./index.html"'),
  );
});
