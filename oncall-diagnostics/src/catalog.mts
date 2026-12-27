import {localClock,localDay} from './display.mts';
import type { Group } from './groups.mts';
import { existsSync, lstatSync, readFileSync, readdirSync } from 'node:fs';
import { numberFor, groupKey, dayKey, pageKey, runKey } from './history.mts';
import { escape } from './archive.mts';
import { translate, addCopy } from './language.mts';
import type { Language, Phrases } from './language.mts';

const idPattern = new RegExp('^' + groupKey + '$');
const dated = new RegExp('^' + dayKey + '$');
const currentFile = new RegExp('^' + pageKey + '\\.html$');
const oldFile = new RegExp('^' + runKey + '\\.html$');
const dayPattern = /^\d{4}-\d{2}-\d{2}$/;
/** Parse a catalog URL and reject impossible UTC dates before building links. */
export function catalogPath(path: string) {
  if (path === '/' || path === '/index.html' || path === '/all/' || path === '/all/index.html')
    return 'all';
  const day = path.match(/^\/day\/(\d{4}-\d\d-\d\d)(?:\/index\.html|\/)?$/)?.[1];
  if (!day || !dayPattern.test(day)) return;
  const time = Date.parse(day + 'T00:00:00Z');
  return Number.isFinite(time) && new Date(time).toISOString().startsWith(day) ? day : undefined;
}

/** Recover the UTC run timestamp from a Moscow filename or a legacy report header. An unknown time is never silently replaced by today’s date. */
export function storedTime(folder: string, stem: string, html: string) {
  // Dated filenames use the Moscow clock. Old run IDs have no timestamp.
  if (folder.includes('-')) {
    const [d, m, y] = folder
      .slice(folder.indexOf('-') + 1)
      .split('.')
      .map(Number);
    const [hour, min, sec] = stem.split('-').map(Number);
    return Date.UTC(y, m - 1, d, hour - 3, min, sec);
  }
  return Date.parse(html.match(/Checked at<\/dt><dd>([^<]{1,44})/)?.[1] ?? '');
}

/** Read a plain-text heading from the trusted report template for use as a list label. Escape the result again before rendering it in a new page. */
function text(html: string, tag: string) {
  return (html.match(new RegExp('<' + tag + '>([^<]+)</' + tag + '>'))?.[1] ?? '')
    .replaceAll('&lt;', '<')
    .replaceAll('&gt;', '>')
    .replaceAll('&#39;', "'")
    .replaceAll('&quot;', '"')
    .replaceAll('&amp;', '&');
}

/** Prefer the reviewed revision when present. A report must be a regular file on the read-only archive volume. */
export function readPage(dir: string, stem: string) {
  const variant = dir + '/.published/' + stem + '.html';
  const file = existsSync(variant) ? variant : dir + '/' + stem + '.html';
  if (!lstatSync(file).isFile()) throw Error('Expected report file');
  return readFileSync(file, 'utf8');
}

/** Load reviewed translations and run-specific titles from the same incident directory as the report. */
export function phrasesFor(dir: string, stem: string) {
  const phrases: Phrases = new Map();
  const glossary = dir + '/.translations.json';
  if (existsSync(glossary)) {
    for (const [key, value] of JSON.parse(readFileSync(glossary, 'utf8'))) phrases.set(key, value);
  }
  const entries =
    stem === 'index'
      ? readdirSync(dir).filter(
          (n) => currentFile.test(n.replace(/\.json$/, '.html')) && n.endsWith('.json'),
        )
      : [stem + '.json'];
  for (const filename of entries) {
    const file = dir + '/' + filename;
    if (existsSync(file)) addCopy(phrases, JSON.parse(readFileSync(file, 'utf8')));
  }
  return phrases;
}

type Row = {
  id: string;
  number: string;
  link: string;
  title: string;
  alert: string;
  time: number;
  day: string;
};

/** Collect only runs belonging to the viewer’s authorized groups. Exclude daily index files and preserve distinct retries in descending time order. */
export function investigations(
  root: string,
  allowed: Set<string>,
  grafana: string,
  lang: Language,
  day: string,
  groups?: Map<string, Group>,
) {
  const rows: Row[] = [];
  for (const entry of readdirSync(root, { withFileTypes: true })) {
    const folder = entry.name;
    const id = folder.split('-')[0];
    if (!entry.isDirectory() || !allowed.has(id) || !idPattern.test(id)) continue;
    const old = folder === id;
    if (!old && !dated.test(folder)) continue;
    const dir = root + '/' + folder;
    const number = groups?.get(id)?.number ?? numberFor(root, id);
    for (const f of readdirSync(dir, { withFileTypes: true })) {
      if (!f.isFile() || !(old ? oldFile : currentFile).test(f.name)) continue;
      const stem = f.name.slice(0, -5);
      const html = readPage(dir, stem);
      const time = storedTime(folder, stem, html);
      if (!Number.isFinite(time)) continue;
      const date = localDay(time);
      if (day !== 'all' && date !== day) continue;
      const original = text(html, 'h1');
      const alert = text(html, 'title').split(' · ')[0];
      const title =
        lang === 'ru'
          ? text(translate('<h1>' + escape(original) + '</h1>', phrasesFor(dir, stem)), 'h1')
          : original;
      const link = old
        ? grafana + '/oncall-reports/' + id + '/' + f.name
        : '/' + number + folder.slice(id.length) + '/' + f.name;
      rows.push({ id, number, title, link, alert: alert === id ? '' : alert, time, day: date });
    }
  }
  return rows.sort((a, b) => b.time - a.time || b.link.localeCompare(a.link));
}

const css = `
*{box-sizing:border-box}body{margin:0;background:#f2f5f7;color:#183344;font:16px/1.45 system-ui,sans-serif}
main{max-width:1000px;margin:auto;padding:0 24px 60px}a{color:#07685e;text-decoration:none}
a:hover{text-decoration:underline}a:focus-visible{outline:3px solid #d58824;outline-offset:4px}
nav{margin-top:14px}h1{font-size:clamp(28px,5vw,38px);line-height:1.2;margin:18px 0 5px}
header p,small{color:#50697b}header p{margin:0 0 28px}section{margin-top:26px}
h2{font-size:19px;margin:0 0 10px;display:flex;justify-content:space-between;gap:12px;align-items:center}
h2 a{font-weight:600;font-size:15px}ol{list-style:none;border:1px solid #d7e1e5;border-radius:12px;padding:0;margin:0;overflow:hidden;background:#fff}
li+li{border-top:1px solid #e1e7eb}li a{display:grid;grid-template-columns:76px 74px minmax(0,1fr) auto;align-items:center;padding:16px 20px;gap:14px}
li a:hover{background:#f2faf8;text-decoration:none}li a:hover strong{text-decoration:underline}
strong{color:#16384a;display:block;font-size:17px}small{display:block;margin-top:4px;overflow-wrap:anywhere;font-size:13px}
time{color:#425d70;font-variant-numeric:tabular-nums;font-size:14px}em{font-weight:650;font-style:normal;overflow-wrap:anywhere}
@media(max-width:640px){main{padding:0 14px 30px}li a{grid-template-columns:1fr auto;gap:6px;padding:13px 16px}li span{grid-column:1/-1}li i{display:none}h2{flex-wrap:wrap}}
`;

/** Render one entry per OnCall group in the catalog or every run on a single incident page. Groups without reports still have an OnCall link. */
export function catalog(
  rows: Row[],
  day: string,
  lang: Language,
  grafana: string,
  groups: Map<string, Group>,
  selected?: Group,
) {
  const ru = lang === 'ru';
  const all = ru ? 'Все расследования' : 'All investigations';
  const byDay = ru ? 'Все расследования за день' : 'All investigations for the day';
  const stamp = (d: string) =>
    new Intl.DateTimeFormat(ru ? 'ru-RU' : 'en-GB', { dateStyle: 'long', timeZone: 'UTC' }).format(
      new Date(d + 'T00:00:00Z'),
    );
  const title = selected
    ? (ru ? 'История инцидента' : 'Incident history') + ' #' + selected.number
    : day === 'all'
      ? all
      : byDay + ' · ' + stamp(day);
  const runs = Map.groupBy(rows, (r) => r.id);
  const incidents = [...groups.values()]
    .filter((g) =>
      selected
        ? g.id === selected.id
        : day === 'all' || runs.has(g.id) || localDay(g.started)===day,
    )
    .sort((a, b) => Number(b.number) - Number(a.number));
  const oncall = escape(grafana) + '/a/grafana-oncall-app/alert-groups';
  const incident = (g: Group) => '/incident/' + g.number + '/index.html?lang=' + lang;
  const states: Record<string, string> = ru
    ? { resolved: 'Закрыт', acknowledged: 'Принят', firing: 'Активен', silenced: 'Заглушён' }
    : {
        resolved: 'Resolved',
        acknowledged: 'Acknowledged',
        firing: 'Firing',
        silenced: 'Silenced',
      };
  const summary = incidents
    .map((g) => {
      const list = runs.get(g.id) ?? [];
      const latest = list[0];
      const description = latest?.title || g.title || 'Grafana OnCall';
      const when = new Date(latest?.time ?? g.started).toISOString();
      const amount = list.length
        ? (ru ? 'Запусков: ' : 'Runs: ') + list.length
        : ru
          ? 'Нет отчёта'
          : 'No report';
      return `<li><a href="${incident(g)}">
      <em>#${g.number}</em><time datetime="${when}">${localDay(Date.parse(when))}<br>${localClock(Date.parse(when))}</time>
      <span><strong>${escape(description)}</strong><small>${g.title && g.title !== description ? escape(g.title) + ' · ' : ''}${states[g.state]} · ${amount}</small></span><i>→</i></a></li>`;
    })
    .join('');
  const items = rows
    .map(
      (r, i) => `<li><a href="${escape(r.link)}?lang=${lang}">
    <em>${ru ? 'Запуск' : 'Run'} ${rows.length - i}</em>
    <time datetime="${new Date(r.time).toISOString()}">${localDay(r.time)}<br>${localClock(r.time)}</time>
    <span><strong>${escape(r.title)}</strong><small>${escape(r.alert)}</small></span><i>→</i></a></li>`,
    )
    .join('');
  const label = ru ? 'Инцидентов' : 'Incidents';
  const dates = Array.from(new Set(rows.map((r) => r.day)))
    .sort()
    .reverse();
  const links = dates
    .map((d) => `<a href="/day/${d}/index.html?lang=${lang}">${stamp(d)}</a>`)
    .join(' · ');
  const heading = selected
    ? escape(selected.title) + ' · ' + states[selected.state]
    : label + ': ' + incidents.length;
  const empty = selected
    ? ru
      ? 'Для этого инцидента пока нет отчёта.'
      : 'This incident has no report yet.'
    : ru
      ? 'Нет инцидентов.'
      : 'No incidents.';
  return `<!doctype html><html lang="${lang}"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
  <title>${title}</title><style>${css}
  li a{grid-template-columns:82px 104px minmax(0,1fr) auto}
  @media(max-width:640px){li a{grid-template-columns:1fr auto}li time{text-align:right}}
  </style></head><body><main>
  <nav>${selected || day !== 'all' ? '<a href="/index.html?lang=' + lang + '">← ' + all + '</a> · ' : ''}<a href="${oncall}${selected ? '/' + selected.id : ''}">Grafana OnCall${selected ? ' #' + selected.number : ''} ↗</a></nav>
  <header><h1>${title}</h1><p>${heading} · ${ru ? 'Запусков' : 'Runs'}: ${rows.length} · ${ru?'МСК':'MSK'} (UTC+3)</p></header>
  ${day === 'all' ? '<nav>' + links + '</nav>' : ''}
  <section><ol>${selected ? items : summary}</ol>${(selected ? items : summary) ? '' : '<p>' + empty + '</p>'}</section>
  </main></body></html>`;
}

/** Attach localized navigation to a rendered page. Legacy pages need an absolute report origin because they are served on the Grafana host. */
export function catalogLinks(
  html: string,
  lang: Language,
  day: string,
  origin = '',
  incident = '',
) {
  const daily = lang === 'ru' ? 'Все расследования за день' : 'All investigations for the day';
  const all = lang === 'ru' ? 'Все расследования' : 'All investigations';
  const history =
    incident
      ? '<a href="' +
        escape(origin) +
        '/incident/' +
        escape(incident) +
        '/index.html?lang=' +
        lang +
        '">' +
        (lang === 'ru' ? 'История инцидента' : 'Incident history') +
        '</a>'
      : '';
  const links = `<nav class="catalog">${history}<a href="${escape(origin)}/index.html?lang=${lang}">${all}</a>${day ? '<a href="' + escape(origin) + '/day/' + day + '/index.html?lang=' + lang + '">' + daily + '</a>' : ''}</nav>`;
  const anchor = html.includes('</nav>')
    ? '</nav>'
    : html.includes('</header>')
      ? '</header>'
      : '<main>';
  // An older per-day link has the same caption as the full history.
  // Keep one stable destination for all of the group's runs across dates.
  return html
    .replace(/<a href="(?:\.\/)?index\.html(?:\?lang=(?:en|ru))?">[^<]*<\/a>/g, '')
    .replace(
      '</head>',
      '<style>.catalog{display:flex;gap:8px 22px;flex-wrap:wrap;font-size:14px;font-weight:600;padding:10px 0 14px;border-bottom:1px solid #d9e2e8}.catalog a{color:#05675f}</style></head>',
    )
    .replace(anchor, anchor + links);
}
