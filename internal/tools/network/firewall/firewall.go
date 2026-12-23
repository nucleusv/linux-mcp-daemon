// Package firewall reports packet filter rules visible to the worker.
package firewall

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const maxOutput = 1 << 20

type capture struct {
	Source  string             `json:"source"`
	State   string             `json:"state"`
	Detail  string             `json:"detail,omitempty"`
	Text    string             `json:"text,omitempty"`
	Counts  map[string]int     `json:"counts,omitempty"`
	Ruleset json.RawMessage    `json:"ruleset,omitempty"`
	Views   map[string]capture `json:"views,omitempty"`
}

func Read(raw []byte) (string, error) {
	return read(raw, query)
}

func read(raw []byte, run func(string, ...string) capture) (string, error) {
	var args struct {
		View string `json:"view"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return "", err
	}
	if args.View == "" {
		args.View = "summary"
	}
	if args.View != "summary" && args.View != "rules" {
		return "", fmt.Errorf("view must be summary or rules")
	}
	rules := args.View == "rules"
	var ufw, firewalld, nftables, ipv4, ipv6 capture
	var group sync.WaitGroup
	group.Go(func() {
		ufw = run("ufw", "status", "verbose")
		if ufw.State == "available" && strings.HasPrefix(ufw.Text, "Status: inactive") {
			ufw.State = "inactive"
		}
	})
	group.Go(func() { firewalld = readFirewalld(run, rules) })
	group.Go(func() { nftables = readNFT(run, rules) })
	group.Go(func() { ipv4 = readLegacy(run, "iptables", rules) })
	group.Go(func() { ipv6 = readLegacy(run, "ip6tables", rules) })
	group.Wait()
	namespace, _ := os.Readlink("/proc/self/ns/net")
	pid1Namespace, _ := os.Readlink("/proc/1/ns/net")
	scope := map[string]any{"source": "worker network namespace", "namespace": namespace}
	if namespace != "" && pid1Namespace != "" {
		scope["shares_pid1_network_namespace"] = namespace == pid1Namespace
	}
	data, err := json.Marshal(map[string]any{"view": args.View, "scope": scope, "managers": map[string]capture{"ufw": ufw, "firewalld": firewalld},
		"backends": map[string]capture{"nftables": nftables, "iptables_legacy_ipv4": ipv4, "iptables_legacy_ipv6": ipv6}})
	return string(data), err
}

func readNFT(run func(string, ...string) capture, rules bool) capture {
	result := run("nft", "-j", "list", "ruleset")
	if result.State != "available" {
		return result
	}
	var decoded struct{ NFTables []map[string]json.RawMessage }
	raw := json.RawMessage(result.Text)
	result.Text = ""
	if err := json.Unmarshal(raw, &decoded); err != nil {
		result.State = "unavailable"
		result.Detail = err.Error()
		return result
	}
	if decoded.NFTables == nil {
		result.State, result.Detail = "unavailable", "nft returned no ruleset field"
		return result
	}
	result.Counts = map[string]int{"table": 0, "chain": 0, "rule": 0}
	for _, entry := range decoded.NFTables {
		for key := range entry {
			if key != "metainfo" {
				result.Counts[key]++
			}
		}
	}
	if rules {
		result.Ruleset = raw
	}
	return result
}

func readLegacy(run func(string, ...string) capture, tool string, rules bool) capture {
	legacy := tool + "-legacy-save"
	result := run(legacy)
	if result.State == "unavailable" && result.Detail == "executable not found" {
		version := run(tool, "--version")
		switch {
		case version.State == "available" && strings.Contains(version.Text, "(nf_tables)"):
			result.Detail = "The default tool uses nftables; a separate legacy command was not found."
			return result
		case version.State == "available" && strings.Contains(version.Text, "(legacy)"):
			result = run(tool + "-save")
		default:
			return result
		}
	}
	if result.State != "available" {
		return result
	}
	result.Counts = map[string]int{"table": 0, "chain": 0, "rule": 0}
	for line := range strings.SplitSeq(result.Text, "\n") {
		switch {
		case strings.HasPrefix(line, "*"):
			result.Counts["table"]++
		case strings.HasPrefix(line, ":"):
			result.Counts["chain"]++
		case strings.HasPrefix(line, "-A "):
			result.Counts["rule"]++
		}
	}
	if !rules {
		result.Text = ""
	}
	return result
}

func readFirewalld(run func(string, ...string) capture, rules bool) capture {
	result := run("firewall-cmd", "--state")
	if result.State == "unavailable" && result.Detail == "not running" {
		result.State = "inactive"
	}
	if result.State != "available" || result.Text != "running" {
		return result
	}
	result.Views = map[string]capture{"active_zones": run("firewall-cmd", "--get-active-zones"), "default_zone": run("firewall-cmd", "--get-default-zone")}
	if rules {
		result.Views["runtime_zones"] = run("firewall-cmd", "--list-all-zones")
		result.Views["runtime_policies"] = run("firewall-cmd", "--list-all-policies")
	}
	return result
}

type limitedBuffer struct {
	data      bytes.Buffer
	truncated bool
}

func (b *limitedBuffer) Write(data []byte) (int, error) {
	remaining := maxOutput - b.data.Len()
	if len(data) > remaining {
		b.truncated = true
		b.data.Write(data[:remaining])
		return len(data), nil
	}
	return b.data.Write(data)
}

func query(name string, args ...string) capture {
	result := capture{Source: strings.Join(append([]string{name}, args...), " "), State: "unavailable"}
	path := ""
	for _, dir := range []string{"/usr/sbin", "/sbin", "/usr/bin", "/bin"} {
		candidate := filepath.Join(dir, name)
		if fi, err := os.Stat(candidate); err == nil && fi.Mode().IsRegular() && fi.Mode()&0111 != 0 {
			path = candidate
			break
		}
	}
	if path == "" {
		result.Detail = "executable not found"
		return result
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, path, args...)
	command.Env = []string{"PATH=/usr/sbin:/sbin:/usr/bin:/bin", "LC_ALL=C"}
	var stdout, stderr limitedBuffer
	command.Stdout, command.Stderr = &stdout, &stderr
	err := command.Run()
	if ctx.Err() != nil {
		result.Detail = "command timed out"
		return result
	}
	if stdout.truncated || stderr.truncated {
		result.Detail = "output limit exceeded"
		return result
	}
	if err != nil {
		result.Detail = strings.TrimSpace(stderr.data.String())
		if result.Detail == "" {
			result.Detail = strings.TrimSpace(stdout.data.String())
		}
		if result.Detail == "" {
			result.Detail = err.Error()
		}
		lower := strings.ToLower(result.Detail)
		if strings.Contains(lower, "permission denied") || strings.Contains(lower, "operation not permitted") || strings.Contains(lower, "must be root") || strings.Contains(lower, "need to be root") || strings.Contains(lower, "not authorized") {
			result.State = "denied"
		}
		return result
	}
	result.State = "available"
	result.Text = strings.TrimSpace(stdout.data.String())
	return result
}
