// Run only in an isolated test process. Reads sanitized cases from standard
// input. It has no alert receiver, filesystem mutator, or resolution callback.
import {readFileSync} from 'node:fs';
const inputs=JSON.parse(readFileSync(0,'utf8'));
const model=process.env.REPLAY_MODEL;
const apiKey=process.env.OPENAI_API_KEY;
if(!apiKey || !model || !Array.isArray(inputs) || inputs.length>200)throw Error('Invalid run');
const policy=readFileSync('/config/agent.md','utf8');
const instructions=policy+'\nThese are independent offline diagnostic exercises. For each ID identify the most specific supported cause from its own observations. Give one short verbatim excerpt from observations as proof. Give one concrete safe next step. For a monitoring heartbeat or inhibition rule explain its role. Never borrow evidence from other IDs. Return only the required JSON.';
const line={type:'string'};
const properties={id:line,cause:line,proof:line,next:line};
const item={type:'object',properties,required:Object.keys(properties),additionalProperties:false};
const format={type:'json_schema',name:'results',strict:true,schema:{type:'object',properties:{results:{type:'array',items:item}},required:['results'],additionalProperties:false}};
let cursor=0;
async function worker(){
  while(cursor<inputs.length){
    const rows=inputs.slice(cursor,cursor+10);
    cursor+=rows.length;
    const r=await fetch('https://api.openai.com/v1/responses',{
      method:'POST',headers:{Authorization:'Bearer '+apiKey,'Content-Type':'application/json'},
      redirect:'error',signal:AbortSignal.timeout(90000),
      body:JSON.stringify({model,store:false,reasoning:{effort:'medium'},instructions,input:JSON.stringify(rows),text:{format},max_output_tokens:6000})
    });
    if(!r.ok)throw Error('Response status '+r.status);
    const response=await r.json();
    const output=response.output.find((p:any)=>p.type==='message')?.content.find((p:any)=>p.type==='output_text');
    const answers=JSON.parse(output.text).results;
    if(answers.length!==rows.length || !rows.every(row=>answers.some((a:any)=>a.id===row.id)))throw Error('Incomplete batch');
    console.log(JSON.stringify({answers,input:response.usage.input_tokens,output:response.usage.output_tokens}));
  }
}
await Promise.all([worker(),worker()]);
