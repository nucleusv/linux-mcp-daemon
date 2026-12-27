import type { Point } from './proof.mts';

/** Timestamps use Unix seconds. Free values and thresholds are percentages. */
export type FileHistory = { points: Point[]; firing?: number; threshold?: number; inodes?:boolean };

/**
 * Match free bytes to capacity at the same scrape timestamp.
 * @returns Free percentages in sample order, excluding missing or inconsistent pairs.
 */
export function freePercent(available: Point[], sizes: Point[]) {
  const capacity = new Map(sizes);
  const values: Point[] = [];
  for (const [t, bytes] of available) {
    const size = capacity.get(t);
    if (
      size &&
      size > 0 &&
      bytes >= 0 &&
      bytes <= size &&
      Number.isFinite(t) &&
      Number.isFinite(size)
    ) {
      values.push([t, (100 * bytes) / size]);
    }
  }
  return values;
}

/**
 * Draw the largest measured drop separately from the time the alert fired.
 * @param history - Chronological measurements with an optional alert time and threshold.
 * @param from - First visible Unix second, inclusive.
 * @param to - Last visible Unix second, inclusive.
 * @param checked - Timestamp of the last measurement, in Unix seconds.
 * @returns Inline HTML and SVG, or an empty string for fewer than two usable samples.
 */
export function diskTimeline(
  history: FileHistory,
  from: number,
  to: number,
  checked: number,
  ru = false,
) {
  const samples = history.points.filter(([t, v]) => t >= from && t <= to && v >= 0 && v <= 100);
  if (samples.length < 2 || to <= from) return '';
  const limit = history.threshold;
  const active = history.firing;
  const clock = (t: number) => new Date(t * 1000).toISOString().slice(11, 19);
  const pc = (v: number) =>
    v.toLocaleString(ru ? 'ru-RU' : 'en-US', { maximumFractionDigits: 2 }) + (ru ? ' %' : '%');
  const x = (t: number) => Number((56 + (680 * (t - from)) / (to - from)).toFixed(1));
  const y = (n: number) => Number((186 - n * 1.46).toFixed(2));
  const spans = samples
    .slice(1)
    .map(([t], i) => t - samples[i][0])
    .filter((n) => n > 0)
    .sort((a, b) => a - b);
  // Break the line across missing scrapes so a gap cannot explain a drop.
  const gap = (spans[Math.floor(spans.length / 2)] ?? 0) * 1.6;
  let drop = 0,
    change = 0;
  let line = '';
  for (const [i, [t, v]] of samples.entries()) {
    const prev = samples[i - 1];
    const connected = prev && t - prev[0] <= gap;
    line += connected ? 'H' + x(t) + 'V' + y(v) : 'M' + x(t) + ' ' + y(v);
    if (connected && prev[1] - v > change) {
      change = prev[1] - v;
      drop = i;
    }
  }
  const first = samples[0],
    last = samples.at(-1)!;
  const before = samples[drop - 1],
    after = samples[drop];
  const show = change >= 1;
  const grid = [100, 75, 50, 25, 0]
    .map(
      (v) =>
        `<path d="M56 ${y(v)}H736" stroke="#d4e2ea"/><text x="47" y="${y(v) + 4}" text-anchor="end">${v}%</text>`,
    )
    .join('');
  const axis = [0, 0.25, 0.5, 0.75, 1]
    .map((a, i) => {
      const t = from + (to - from) * a;
      return `<text x="${x(t)}" y="207" text-anchor="${i === 0 ? 'start' : i === 4 ? 'end' : 'middle'}">${clock(t)}</text>`;
    })
    .join('');
  function pin(t: number, color: string, tag: string, high: number) {
    if (t < from || t > to) return '';
    return `<path d="M${x(t)} 37V186" stroke="${color}" stroke-dasharray="4 4" stroke-width="1.5"/><text font-weight="700" fill="${color}" x="${x(t)}" y="${high}" text-anchor="${x(t) > 535 ? 'end' : 'start'}">${tag} · ${clock(t)}</text>`;
  }
  const dropName = ru ? 'Падение' : 'Free space fell';
  const alertName = ru ? 'Алерт' : 'Alert fired';
  const threshold =
    limit != null && limit > 0 && limit < 100
      ? `<rect x="56" y="${y(limit)}" width="680" height="${186 - y(limit)}" fill="#fcf0df"/><path d="M56 ${y(limit)}H736" stroke="#ab6411" stroke-width="1.5" stroke-dasharray="6 4"/>`
      : '';
  const interval = show
    ? `<div><b>${clock(before[0])} – ${clock(after[0])} UTC</b><span>${history.inodes?(ru?'Свободные inode':'Free inodes'):ru ? 'Свободное место' : 'Free space'} · ${pc(before[1])} → ${pc(after[1])}</span></div>`
    : '';
  const fired = active != null && active >= from && active <= to;
  const state = fired
    ? `<div><b>${clock(active)} UTC</b><span>${ru ? 'Алерт перешёл в состояние Firing' : 'Alert entered the firing state'}</span></div>`
    : '';
  const details = show
    ? ru
      ? 'Время записи известно с точностью до интервала между двумя замерами.'
      : 'The drop occurred between these samples. The exact write time is unknown.'
    : ru
      ? 'Показаны фактические замеры за выбранный период.'
      : 'This chart shows the available measurements.';
  const title = history.inodes ? (ru?'Свободные inode':'Free inodes') : (ru ? 'Свободное место на диске' : 'Free disk space');
  const description = ru
    ? 'Метка алерта обозначает время срабатывания.'
    : 'The alert marker shows when the alert fired.';
  const meta =
    limit == null
      ? ''
      : `<span style="color:#8d4f08">┄ ${ru ? 'Порог предупреждения' : 'Warning threshold'} · ${pc(limit)}</span>`;
  return `<div class="disk-timeline" style="font:14px/1.5 system-ui,sans-serif;color:#3f5664">
  <div style="display:flex;flex-wrap:wrap;gap:6px 20px"><span>${ru ? 'Начало окна' : 'Window start'} · ${clock(from)} UTC</span>${meta}</div>
  <svg role="img" aria-label="${title}" style="display:block;width:100%;font:13px system-ui,sans-serif;fill:#405e69" viewBox="0 0 760 223">
    <title>${title} · ${clock(from)} – ${clock(to)} UTC</title>
    ${samples[0][0]-from>gap?'<rect x="56" y="40" width="'+(x(samples[0][0])-56)+'" height="146" fill="#edf1f4"/><text x="'+x((from+samples[0][0])/2)+'" y="106" text-anchor="middle">'+(ru?'Нет замеров':'No samples')+'</text>':''}
    ${threshold}${grid}${axis}
    ${show ? pin(after[0], '#106860', dropName, 13) : ''}${fired ? pin(active, '#a53e20', alertName, 30) : ''}
    <path d="${line}" stroke="#007568" stroke-width="3" fill="none"/>
    <g fill="#007568"><circle cx="${x(first[0])}" cy="${y(first[1])}" r="4"/><circle cx="${x(last[0])}" cy="${y(last[1])}" r="4"/></g>
  </svg>
  <div style="display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,195px),1fr));gap:12px;padding:14px;background:#f2f7f8;border-radius:9px">
  ${samples[0][0]-from>gap?'<div><b>'+clock(first[0])+' UTC</b><br><span>'+(ru?'Первый замер':'First measurement')+' · '+pc(first[1])+'</span></div>':''}${interval}${state}<div><b>${clock(checked)} UTC</b><span>${ru ? 'Последний замер' : 'Last measurement'} · ${pc(last[1])}</span></div></div>
  <p style="font-size:13px;margin:11px 0">${details} ${fired ? description : ''}</p></div>`.replaceAll(
    '</b><span>',
    '</b><br><span>',
  );
}
