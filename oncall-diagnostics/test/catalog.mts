import { test } from 'node:test';
import assert from 'node:assert/strict';
import { mkdtempSync, mkdirSync, writeFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { catalogPath, catalogLinks, investigations, catalog } from '../src/catalog.mts';
import { freePercent, diskTimeline } from '../src/timeline.mts';

test('report and history links preserve the language and use the report host for legacy pages', () => {
  for (const block of ['<header></header>', '<nav></nav>', '']) {
    const body = catalogLinks(
      '<head></head><main>' + block + '</main>',
      'ru',
      '2026-12-27',
      'https://reports.example.org',
    );
    assert.match(body, /Все расследования за день/);
    assert.ok(body.includes('https://reports.example.org/day/2026-12-27/index.html?lang=ru'));
    assert.ok(body.includes('https://reports.example.org/index.html?lang=ru'));
  }
  assert.equal(catalogPath('/day/2026-02-30/index.html'), undefined);
  assert.equal(catalogPath('/index.html'), 'all');
});

test('only accessible runs appear once, sorted by time across groups', async (t) => {
  const root = mkdtempSync(join(tmpdir(), 'catalog-'));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  for (const id of ['I000001', 'I000002', 'I000003']) {
    const folder = join(root, id + '-27.12.2026');
    mkdirSync(folder);
    writeFileSync(join(folder, 'index.html'), '');
    writeFileSync(
      join(folder, '10-00-0' + id.at(-1) + '-0123456789abcdef01.html'),
      '<h1>' + id + '</h1>',
    );
  }
  const allowed = new Set(['I000001', 'I000002']);
  const rows = investigations(root, allowed, 'https://example.org', 'en', '2026-12-27');
  assert.deepEqual(
    rows.map((r) => r.id),
    ['I000002', 'I000001'],
  );
  assert.equal(rows[0].time, Date.parse('2026-12-27T07:00:02Z'));
  const groups = new Map(
    rows.map((r) => [
      r.id,
      { id: r.id, number: r.id.slice(-1), started: r.time, state: 'resolved', title: 'Sample' },
    ]),
  );
  const body = catalog(rows, 'all', 'ru', 'https://example.org', groups);
  assert.ok(body.includes('Все расследования'));
  assert.ok(!body.includes('I000003'));
});

test('use matching samples for free space and mark the drop and the firing time separately', () => {
  const points = freePercent(
    [
      [1, 99],
      [31, 14],
      [61, 14],
      [91, 13],
    ],
    [
      [1, 100],
      [31, 100],
      [61, 100],
    ],
  );
  assert.equal(points.length, 3);
  const graph = diskTimeline({ points, firing: 55, threshold: 15 }, 0, 70, 61);
  assert.ok(graph.includes('99% → 14%'));
  assert.ok(graph.includes('00:00:55'));
  assert.ok(graph.includes('00:00:01 – 00:00:31'));
});
