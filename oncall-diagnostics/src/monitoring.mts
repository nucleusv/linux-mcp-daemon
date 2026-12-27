import {publicOrigin, type GrafanaSettings} from './grafana.mts';
export type Sources = GrafanaSettings & {prometheus:string, victoriaLogs:string, dashboard:string};
export type Scope = {host:string, instance:string, namespace:string, pod:string, mount:string, disk:boolean};

export async function query(base:string, path:string, params:Record<string,string>) {
  const url=new URL(path,base);
  url.search=new URLSearchParams(params).toString();
  const res=await fetch(url,{redirect:'error',signal:AbortSignal.timeout(6500)});
  if(!res.ok || !res.body)throw Error('Monitoring query failed');
  const chunks=[];
  let size=0;
  for await (const chunk of res.body) {
    size+=chunk.length;
    if(size>65536)throw Error('Monitoring result too large');
    chunks.push(chunk);
  }
  return Buffer.concat(chunks).toString();
}

export function nodeMetrics(instance:string,mount:string) {
  const node='{job="node-exporter",instance='+JSON.stringify(instance);
  const disk=node+',mountpoint='+JSON.stringify(mount)+'}';
  const free='node_filesystem_avail_bytes'+disk;
  const selector=node+'}';
  const values={
    availablePercent:'100 * '+free+' / node_filesystem_size_bytes'+disk,
    availableBytes:free,
    changeBytes30m:'delta('+free+'[30m])',
    minimumAvailableBytes30m:'min_over_time('+free+'[30m])',
    busyCpuPercent5m:'100 * (1 - avg(rate(node_cpu_seconds_total'+node+',mode="idle"}[5m])))',
    availableMemoryBytes:'node_memory_MemAvailable_bytes'+selector,
    load1:'node_load1'+selector,
    readBytesPerSecond5m:'sum(rate(node_disk_read_bytes_total'+selector+'[5m]))',
    writtenBytesPerSecond5m:'sum(rate(node_disk_written_bytes_total'+selector+'[5m]))',
    freeInodes:'node_filesystem_files_free'+disk,
    totalInodes:'node_filesystem_files'+disk
  };
  return values;
}

export function nodeQuery(instance:string,mount:string) {
  return Object.entries(nodeMetrics(instance,mount)).map(([key,expr])=>
    'label_replace(('+expr+'), "measurement", "'+key+'", "", "")').join(' or ');
}

export function logFilter(scope:Scope) {
  const filters=['kubernetes.pod_node_name:='+JSON.stringify(scope.host)];
  if(!scope.disk){
    if(!scope.namespace || scope.namespace==='unknown' || !/^[a-z0-9][a-z0-9-]{0,62}$/.test(scope.namespace))throw Error('Missing namespace');
    filters.push('kubernetes.pod_namespace:='+JSON.stringify(scope.namespace));
    if(/^[a-z0-9][a-z0-9.-]{0,252}$/.test(scope.pod))filters.push('kubernetes.pod_name:='+JSON.stringify(scope.pod));
  }
  return filters.join(' ');
}

export function logQuery(scope:Scope) {
  return logFilter(scope)+' | stats count() as events, count() if (_msg:i("error") OR _msg:i("failed")) as errors, count() if (_msg:i("no space left on device") OR _msg:i("ENOSPC")) as spaceErrors, count() if (_msg:i("out of memory") OR _msg:i("OOMKilled")) as memoryErrors, count() if (_msg:i("ENOENT") OR _msg:i("no such file or directory")) as missingFiles, count() if (_msg:i("EACCES") OR _msg:i("permission denied")) as accessDenied, count() if (_msg:i("ECONNREFUSED") OR _msg:i("connection refused")) as connectionRefused';
}

export function observe(config:Sources,scope:Scope,now=Date.now()) {
  const until=Math.floor(now/1000);
  const origin=publicOrigin(config);
  const dashboard=new URL(config.dashboard,origin);
  if(dashboard.origin!==origin)throw Error('Expected a Grafana dashboard path');
  dashboard.search=new URLSearchParams({'var-instance':scope.instance,'var-datasource':'prometheus',
    from:String((until-1800)*1000),to:String(until*1000)}).toString();
  async function metrics(at=until){
    const data=JSON.parse(await query(config.prometheus,'/api/v1/query',{
      query:nodeQuery(scope.instance,scope.mount),time:String(at),timeout:'4s'
    }));
    const result:Record<string,number>={};
    for(const row of data.data.result){
      const key=row.metric.measurement;
      const value=Number(row.value[1]);
      if(!/^[a-zA-Z0-9]+$/.test(key) || key in result || !Number.isFinite(value))throw Error('Ambiguous metric');
      result[key]=Number(value.toFixed(3));
    }
    if(!Object.keys(result).length)throw Error('No node measurements');
    return {instance:scope.instance,mount:scope.mount,...result};
  }
  async function logs(){
    const text=await query(config.victoriaLogs,'/select/logsql/query',{
      query:logQuery(scope),start:String(until-1800),end:String(until)
    });
    const row=JSON.parse(text);
    const values:Record<string,number>={};
    for(const field of ['events','errors','spaceErrors','memoryErrors','missingFiles','accessDenied','connectionRefused']){
      if(row[field]==null || row[field]==='')throw Error('Missing count');
      const value=Number(row[field]);
      if(!Number.isSafeInteger(value) || value<0)throw Error('Missing count');
      values[field]=value;
    }
    return {scope:scope.disk?'Kubernetes workloads on this node':scope.namespace+'/'+(scope.pod||'*'),
      windowMinutes:30,...values};
  }
  async function details(){
    if(!scope.pod || scope.disk)throw Error('Missing pod');
    const filter=logFilter(scope);
    const text=await query(config.victoriaLogs,'/select/logsql/query',{
      query:filter+' (_msg:ENOENT OR _msg:ENOSPC OR _msg:EMFILE OR _msg:EACCES OR _msg:ECONNREFUSED OR _msg:ETIMEDOUT OR _msg:EROFS OR _msg:EIO OR _msg:OOMKilled) | fields _msg',
      start:String(until-1800),end:String(until),limit:'30'
    });
    return {sampleLimit:30,signals:signals(text)};
  }
  const checks={
    prometheusAtStart:(start:string)=>{
      const at=Math.floor(Date.parse(start)/1000);
      if(!Number.isFinite(at) || at>until || at<until-86400*30)return Promise.resolve({unavailable:true});
      return metrics(at).then(data=>({...data,at})).catch(()=>({unavailable:true}));
    },
    logSignals:()=>details().catch(()=>({unavailable:true})),
    prometheus:()=>metrics().catch(()=>({unavailable:true})),
    victoriaLogs:()=>logs().catch(()=>({unavailable:true}))
  };
  return {checks,dashboard:dashboard.href};
}

// Resolve the workload through its owner. kube-state-metrics labels can point at
// the collector pod even when the workload failed on a different node.
export async function locateJob(config:Sources,host:string,namespace:string,job:string) {
  const resource=/^[a-z0-9][a-z0-9.-]{0,62}$/;
  if(!resource.test(namespace) || !resource.test(job))throw Error('Invalid job name');
  const selector='namespace='+JSON.stringify(namespace)+',owner_kind="Job",owner_name='+JSON.stringify(job);
  const q='kube_pod_owner{'+selector+'} * on(namespace,pod) group_left(node) kube_pod_info{node='+JSON.stringify(host)+'}';
  const result=JSON.parse(await query(config.prometheus,'/api/v1/query',{query:q,timeout:'4s'}));
  const names=new Set<string>(result.data.result.map((row:any)=>row.metric.pod));
  const [pod]=names;
  if(names.size!==1 || !/^[a-z0-9][a-z0-9.-]{0,252}$/.test(pod))throw Error('Ambiguous job pod');
  return pod;
}

export async function jobEvidence(config:Sources,namespace:string,pod:string){
  const selector='namespace='+JSON.stringify(namespace)+',pod='+JSON.stringify(pod);
  const data=JSON.parse(await query(config.prometheus,'/api/v1/query',{
    query:'kube_pod_container_status_terminated_reason{'+selector+'} == 1 or kube_pod_container_status_last_terminated_exitcode{'+selector+'}',
    timeout:'4s'
  }));
  return data.data.result.slice(0,5).map((r:any)=>({container:r.metric.container,
    reason:r.metric.reason,exitCode:r.metric.reason?undefined:Number(r.value[1])}));
}

// Project only recognized OS error codes and non-sensitive workload paths.
// Never pass whole log messages to a model, even if a label asks for them.
export function signals(text:string){
  const rows=new Map<string,number>();
  for(const line of text.trim().split('\n')){
    if(!line)continue;
    const message=JSON.parse(line)._msg;
    if(typeof message!=='string')continue;
    const code=message.match(/\b(ENOENT|ENOSPC|EMFILE|EACCES|ECONNREFUSED|ETIMEDOUT|EROFS|EIO|OOMKilled)\b/)?.[1];
    if(!code)continue;
    const path=message.match(/(?:^|\s)(\/(?:input|data|scratch|mnt|app|opt|work|usr|var\/log)\/[a-zA-Z0-9_./-]{1,128})(?:\s|$)/)?.[1];
    const safe=path && !/\.\.|\/\.|password|secret|credential|token|\.pem|\.key/i.test(path);
    // Keep only bounded OS measurements. Never forward the full application log.
    const limit=message.match(/open handles: (\d{1,6}) soft limit: (\d{1,7})$/);
    const volume=message.match(/fs blocks (\d{1,13}) available (\d{1,13}) block size (\d{1,7}) requested (\d{1,14})$/);
    const mode=message.match(/mode ([0-7]{1,4}) owner (\d{1,10}) uid (\d{1,10})$/);
    let key=safe?code+' '+path:code;
    if(code==='EMFILE' && limit)key+=' openHandles='+limit[1]+' softLimit='+limit[2];
    if(code==='ENOSPC' && volume)key+=' blocks='+volume[1]+' available='+volume[2]+' blockSize='+volume[3]+' requestedBytes='+volume[4];
    if(code==='EACCES' && mode)key+=' mode='+mode[1]+' owner='+mode[2]+' uid='+mode[3];
    if(code==='EROFS' && /root mount options ro(?:,|$)/.test(message))key+=' rootMount=ro';
    rows.set(key,(rows.get(key)??0)+1);
  }
  return [...rows].sort((a,b)=>b[1]-a[1]).slice(0,5).map(([signal,count])=>({signal,count}));
}

export function acceptsJob(labels:Record<string,unknown>[],pod:string,host:string,services:Record<string,string[]>){
  const [first]=labels;
  return Boolean(pod && first && first.namespace && first.job_name && first.service &&
    services.monitoring?.includes(String(first.service)) && labels.every(l=>
      l.alertname==='KubeJobFailed' && l.job==='kube-state-metrics' && l.service===first.service &&
      l.job_name===first.job_name && l.namespace===first.namespace && (!l.node || l.node===host)));
}
