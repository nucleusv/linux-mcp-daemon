import { test } from 'node:test';
import assert from 'node:assert/strict';
import { onCallGroups, groupPath } from '../src/groups.mts';
import { catalog } from '../src/catalog.mts';

function item(n: number) {
  return {
    pk: 'I00000' + n,
    inside_organization_number: n,
    started_at: '2026-12-27T10:00:00Z',
    render_for_web: { title: 'DiskPressure (node)' },
    resolved: true,
  };
}

test('read the cursor without following a server-provided origin and retain groups without reports', async () => {
  const queries: string[] = [];
  const groups = await onCallGroups(async (query) => {
    queries.push(query);
    return query
      ? { results: [item(1)] }
      : { results: [item(2)], next: 'https://example.org/?cursor=q%2B1&other=2' };
  });
  assert.deepEqual(queries, ['', '?cursor=q%2B1']);
  assert.ok(groups);
  const body = catalog([], 'all', 'en', 'https://example.org', groups);
  assert.match(body, /Incidents: 2/);
  assert.equal(body.match(/No report/g)?.length, 2);
  assert.equal(groupPath('/incident/12/index.html'), '12');
  assert.equal(groupPath('/incident/12/../index.html'), undefined);
});

test('group by immutable ID and link every run from the incident history', async () => {
  const groups = await onCallGroups(async () => ({ results: [item(4)] }));
  assert.ok(groups);
  const selected = groups.get('I000004')!;
  const first = {
    id: selected.id,
    number: '4',
    link: '/first.html',
    title: 'Free space fell',
    alert: 'LowDisk',
    time: selected.started,
    day: '2026-12-27',
  };
  const rows = [{ ...first, link: '/latest.html', time: first.time + 10000 }, first];
  const html = catalog(rows, 'all', 'en', 'https://example.org', groups);
  assert.equal(html.match(/<li>/g)?.length, 1);
  assert.equal(html.match(/\/incident\/4\//g)?.length, 1);
  const detail = catalog(rows, 'all', 'en', 'https://example.org', groups, selected);
  assert.equal(detail.match(/<li>/g)?.length, 2);
  assert.ok(detail.includes('/alert-groups/I000004'));
  assert.ok(detail.includes('Run 2') && detail.includes('Run 1'));
});

test('deny malformed, conflicting and incomplete OnCall snapshots', async () => {
  assert.equal(await onCallGroups(async () => null), null);
  await assert.rejects(onCallGroups(async () => ({ results: [item(4)], next: '/?cursor=repeat' })));
  await assert.rejects(
    onCallGroups(async () => ({ results: [item(1), { ...item(1), pk: 'I000002' }] })),
  );
  await assert.rejects(onCallGroups(async () => ({ results: [{ ...item(1), pk: '../outside' }] })));
});
