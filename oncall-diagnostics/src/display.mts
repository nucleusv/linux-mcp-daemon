/**
 * Apply a single display clock to archived and newly generated reports.
 * Machine timestamps, opaque filenames and Prometheus query bounds stay in UTC.
 */
export const displayZone = 'Europe/Moscow';
const offset = 3 * 3600 * 1000;

/** Return the archive's civil day for a UTC timestamp in milliseconds. */
export function localDay(timestamp:number) {
  return new Date(timestamp+offset).toISOString().slice(0,10);
}

/** Display an HH:mm:ss label for a UTC instant without changing the instant in links. */
export function localClock(timestamp:number) {
  return new Date(timestamp+offset).toISOString().slice(11,19);
}

/**
 * Use a three-character Explore panel ID and explicit absolute bounds. A viewer
 * can open this link days later and still see the incident window.
 */
export function exploreRange(url:URL,panes:Record<string,unknown>,from:number,to:number) {
  const range={from:String(Math.floor(from*1000)),to:String(Math.ceil(to*1000))};
  url.search=new URLSearchParams({schemaVersion:'1',panes:JSON.stringify({rca:{...panes,range}}),orgId:'1',...range,timezone:displayZone}).toString();
  return url.href;
}

/** Upgrade embedded links on old pages, retaining their data source and query. */
function archivedGraph(href:string) {
  try{
    const url=new URL(href.replaceAll('&amp;','&'));
    if(url.pathname!=='/explore' || url.protocol!=='https:')return href;
    const panes=JSON.parse(url.searchParams.get('panes')??'{}');
    const pane=panes.proof??panes.rca;
    if(!pane?.range)return href;
    const {from,to}=pane.range;
    if(!/^\d{13}$/.test(from)||!/^\d{13}$/.test(to)||Number(to)<=Number(from))return href;
    return exploreRange(url,pane,Number(from)/1000,Number(to)/1000).replaceAll('&','&amp;');
  }catch{return href;}
}

/**
 * Translate the clock only on known UTC templates. Never modify raw logs,
 * filenames, commands, SVG coordinates or links by doing a global time replace.
 */
export function operatorView(html:string,ru:boolean) {
  const suffix=ru?'МСК':'MSK';
  const shift=(value:string)=>localClock(Date.parse('2000-01-01T'+value+'Z'));
  return html.replace(/<(style|script|code|pre)\b[^>]*>[\s\S]*?<\/\1>|<[^>]+>|[^<]+/gi,(part:string)=>{
    if(part.startsWith('<a '))return part.replace(/href="([^"]+)"/,(_,url)=>'href="'+archivedGraph(url)+'"');
    if(part.startsWith('<'))return part;
    if(!part.includes('UTC')&&!/^\s*\d\d:\d\d:\d\d\s*$/.test(part)&&!/^.* · \d\d:\d\d:\d\d$/.test(part))return part;
    return part.replace(/\b(?:[01]\d|2[0-3]):[0-5]\d:[0-5]\d\b/g,shift).replace(/\bUTC\b/g,suffix);
  });
}
