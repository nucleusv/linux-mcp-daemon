import {exploreRange} from './display.mts';
import { diskTimeline } from './timeline.mts';
import type { Excerpt } from './configuration.mts';
import type { Proof, Trace } from './proof.mts';

/** Public report aliases. The collector uses the real selectors before rendering. */
export const reportNode = 'testnode-01';
export const exampleAddress = '192.0.2.10';

/**
 * Replace the configured host, its numeric suffix variant and IPv4 literals with display aliases.
 * Use this on report text or serialized model input after collecting the measurements.
 * @param address - The configured host address, if available.
 */
export function reportText(text: string, host: string, address?: string) {
  const names = [host, host.replace(/-([0-9]+)$/, '$1')].map((v) =>
    v.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'),
  );
  const alias = text.replace(new RegExp(names.join('|'), 'gi'), reportNode);
  const masked = address ? alias.replaceAll(address, exampleAddress) : alias;
  return masked.replace(/\b(?:[0-9]{1,3}\.){3}[0-9]{1,3}(?::[0-9]{1,5})?\b/g, (ip) =>
    ip === exampleAddress
      ? ip
      : ip.startsWith('10.') || ip.startsWith('172.') || ip.startsWith('192.168.')
        ? 'internal endpoint'
        : exampleAddress,
  );
}

/** Encode plain text for an HTML text node or a quoted attribute. */
export const escape = (value: unknown) =>
  String(value ?? 'Unknown').replace(
    /[&<>"']/g,
    (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]!,
  );

export const authorityNotice =
  '<p><strong>Read-only investigation.</strong> OnCall Diagnostics has no permission to change the monitored systems or resolve alerts. Only an authorized operator may apply the recommendations.</p>';

const utc = new Intl.DateTimeFormat('en-GB', {
  day: '2-digit',
  month: 'short',
  year: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
  second: '2-digit',
  hourCycle: 'h23',
  timeZone: 'UTC',
});

/**
 * Format a UTC timestamp or return “Unknown” for invalid input.
 * @param value - A date string or milliseconds since the Unix epoch.
 * @param short - Show only the time of day and the UTC suffix.
 */
export function humanTime(value: string | number, short = false) {
  const t = new Date(value);
  if (value == null || !Number.isFinite(t.getTime())) return 'Unknown';
  return (short ? t.toISOString().slice(11, 19) : utc.format(t)) + ' UTC';
}

/** Format Prometheus state flags, counts and measurements for the chart caption. */
function figure(n: number, unit: string) {
  if (unit === 'state') return n === 1 ? 'Yes' : 'No';
  return (
    n.toLocaleString('en-US', { maximumFractionDigits: 2 }) +
    (unit === '%' ? '%' : unit === 'pods' || unit === 'containers' ? '' : ' ' + unit)
  );
}

/** Draw a static SVG with breaks where scrapes are missing and steps for discrete counts. */
function snapshot(trace: Trace, proof: Proof, started: string | undefined) {
  const points = trace.points;
  if (!points.length) return '<p class="quiet">No samples in this window.</p>';
  const stepped = ['state', 'pods', 'containers'].includes(trace.unit);
  const values = points.map(([, v]) => v);
  const low = Math.min(...values),
    high = Math.max(...values);
  const pad = low === high ? Math.max(1, high * 0.08) : (high - low) * 0.15;
  const floor = stepped ? 0 : Math.max(0, low - pad);
  const ceil = stepped ? Math.max(1, high) : high + pad;
  const x = (t: number) => Math.round(42 + (638 * (t - proof.from)) / (proof.to - proof.from));
  const y = (v: number) => Number((110 - (86 * (v - floor)) / (ceil - floor)).toFixed(2));
  const tick = (n: number) => n.toLocaleString('en-US', { maximumFractionDigits: 2 });
  const grid = [floor, ceil]
    .map(
      (v) =>
        `<path d="M42 ${y(v)}H680" stroke="#dfe7ee"/><text x="35" y="${y(v) + 4}" text-anchor="end">${tick(v)}</text>`,
    )
    .join('');
  const mark = Date.parse(started ?? '') / 1000;
  const start =
    mark > proof.from && mark < proof.to
      ? `<path d="M${x(mark)} 17V115" stroke="#bb630e" stroke-dasharray="4 3"/><text x="${x(mark) > 585 ? x(mark) - 6 : x(mark) + 5}" y="12" text-anchor="${x(mark) > 585 ? 'end' : 'start'}" fill="#91420c">Alert</text>`
      : '';
  let line = '';
  let previous = 0;
  const dots = [];
  for (const [time, value] of points) {
    const gap = !previous || time - previous > proof.step * 1.5;
    line += gap
      ? 'M' + x(time) + ' ' + y(value)
      : stepped
        ? 'H' + x(time) + 'V' + y(value)
        : 'L' + x(time) + ' ' + y(value);
    if (gap || time === points.at(-1)?.[0])
      dots.push(`<circle cx="${x(time)}" cy="${y(value)}" r="3.5"/>`);
    previous = time;
  }
  const t = (v: number) => humanTime(v * 1000, true).slice(0, 8);
  const axis = [0, 0.5, 1]
    .map((r, i) => {
      const time = proof.from + (proof.to - proof.from) * r;
      return `<text x="${x(time)}" y="135" text-anchor="${['start', 'middle', 'end'][i]}">${t(time)}</text>`;
    })
    .join('');
  return `<svg class="trend" role="img" aria-label="${escape(trace.title)} in UTC" viewBox="0 0 706 146" xmlns="http://www.w3.org/2000/svg">
    <title>${escape(trace.title)} · ${escape(trace.metric)}</title>${grid}${start}
    <path fill="none" stroke="#08766a" stroke-width="2.6" stroke-linejoin="round" d="${line}"/>
    <g fill="#08766a">${dots.join('')}</g>${axis}</svg>`;
}

/** Open the displayed PromQL query in Grafana Explore for the same time window in milliseconds. */
function grafanaLink(base: string | undefined, trace: Trace, proof: Proof) {
  if (!trace.expression || !base?.startsWith('https://')) return '';
  const url = new URL('/explore', base);
  const panes = {
    proof: {
      datasource: 'prometheus',
      queries: [
        {
          refId: 'A',
          expr: trace.expression,
          range: true,
          instant: false,
          datasource: { type: 'prometheus', uid: 'prometheus' },
          editorMode: 'code',
        },
      ],
      range: { from: String(proof.from * 1000), to: String(proof.to * 1000) },
    },
  };
  exploreRange(url, panes.proof, proof.from, proof.to);
  return `<a href="${escape(url.href)}" target="_blank" rel="noopener noreferrer">Open in Grafana ↗</a>`;
}

/** Show the latest reading and choose the disk timeline only for measured percentages. */
function chart(trace: Trace, proof: Proof, started: string | undefined, base: string | undefined) {
  const pts = trace.points;
  const last = pts.at(-1);
  const sample = last?.[1];
  const reading = sample == null ? 'No data' : figure(sample, trace.unit);
  const first = pts[0];
  const step =
    first && first[0] > proof.from + proof.step
      ? ' · First sample ' + humanTime(first[0] * 1000, true)
      : '';
  return `<figure><figcaption><strong>${escape(trace.title)}</strong><b>${escape(reading)}</b></figcaption>
  ${trace.unit === '%' && trace.measured && last ? diskTimeline(trace, proof.from, proof.to, last[0]) : snapshot(trace, proof, started)}
  <div class="source"><span>Prometheus · ${pts.length} samples · UTC${escape(step)}</span>${grafanaLink(base, trace, proof)}</div>
  <code>${escape(trace.metric)}</code></figure>`;
}

/** Keep unavailable log data distinct from a successful query that returned zero matching entries. */
function logWindow(proof: Proof) {
  if (!proof.logs) return '<p class="quiet">Log samples were unavailable for this window.</p>';
  const lines = proof.logs
    .map((l) => `<div><time>${humanTime(l.time, true)}</time><code>${escape(l.text)}</code></div>`)
    .join('');
  const summary = proof.logs.length
    ? 'Log entries (' + proof.logs.length + ')'
    : 'No matching log entries';
  return `<details class="log" open><summary>${summary}</summary>
  <div class="subtitle">VictoriaLogs · ${escape(proof.scope)} · UTC</div>
  <div class="terminal">${lines || 'No matching error code in the selected sample.'}</div>
  <small>Up to ${proof.limit} matches. An ellipsis marks a filtered line.</small></details>`;
}

const css = `
*{box-sizing:border-box}
:root{color-scheme:light;--ink:#162738;--muted:#52687a;--edge:#d9e2e8;--teal:#066d63;--mono:ui-monospace,SFMono-Regular,Consolas,monospace}
body{margin:0;background:#f4f6f8;color:var(--ink);font:16px/1.55 -apple-system,BlinkMacSystemFont,"Segoe UI",Arial,sans-serif}
main{margin:auto;max-width:984px;padding:0 32px 48px;overflow-wrap:anywhere}
nav,.row,figcaption,.source,footer{display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap}
nav{padding:22px 0 16px;border-bottom:1px solid var(--edge);font-size:14px;font-weight:600}
a{color:#006b61;text-decoration:none}a:hover,a:focus{text-decoration:underline}
header{padding:29px 0 22px}h1,h2,h3,p,figure,dl,dd{margin:0}
h1{font-size:clamp(27px,4vw,39px);line-height:1.16;letter-spacing:-.032em;max-width:830px;margin:15px 0 12px}
header p{color:#395268;max-width:760px;font-size:18px}
h2{font-size:21px;letter-spacing:-.02em;margin-bottom:6px}
h3{font-size:17px;margin-bottom:5px}section,article{background:white;border:1px solid var(--edge);border-radius:14px;padding:24px 28px;margin-bottom:16px}
.sub,dt,.source,small,footer,.quiet,.subtitle{color:var(--muted);font-size:13px}
.sub{display:flex;flex-wrap:wrap;gap:8px 16px;align-items:center;font-size:14px}
.tag{display:inline-flex;align-items:center;gap:7px;border-radius:6px;background:#ffeed8;color:#88450c;padding:3px 9px;font-size:13px;font-weight:650}
.tag:before{content:'';width:7px;height:7px;background:#cf7309;border-radius:50%}
.meta{display:grid;grid-template-columns:1fr 1.22fr 1.22fr 1fr;gap:16px;margin:22px 0 5px}
dt{margin-bottom:2px;font-weight:550}dd{font-weight:600;font-size:15px;font-variant-numeric:tabular-nums}
dd time,dd small{display:block;font-weight:450;font-size:14px}
code,time,.terminal{font-family:var(--mono);font-size:13px}
.what{display:grid;grid-template-columns:1fr 1fr;gap:30px;padding-top:3px}
.what h2{font-size:14px;letter-spacing:0;color:var(--teal)}
.what p{font-size:16px}.what p+p{margin-top:8px}
article>p{margin:4px 0 16px;color:#43596a;max-width:78ch}
.kicker{font-size:11px;letter-spacing:.105em;text-transform:uppercase;color:#526c80;font-weight:750;margin-bottom:8px}
figure,.log{border:1px solid var(--edge);border-radius:10px;overflow:hidden;margin:15px 0 3px;background:#fbfcfd;padding:17px 19px}
figure b{font-size:23px;font-variant-numeric:tabular-nums}
figure code{display:block;color:#586d7c;margin-top:8px;font-size:12px}
.trend{display:block;width:100%;font:11px var(--mono);fill:#597184}
.source{border-top:1px solid var(--edge);padding-top:10px}
.source a,.row a{font-weight:650}
summary{font-weight:600;cursor:pointer;color:#174456}
.subtitle{margin:8px 0}
.terminal{background:#102639;color:#edf6f7;border-radius:7px;overflow:auto;max-height:250px;padding:9px 13px;margin:10px 0}
.terminal>div{display:grid;grid-template-columns:114px 1fr;gap:12px;padding:7px 0;align-items:baseline}
.terminal>div+div{border-top:1px solid #ffffff1c}.terminal time{color:#91d6ce}.terminal code{white-space:pre-wrap;overflow-wrap:anywhere}
.terminal mark{color:#ffd394;background:transparent;font-weight:bold}
.steps{border-left:4px solid var(--teal)}.steps h3{margin-top:14px;color:var(--teal);font-size:15px}
ul,ol{padding-left:20px;margin:8px 0}li+li{margin-top:8px}
footer{padding:9px 0 18px}footer p{margin:2px 0}
table{border-collapse:collapse;width:100%;font-size:14px;margin-top:12px}th{text-align:left}td,th{padding:9px 4px;border-bottom:1px solid var(--edge)}
td:last-child,th:last-child{text-align:right;white-space:nowrap}
details+details{margin-top:14px}
@media(max-width:720px){main{padding:0 14px 38px}.meta{grid-template-columns:1fr 1fr}.what{grid-template-columns:1fr;gap:15px}section,article{padding:17px 16px}figure,.log{padding:12px 10px}header p{font-size:16px}.terminal>div{grid-template-columns:1fr;gap:3px}.trend{font-size:17px}figure code{font-size:11px}}
@media print{body{background:white}main{max-width:none;padding:0}figure,.log,.what{break-inside:avoid}.terminal{max-height:none;color:#122435;background:white}.terminal time,.terminal mark{color:#163d50}}
`;

/** Split a valid timestamp into date and time slots for the report header. */
function stamp(raw?: string) {
  if (!raw || !Number.isFinite(Date.parse(raw))) return 'Unknown';
  const [day, time] = humanTime(raw).split(', ');
  return escape(day) + '<time>' + escape(time) + '</time>';
}
type DiskEntry = { bytes: number } & ({ path: string } | { directory: string });

/** Render file or directory sizes in MiB using the allocated byte counts returned by MCPD. */
function files(rows: readonly DiskEntry[] | undefined, title: string) {
  if (!rows?.length) return '';
  return `<article><div class="kicker">MCPD · Disk usage</div><h2>${title}</h2>
  <table><thead><tr><th>Path</th><th>Space used</th></tr></thead><tbody>${rows
    .map(
      (r) =>
        '<tr><td><code>' +
        escape('path' in r ? r.path : r.directory) +
        '</code></td><td>' +
        figure(r.bytes / 1048576, 'MiB') +
        '</td></tr>',
    )
    .join('')}</tbody></table></article>`;
}

/** A fallback report can contain only an alert name and a check time. */
export type ReportContext = {
  excerpt?: Excerpt;
  name: string;
  severity?: string;
  status?: string;
  namespace?: string;
  service?: string;
  pod?: string;
  workloadPod?: string;
  workload?: string;
  mountpoint?: string;
  jobName?: string;
  started?: string;
  checked?: string;
  dashboard?: string;
  proof?: Proof;
  files?: readonly DiskEntry[];
  directories?: readonly DiskEntry[];
  sources?: { victoriaLogs?: { errors?: number } };
  usage?: { requests: number };
};

/** Operator-facing copy. Measured data comes from the collector. */
export type Report = {
  finding: string;
  cause: string;
  action: string;
  verification: string;
  evidence?: string[] | string;
  options?: string[];
};

/**
 * Build a standalone HTML report with the measurements available for this run.
 * @param id - Full OnCall group ID, used in the link back to Grafana.
 * @param tag - Run ID shared by the report and resolution notes.
 * @param context - Alert metadata and optional measurements collected by the worker.
 * @param report - Findings and proposed actions for the operator.
 * @param checks - Names of attempted MCP checks, including unsuccessful ones.
 * @param grafanaOrigin - The public origin that the operator's browser can reach.
 * @returns English HTML suitable for archiving and subsequent translation.
 */
export function render(
  id: string,
  tag: string,
  context: ReportContext,
  report: Report,
  checks: readonly string[],
  grafanaOrigin: string,
): string {
  const proof: Proof | undefined = context.proof;
  const clusterJob = !!context.jobName;
  const disk = !!context.mountpoint;
  const esc = escape;
  const title = esc(report.finding || context.name);
  const heading = context.workload ? 'Resource' : clusterJob ? 'Job' : disk ? 'Mount point' : 'Alert';
  const focus = esc(context.workload || context.jobName || context.mountpoint || context.name);
  const charts = proof?.series ?? [];
  const graphs = (rows: Trace[]) =>
    proof ? rows.map((row) => chart(row, proof, context.started, context.dashboard)).join('') : '';
  const main = charts[0];
  const inodeAlert = main?.title === 'Free inodes';
  const evidence = report.evidence == null ? [] : [report.evidence].flat();
  const notes = evidence.slice(1).map((s) => '<li>' + esc(s) + '</li>').join('');
  const labels = proof
    ? humanTime(proof.from * 1000) + ' – ' + humanTime(proof.to * 1000, true)
    : '';
  const filesSeen = context.files ?? [];
  const series = main?.points ?? [];
  const last = series.at(-1)?.[1];
  const diskFinding =
    last != null
      ? 'At the last check, ' + figure(last, '%') + ' of the disk was free.'
      : 'No free space reading was available.';
  const jobFinding =
    last !== undefined
      ? 'Prometheus counted ' +
        figure(last, 'pods') +
        ' failed ' +
        (last === 1 ? 'pod' : 'pods') +
        ' in this Job.'
      : 'No failed pod count was available.';
  const scope = context.workload ? context.namespace + ' / ' + context.workload : clusterJob
    ? context.namespace + ' / ' + context.jobName
    : context.mountpoint || context.service;
  const logs = proof?.logs;
  const logTitle = logs?.length
    ? 'The app logged the same error ' + logs.length + ' times.'
    : 'Application logs';
  const firstLog = logs?.[0]?.text;
  const sameLog = logs?.every((row) => row.text === firstLog);
  const detail = firstLog?.includes('ENOENT ')
    ? 'The app could not find ' + firstLog.split('ENOENT ')[1] + '.'
    : '';
  const pod = esc(context.workloadPod || context.pod || '');
  const count = logs?.length ?? 0;
  const top = clusterJob || context.workload ? 3 : 1;
  const options = report.options ?? [];
  const unknown = options.filter((v) => /^(We (do not|don.t) know|It is unclear|Unknown)/i.test(v));
  const usage = context.usage;
  const chartItem = main
    ? `<article><div class="kicker">Prometheus · ${clusterJob || context.workload ? 'Kubernetes' : 'Node Exporter'}</div>
    <h2>${esc(clusterJob ? jobFinding : disk && !inodeAlert ? diskFinding : main.title)}</h2>
    ${clusterJob ? '<p>The graph shows when the pod failed. It does not tell us why.</p>' : ''}
    ${graphs([main])}</article>`
    : '';
  const logItem =
    proof &&
    (logs?.length || clusterJob || ((context.sources?.victoriaLogs?.errors ?? 0) > 0 && !disk))
      ? `<article><div class="kicker">VictoriaLogs · ${pod || esc(proof.scope)}</div>
    <h2>${esc(sameLog && count > 1 ? logTitle : count ? 'Matching errors in the logs' : 'Log search')}</h2>
    ${detail ? '<p>' + esc(detail) + '</p>' : ''}${logWindow(proof)}</article>`
      : '';
  const extra = charts.slice(top);
  const textEvidence =
    notes
      ? '<article><h2>What we observed</h2><ul>' + notes + '</ul></article>'
      : '';
  return `<!doctype html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>${esc(context.name)} · ${title}</title><style>${css}</style></head><body><main>
<nav><a href="${esc(grafanaOrigin)}/a/grafana-oncall-app/alert-groups/${esc(id)}">← Grafana OnCall</a><a href="./index.html">All investigations for this day →</a></nav>
<header><div class="sub"><span class="tag">${esc(context.severity ?? 'Incident')}</span><b>${esc(context.name)}</b>
<span>${esc(scope)}</span></div>
<h1>${title}</h1><p>${esc(report.cause)}</p>
<dl class="meta"><div><dt>Node</dt><dd>${reportNode}<small>${exampleAddress}</small></dd></div>
<div><dt>Started</dt><dd>${stamp(context.started)}</dd></div><div><dt>Checked at</dt><dd>${stamp(context.checked)}</dd></div>
<div><dt>State at check</dt><dd>${esc(context.status)}<small>${esc(context.namespace)}</small></dd></div></dl>
<small>Example node name and IP · All times in UTC</small></header>
<section><div class="what"><div><h2>What we know</h2><p>${esc(evidence[0] ?? report.cause)}</p></div>
 ${options.length ? `<div><h2>${unknown.length ? 'What we don’t know' : 'Next check'}</h2><p>${esc(unknown[0] ?? options[0])}</p></div>` : ''}</div></section>
${context.excerpt ? `<article class="configuration"><h2>${context.excerpt.measured ? 'Quota reported by Prometheus' : 'Configuration at check time'}</h2>
<p>Source · <code>${esc(context.excerpt.source)}</code></p>
<pre dir="ltr" style="overflow:auto;padding:1em;background:#101827;color:#e2e8f0;border-radius:8px"><code>${esc(context.excerpt.code)}</code></pre>
<small>${context.excerpt.measured ? 'The metric shows the enforced limit. The original manifest was unavailable.' : 'Only selected settings are shown.'}</small></article>` : ''}
<div class="row"><h2>Evidence</h2><small>${esc(labels)}</small></div>
${logItem}${chartItem}
${clusterJob || context.workload ? graphs(charts.slice(1, top)) : ''}
${files(filesSeen, 'Largest files on this disk')}
${files(context.directories, 'Directory sizes · nested totals overlap')}
${textEvidence}
${extra.length ? '<article><details><summary>More node metrics (' + extra.length + ')</summary>' + graphs(extra) + '</details></article>' : ''}
<section class="steps"><h2>What to do next</h2><p>${esc(report.action)}</p>
<h3>How to verify recovery</h3><p>${esc(report.verification)}</p></section>
<footer>${authorityNotice}<span>Run ${esc(tag)}</span><span>${esc(usage ? 'Model requests: ' + usage.requests : '')}</span><span>${esc(checks.length ? 'MCP checks: ' + checks.length : '')}</span></footer>
</main></body></html>`;
}
