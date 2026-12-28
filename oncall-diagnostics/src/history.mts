import {
  mkdirSync,
  writeFileSync,
  renameSync,
  readFileSync,
  readdirSync,
  existsSync,
  linkSync,
  unlinkSync,
} from 'node:fs';
import { randomUUID } from 'node:crypto';
import { authorityNotice, escape } from './archive.mts';

export const groupKey = 'I[A-Z0-9]{6,24}';
export const runKey = '[a-f0-9]{18}';
export const numberKey = '[1-9][0-9]{0,12}';

/**
 * Return the display number only when both alias files agree.
 * Use the full OnCall group ID for authorization and archive writes.
 */
export function numberFor(root: string, id: string) {
  if (!new RegExp('^' + groupKey + '$').test(id)) return id;
  const path = root + '/.numbers/' + id;
  if (!existsSync(path)) return id;
  const number = readFileSync(path, 'utf8').trim();
  return new RegExp('^' + numberKey + '$').test(number) && groupFor(root, number) === id
    ? number
    : id;
}

/**
 * Resolve a URL key to a full group ID before checking the viewer's access.
 * @returns The ID, or null for an invalid key or a missing number mapping.
 */
export function groupFor(root: string, key: string) {
  if (new RegExp('^' + groupKey + '$').test(key)) return key;
  if (!new RegExp('^' + numberKey + '$').test(key)) return null;
  const path = root + '/.numbers/' + key;
  if (!existsSync(path)) return null;
  const id = readFileSync(path, 'utf8').trim();
  return new RegExp('^' + groupKey + '$').test(id) ? id : null;
}

export const dayKey = '(?:' + groupKey + '|' + numberKey + ')' + '-[0-9]{2}\\.[0-9]{2}\\.[0-9]{4}';
export const pageKey = '[0-9]{2}-[0-9]{2}-[0-9]{2}-' + runKey;
const dateTime = new Intl.DateTimeFormat('en-GB', {
  timeZone: 'Europe/Moscow',
  day: '2-digit',
  month: '2-digit',
  year: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
  second: '2-digit',
  hourCycle: 'h23',
});

/**
 * Build the immutable path for a run using the archive's Moscow clock.
 * @param tag - The 18-character hexadecimal run ID from the webhook.
 * @throws If a group or run ID cannot be used as a path component.
 */
export function locationFor(id: string, tag: string, when: Date) {
  if (!new RegExp('^' + groupKey + '$').test(id) || !new RegExp('^' + runKey + '$').test(tag)) {
    throw Error('Invalid report identifier');
  }
  const d = Object.fromEntries(dateTime.formatToParts(when).map((p) => [p.type, p.value]));
  const folder = id + '-' + [d.day, d.month, d.year].join('.');
  const name = [d.hour, d.minute, d.second, tag].join('-');
  return {
    folder,
    name,
    url: '/' + folder + '/' + name + '.html',
    time: [d.hour, d.minute, d.second].join(':'),
  };
}

/** The JSON sidecar stores the conclusion and operator instructions used by the daily index. */
export type Summary = {
  ru?: { finding: string; cause: string; action: string; verification: string };
  name: string;
  finding: string;
  cause: string;
  action: string;
  verification: string;
};

/** Convert a Moscow filename time to the UTC clock shown next to each run. */
function storedTime(name: string) {
  // Keep the old MSK filename for links. The visible clock is always UTC.
  const [h, m, s] = name.split('-').map(Number);
  return new Date(Date.UTC(2000, 0, 1, h - 3, m, s)).toISOString().slice(11, 19) + ' UTC';
}

/** List published runs for one group and date, with the latest conclusion first. */
function indexPage(id: string, folder: string, entries: Summary[], grafana: string) {
  const latest = entries.at(-1);
  if (!latest) throw Error('Missing investigation summary');
  const rows = entries
    .map((entry, i) => {
      const time = storedTime(entry.name);
      return `<li><a href="${entry.name}.html">Investigation ${i + 1} · ${time}</a>
              <p>${escape(entry.finding)}</p></li>`;
    })
    .join('');
  return `<!doctype html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>${id} · ${folder.slice(id.length + 1)} · Investigation history</title>
<style>
*{box-sizing:border-box}body{margin:0;background:#f1f4f6;color:#172a38;font:17px/1.6 system-ui,sans-serif}
main{max-width:920px;margin:auto;padding:36px 20px 64px;overflow-wrap:anywhere}
a{color:#07685e}h1{font-size:clamp(24px,4vw,36px);line-height:1.23;margin:20px 0}
header{background:#122e40;color:white;border-radius:14px;padding:24px 30px;margin:24px 0}
header a{color:#a1efd9}header h2{margin:5px 0}small{color:#a1efd9}strong{display:block;margin-top:14px}
section{border:1px solid #d7e1e5;border-radius:12px;padding:16px 26px;background:white}
section h2{margin:0;font-size:21px}ol{margin:0;padding-left:24px}li{padding:15px 0 12px}
li+li{border-top:1px solid #d7e1e5}p{margin:5px 0}li a{font-weight:650}
</style></head><body><main>
<nav><a href="${grafana}/a/grafana-oncall-app/alert-groups/${id}">← Grafana OnCall · ${id}</a></nav>
<h1>Investigation history · ${folder.slice(id.length + 1)}</h1>
<header><small>Latest report · ${storedTime(latest.name)}</small>
${authorityNotice}
<h2>Conclusion</h2><p>${escape(latest.finding)}</p><p>${escape(latest.cause)}</p>
<strong>Recommended action for the operator</strong><p>${escape(latest.action)}</p>
<strong>How to verify</strong><p>${escape(latest.verification)}</p>
<a href="${latest.name}.html">Read the latest investigation →</a></header>
<section><h2>All investigations (${entries.length})</h2><ol>${rows}</ol></section>
</main></body></html>`;
}

/**
 * Publish a complete file in the same directory as its temporary copy.
 * Linking preserves an existing run on retry. Only the generated index may be replaced.
 */
function atomic(path: string, body: string, replace = false) {
  const temp = path + '.' + randomUUID();
  writeFileSync(temp, body, { mode: 0o600, flag: 'wx', flush: true });
  if (replace) {
    renameSync(temp, path);
    return;
  }
  try {
    linkSync(temp, path);
  } catch (error: unknown) {
    if (!(error instanceof Error && 'code' in error) || error.code !== 'EEXIST') throw error;
  } finally {
    unlinkSync(temp);
  }
}

/**
 * Publish one run and rebuild the daily history from complete HTML and JSON pairs.
 * The worker is the only writer. A retry can rebuild the index after a partial publication.
 * @param root - The worker's writable report directory.
 * @param grafana - The browser-facing Grafana origin for the OnCall link.
 * @returns The immutable run location, including its date and filename.
 * @throws If the requested run still lacks a published report or summary.
 */
export function archive(
  root: string,
  id: string,
  tag: string,
  when: Date,
  grafana: string,
  report?: Omit<Summary, 'name'>,
  html?: string,
) {
  const location = locationFor(id, tag, when);
  const folder = root + '/' + location.folder + '/';
  mkdirSync(folder, { recursive: true, mode: 0o700 });
  const file = folder + location.name;
  if (report && html) {
    atomic(file + '.json', JSON.stringify({ ...report, name: location.name }));
    atomic(file + '.html', html);
  }
  const valid = new RegExp('^' + pageKey + '\\.json$');
  const rows: Summary[] = readdirSync(folder)
    .filter((name) => valid.test(name))
    .sort()
    .filter((name) => existsSync(folder + name.replace(/\.json$/, '.html')))
    .map((name) => JSON.parse(readFileSync(folder + name, 'utf8')));
  if (!rows.some((r) => r.name === location.name)) throw Error('Report was not published');
  atomic(folder + 'index.html', indexPage(id, location.folder, rows, grafana), true);
  return location;
}
