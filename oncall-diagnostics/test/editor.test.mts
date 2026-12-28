import assert from 'node:assert/strict';
import { test } from 'node:test';
import { editOnce, inodeFacts, inodeGuide, review, validReport } from '../src/editor.mts';

const mount = '/mnt/data-test';
const directory = mount + '/jobs/work';
const direct = { total_inodes: 256, free_inodes: 10 };
const entries = { directories: [{ directory, entries: 242 }] };
const sample = inodeFacts(mount, direct, entries, { availableBytes: 7331840 })!;

test('explain low inodes on a volume with available bytes without guessing the writer', () => {
  assert.equal(sample.target, 103);
  assert.equal(sample.gap, 93);
  const report = inodeGuide(sample);
  assert.ok(validReport(report));
  assert.deepEqual(review(report, sample), []);
  for (const copy of [report, report.ru]) {
    assert.ok(copy.action.includes('df -i -- ' + mount));
    assert.ok(copy.action.includes('du --inodes -x --max-depth=1 -- ' + mount));
    assert.ok(copy.cause.includes(directory));
    assert.ok(copy.evidence.some((row) => row.includes('242')));
    assert.ok(copy.evidence.some((row) => row.includes('7331840')));
    assert.ok(copy.evidence.some((row) => row.includes('93')));
    assert.match(copy.verification, /103/);
    assert.doesNotMatch(copy.action, /expired|processed|просрочен|обработан/i);
  }
});

test('do not combine inode samples, invent missing bytes, or suggest unbounded scans', () => {
  assert.equal(inodeFacts('/', { unavailable: true }, undefined, { totalInodes: 256 }), undefined);
  assert.equal(inodeFacts('/', { total_inodes: 10, free_inodes: 11 }), undefined);
  const exporter = inodeFacts('/', { unavailable: true }, undefined, {
    freeInodes: 0,
    totalInodes: 25000,
  })!;
  assert.equal(exporter.source, 'Prometheus');
  assert.equal(exporter.gap, 10000);
  assert.doesNotMatch(inodeGuide(exporter).action, /du --inodes/);
  assert.doesNotMatch(
    inodeGuide({ ...sample, mount: '/mnt/bad;name' }).action,
    /df -i|du --inodes/,
  );
  assert.equal(inodeFacts(mount, { total_inodes: 4, free_inodes: 2 })?.gap, 0);
});

test('combine editorial and evidence gaps in a single rewrite and check the result', async () => {
  const draft = inodeGuide(sample);
  const revision = structuredClone(draft);
  draft.action = 'Confirm processed or expired entries.';
  draft.cause = 'A batch job created these files.';
  draft.ru.action = 'Подтвердите, какие записи просрочены или обработаны.';
  let calls = 0;
  const result = await editOnce(
    draft,
    sample,
    (copy) => (copy === draft ? ['Missing measured path'] : []),
    async (issues, previous) => {
      calls++;
      assert.equal(previous, draft);
      assert.ok(issues.includes('Missing measured path'));
      assert.ok(issues.some((x) => x.includes('lifecycle')));
      assert.ok(issues.some((x) => x.includes('writer')));
      return revision;
    },
  );
  assert.equal(result, revision);
  assert.equal(calls, 1);
});

test('a failed or invalid review uses the measured guide without a second rewrite', async () => {
  const draft = inodeGuide(sample);
  draft.ru.verification = 'Проверьте позже.';
  const guide = inodeGuide(sample);
  assert.deepEqual(
    await editOnce(
      draft,
      sample,
      () => [],
      async () => {
        throw Error('timeout');
      },
    ),
    guide,
  );
  assert.deepEqual(
    await editOnce(
      draft,
      sample,
      () => [],
      async () => ({ ru: null }),
    ),
    guide,
  );
  assert.equal(await editOnce(null, undefined, () => [], undefined), undefined);
  assert.equal(validReport({ ...guide, ru: { ...guide.ru, evidence: [] } }), false);
  assert.equal(validReport({ ...guide, action: 'rm -rf /tmp/example' }), false);
});

test('accept targeted operator advice without requesting another run', async () => {
  const report = inodeGuide(sample);
  report.action =
    'Check the retention policy. If the process still has the file open, ask its owner to rotate it.';
  report.ru.action =
    'Проверьте срок хранения. Если процесс использует файл, уточните, когда его можно ротировать.';
  const finished = await editOnce(
    report,
    undefined,
    () => [],
    async () => assert.fail('Unexpected revision'),
  );
  assert.equal(finished, report);
});

test('review asks for language an operator can read in both versions', () => {
  const draft = inodeGuide(sample);
  draft.evidence.push('workloadState shows 0.332456% ready.');
  draft.ru.finding = 'Невозможно опросить 1 из 1 цели';
  assert.ok(review(draft).some((issue) => issue.includes('internal field names')));
});
