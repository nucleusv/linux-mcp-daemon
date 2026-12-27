import {test} from 'node:test';
import assert from 'node:assert/strict';
import {mkdtempSync,readFileSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {render} from '../src/archive.mts';
import {archive,locationFor} from '../src/history.mts';

const group='ITEST123';
const grafana='https://grafana.example.test';
const tag='a'.repeat(18);
test('use the group ID and local date across midnight',()=>{
  assert.equal(locationFor(group,tag,new Date('2026-12-26T21:00:01Z')).folder,group+'-27.12.2026');
  assert.throws(()=>locationFor('../../../etc',tag,new Date()));
  assert.throws(()=>locationFor(group,'../',new Date()));
});

test('a repeat delivery preserves the first page and the newest conclusion',t=>{
  const root=mkdtempSync(join(tmpdir(),'oncall-index-'));
  t.after(()=>rmSync(root,{recursive:true,force:true}));
  const file=(n:number)=>archive(root,group,tag.slice(1)+n,new Date(Date.UTC(2026,11,27,9,n,0)),grafana,
    {finding:'Check '+n,cause:'Cause '+n+' <script>',action:'Action '+n,verification:'Verify '+n},'Report '+n);
  const first=file(1);
  const history=()=>readFileSync(join(root,first.folder,'index.html'),'utf8');
  assert.match(history(),/All investigations \(1\)/);
  const next=file(2);
  assert.match(history(),/Cause 2 &lt;script&gt;/);
  const last=file(3);
  file(1);
  const html=history();
  assert.match(html,/OnCall Diagnostics has no permission to change the monitored systems or resolve alerts/);
  assert.equal(readFileSync(root+first.url,'utf8'),'Report 1');
  assert.match(html,/All investigations \(3\)/);
  assert.match(html,/Cause 3 &lt;script&gt;/);
  assert(!html.includes('Cause 2')&&!html.includes('<script>'));
  for(const page of [first,next,last])assert(html.includes('href="'+page.name+'.html"'));
});

test('show the service permission boundary independently of the model response',()=>{
  const html=render(group,tag,{name:'Disk warning'},{
    finding:'Low space',evidence:[],cause:'Unconfirmed',options:[],
    action:'Inspect the largest directory.',verification:'Check available bytes.'
  },[],grafana);
  assert.match(html,/OnCall Diagnostics has no permission to change the monitored systems or resolve alerts/);
  assert.match(html,/Recommended action for the operator/);
});

test('use the same node alias for archived reports, daily summaries and model input',async()=>{
  const {reportText}=await import('../src/archive.mts');
  const host='internal-machine-nl-01';
  const raw='<dd>'+host+'</dd><p>Check INTERNAL-MACHINE-NL01 and '+host+' again.</p>';
  const display=reportText(raw,host);
  assert.equal(display,'<dd>testnode-01</dd><p>Check testnode-01 and testnode-01 again.</p>');
  assert.equal(reportText(display,host),display);
  const context={node:host,service:'node-exporter'};
  const payload=JSON.parse(reportText(JSON.stringify(context),host));
  assert.deepEqual(payload,{node:'testnode-01',service:'node-exporter'});
  assert.equal(context.node,host);
});
