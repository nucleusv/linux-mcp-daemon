import test from 'node:test';
import assert from 'node:assert/strict';
import { publishReportNote } from '../src/notes.mts';

const group = 'ITEST1234';
const history = 'https://reports.example.test/incident/4/index.html';
const url = 'https://reports.example.test/4-27.12.2026/15-00-00-aabbccddeeff001122.html';
const note = { id: 'note1', alert_group_id: group, text: history + '\n\nReport\n\n' + url };
const timeout = () => new DOMException('mock deadline', 'TimeoutError');

test('recover a timed-out POST that OnCall already committed', async () => {
  let posts = 0;
  const id = await publishReportNote(
    group,
    url,
    async () => {
      posts++;
      throw timeout();
    },
    async () => ({ results: [note] }),
    false,
  );
  assert.equal(id, note.id);
  assert.equal(posts, 1);
});

test('retry once after a timeout if neither the group nor the run matches', async () => {
  let posts = 0;
  const id = await publishReportNote(
    group,
    url,
    async () => {
      if (++posts === 1) throw timeout();
      return 'note2';
    },
    async () => ({
      results: [
        { ...note, text: history + '\n' + url + '0' },
        { ...note, text: history },
        { ...note, alert_group_id: 'IOTHER123' },
      ],
    }),
    false,
  );
  assert.equal(id, 'note2');
  assert.equal(posts, 2);
});

test('a replay finds the original run on another page without posting', async () => {
  const id = await publishReportNote(
    group,
    url,
    async () => assert.fail('duplicate POST'),
    async (page) =>
      page === 1 ? { results: [{ ...note, text: history }], next: 'page-2' } : { results: [note] },
    true,
  );
  assert.equal(id, note.id);
});

test('stop on authorization failures without a retry', async () => {
  let posts = 0;
  await assert.rejects(
    publishReportNote(
      group,
      url,
      async () => {
        posts++;
        throw Error('OnCall HTTP 403');
      },
      async () => assert.fail('unexpected GET'),
      false,
    ),
    /403/,
  );
  assert.equal(posts, 1);
});
