import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Process Introspection

**URI Template**: `process://{pid}/{target}`

Use a PID and a view to read process information from `/proc`. Choose `status` for state, memory, IDs, threads, and capabilities. Choose `cmdline` for arguments, `environ` for environment variables, `limits` for resource limits, or `open_files` for file descriptors and their targets. Find PIDs with [processes/list](../tools/processes/list.md).

For descriptor counts and NOFILE limits, use [Process File Descriptor Usage](./Process%20File%20Descriptor%20Usage.md). To check startup variables, start with [Process Environment Names](./Process%20Environment%20Names.md) or read [one variable](./Process%20Environment%20Variable.md).

## Arguments

Substitute the values below and pass the completed URI as the string argument `uri` to `resources/read`.

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `pid` | integer | yes | Positive PID of the process to inspect. |
| `target` | string | yes | `status`, `cmdline`, `environ`, `limits`, or `open_files`. See the dedicated templates for descriptor usage and environment names or a single value. |

<span id="example" />

## Usage

Use the `linuxctl` command or send the JSON-RPC example through a legacy SSE session. To open the session and find its POST URL, see [MCP API Overview](../overview#legacy-sse).

<details>
<summary><b>linuxctl</b></summary>

```bash
linuxctl resource process://1/status
```

Output:
```text
Name:	systemd
Umask:	0000
State:	S (sleeping)
Tgid:	1
Ngid:	0
Pid:	1
PPid:	0
TracerPid:	0
Uid:	0	0	0	0
Gid:	0	0	0	0
FDSize:	256
Groups:	0 
NStgid:	1
NSpid:	1
NSpgid:	1
NSsid:	1
Kthread:	0
VmPeak:	   30340 kB
VmSize:	   29784 kB
VmLck:	       0 kB
VmPin:	       0 kB
VmHWM:	   19392 kB
VmRSS:	   19392 kB
RssAnon:	    9480 kB
RssFile:	    9912 kB
RssShmem:	       0 kB
VmData:	    8532 kB
VmStk:	     132 kB
VmExe:	     120 kB
VmLib:	   17976 kB
VmPTE:	      96 kB
VmSwap:	       0 kB
HugetlbPages:	       0 kB
CoreDumping:	0
THP_enabled:	1
untag_mask:	0xffffffffffffff
Threads:	1
SigQ:	0/31882
SigPnd:	0000000000000000
ShdPnd:	0000000000000000
SigBlk:	7fefc1fe28014a03
SigIgn:	0000000000001000
SigCgt:	00000000000004ec
CapInh:	0000000000000000
CapPrm:	000001ffffffffff
CapEff:	000001ffffffffff
CapBnd:	000001ffffffffff
CapAmb:	0000000000000000
NoNewPrivs:	0
Seccomp:	0
Seccomp_filters:	0
Speculation_
...
```

</details>

<details>
<summary><b>curl (raw MCP JSON-RPC)</b></summary>

```bash
curl -N -s --cacert mcpd.crt -H "Authorization: Bearer $MCP_TOKEN" https://localhost:9091/sse &
# server sends: event: endpoint / data: /message?session_id=...

curl -s --cacert mcpd.crt -X POST "https://localhost:9091/message?session_id=<from step 1>" \
  -H "Authorization: Bearer $MCP_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "id": "1", "method": "resources/read", "params": {"uri": "process://1/status"}}'
```

Response:
<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
Name:	systemd
Umask:	0000
State:	S (sleeping)
Tgid:	1
Ngid:	0
Pid:	1
PPid:	0
TracerPid:	0
Uid:	0	0	0	0
Gid:	0	0	0	0
FDSize:	256
Groups:	0
NStgid:	1
NSpid:	1
NSpgid:	1
NSsid:	1
Kthread:	0
VmPeak:	   30340 kB
VmSize:	   29784 kB
VmLck:	       0 kB
VmPin:	       0 kB
VmHWM:	   19392 kB
VmRSS:	   19392 kB
RssAnon:	    9480 kB
RssFile:	    9912 kB
RssShmem:	       0 kB
VmData:	    8532 kB
VmStk:	     132 kB
VmExe:	     120 kB
VmLib:	   17976 kB
VmPTE:	      96 kB
VmSwap:	       0 kB
HugetlbPages:	       0 kB
CoreDumping:	0
THP_enabled:	1
untag_mask:	0xffffffffffffff
Threads:	1
SigQ:	0/31882
SigPnd:	0000000000000000
ShdPnd:	0000000000000000
SigBlk:	7fefc1fe28014a03
SigIgn:	0000000000001000
SigCgt:	00000000000004ec
CapInh:	0000000000000000
CapPrm:	000001ffffffffff
CapEff:	000001ffffffffff
CapBnd:	000001ffffffffff
CapAmb:	0000000000000000
NoNewPrivs:	0
Seccomp:	0
Seccomp_filters:	0
Speculation_
...
```

</TabItem>
<TabItem value="json" label="JSON">

```json
{
  "jsonrpc": "2.0",
  "id": "46",
  "result": {
    "contents": [
      {
        "mimeType": "text/plain",
        "text": "Name:\tsystemd\nUmask:\t0000\nState:\tS (sleeping)\nTgid:\t1\nNgid:\t0\nPid:\t1\nPPid:\t0\nTracerPid:\t0\nUid:\t0\t0\t0\t0\nGid:\t0\t0\t0\t0\nFDSize:\t256\nGroups:\t0 \nNStgid:\t1\nNSpid:\t1\nNSpgid:\t1\nNSsid:\t1\nKthread:\t0\nVmPeak:\t   30340 kB\nVmSize:\t   29784 kB\nVmLck:\t       0 kB\nVmPin:\t       0 kB\nVmHWM:\t   19392 kB\nVmRSS:\t   19392 kB\nRssAnon:\t    9480 kB\nRssFile:\t    9912 kB\nRssShmem:\t       0 kB\nVmData:\t    8532 kB\nVmStk:\t     132 kB\nVmExe:\t     120 kB\nVmLib:\t   17976 kB\nVmPTE:\t      96 kB\nVmSwap:\t       0 kB\nHugetlbPages:\t       0 kB\nCoreDumping:\t0\nTHP_enabled:\t1\nuntag_mask:\t0xffffffffffffff\nThreads:\t1\nSigQ:\t0/31882\nSigPnd:\t0000000000000000\nShdPnd:\t0000000000000000\nSigBlk:\t7fefc1fe28014a03\nSigIgn:\t0000000000001000\nSigCgt:\t00000000000004ec\nCapInh:\t0000000000000000\nCapPrm:\t000001ffffffffff\nCapEff:\t000001ffffffffff\nCapBnd:\t000001ffffffffff\nCapAmb:\t0000000000000000\nNoNewPrivs:\t0\nSeccomp:\t0\nSeccomp_filters:\t0\nSpeculation_\n...",
        "uri": "process://1/status"
      }
    ]
  }
}
```

</TabItem>
</Tabs>

</details>

