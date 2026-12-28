// Read a sanitized inventory, prepare observations, and score locally.
// stdin never contains API credentials, raw logs, or a working webhook.
import {readFileSync} from 'node:fs';
import {scenario} from './scenarios.mts';
import {createHash} from 'node:crypto';

const rules=JSON.parse(readFileSync(process.argv[2],'utf8'));
const cases=rules.map((rule:any,index:number)=>{
  const {name,severity,seconds}=rule;
  const id=String(index+1).padStart(3,'0');
  if(!/^[a-zA-Z0-9_:]{1,96}$/.test(name))throw Error('Invalid rule');
  const {facts,expected}=scenario(name);
  return {id,name,severity,seconds,facts,expected};
});

if(process.argv[3]==='prepare'){
  // The evaluator owns the answer. Randomize case order so variants are not adjacent.
  const packets=cases.map(({id,name,severity,seconds,facts}:any)=>({
    id,alertname:name,severity,forSeconds:seconds,observations:facts
  }));
  const digest=(row:any)=>createHash('sha256').update(row.id).digest('hex');
  console.log(JSON.stringify(packets.sort((a:any,b:any)=>digest(a).localeCompare(digest(b)))));
}else{
  const results=JSON.parse(readFileSync(process.argv[3],'utf8'));
  const rows=cases.map((c:any)=>{
    const responses=results.filter((row:any)=>row.id===c.id);
    if(responses.length!==1)throw Error('Missing or duplicate answer: '+c.id);
    const {cause,proof,next}=responses[0];
    const hit=c.expected.test(cause) && c.facts.includes(proof) && proof.length>3 && next.trim().length>8;
    return {id:c.id,rule:c.name,seconds:c.seconds,severity:c.severity,hit,cause,proof,next};
  });
  console.log(JSON.stringify(rows,null,2));
  console.error('Rules:',rows.length,'Distinct evidence profiles:',new Set(cases.map((c:any)=>c.facts)).size,
    'Candidate matches:',rows.filter((r:any)=>r.hit).length,'Review:',rows.filter((r:any)=>!r.hit).map((r:any)=>r.rule));
}
