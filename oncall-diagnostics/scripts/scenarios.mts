// Replay the evidence contract offline. Each tuple contains a rule matcher,
// independent observations, and a private scoring key. Never send the key.
const profiles:[RegExp,string,RegExp][]=[
  [/Conntrack/, 'Used 65000 of 65536 entries. 58000 UDP mappings came from one DNS client retrying unreachable resolvers with no delay.',/retry|resolver|DNS/i],
  [/ReadinessFlapping|NodeNotReady/, 'The kubelet missed its heartbeats at each disk stall. Kernel reports read timeouts on the device containing the runtime state. Link up throughout.',/disk|storage|I\/O|read timeout/i],
  [/Overcommit/, 'After loss of a node only 12 units of allocatable capacity remain. Guaranteed resource requests sum to 14 units. The previous total was 18 units.',/lost|loss|node|capacity/i],
  [/Replica|NotReady|Hpa|Rollout|HealthyPods|PodNotReady/, '5 replicas requested, 2 ready. FailedScheduling on 3 pods: requested RAM 5 GiB. Largest allocatable after system reservations 4 GiB. No container exits.',/5 GiB|memory|RAM/i],
  [/DeploymentGeneration|StatefulSetGeneration|NotScheduled|MisScheduled|UpdateNotRolledOut/, 'Controller sees old generation. The watch stream from the API fails with 403 after loss of list/watch verbs. Other clients are unaffected.',/403|RBAC|verb|permission/i],
  [/TooManyPods/, '108 of 110 pod slots occupied. A test deployment increased from 2 to 85 single-container replicas. CPU and memory requests are below 30%.',/deployment|replicas|slots/i],
  [/RemoteWriteDesiredShards/, 'Desired sender parallelism 19, configured maximum 4. Receiver p99 jumped from 40 ms to 5 s. The remote endpoint is accepting only 100 samples per second.',/latency|receiver|parallel|remote/i],
  [/ClientCertificate|ServerCertificate/, 'Remaining validity 3300 s. The most recent renewal failed because the signer rejected the request. System clock matches the peer.',/signer|reject/i],
  [/Systemd|ClusterCrashloop/, 'Service stopped seven times. Unit reports exit 203/EXEC after upgrading the binary. Its configured executable path no longer exists.',/executable|203|path|missing/i],
  [/ContainerWaiting/, 'Pod waiting. Registry responds 404 manifest unknown. The release references a tag absent from the catalog. Pull authorization succeeded.',/tag|manifest/i],
  [/Pod.*Crash/, 'Pod restarts every 45 seconds. Container memory reaches its 128 MiB cap and last termination reason is OOMKilled. Node has 4 GiB available.',/memory|OOM|128 MiB/i],
  [/ConfigInconsistent/, 'One replica kept an older checksum. Its mounted directory contains the previous version because a subPath mount pins the file.',/subpath|pin/i],
  [/QueueRunning/, 'Input rate 30/s. Delivery throughput 1/s. Alertmanager receiver returns 429 for all but one request per second.',/429|rate.limit|throttl/i],
  [/APITerminated|ErrorBudget|AggregatedAPIErrors/, 'All affected requests failed at 1 s. Traces show 990 ms spent in the admission webhook. Other API routes are healthy.',/admission|webhook/i],
  [/TextFileCollector/, 'Reading /data/probe.prom failed: invalid numeric field at line 8. The new writer included a unit suffix after the value.',/suffix|unit|numeric/i],
  [/SyncFailure|ResourceError/, 'Controller returned Forbidden on updating objects after its write role was removed. A GET still succeeds.',/role|permission|RBAC|forbidden/i],
  [/LimitHit/, 'One discovery update added 5000 targets and 120 labels per sample. New endpoint responses increased from 8 KiB to 20 MiB. The configured cap rejected the batch.',/discovery|target|label|cap/i],
  [/Crash[Ll]oop/, 'Process died at startup. Seven ENOENT errors for /input/catalog.csv. The volume contains no catalog.csv. No memory pressure.',/catalog\.csv/i],
  [/Sharding|Shards/, 'Two shard ordinals expected: 0 and 1. Both collectors report ordinal 0. Controller args on replica B still specify ordinal 0.',/ordinal|duplicate shard/i],
  [/Flapping|Toggling/, 'Six transitions coincided with NIC link resets. The switch reports loss of carrier on the only uplink.',/carrier|uplink|NIC/i],
  [/ResourceError/, 'Reconciler: webhook denied the resource because two rules share a duplicate name. Other resources reconcile.',/duplicate|same name/i],
  [/Watchdog/, 'vector(1) = 1. The downstream receiver missed two heartbeats. Scrapes succeeded.',/heartbeat|notification|delivery/i],
  [/InfoInhibitor/, 'The same namespace has an info event and a warning. The inhibition policy suppresses info events.',/inhibit|suppress/i],
  [/Filesystem.*Files|VolumeInodes/, 'Available bytes 64%. Inodes 99.9% allocated. Per-directory count: 850000 zero-byte session files under /data/sessions.',/inode/i],
  [/Filesystem|RootFS|VolumeFilling/, 'Available bytes 3%. Directory /data/tmp holds 94% of blocks. Allocated file /data/tmp/export.bin grew 4 GiB during the alert. Inodes 81% free.',/export\.bin/i],
  [/VolumeErrors/, 'PVC is Lost. The bound PV is absent and the claim still references its old UID.',/volume|PV\b|binding/i],
  [/Throttl/, 'Host CPU idle 72%. Container requests 400m. Limit 100m. 89 of 100 CFS periods throttled.',/quota|limit|cgroup/i],
  [/Quota/, 'New pod rejected: forbidden, requested 1 CPU, namespace used 4 of 4 CPU. Host idle 70%.',/quota|namespace.*limit/i],
  [/Memory|PagesFaults/, 'Host available RAM 43 MiB. Swap-ins 80 MiB/s. Process RSS grew from 80 MiB to 6 GiB while its cache grew. Cache has no bound.',/cache|rss/i],
  [/DiskIO|IOWait|Saturation|NodeLoad|PLEG|Pleg|StartUpLatency/, 'Disk await jumped to 950 ms and runnable queue stayed at one. A backup wrote 300 MiB/s at onset. Sampled tasks blocked on disk.',/backup|write burst/i],
  [/CPU|HighQueryLoad/, 'Sustained CPU busy 99%. 91% of CPU samples belonged to the same query worker. Concurrency changed from 2 to 200.',/concurren|worker/i],
  [/Clock/, 'Clock offset +9 s. No peers reachable. Firewall counter shows drops to UDP 123 starting at the first bad sample.',/NTP|123|time sync/i],
  [/RAID/, 'Array md2 reports one failed member. Device sdb reports recurring uncorrectable media errors.',/sdb|media error/i],
  [/Bond|Network|Conntrack/, 'Interface drops increased. A switch port recorded loss of carrier at the same instants. Peer link was unplugged.',/carrier|physical|link|cable/i],
  [/Descriptor/, 'Open file count 980 of 1024. The worker holds 921 sockets in CLOSE_WAIT after peers closed them.',/close.wait|socket/i],
  [/JobFailed|CrashLoop|ServiceFailed|ServiceCrash|ContainerWaiting|JobNotCompleted/, 'Container exited after 2 s. Seven VictoriaLogs events: ENOENT /input/batch.csv. No OOM kills. Mounted input does not contain batch.csv.',/batch\.csv/i],
  [/Certificate/, 'Peer returned x509 certificate expired. The certificate ended yesterday. The renewal request was denied by the signer.',/signer|renewal.*denied/i],
  [/Generation|Replicas|Rollout|Update|NotReady|HealthyPods|DaemonSet|Maxed|Hpa|TooManyPods|Overcommit/, 'Desired replicas 5. Ready 2. Remaining replicas have FailedScheduling: insufficient memory. Each requests 5 GiB. Largest available node allocatable 4 GiB.',/memory|RAM/i],
  [/Config|Reload|Rejected|BadConfig|TextFile/, 'Last reload rejected at 10:01. Parser reports duplicate YAML key at line 12. Previous version still loaded.',/duplicate|yaml/i],
  [/List|WatchErrors|Refresh|Discovery|Lookup|Reconcile|SyncFailed|StatusUpdate|Kubernetes.*Fail/, 'Controller requests returned HTTP 403 after a role binding was removed. Server responds to other clients.',/permission|binding|RBAC|forbidden/i],
  [/Timestamp/, 'Two scrape targets acquired identical labels after relabeling. Each emits a different value at the same timestamp.',/label|colli/i],
  [/Compaction|TSDB|Ingesting/, 'TSDB writes fail with EROFS. Storage driver remounted the volume read-only after an I/O error.',/read.only|EROFS/i],
  [/LimitHit/, 'A release added a unique per-request identifier to every metric. Response bytes and series grew 50x. The scrape rejected the entire sample.',/cardinal|identifier|label/i],
  [/Down|Unreachable|FailedPeer|Connection|Connected|Sending|Send|Notifi|Remote|Cluster|Target|NotReady/, 'Endpoint DNS resolves. TCP attempts time out. The destination listener is healthy locally. An egress policy started dropping traffic to the selected destination port.',/policy|egress|network/i],
  [/Version|Shards|Inconsistent|SyncFailure/, 'Replica A advertises revision 7. Replica B still runs revision 6. Rollout paused at 50% after replacing A.',/version|rollout|revision/i],
  [/Eviction|Pressure/, 'DiskPressure true at eviction time. Available inodes 0. The application created one tiny file per request without expiry.',/inode/i],
  [/API|ClientError|TerminatedRequests/, 'Requests exceeded the 1 s timeout. Trace shows 990 ms in the admission webhook. Dependency p99 rose after a certificate lookup change.',/admission|webhook/i],
  [/RuleFailures|Evaluations/, 'Last evaluation failed: many-to-many matching. Two right-hand series share the same join labels.',/join|many.to.many|duplicat/i]
];

export function scenario(name:string){
  const match=profiles.find(([pattern])=>pattern.test(name));
  if(!match)throw Error('Missing scenario: '+name);
  const [,facts,expected]=match;
  return {facts,expected};
}
