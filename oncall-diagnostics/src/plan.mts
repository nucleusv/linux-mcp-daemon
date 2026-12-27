export function batch(keys:unknown,choices:string[],remaining:number) {
  if(!Array.isArray(keys) || keys.length>remaining || keys.some(key=>!choices.includes(key)) ||
     new Set(keys).size!==keys.length)throw Error('Invalid check plan');
  return keys;
}

export function compact(evidence:Record<string,any>){
  return Object.fromEntries(Object.entries(evidence).map(([name,value])=>{
    if(!name.startsWith('directory') || !value.largest)return [name,value];
    const {path,totalBytes,directBytes,largest}=value;
    return [name,{path,totalBytes,directBytes,largest}];
  }));
}

// Score only facts that the service actually observed. Missing measurements
// cannot become guessed causes in a second prompt.
export function omissions(report:{cause:string,finding:string},measurements:any,sources:any) {
  const diagnosis=report.cause+' '+report.finding;
  const missing:string[]=[];
  const file=measurements.files?.files?.[0];
  if(file && !diagnosis.includes(file.path) && !diagnosis.includes(file.path.split('/').pop())){
    missing.push('Cite a measured file and its containing directory in the cause. Explain its contribution without guessing its writer.');
  }
  const signals=sources.logSignals?.signals;
  if(signals?.length===1 && signals[0].count>=2){
    const [code,detail]=signals[0].signal.split(' ');
    const path=detail?.startsWith('/')?detail:undefined;
    if(!diagnosis.includes(code) || (path && !diagnosis.includes(path))){
      missing.push('Account for the repeated scoped log error. Cite its code and resource path in the cause. If the error is unrelated, explain the conflict.');
    }
  }
  return missing;
}
