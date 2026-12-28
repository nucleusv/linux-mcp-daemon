// Print an isolated, short-lived Job. The scoring step reads a report from
// stdin and never sends the private expectation through the OnCall webhook.
import {readFileSync} from 'node:fs';
import {randomUUID} from 'node:crypto';

const [mode,namespace,name]=process.argv.slice(2);
if(!/^[a-z0-9][a-z0-9-]{0,62}$/.test(namespace) || !/^rca-drill-[a-f0-9]{12}$/.test(name)){
  throw Error('Supply a test namespace and rca-drill- followed by 12 hex digits');
}
if(mode==='prepare'){
  const input='/input/'+randomUUID().slice(0,8)+'.csv';
  const labels={'rca-drill':name};
  const metadata={name,namespace,labels};
  const deny={apiVersion:'networking.k8s.io/v1',kind:'NetworkPolicy',metadata,
    spec:{podSelector:{matchLabels:labels},policyTypes:['Ingress','Egress'],ingress:[],egress:[]}};
  const script=[
    "const fs=require('node:fs');",
    'const input='+JSON.stringify(input)+';',
    'function start(){',
    '  try{ fs.accessSync(input,fs.constants.R_OK);process.exit(0) }',
    "  catch(e){ console.error('ERROR startup validation failed',e.code,e.path) }",
    '}',
    'start();setInterval(start,10000);setTimeout(()=>process.exit(42),65000);'
  ].join('\n');
  const container={name:'reader',image:'node:24-alpine',imagePullPolicy:'IfNotPresent',
    command:['node','-e',script],resources:{requests:{cpu:'5m',memory:'16Mi'},limits:{cpu:'100m',memory:'64Mi'}},
    securityContext:{allowPrivilegeEscalation:false,readOnlyRootFilesystem:true,capabilities:{drop:['ALL']}}};
  const pod={automountServiceAccountToken:false,restartPolicy:'Never',enableServiceLinks:false,
    securityContext:{runAsNonRoot:true,runAsUser:1001,seccompProfile:{type:'RuntimeDefault'}},containers:[container]};
  const job={apiVersion:'batch/v1',kind:'Job',metadata,spec:{backoffLimit:0,activeDeadlineSeconds:120,
    ttlSecondsAfterFinished:2400,template:{metadata:{labels},spec:pod}}};
  console.log(JSON.stringify({apiVersion:'v1',kind:'List',items:[deny,job]},null,2));
}else if(mode==='score'){
  const fixture=JSON.parse(readFileSync(process.argv[5],'utf8'));
  const job=fixture.items.find((r:any)=>r.kind==='Job');
  const path=job.spec.template.spec.containers[0].command[2].match(/const input="(\/input\/[a-f0-9]{8}\.csv)";/)?.[1];
  if(!path || job.metadata.name!==name || job.metadata.namespace!==namespace)throw Error('Wrong test workload');
  const page=readFileSync(0,'utf8');
  const cause=page.match(/<h2>Root cause[^<]*<\/h2><p>([^<]*)<\/p>/i)?.[1]??'';
  const checks={
    affectedWorkload:page.includes(name+'-') && page.includes(namespace),
    errorInCause:cause.includes('ENOENT'),
    resourceInCause:cause.includes(path),
    podEvidence:page.includes('VictoriaLogs') && page.includes('Prometheus')
  };
  console.log(JSON.stringify(checks));
  if(!Object.values(checks).every(Boolean))process.exitCode=1;
}else throw Error('Use prepare or score');
