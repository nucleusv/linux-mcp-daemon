import { readerOrigins } from './grafana.mts';
import {operatorView,localDay} from './display.mts';
import { onCallGroups, groupPath } from './groups.mts';
import type { Group } from './groups.mts';
import {
  catalogPath,
  storedTime,
  readPage,
  phrasesFor,
  investigations,
  catalog,
  catalogLinks,
} from './catalog.mts';
import { page, selectLanguage } from './language.mts';
import { reportText } from './archive.mts';
import { createServer } from 'node:http';
import type { IncomingMessage, ServerResponse } from 'node:http';
import { randomBytes } from 'node:crypto';
import { lstatSync, readdirSync } from 'node:fs';
import { groupFor, numberFor, dayKey, groupKey, pageKey, runKey } from './history.mts';

const root = '/reports';
const archiveNode = process.env.ARCHIVE_NODE ?? '';
if (!archiveNode) throw Error('Missing report volume node');
const { grafana, plugin } = readerOrigins(process.env);
const reports = new URL(process.env.REPORT_ORIGIN!);
const pathPattern = new RegExp('^/(' + dayKey + ')/(index|' + pageKey + ')\\.html$');
const legacyPattern = new RegExp(
  '^/oncall-reports/(' + groupKey + ')/(?:(' + runKey + ')\\.html)?$',
);

/** Server-side authorization state. The browser receives only an opaque random key. */
type Grant = { id: string; groups?: Map<string, Group>; path: string; expires: number };
const tickets = new Map<string, Grant>();
const grants = new Map<string, Grant>();
/** Generate an opaque lookup key. Never derive it from a public incident number. */
const random = () => randomBytes(32).toString('hex');
const cookieName = '__Host-oncall-report';

/** Discard expired handoff tickets and reader sessions before accepting new requests. */
function expire() {
  for (const table of [tickets, grants]) {
    for (const [token, grant] of table) if (grant.expires <= Date.now()) table.delete(token);
  }
}

/**
 * Extract exactly one session cookie. Reject duplicates so a proxy and the
 * plugin cannot disagree about which user's permissions are being checked.
 */
function viewerCookie(req: IncomingMessage): string | undefined {
  const cookies = req.headers.cookie?.split(/;\s*/).filter((c) => c.startsWith('grafana_session='));
  if (cookies?.length !== 1 || cookies[0] === 'grafana_session=') return;
  return cookies[0];
}

/** Verify the full alert group ID through the Grafana plugin. Forward only the Grafana session cookie and refuse redirects. */
async function checkAccess(req: IncomingMessage, id: string) {
  const cookie = viewerCookie(req);
  if (!cookie) return 401;
  const response = await fetch(
    plugin + '/api/plugins/grafana-oncall-app/resources/alertgroups/' + id + '/',
    {
      headers: { Cookie: cookie, Accept: 'application/json' },
      redirect: 'manual',
      signal: AbortSignal.timeout(8000),
    },
  );
  if (response.status === 401 || response.status === 302) return 401;
  if (response.status === 403 || response.status === 404) return 403;
  if (!response.ok) return 503;
  const group: { pk?: unknown } = await response.json();
  return group.pk === id ? 200 : 403;
}

/** Write a private, non-cacheable response. Only the handoff page may override the default script and form restrictions. */
function respond(
  res: ServerResponse,
  status: number,
  body: string | Buffer = '',
  headers: Record<string, string> = {},
) {
  res.writeHead(status, {
    'Content-Type': 'text/html; charset=utf-8',
    'Cache-Control': 'private, no-store',
    'Referrer-Policy': 'no-referrer',
    'X-Content-Type-Options': 'nosniff',
    'Content-Security-Policy':
      "default-src 'none'; style-src 'unsafe-inline'; img-src data:; base-uri 'none'; frame-ancestors 'none'; form-action 'none'",
    ...headers,
  });
  res.end(body);
}

/** Redirect after authentication without replaying the POST body. */
function redirect(res: ServerResponse, url: string) {
  respond(res, 303, '', { Location: url });
}

/** Transfer a single group or the viewer’s catalog snapshot to the reader with a short-lived, single-use form ticket. The Grafana cookie stays on its original host. */
function handoff(res: ServerResponse, id: string, path: string, groups?: Map<string, Group>) {
  if (tickets.size >= 1000 || grants.size >= 5000) return respond(res, 503);
  const ticket = random();
  const nonce = random();
  tickets.set(ticket, { id, path, groups, expires: Date.now() + 15000 });
  respond(
    res,
    200,
    `<!doctype html><html lang="en"><meta charset="utf-8"><title>Open report</title>
<form method="post" action="${reports.origin}/session">
<input type="hidden" name="ticket" value="${ticket}"><button>Open investigation</button></form>
<script nonce="${nonce}">document.forms[0].submit()</script></html>`,
    {
      // A POST form with no-referrer can send "Origin: null". Send the
      // Grafana origin only for this page so the session endpoint can check it.
      'Referrer-Policy': 'strict-origin',
      'Content-Security-Policy':
        "default-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action " +
        reports.origin +
        "; script-src 'nonce-" +
        nonce +
        "'",
    },
  );
}

/** Exchange a one-time Grafana ticket for a secure, host-only reader session. Consume the ticket before replying so parallel requests cannot replay it. */
async function accept(req: IncomingMessage, res: ServerResponse) {
  if (req.headers.origin !== grafana.origin) return respond(res, 403);
  let body = '';
  for await (const chunk of req) {
    body += chunk;
    if (body.length > 128) return respond(res, 413);
  }
  const token = new URLSearchParams(body).get('ticket') ?? '';
  const ticket = tickets.get(token);
  tickets.delete(token);
  if (!ticket || ticket.expires <= Date.now()) return respond(res, 403);
  if (grants.size >= 5000) return respond(res, 503);
  const cookie = random();
  grants.set(cookie, { ...ticket, expires: Date.now() + 120000 });
  respond(res, 303, '', {
    'Set-Cookie':
      cookieName + '=' + cookie + '; Max-Age=120; Path=/; HttpOnly; Secure; SameSite=Lax',
    Location: ticket.path,
  });
}

/** List older runs whose filenames predate the dated archive layout. */
function legacyIndex(id: string) {
  const entries = readdirSync(root + '/' + id, { withFileTypes: true })
    .filter((e) => e.isFile() && new RegExp('^' + runKey + '\\.html$').test(e.name))
    .sort((a, b) => a.name.localeCompare(b.name));
  const rows = entries.map((p) => '<li><a href="' + p.name + '">' + p.name + '</a></li>').join('');
  return (
    '<!doctype html><html lang="en"><head><meta charset="utf-8">' +
    '<meta name="viewport" content="width=device-width,initial-scale=1">' +
    '<title>OnCall ' +
    id +
    '</title></head><body><main><h1>Investigation history</h1><p>' +
    id +
    '</p><ol>' +
    rows +
    '</ol></main></body></html>'
  );
}

/** Route requests on the two trusted hosts. Resolve a display number to its full group ID and authorize the request before opening an archive file. */
async function serve(req: IncomingMessage, res: ServerResponse) {
  const lang = selectLanguage(req.url?.split('?')[1] ?? '', req.headers.cookie ?? '');
  const query = '?lang=' + lang;
  const path = req.url?.split('?')[0] ?? '';
  if (path === '/ready') return respond(res, lstatSync(root).isDirectory() ? 200 : 503);
  const legacy = req.headers.host === grafana.host;
  if (!legacy && req.headers.host !== reports.host) return respond(res, 404);
  expire();
  if (!legacy && path === '/session' && req.method === 'POST') return accept(req, res);
  if (!['GET', 'HEAD'].includes(req.method ?? '')) return respond(res, 405);
  if (!legacy && new RegExp('^/' + dayKey + '/?$').test(path))
    return redirect(res, path.replace(/\/$/, '') + '/index.html' + query);
  const bridge = legacy && path.startsWith('/oncall-reports/access/');
  const realPath = bridge ? path.slice('/oncall-reports/access'.length) : path;
  const incident = !legacy || bridge ? groupPath(realPath) : undefined;
  const day = incident ? 'all' : !legacy || bridge ? catalogPath(realPath) : undefined;
  const headers = {
    'Content-Language': lang,
    'Set-Cookie':
      '__Host-report-language=' +
      lang +
      '; Max-Age=31536000; Path=/; HttpOnly; Secure; SameSite=Lax',
  };
  if (day) {
    const location = incident
      ? realPath + query
      : (day === 'all' ? '/index.html' : '/day/' + day + '/index.html') + query;
    if (bridge) {
      const cookie = viewerCookie(req);
      if (!cookie) {
        return redirect(
          res,
          grafana.origin + '/login?redirectTo=' + encodeURIComponent(path + query),
        );
      }
      const groups = await onCallGroups(async (search) => {
        const response = await fetch(
          plugin + '/api/plugins/grafana-oncall-app/resources/alertgroups/' + search,
          {
            headers: { Cookie: cookie, Accept: 'application/json' },
            redirect: 'manual',
            signal: AbortSignal.timeout(8000),
          },
        );
        if (response.status === 401 || response.status === 302) return null;
        if (!response.ok) throw Error('Cannot list groups');
        return response.json();
      });
      if (!groups)
        return redirect(
          res,
          grafana.origin + '/login?redirectTo=' + encodeURIComponent(path + query),
        );
      return handoff(res, 'catalog', location, groups);
    }
    const session = req.headers.cookie
      ?.split(/;\s*/)
      .find((c) => c.startsWith(cookieName + '='))
      ?.slice(cookieName.length + 1);
    const grant = session && grants.get(session);
    if (!grant || grant.id !== 'catalog' || !grant.groups || grant.expires <= Date.now()) {
      return redirect(res, grafana.origin + '/oncall-reports/access' + location);
    }
    const groups = grant.groups;
    const chosen = incident
      ? [...groups.values()].find((g) => g.number === incident || g.id === incident)
      : undefined;
    if (incident && !chosen) return respond(res, 404);
    const ids = chosen ? new Set([chosen.id]) : new Set(groups.keys());
    const rows = investigations(root, ids, grafana.origin, lang, day, groups);
    const document = catalog(rows, day, lang, grafana.origin, groups, chosen);
    return respond(res, 200, reportText(page(document, lang, new Map()), archiveNode), headers);
  }
  const match = legacy && !bridge ? legacyPattern.exec(path) : pathPattern.exec(realPath);
  if (!match) return respond(res, 404);
  const [, folder, stem] = match;
  const key = folder.split('-')[0];
  const id = groupFor(root, key);
  if (!id) return respond(res, 404);
  if (legacy) {
    const status = await checkAccess(req, id);
    if (status === 401)
      return redirect(
        res,
        grafana.origin + '/login?redirectTo=' + encodeURIComponent(path + query),
      );
    if (status !== 200) return respond(res, status, 'Cannot verify access to this group.');
    if (bridge)
      return handoff(
        res,
        id,
        realPath.replace('/' + id + '-', '/' + numberFor(root, id) + '-') + query,
      );
  } else {
    const session = req.headers.cookie
      ?.split(/;\s*/)
      .find((c) => c.startsWith(cookieName + '='))
      ?.slice(cookieName.length + 1);
    const grant = session && grants.get(session);
    if (!grant || (grant.id !== id && !grant.groups?.has(id)) || grant.expires <= Date.now()) {
      return redirect(res, grafana.origin + '/oncall-reports/access' + realPath + query);
    }
  }
  const dir = root + '/' + id + folder.slice(key.length);
  if (!lstatSync(dir).isDirectory()) return respond(res, 404);
  if (!stem)
    return respond(
      res,
      200,
      catalogLinks(
        page(legacyIndex(id), lang, new Map()),
        lang,
        '',
        reports.origin,
        numberFor(root, id),
      ),
      headers,
    );
  // A regenerated page can supersede a run without destroying its original.
  // The ACL above is always checked against the full alert group ID.
  const html = readPage(dir, stem);
  const words = lang === 'ru' ? phrasesFor(dir, stem) : new Map<string, string>();
  const time = storedTime(
    id + folder.slice(key.length),
    stem === 'index' ? '12-00-00' : stem,
    html,
  );
  const date = Number.isFinite(time) ? localDay(time) : '';
  const localized = catalogLinks(
    page(html, lang, words),
    lang,
    date,
    legacy ? reports.origin : '',
    numberFor(root, id),
  );
  return respond(res, 200, operatorView(reportText(localized, archiveNode),lang==='ru'), headers);
}

const server = createServer((req, res) =>
  serve(req, res).catch((error) => {
    if (!res.headersSent) respond(res, error.code === 'ENOENT' ? 404 : 503);
  }),
);
server.requestTimeout = 12000;
server.headersTimeout = 6000;
server.listen(8080, '0.0.0.0');
process.once('SIGTERM', () => server.close());
