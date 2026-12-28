import {test} from 'node:test';
import assert from 'node:assert/strict';
import {summarizeUsage,parseFiles,headroom} from '../src/disk.mts';
import {batch} from '../src/plan.mts';
import {nodeQuery,logQuery,signals} from '../src/monitoring.mts';
import {groupFor,numberFor} from '../src/history.mts';
import {mkdirSync,mkdtempSync,rmSync,writeFileSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';

test('investigate the largest branch even if no branch holds a majority',()=>{
  const sample=summarizeUsage('/data',{total_size:100,directory_sizes:{
    '/data':100,'/data/b':30,'/data/a':40,'/data/c':25,'/data/b/nested':25,'/other':90
  }});
  assert.equal(sample.next,'/data/a');
  assert.equal(sample.directBytes,5);
});

test('project the benefit of a single allocation and reject unrelated files',()=>{
  const files=parseFiles('/srv','581169152\t/srv/item.bin\n581169152\t/srv/item.bin\n900000000\t/srv/.env\n50000000\t/etc/x\n');
  assert.deepEqual(files,[{path:'/srv/item.bin',bytes:581169152}]);
  const plan=headroom({total_bytes:2040373248,used_bytes:1744068608,free_bytes:279527424},files)!;
  assert.equal(plan.additionalFreeBytesNeeded,128547226);
  assert.equal(plan.conditionalCandidates.length,1);
  assert.equal(plan.projectedAvailablePercent,42.18);
});

test('a follow-up cannot exceed its budget or repeat a completed check',()=>{
  assert.throws(()=>batch(['load','load'],['load'],2));
  assert.throws(()=>batch(['journal'],['load'],1));
  assert.throws(()=>batch(['load'],['load'],0));
  assert.deepEqual(batch(['load','disk'],['load','disk'],2),['load','disk']);
});

test('scope the monitoring requests and discard raw messages',()=>{
  const scope={host:'server',namespace:'frontend',pod:'worker-123',disk:false,instance:'node:9100',mount:'/'};
  assert.match(logQuery(scope),/worker-123/);
  assert.throws(()=>logQuery({...scope,namespace:'* | limit 2'}));
  assert.match(nodeQuery(scope.instance,scope.mount),/node_cpu_seconds_total/);
  assert.deepEqual(signals('{"_msg":"error ENOENT /work/test.csv hidden-value"}'),[{signal:'ENOENT /work/test.csv',count:1}]);
  assert.deepEqual(signals('{"_msg":"EACCES /work/secret.key"}'),[{signal:'EACCES',count:1}]);
});

test('authorize using a full ID even if a short number is present',t=>{
  const root=mkdtempSync(join(tmpdir(),'incident-'));
  t.after(()=>rmSync(root,{recursive:true,force:true}));
  const id='ITEST123';
  const dir=join(root,'.numbers');
  assert.equal(groupFor(root,'../x'),null);
  assert.equal(numberFor(root,id),id);
  assert.equal(groupFor(root,id),id);
  assert.equal(groupFor(root,'4'),null);
  mkdirSync(dir);
  writeFileSync(join(dir,'4'),id);
  writeFileSync(join(dir,id),'4');
  assert.equal(groupFor(root,'4'),id);
  assert.equal(numberFor(root,id),'4');
});

test('ask for the missing measurement without leaking the test answer',async()=>{
  const {omissions}=await import('../src/plan.mts');
  const evidence={files:{files:[{path:'/data/sample.bin',bytes:10000000}]}};
  const sources={logSignals:{signals:[{signal:'ENOENT /input/batch.csv',count:3}]}};
  assert.equal(omissions({cause:'Low space',finding:'File missing'},evidence,sources).length,2);
  assert.deepEqual(omissions({cause:'/data/sample.bin consumes space',finding:'ENOENT /input/batch.csv'},evidence,sources),[]);
  assert.deepEqual(omissions({cause:'Unknown',finding:'Unknown'},{},{logSignals:{unavailable:true}}),[]);
});

test('bind a Job by its owner pod and validate the collector in monitoring',async()=>{
  const {acceptsJob}=await import('../src/monitoring.mts');
  const row={alertname:'KubeJobFailed',job:'kube-state-metrics',namespace:'batch',job_name:'daily',service:'exporter'};
  const services={monitoring:['exporter']};
  assert.equal(acceptsJob([row],'daily-abc','node',services),true);
  assert.equal(acceptsJob([row],'','node',services),false);
  assert.equal(acceptsJob([row,{...row,job_name:'other'}],'daily-abc','node',services),false);
  assert.equal(acceptsJob([row],'daily-abc','node',{batch:['exporter']}),false);
});
