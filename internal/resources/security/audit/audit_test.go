package audit

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseStatus(t *testing.T) {
	const output = "enabled 2\nfailure 1\npid 456\nrate_limit 0\nbacklog_limit 8192\nlost 17\nbacklog 42\nbacklog_wait_time 60000\n"
	got, err := parseStatus(output)
	if err != nil || got != (statusReport{Scope: auditScope, Enabled: 2, AuditdPID: 456, BacklogLimit: 8192, Lost: 17, Backlog: 42}) {
		t.Fatalf("parseStatus: %+v, %v", got, err)
	}
	got, err = parseStatus(strings.Replace(output, "pid 456", "pid 0", 1))
	if err != nil || got.AuditdPID != 0 {
		t.Fatalf("unregistered daemon: %+v, %v", got, err)
	}
	for _, bad := range []string{
		"",
		strings.Replace(output, "lost 17\n", "", 1),
		strings.Replace(output, "lost 17", "lost unknown", 1),
		output + "enabled 1\n",
	} {
		if _, err := parseStatus(bad); err == nil {
			t.Error("incomplete or invalid status was accepted")
		}
	}
}

func TestParseOrderedRules(t *testing.T) {
	want := []string{"-w /etc/hostname -p wa -k fixture", "-a always,exit -F arch=b64 -S stat -k next "}
	got, err := parseRules(strings.Join(want, "\n") + "\n")
	if err != nil || !reflect.DeepEqual(got.Rules, want) || !got.Complete || got.Scope != auditScope {
		t.Fatalf("parseRules: %+v, %v", got, err)
	}
	empty, err := parseRules("No rules\n")
	if err != nil || empty.Rules == nil || len(empty.Rules) != 0 || !empty.Complete {
		t.Fatalf("empty parseRules: %+v, %v", empty, err)
	}
	for _, bad := range []string{"", "NLMSG_ERROR 1 (Operation not permitted)\n", strings.Join(want, "\n") + "\nNo rules\n"} {
		if _, err := parseRules(bad); err == nil {
			t.Error("missing, incomplete or invalid rule inventory was accepted")
		}
	}
}

func TestReadAuditctlFixture(t *testing.T) {
	for _, tc := range []struct {
		name, output, errPart string
	}{
		{"empty rules", "echo 'No rules'", ""},
		{"denied", "echo 'You must be root to run this program.' >&2; exit 4", "access denied"},
		{"netlink denial on stdout", "echo 'NLMSG_ERROR 1 (Operation not permitted)'", "access denied"},
		{"kernel unavailable", "echo 'Protocol not supported' >&2; exit 1", "interface unavailable"},
		{"output limit", "printf '%1048577s' ''", "exceeded limit"},
		{"missing command", "", "Install it with apt install auditd (Debian/Ubuntu), dnf install audit (RHEL/Fedora), or apk add audit (Alpine)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "auditctl-fixture")
			if tc.output != "" {
				script := "#!/bin/sh\n[ \"$#\" = 1 ] && [ \"$1\" = -l ] || exit 9\n" + tc.output + "\n"
				if err := os.WriteFile(path, []byte(script), 0700); err != nil {
					t.Fatal(err)
				}
			}
			result, err := auditctl([]string{path}, "-l")
			if tc.errPart != "" {
				if err == nil || !strings.Contains(err.Error(), tc.errPart) {
					t.Fatalf("want error containing %q, got %v", tc.errPart, err)
				}
			} else if err != nil || result != "No rules\n" {
				t.Fatalf("auditctl fixture: %q, %v", result, err)
			}
		})
	}
}
