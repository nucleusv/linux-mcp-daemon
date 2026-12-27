import {existsSync,lstatSync,readFileSync,readdirSync} from 'node:fs';
import {numberFor,groupKey,dayKey,pageKey,runKey} from './history.mts';
import {escape} from './archive.mts';
import {translate,addCopy} from './language.mts';
import type {Language,Phrases} from './language.mts';

const idPattern=new RegExp('^'+groupKey+'$');
const dated=new RegExp('^'+dayKey+'$');
const currentFile=new RegExp('^'+pageKey+'\\.html$');
const oldFile=new RegExp('^'+runKey+'\\.html$');
const dayPattern=/^\d{4}-\d{2}-\d{2}$/;
export function catalogPath(path:string){
  if(path==='/' || path==='/index.html' || path==='/all/' || path==='/all/index.html')return 'all';
  const day=path.match(/^\/day\/(\d{4}-\d\d-\d\d)(?:\/index\.html|\/)?$/)?.[1];
  if(!day || !dayPattern.test(day))return;
  const time=Date.parse(day+'T00:00:00Z');
  return Number.isFinite(time) && new Date(time).toISOString().startsWith(day)?day:undefined;
}

export function groupIds(root:string):string[]{
  const ids=new Set<string>();
  for(const row of readdirSync(root,{withFileTypes:true})){
    if(!row.isDirectory())continue;
    const id=row.name.split('-')[0];
    if(idPattern.test(id) && (idPattern.test(row.name)||dated.test(row.name)))ids.add(id);
  }
  return [...ids];
}

// Check authorization before reading any summary. Bound the number of requests
// to the OnCall backend even when users have access to many groups.
export async function visibleGroups(ids:string[],check:(id:string)=>Promise<number>){
  const allowed=new Set<string>();
  let next=0;
  let status=200;
  async function worker(){
    while(next<ids.length && status===200){
      const id=ids[next++];
      const result=await check(id);
      if(result===200)allowed.add(id);
      else if(result!==403 && result!==404)status=result;
    }
  }
  await Promise.all(Array.from({length:Math.min(ids.length,4)},worker));
  return {allowed,status};
}

export function storedTime(folder:string,stem:string,html:string){
  // Dated filenames use the Moscow clock. Old run IDs have no timestamp.
  if(folder.includes('-')){
    const [d,m,y]=folder.slice(folder.indexOf('-')+1).split('.').map(Number);
    const [hour,min,sec]=stem.split('-').map(Number);
    return Date.UTC(y,m-1,d,hour-3,min,sec);
  }
  return Date.parse(html.match(/Checked at<\/dt><dd>([^<]{1,44})/)?.[1]??'');
}

function text(html:string,tag:string){
  return (html.match(new RegExp('<'+tag+'>([^<]+)</'+tag+'>'))?.[1]??'')
    .replaceAll('&lt;','<').replaceAll('&gt;','>').replaceAll('&#39;',"'")
    .replaceAll('&quot;','"').replaceAll('&amp;','&');
}

export function readPage(dir:string,stem:string){
  const variant=dir+'/.published/'+stem+'.html';
  const file=existsSync(variant)?variant:dir+'/'+stem+'.html';
  if(!lstatSync(file).isFile())throw Error('Expected report file');
  return readFileSync(file,'utf8');
}

export function phrasesFor(dir:string,stem:string){
  const phrases:Phrases=new Map();
  const glossary=dir+'/.translations.json';
  if(existsSync(glossary)){
    for(const [key,value] of JSON.parse(readFileSync(glossary,'utf8')))phrases.set(key,value);
  }
  const entries=stem==='index'?readdirSync(dir).filter(n=>currentFile.test(n.replace(/\.json$/,'.html'))&&n.endsWith('.json')):[stem+'.json'];
  for(const filename of entries){
    const file=dir+'/'+filename;
    if(existsSync(file))addCopy(phrases,JSON.parse(readFileSync(file,'utf8')));
  }
  return phrases;
}

type Row={id:string; number:string; link:string; title:string; alert:string; time:number; day:string};

export function investigations(root:string,allowed:Set<string>,grafana:string,lang:Language,day:string){
  const rows:Row[]=[];
  for(const entry of readdirSync(root,{withFileTypes:true})){
    const folder=entry.name;
    const id=folder.split('-')[0];
    if(!entry.isDirectory() || !allowed.has(id) || !idPattern.test(id))continue;
    const old=folder===id;
    if(!old && !dated.test(folder))continue;
    const dir=root+'/'+folder;
    const number=numberFor(root,id);
    for(const f of readdirSync(dir,{withFileTypes:true})){
      if(!f.isFile() || !(old?oldFile:currentFile).test(f.name))continue;
      const stem=f.name.slice(0,-5);
      const html=readPage(dir,stem);
      const time=storedTime(folder,stem,html);
      if(!Number.isFinite(time))continue;
      const date=new Date(time).toISOString().slice(0,10);
      if(day!=='all' && date!==day)continue;
      const original=text(html,'h1');
      const alert=text(html,'title').split(' · ')[0];
      const title=lang==='ru'?text(translate('<h1>'+escape(original)+'</h1>',phrasesFor(dir,stem)),'h1'):original;
      const link=old?grafana+'/oncall-reports/'+id+'/'+f.name:'/'+number+folder.slice(id.length)+'/'+f.name;
      rows.push({id,number,title,link,alert:alert===id?'':alert,time,day:date});
    }
  }
  return rows.sort((a,b)=>b.time-a.time||b.link.localeCompare(a.link));
}

const css=`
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

export function catalog(rows:Row[],day:string,lang:Language,grafana:string){
  const ru=lang==='ru';
  const all=ru?'Все расследования':'All investigations';
  const byDay=ru?'Все расследования за день':'All investigations for the day';
  const date=(d:string)=>new Intl.DateTimeFormat(ru?'ru-RU':'en-GB',{dateStyle:'long',timeZone:'UTC'}).format(new Date(d+'T00:00:00Z'));
  const title=day==='all'?all:byDay+' · '+date(day);
  const days=Map.groupBy(rows,r=>r.day);
  const count=new Set(rows.map(r=>r.id)).size;
  const sections=[...days].map(([d,list])=>{
    const link=day==='all'?`<a href="/day/${d}/index.html?lang=${lang}">${ru?'За весь день':'View day'} →</a>`:'';
    const items=list.map(r=>`<li><a href="${escape(r.link)}?lang=${lang}">
      <time datetime="${new Date(r.time).toISOString()}">${new Date(r.time).toISOString().slice(11,19)}</time>
      <em>${r.id===r.number?escape(r.number):'#'+escape(r.number)}</em>
      <span><strong>${escape(r.title)}</strong>${r.alert&&r.alert!==r.title?'<small>'+escape(r.alert)+'</small>':''}</span><i aria-hidden="true">→</i>
    </a></li>`).join('');
    return `<section><h2>${day==='all'?date(d):ru?'Запуски':'Investigations'} · ${list.length}${link}</h2><ol>${items}</ol></section>`;
  }).join('');
  return `<!doctype html><html lang="${lang}"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
  <title>${title}</title><style>${css}</style></head><body><main>
  <nav style="float:right"><a href="?lang=en" lang="en">English</a> · <a href="?lang=ru" lang="ru">Русский</a></nav>
  <nav>${day!=='all'?'<a href="/index.html?lang='+lang+'">← '+all+'</a>':'<a href="'+escape(grafana)+'/a/grafana-oncall-app/alert-groups">← Grafana OnCall</a>'}</nav>
  <header><h1>${title}</h1><p>${ru?'Расследований':'Investigations'}: ${rows.length} · ${ru?'Инцидентов':'Incidents'}: ${count} · UTC</p></header>
  ${sections||'<p>'+(ru?'Нет доступных расследований.':'No investigations available.')+'</p>'}
  </main></body></html>`;
}

export function catalogLinks(html:string,lang:Language,day:string,origin=''){
  const daily=lang==='ru'?'Все расследования за день':'All investigations for the day';
  const all=lang==='ru'?'Все расследования':'All investigations';
  const links=`<nav class="catalog"><a href="${escape(origin)}/index.html?lang=${lang}">${all}</a>${day?'<a href="'+escape(origin)+'/day/'+day+'/index.html?lang='+lang+'">'+daily+'</a>':''}</nav>`;
  const anchor=html.includes('</nav>')?'</nav>':html.includes('</header>')?'</header>':'<main>';
  return html.replace('</head>','<style>.catalog{display:flex;gap:8px 22px;flex-wrap:wrap;font-size:14px;font-weight:600;padding:10px 0 14px;border-bottom:1px solid #d9e2e8}.catalog a{color:#05675f}</style></head>')
     .replace(anchor,anchor+links);
}
