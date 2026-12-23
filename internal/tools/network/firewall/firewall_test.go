package firewall

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFirewallSources(t *testing.T) {
	for _, running := range []bool{false, true} {
		name := "inactive-managers"
		if running {
			name = "active-managers-with-legacy"
		}
		t.Run(name, func(t *testing.T) {
			run := func(name string, args ...string) capture {
				command := strings.Join(append([]string{name}, args...), " ")
				available := func(text string) capture { return capture{Source: command, State: "available", Text: text} }
				switch command {
				case "ufw status verbose":
					if running {
						return available("Status: active\n22/tcp ALLOW IN Anywhere")
					}
					return available("Status: inactive")
				case "firewall-cmd --state":
					if running {
						return available("running")
					}
					return capture{State: "unavailable", Detail: "not running"}
				case "firewall-cmd --get-active-zones":
					return available("public\n  interfaces: eth0")
				case "firewall-cmd --get-default-zone":
					return available("public")
				case "firewall-cmd --list-all-zones":
					return available("public\n  services: ssh https")
				case "firewall-cmd --list-all-policies":
					return available("public-to-host")
				case "nft -j list ruleset":
					return available(`{"nftables":[{"table":{"name":"filter"}},{"chain":{"name":"input"}}]}`)
				case "iptables --version":
					return available("iptables v1.8.10 (nf_tables)")
				case "ip6tables-legacy-save":
					if running {
						return available("*filter\n:INPUT ACCEPT [0:0]\n-A INPUT -i lo -j ACCEPT\nCOMMIT")
					}
				case "iptables-legacy-save", "ip6tables --version":
					return capture{State: "unavailable", Detail: "executable not found"}
				default:
					t.Errorf("unexpected command %s", command)
				}
				return capture{State: "unavailable", Detail: "executable not found"}
			}
			out, err := read([]byte(`{"view":"rules"}`), run)
			if err != nil {
				t.Fatal(err)
			}
			var result struct {
				Managers map[string]capture
				Backends map[string]capture
			}
			if err := json.Unmarshal([]byte(out), &result); err != nil {
				t.Fatal(err)
			}
			nft := result.Backends["nftables"]
			if nft.State != "available" || nft.Counts["rule"] != 0 || len(nft.Ruleset) == 0 || result.Backends["iptables_legacy_ipv4"].State != "unavailable" {
				t.Fatalf("unexpected nftables or iptables-nft result: %+v", result.Backends)
			}
			ufw, firewalld := result.Managers["ufw"], result.Managers["firewalld"]
			if !running {
				if ufw.State != "inactive" || firewalld.State != "inactive" {
					t.Fatalf("expected inactive managers: %+v", result.Managers)
				}
				return
			}
			if ufw.State != "available" || !strings.Contains(ufw.Text, "22/tcp") || !strings.Contains(firewalld.Views["runtime_zones"].Text, "https") || firewalld.Views["runtime_policies"].Text != "public-to-host" {
				t.Fatalf("expected runtime manager data: %+v", result.Managers)
			}
			if result.Backends["iptables_legacy_ipv6"].Counts["rule"] != 1 {
				t.Fatalf("legacy rules missing alongside nftables: %+v", result.Backends)
			}
		})
	}
}
