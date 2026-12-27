import { setTimeout as delay } from 'node:timers/promises';

export type ResolutionNote = { id: string; alert_group_id: string; text: string };
export type NotePage = { results: ResolutionNote[]; next?: string | null };

/**
 * Confirm an ambiguous OnCall write before attempting another POST.
 *
 * A timeout can happen after OnCall stores a note. Match the exact run URL
 * on its own line. The incident history URL also occurs in unrelated runs.
 *
 * @param group - Verified public alert group ID.
 * @param url - Absolute URL of the immutable HTML file for this run.
 * @param post - Publish and verify one resolution note.
 * @param list - Read notes for this group by page number.
 * @param archived - Check for a previous delivery when reopening a saved run.
 * @returns The existing or newly created resolution note ID.
 * @throws When the read fails, the API reports a non-timeout error or two
 * attempts time out without a matching note.
 */
export async function publishReportNote(
  group: string,
  url: string,
  post: () => Promise<string>,
  list: (page: number) => Promise<NotePage>,
  archived: boolean,
): Promise<string> {
  async function findRun() {
    for (let page = 1; page <= 100; page++) {
      const notes = await list(page);
      const found = notes.results.find(
        (note) =>
          note.alert_group_id === group &&
          note.text.split(/\r?\n/).some((line) => line.trim() === url),
      );
      if (found?.id) return found.id;
      if (!notes.next) return undefined;
      if (!notes.results.length) break;
    }
    throw Error('Incomplete OnCall note list');
  }

  if (archived) {
    const existing = await findRun();
    if (existing) return existing;
  }
  for (let attempt = 1; ; attempt++) {
    try {
      return await post();
    } catch (error) {
      if (!(error instanceof Error) || error.name !== 'TimeoutError') throw error;
      await delay(1000);
      const existing = await findRun();
      if (existing) return existing;
      if (attempt === 2) throw error;
    }
  }
}
