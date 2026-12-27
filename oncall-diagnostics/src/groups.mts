import { groupKey } from './history.mts';

/** Display metadata only. The full ID is the authorization key. */
export type Group = { id: string; number: string; title: string; started: number; state: string };
const pattern = new RegExp('^' + groupKey + '$');

type OnCallRow = {
  pk: string;
  inside_organization_number: number;
  started_at: string;
  render_for_web?: { title?: string };
  resolved?: boolean;
  acknowledged?: boolean;
  silenced?: boolean;
};

/** Fields returned by the Grafana plugin list endpoint for the current viewer. */
export type GroupPage = { results: OnCallRow[]; next?: string | null };

/**
 * List the groups visible to a Grafana viewer. Only forward the cursor to the
 * configured plugin host. Following the backend URL directly would also send
 * the viewer's session cookie to that host.
 *
 * @returns A snapshot keyed by the full group ID, or null for an expired session.
 * @throws If a page is malformed, repeats a cursor or conflicts with an earlier ID.
 */
export async function onCallGroups(load: (query: string) => Promise<GroupPage | null>) {
  let query = '';
  const cursors = new Set<string>();
  const groups = new Map<string, Group>();
  const numbers = new Map<number, string>();
  for (let page = 1; page <= 100; page++) {
    const data = await load(query);
    if (data === null) return null;
    if (!Array.isArray(data.results)) throw Error('Invalid OnCall response');
    for (const row of data.results) {
      const id = row.pk;
      const number = row.inside_organization_number;
      const started = Date.parse(row.started_at);
      if (
        typeof id !== 'string' ||
        !pattern.test(id) ||
        !Number.isSafeInteger(number) ||
        number <= 0 ||
        !Number.isFinite(started)
      ) {
        throw Error('Invalid OnCall group');
      }
      if (groups.has(id) && groups.get(id)?.number !== String(number))
        throw Error('Conflicting incident ID');
      if (numbers.has(number) && numbers.get(number) !== id)
        throw Error('Conflicting incident number');
      numbers.set(number, id);
      const name = row.render_for_web?.title;
      const title = typeof name === 'string' ? name.split(/[ (\n]/)[0].slice(0, 110) : '';
      groups.set(id, {
        id,
        number: String(number),
        started,
        title,
        state: row.resolved
          ? 'resolved'
          : row.acknowledged
            ? 'acknowledged'
            : row.silenced
              ? 'silenced'
              : 'firing',
      });
    }
    if (!data.next) return groups;
    const cursor = new URL(data.next, 'https://example.org').searchParams.get('cursor');
    if (!data.results.length || !cursor || cursor.length > 1024 || cursors.has(cursor)) {
      throw Error('Invalid OnCall pagination');
    }
    cursors.add(cursor);
    query = '?' + new URLSearchParams({ cursor }).toString();
  }
  throw Error('Incomplete group list');
}

/**
 * Accept a numeric alias or a full group ID. Authorization uses the selected
 * group's immutable ID, even when the URL contains its display number.
 */
export function groupPath(path: string) {
  return path.match(/^\/incident\/([1-9][0-9]{0,12}|I[A-Z0-9]{6,24})\/(?:index\.html)?$/)?.[1];
}
