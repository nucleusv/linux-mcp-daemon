import {mkdirSync, writeFileSync, renameSync, readFileSync, readdirSync, existsSync, linkSync, unlinkSync} from 'node:fs';
import {randomUUID} from 'node:crypto';
import {authorityNotice, escape} from './archive.mts';

export const groupKey = 'I[A-Z0-9]{6,24}';
export const runKey = '[a-f0-9]{18}';
export const numberKey = '[1-9][0-9]{0,12}';

// A number is an optional display alias. A session always authorizes the full ID.
export function numberFor(root:string,id:string){
  if(!new RegExp('^'+groupKey+'$').test(id))return id;
  const path=root+'/.numbers/'+id;
  if(!existsSync(path))return id;
  const number=readFileSync(path,'utf8').trim();
  return new RegExp('^'+numberKey+'$').test(number) && groupFor(root,number)===id ? number : id;
}

export function groupFor(root:string,key:string){
  if(new RegExp('^'+groupKey+'$').test(key))return key;
  if(!new RegExp('^'+numberKey+'$').test(key))return null;
  const path=root+'/.numbers/'+key;
  if(!existsSync(path))return null;
  const id=readFileSync(path,'utf8').trim();
  return new RegExp('^'+groupKey+'$').test(id) ? id : null;
}

export const dayKey = '(?:'+groupKey+'|'+numberKey+')'+'-[0-9]{2}\\.[0-9]{2}\\.[0-9]{4}';
export const pageKey = '[0-9]{2}-[0-9]{2}-[0-9]{2}-'+runKey;
const dateTime = new Intl.DateTimeFormat('en-GB',{
  timeZone:'Europe/Moscow',day:'2-digit',month:'2-digit',year:'numeric',
  hour:'2-digit',minute:'2-digit',second:'2-digit',hourCycle:'h23'
});

export function locationFor(id:string,tag:string,when:Date) {
  if (!new RegExp('^'+groupKey+'$').test(id) || !new RegExp('^'+runKey+'$').test(tag)) {
    throw Error('Invalid report identifier');
  }
  const d=Object.fromEntries(dateTime.formatToParts(when).map(p=>[p.type,p.value]));
  const folder=id+'-'+[d.day,d.month,d.year].join('.');
  const name=[d.hour,d.minute,d.second,tag].join('-');
  return {folder, name, url:'/'+folder+'/'+name+'.html',time:[d.hour,d.minute,d.second].join(':')};
}

export type Summary = {
  ru?:{finding:string;cause:string;action:string;verification:string};
  name:string;
  finding:string;
  cause:string;
  action:string;
  verification:string;
};

function storedTime(name:string){
  // Keep the old MSK filename for links. The visible clock is always UTC.
  const [h,m,s]=name.split('-').map(Number);
  return new Date(Date.UTC(2000,0,1,h-3,m,s)).toISOString().slice(11,19)+' UTC';
}

function indexPage(id:string,folder:string,entries:Summary[],grafana:string) {
  const latest=entries.at(-1)!;
  const rows=entries.map((entry,i)=>{
    const time=storedTime(entry.name);
    return `<li><a href="${entry.name}.html">Investigation ${i+1} · ${time}</a>
              <p>${escape(entry.finding)}</p></li>`;
  }).join('');
  return `<!doctype html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>${id} · ${folder.slice(id.length+1)} · Investigation history</title>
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
<h1>Investigation history · ${folder.slice(id.length+1)}</h1>
<header><small>Latest report · ${storedTime(latest.name)}</small>
${authorityNotice}
<h2>Conclusion</h2><p>${escape(latest.finding)}</p><p>${escape(latest.cause)}</p>
<strong>Recommended action for the operator</strong><p>${escape(latest.action)}</p>
<strong>How to verify</strong><p>${escape(latest.verification)}</p>
<a href="${latest.name}.html">Read the latest investigation →</a></header>
<section><h2>All investigations (${entries.length})</h2><ol>${rows}</ol></section>
</main></body></html>`;
}

function atomic(path:string,body:string,replace=false) {
  const temp=path+'.'+randomUUID();
  writeFileSync(temp,body,{mode:0o600,flag:'wx',flush:true});
  if(replace){
    renameSync(temp,path);
    return;
  }
  try{linkSync(temp,path)}
  catch(error:any){if(error.code!=='EEXIST')throw error}
  finally{unlinkSync(temp)}
}

// The single writer publishes immutable reports first. Rebuild the index after a
// retry as well, in case a previous writer stopped between the two operations.
export function archive(root:string,id:string,tag:string,when:Date,grafana:string,
                        report?:Omit<Summary,'name'>,html?:string) {
  const location=locationFor(id,tag,when);
  const folder=root+'/'+location.folder+'/';
  mkdirSync(folder,{recursive:true,mode:0o700});
  const file=folder+location.name;
  if(report && html){
    atomic(file+'.json',JSON.stringify({...report,name:location.name}));
    atomic(file+'.html',html);
  }
  const valid=new RegExp('^'+pageKey+'\\.json$');
  const rows:Summary[]=readdirSync(folder).filter(name=>valid.test(name)).sort()
    .filter(name=>existsSync(folder+name.replace(/\.json$/,'.html')))
    .map(name=>JSON.parse(readFileSync(folder+name,'utf8')));
  if(!rows.some(r=>r.name===location.name))throw Error('Report was not published');
  atomic(folder+'index.html',indexPage(id,location.folder,rows,grafana),true);
  return location;
}
