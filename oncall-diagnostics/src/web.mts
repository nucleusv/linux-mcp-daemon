import {readerOrigins} from './grafana.mts';
import { catalogPath, groupIds, visibleGroups, storedTime, readPage, phrasesFor, investigations, catalog, catalogLinks } from './catalog.mts';
import { page, selectLanguage } from './language.mts';
import { reportText } from './archive.mts';
import {createServer} from 'node:http';
import type {IncomingMessage,ServerResponse} from 'node:http';
import {randomBytes} from 'node:crypto';
import {lstatSync, readdirSync} from 'node:fs';
import {groupFor, numberFor, dayKey, groupKey, pageKey, runKey} from './history.mts';

const root = '/reports';
const archiveNode=process.env.ARCHIVE_NODE;
if(!archiveNode)throw Error('Missing report volume node');
const {grafana, plugin} = readerOrigins(process.env);
const reports = new URL(process.env.REPORT_ORIGIN!);
const pathPattern = new RegExp('^/('+dayKey+')/(index|'+pageKey+')\\.html$');
const legacyPattern = new RegExp('^/oncall-reports/('+groupKey+')/(?:('+runKey+')\\.html)?$');

type Grant = {id:string; groups?:Set<string>; path:string; expires:number};
const tickets = new Map<string,Grant>();
const grants = new Map<string,Grant>();
const random = () => randomBytes(32).toString('hex');
const cookieName = '__Host-oncall-report';

function expire() {
  for (const table of [tickets,grants]) {
    for (const [token,grant] of table) if (grant.expires <= Date.now()) table.delete(token);
  }
}

async function checkAccess(req:IncomingMessage,id:string) {
  const cookie = req.headers.cookie?.split(/;\s*/).find(c=>c.startsWith('grafana_session='));
  if (!cookie) return 401;
  const response=await fetch(plugin+'/api/plugins/grafana-oncall-app/resources/alertgroups/'+id+'/',{
    headers:{Cookie:cookie,Accept:'application/json'},redirect:'manual',signal:AbortSignal.timeout(8000)
  });
  if(response.status===401 || response.status===302)return 401;
  if(response.status===403 || response.status===404)return 403;
  if(!response.ok)return 503;
  const group=await response.json();
  return group.pk===id?200:403;
}

function respond(res:ServerResponse,status:number,body:string|Buffer='',headers:Record<string,string>={}){
  res.writeHead(status,{
    'Content-Type':'text/html; charset=utf-8','Cache-Control':'private, no-store',
    'Referrer-Policy':'no-referrer','X-Content-Type-Options':'nosniff',
    'Content-Security-Policy':"default-src 'none'; style-src 'unsafe-inline'; img-src data:; base-uri 'none'; frame-ancestors 'none'; form-action 'none'",
    ...headers
  });
  res.end(body);
}

function redirect(res:ServerResponse,url:string) {
  respond(res,303,'',{Location:url});
}

// A Grafana session belongs to its own host. Grant a single group to the report
// host using a one-time POST. Neither the cookie nor the ticket enters a URL.
function handoff(res:ServerResponse,id:string,path:string,groups?:Set<string>) {
  if (tickets.size>=1000 || grants.size>=5000) return respond(res,503);
  const ticket=random();
  const nonce=random();
  tickets.set(ticket,{id,path,groups,expires:Date.now()+15000});
  respond(res,200,`<!doctype html><html lang="en"><meta charset="utf-8"><title>Open report</title>
<form method="post" action="${reports.origin}/session">
<input type="hidden" name="ticket" value="${ticket}"><button>Open investigation</button></form>
<script nonce="${nonce}">document.forms[0].submit()</script></html>`,
    {
      // A POST form with no-referrer can send "Origin: null". Send the
      // Grafana origin only for this page so the session endpoint can check it.
      'Referrer-Policy': 'strict-origin',
      'Content-Security-Policy':"default-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action "+reports.origin+"; script-src 'nonce-"+nonce+"'"});
}

async function accept(req:IncomingMessage,res:ServerResponse) {
  if (req.headers.origin!==grafana.origin) return respond(res,403);
  let body='';
  for await (const chunk of req) {
    body+=chunk;
    if(body.length>128)return respond(res,413);
  }
  const token=new URLSearchParams(body).get('ticket') ?? '';
  const ticket=tickets.get(token);
  tickets.delete(token);
  if(!ticket || ticket.expires<=Date.now())return respond(res,403);
  const cookie=random();
  grants.set(cookie,{...ticket,expires:Date.now()+120000});
  respond(res,303,'',{
    'Set-Cookie':cookieName+'='+cookie+'; Max-Age=120; Path=/; HttpOnly; Secure; SameSite=Lax',
    Location:ticket.path
  });
}

function legacyIndex(id:string) {
  const entries = readdirSync(root+'/'+id,{withFileTypes:true})
    .filter(e=>e.isFile() && new RegExp('^'+runKey+'\\.html$').test(e.name))
    .sort((a,b)=>a.name.localeCompare(b.name));
  const rows=entries.map(p=>'<li><a href="'+p.name+'">'+p.name+'</a></li>').join('');
  return '<!doctype html><html lang="en"><head><meta charset="utf-8">'+
    '<meta name="viewport" content="width=device-width,initial-scale=1">'+
    '<title>OnCall '+id+'</title></head><body><main><h1>Investigation history</h1><p>'+id+
    '</p><ol>'+rows+'</ol></main></body></html>';

}

async function serve(req:IncomingMessage,res:ServerResponse){
  const lang=selectLanguage(req.url?.split('?')[1]??'',req.headers.cookie??'');
  const query='?lang='+lang;
  const path=req.url?.split('?')[0]??'';
  if(path==='/ready')return respond(res,lstatSync(root).isDirectory()?200:503);
  const legacy=req.headers.host===grafana.host;
  if(!legacy && req.headers.host!==reports.host)return respond(res,404);
  expire();
  if(!legacy && path==='/session' && req.method==='POST')return accept(req,res);
  if(!['GET','HEAD'].includes(req.method??''))return respond(res,405);
  if(!legacy && new RegExp('^/'+dayKey+'/?$').test(path))return redirect(res,path.replace(/\/$/,'')+'/index.html'+query);
  const bridge=legacy && path.startsWith('/oncall-reports/access/');
  const realPath=bridge?path.slice('/oncall-reports/access'.length):path;
  const day=(!legacy||bridge)?catalogPath(realPath):undefined;
  const headers={'Content-Language':lang,'Set-Cookie':'__Host-report-language='+lang+'; Max-Age=31536000; Path=/; HttpOnly; Secure; SameSite=Lax'};
  if(day){
    const location=(day==='all'?'/index.html':'/day/'+day+'/index.html')+query;
    if(bridge){
      if(!req.headers.cookie?.split(/;\s*/).some(c=>c.startsWith('grafana_session='))){
        return redirect(res,grafana.origin+'/login?redirectTo='+encodeURIComponent(path+query));
      }
      const {status,allowed}=await visibleGroups(groupIds(root),id=>checkAccess(req,id));
      if(status===401)return redirect(res,grafana.origin+'/login?redirectTo='+encodeURIComponent(path+query));
      if(status!==200)return respond(res,503,'Cannot verify access.');
      return handoff(res,'catalog',location,allowed);
    }
    const session=req.headers.cookie?.split(/;\s*/).find(c=>c.startsWith(cookieName+'='))?.slice(cookieName.length+1);
    const grant=session && grants.get(session);
    if(!grant || grant.id!=='catalog' || !grant.groups || grant.expires<=Date.now()){
      return redirect(res,grafana.origin+'/oncall-reports/access'+location);
    }
    const rows=investigations(root,grant.groups,grafana.origin,lang,day);
    const document=catalog(rows,day,lang,grafana.origin);
    return respond(res,200,reportText(page(document,lang,new Map()),archiveNode),headers);
  }
  const match=legacy&&!bridge ? legacyPattern.exec(path) : pathPattern.exec(realPath);
  if(!match)return respond(res,404);
  const [,folder,stem]=match;
  const key=folder.split('-')[0];
  const id=groupFor(root,key);
  if(!id)return respond(res,404);
  if(legacy){
    const status=await checkAccess(req,id);
    if(status===401)return redirect(res,grafana.origin+'/login?redirectTo='+encodeURIComponent(path+query));
    if(status!==200)return respond(res,status,'Cannot verify access to this group.');
    if(bridge)return handoff(res,id,realPath.replace('/'+id+'-','/'+numberFor(root,id)+'-')+query);
  }else{
    const session=req.headers.cookie?.split(/;\s*/).find(c=>c.startsWith(cookieName+'='))?.slice(cookieName.length+1);
    const grant=session && grants.get(session);
    if(!grant || (grant.id!==id && !grant.groups?.has(id)) || grant.expires<=Date.now()) {
      return redirect(res,grafana.origin+'/oncall-reports/access'+realPath+query);
    }
  }
  const dir=root+'/'+id+folder.slice(key.length);
  if(!lstatSync(dir).isDirectory())return respond(res,404);
  if(!stem)return respond(res,200,catalogLinks(page(legacyIndex(id),lang,new Map()),lang,'',reports.origin),headers);
  // A regenerated page can supersede a run without destroying its original.
  // The ACL above is always checked against the full alert group ID.
  const html=readPage(dir,stem);
  const words=lang==='ru'?phrasesFor(dir,stem):new Map<string,string>();
  const time=storedTime(id+folder.slice(key.length),stem==='index'?'12-00-00':stem,html);
  const date=Number.isFinite(time)?new Date(time).toISOString().slice(0,10):'';
  const localized=catalogLinks(page(html,lang,words),lang,date,legacy?reports.origin:'');
  return respond(res,200,reportText(localized,archiveNode),headers);
}

const server=createServer((req,res)=>serve(req,res).catch(error=>{
  if(!res.headersSent)respond(res,error.code==='ENOENT'?404:503);
}));
server.requestTimeout=12000;
server.headersTimeout=6000;
server.listen(8080,'0.0.0.0');
process.once('SIGTERM',()=>server.close());
