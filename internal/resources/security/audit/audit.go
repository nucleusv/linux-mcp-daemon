// Package audit reads Linux Audit status and rules through auditctl.
package audit

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const auditScope = "host kernel"

var auditctlPaths = []string{"/usr/sbin/auditctl", "/sbin/auditctl", "/usr/bin/auditctl"}

type statusReport struct {
	Scope        string `json:"scope"`
	Enabled      uint64 `json:"enabled"`
	AuditdPID    uint64 `json:"auditd_pid,omitempty"`
	BacklogLimit uint64 `json:"backlog_limit"`
	Lost         uint64 `json:"lost"`
	Backlog      uint64 `json:"backlog"`
}

type rulesReport struct {
	Scope    string   `json:"scope"`
	Complete bool     `json:"complete"`
	Rules    []string `json:"rules"`
}

func ReadStatus(_ []byte) (string, error) {
	output, err := auditctl(auditctlPaths, "-s")
	if err != nil {
		return "", err
	}
	result, err := parseStatus(output)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(result)
	return string(data), err
}

func ReadRules(_ []byte) (string, error) {
	output, err := auditctl(auditctlPaths, "-l")
	if err != nil {
		return "", err
	}
	result, err := parseRules(output)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(result)
	return string(data), err
}

var errOutputLimit = errors.New("auditctl output exceeded limit")

type limitedOutput struct {
	buffer bytes.Buffer
	limit  int
	full   bool
}

func (o *limitedOutput) Write(p []byte) (int, error) {
	if len(p) > o.limit-o.buffer.Len() {
		o.full = true
		return 0, errOutputLimit
	}
	return o.buffer.Write(p)
}

func auditctl(paths []string, flag string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, path := range paths {
		stdout := limitedOutput{limit: 1 << 20}
		stderr := limitedOutput{limit: 16 << 10}
		cmd := exec.CommandContext(ctx, path, flag)
		cmd.Env = []string{"LC_ALL=C"}
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		cmd.WaitDelay = time.Second
		err := cmd.Run()
		if ctx.Err() != nil {
			return "", errors.New("auditctl timed out")
		}
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if stdout.full || stderr.full {
			return "", errOutputLimit
		}
		output, diagnostic := stdout.buffer.String(), strings.TrimSpace(stderr.buffer.String())
		for line := range strings.SplitSeq(output, "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "NLMSG_ERROR") {
				diagnostic += "\n" + line
			}
		}
		if err == nil && diagnostic == "" {
			return output, nil
		}
		return "", auditctlError(err, diagnostic+"\n"+output)
	}
	return "", errors.New("auditctl not found where the MCPd worker runs. Install it with apt install auditd (Debian/Ubuntu), dnf install audit (RHEL/Fedora), or apk add audit (Alpine)")
}

func auditctlError(err error, diagnostic string) error {
	message := strings.ToLower(diagnostic)
	switch {
	case errors.Is(err, os.ErrPermission), strings.Contains(message, "permission denied"), strings.Contains(message, "operation not permitted"), strings.Contains(message, "must be root"), strings.Contains(message, "cap_audit_control"):
		return errors.New("auditctl access denied by the operating system")
	case strings.Contains(message, "protocol not supported"), strings.Contains(message, "operation not supported"), strings.Contains(message, "address family not supported"), strings.Contains(message, "kernel doesn't support audit"):
		return errors.New("Linux Audit interface unavailable")
	default:
		return errors.New("auditctl failed to read Linux Audit data")
	}
}

func parseStatus(output string) (statusReport, error) {
	result := statusReport{Scope: auditScope}
	fields := map[string]*uint64{
		"enabled": &result.Enabled, "pid": &result.AuditdPID, "backlog_limit": &result.BacklogLimit,
		"lost": &result.Lost, "backlog": &result.Backlog,
	}
	seen := make(map[string]bool, len(fields))
	for line := range strings.SplitSeq(output, "\n") {
		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}
		name := parts[0]
		dest, known := fields[name]
		if !known {
			continue
		}
		if len(parts) != 2 || seen[name] {
			return statusReport{}, fmt.Errorf("invalid auditctl status field %s", name)
		}
		value, err := strconv.ParseUint(parts[1], 10, 32)
		if err != nil || (name == "enabled" && value > 2) {
			return statusReport{}, fmt.Errorf("invalid auditctl status field %s", name)
		}
		*dest = value
		seen[name] = true
	}
	if len(seen) != len(fields) {
		return statusReport{}, errors.New("auditctl status is missing required fields")
	}
	return result, nil
}

func parseRules(output string) (rulesReport, error) {
	result := rulesReport{Scope: auditScope, Complete: true, Rules: []string{}}
	output = strings.TrimSuffix(output, "\n")
	if output == "No rules" {
		return result, nil
	}
	for line := range strings.SplitSeq(output, "\n") {
		first, tail, ok := strings.Cut(line, " ")
		if !ok || strings.TrimSpace(tail) == "" || (first != "-a" && first != "-A" && first != "-w") {
			return rulesReport{}, errors.New("auditctl returned an invalid rule inventory")
		}
		result.Rules = append(result.Rules, line)
	}
	return result, nil
}
