# Firewall Status and Rules

**Tool Name**: `network/firewall`

Run `linuxctl get network firewall` for source status and rule counts. To see the rules and chain policies, ask for the detailed view.

```bash
linuxctl get network firewall --view rules --privileged true
```

The tool checks UFW and firewalld separately. UFW reports its current status. If firewalld is running, the summary shows its active zone bindings and default zone. The detailed view also includes runtime zone and policy settings. Kernel rules come from `nft list ruleset` and the IPv4 and IPv6 legacy iptables tools where available. Rules applied through iptables-nft appear in the nftables output.

Each source has a status. An `available` backend with zero rules was read successfully. An `unavailable` or `denied` backend could not be read. An inactive manager says nothing about the rules loaded by other managers. If a command times out or exceeds its output limit, that source reports an error.

Kernel rules apply to the worker's network namespace. Check the returned namespace before drawing conclusions about the host. A Docker container with its own network namespace sees its own kernel rules. Manager output depends on the configuration files or system bus visible to the worker. Elevated reads need a tool grant and the worker's network capabilities.

To use it over MCP, call `tools/call` with `{"name":"network/firewall","arguments":{"view":"rules","privileged":true}}`.

See the [nftables manual](https://netfilter.org/projects/nftables/manpage.html) and [firewall-cmd manual](https://firewalld.org/documentation/man-pages/firewall-cmd.html) for native rule and manager formats.
