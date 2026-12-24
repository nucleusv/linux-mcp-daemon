import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

# Firewall Status and Rules

**Tool Name**: `network/firewall`

Inspect firewall status and rules. The summary shows which sources are readable and how many rules they report. The rules view also shows chain policies and rule definitions.

The tool checks UFW and firewalld separately. UFW reports its current status. If firewalld is running, the summary shows its active zone bindings and default zone. The detailed view also includes runtime zone and policy settings. Kernel rules come from `nft list ruleset` and the IPv4 and IPv6 legacy iptables tools where available. Rules applied through iptables-nft appear in the nftables output.

Each source has a status. An `available` backend with zero rules was read successfully. An `unavailable` or `denied` backend could not be read. An inactive manager says nothing about the rules loaded by other managers. If a command times out or exceeds its output limit, that source reports an error.

Kernel rules apply to the worker's network namespace. Check the returned namespace before drawing conclusions about the host. A Docker container with its own network namespace sees its own kernel rules. Manager output depends on the configuration files or system bus visible to the worker. Elevated reads need a tool grant and the worker's network capabilities.

For a direct MCP call, set `name` to `network/firewall` in `tools/call`.

## Arguments

| Argument | Type | Required | Description |
| --- | --- | --- | --- |
| `view` | string | no | `summary` (default) reports status and counts. `rules` also returns native rules and manager settings. |
| `privileged` | boolean | no | Defaults to `false`. Set `true` to request elevated access. Requires a `network/firewall` grant in `mcp-sudo.yaml`. |

## Usage

### Check source status and rule counts

Run the summary with JSON output to see the status of each firewall source.

```bash
linuxctl get network firewall -o json
```

This excerpt comes from a VPS where the MCP account ran the summary with ordinary permissions. It shows the status of each source, with diagnostic messages omitted.

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
backends:
  iptables_legacy_ipv4:
    state: denied
  iptables_legacy_ipv6:
    state: available
    counts:
      chain: 0
      rule: 0
      table: 0
  nftables:
    state: denied
managers:
  firewalld:
    state: unavailable
    detail: executable not found
  ufw:
    state: denied
view: summary
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "backends": {
    "iptables_legacy_ipv4": { "state": "denied" },
    "iptables_legacy_ipv6": {
      "state": "available",
      "counts": { "chain": 0, "rule": 0, "table": 0 }
    },
    "nftables": { "state": "denied" }
  },
  "managers": {
    "firewalld": { "state": "unavailable", "detail": "executable not found" },
    "ufw": { "state": "denied" }
  },
  "view": "summary"
}
```

</TabItem>
</Tabs>

The worker read the legacy IPv6 backend and counted zero rules. The other backend results leave their rules undetermined. Use the detailed command above with a matching grant to check those backends.

### Read nftables rules and chain policies

```bash
linuxctl get network firewall --view rules --privileged true -o yaml
```

This excerpt is Linuxctl's YAML output from an isolated network namespace on an Ubuntu VPS. It shows the nftables backend and both rules in the test chain.

<Tabs>
<TabItem value="text" label="Text" default>

Readable rendering of the response shown in JSON.

```text
    nftables:
        source: nft -j list ruleset
        state: available
        counts:
            chain: 1
            rule: 2
            table: 1
        ruleset:
            nftables:
                - metainfo:
                    version: 1.1.6
                    release_name: 'Commodore Bullmoose #7'
                    json_schema_version: 1
                - table:
                    family: inet
                    name: docs_fixture
                    handle: 1
                - chain:
                    family: inet
                    table: docs_fixture
                    name: input
                    handle: 1
                    type: filter
                    hook: input
                    prio: 0
                    policy: accept
                - rule:
                    family: inet
                    table: docs_fixture
                    chain: input
                    handle: 2
                    expr:
                        - match:
                            op: ==
                            left:
                                meta:
                                    key: iifname
                            right: lo
                        - accept: null
                - rule:
                    family: inet
                    table: docs_fixture
                    chain: input
                    handle: 3
                    expr:
                        - match:
                            op: ==
                            left:
                                payload:
                                    protocol: tcp
                                    field: dport
                            right: 8443
                        - accept: null
```

</TabItem>
<TabItem value="json" label="JSON">

```text
{
  "nftables": {
    "source": "nft -j list ruleset",
    "state": "available",
    "counts": {
      "chain": 1,
      "rule": 2,
      "table": 1
    },
    "ruleset": {
      "nftables": [
        {
          "metainfo": {
            "version": "1.1.6",
            "release_name": "Commodore Bullmoose #7",
            "json_schema_version": 1
          }
        },
        {
          "table": {
            "family": "inet",
            "name": "docs_fixture",
            "handle": 1
          }
        },
        {
          "chain": {
            "family": "inet",
            "table": "docs_fixture",
            "name": "input",
            "handle": 1,
            "type": "filter",
            "hook": "input",
            "prio": 0,
            "policy": "accept"
          }
        },
        {
          "rule": {
            "family": "inet",
            "table": "docs_fixture",
            "chain": "input",
            "handle": 2,
            "expr": [
              {
                "match": {
                  "op": "==",
                  "left": {
                    "meta": {
                      "key": "iifname"
                    }
                  },
                  "right": "lo"
                }
              },
              {
                "accept": null
              }
            ]
          }
        },
        {
          "rule": {
            "family": "inet",
            "table": "docs_fixture",
            "chain": "input",
            "handle": 3,
            "expr": [
              {
                "match": {
                  "op": "==",
                  "left": {
                    "payload": {
                      "protocol": "tcp",
                      "field": "dport"
                    }
                  },
                  "right": 8443
                }
              },
              {
                "accept": null
              }
            ]
          }
        }
      ]
    }
  }
}
```

</TabItem>
</Tabs>

The chain's default policy is `accept`. The two rules explicitly accept traffic on `lo` and traffic to TCP port `8443`. Omit `-o yaml` to see the same response as compact JSON.

See the [nftables manual](https://netfilter.org/projects/nftables/manpage.html) and [firewall-cmd manual](https://firewalld.org/documentation/man-pages/firewall-cmd.html) for native rule and manager formats.
