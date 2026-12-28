package config

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func execConfig(path, args string) string {
	return `users:
  alice:
    privileged:
      tools:
        system/execute:
          executables:
            ` + path + `:
              args: ` + args
}

func TestHostExecPatterns(t *testing.T) {
	const path = "/usr/bin/printf"
	data := execConfig(path, `[["%s\n", '*'], ["%s\n", {regex: 'job-[0-9]+|task-[a-z]+'}]]`)
	cfg, err := ParseSudoConfig([]byte(data), true)
	if err != nil {
		t.Fatal(err)
	}
	for _, arg := range []string{"*", "job-42", "task-main"} {
		if err := cfg.CheckHostExec("alice", path, []string{"%s\n", arg}, false); err != nil {
			t.Errorf("%q: %v", arg, err)
		}
	}
	for _, args := range [][]string{{"%s\n", "xjob-42"}, {"%s\n", "task-main!"}, {"%s\n", "job-42\n"}, {"%s\n", "job-42", "extra"}, {"job-42", "%s\n"}, {"%s\n"}, {"%s\n", "any"}} {
		if cfg.CheckHostExec("alice", path, args, false) == nil {
			t.Errorf("accepted %q", args)
		}
	}
	if cfg.CheckHostExec("alice", path, []string{"%s\n", "job-42"}, true) == nil {
		t.Error("unexpected root access")
	}
}

func TestHostExecRejectInvalidGrant(t *testing.T) {
	for _, value := range []string{"{regex: '['}", "{regex: ''}", "{regexp: '.*'}", "{regex: '.*', extra: 'x'}", "{regex: 'a', regex: 'b'}", "{regex: 1}", "null", "{}", "[]"} {
		for _, strict := range []bool{false, true} {
			if _, err := ParseSudoConfig([]byte(execConfig("/usr/bin/printf", `[["%s\n", `+value+`]]`)), strict); err == nil {
				t.Errorf("accepted %s strict=%v", value, strict)
			}
		}
	}
}

func TestHostExecBuiltinsStillApply(t *testing.T) {
	data := execConfig("/usr/bin/printf", `[["%s\n",{regex: '(?s).*'}]]`)
	cfg, err := ParseSudoConfig([]byte(data), true)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{strings.Repeat("z", 8193), "x\x00y"} {
		if cfg.CheckHostExec("alice", "/usr/bin/printf", []string{"%s\n", s}, false) == nil {
			t.Error("worker limit bypassed")
		}
	}
	for _, path := range []string{"/usr/bin/psql", "/bin/sh"} {
		if _, err := ParseSudoConfig([]byte(execConfig(path, `[[{regex: '.*'}]]`)), true); err == nil {
			t.Errorf("accepted %q", path)
		}
	}
}

func TestHostExecSQLAndFileArguments(t *testing.T) {
	// Test matching independently. The built-in diagnostics do not include psql.
	const data = `
args:
  - ["-X", "-d", {regex: 'shop_(dev|test)'}, "-c", {regex: 'SELECT \* FROM [a-z_][a-z0-9_]*;'}]
  - - "-X"
    - "-d"
    - "shop_lab"
    - "-f"
    - regex: '/run/lab/[0-9]{3}\.sql'
`
	var rule ExecRule
	if err := decodeYAML([]byte(data), &rule, true); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		db, flag, value string
		want            bool
	}{
		{"shop_dev", "-c", "SELECT * FROM orders;", true},
		{"shop_test", "-c", "SELECT * FROM customers;", true},
		{"shop_test", "-c", "SELECT * FROM customers; SELECT 1;", false},
		{"shop_test", "-c", "SELECT id FROM orders;", false},
		{"shop_lab", "-c", "SELECT * FROM orders;", false},
		{"shop_lab", "-f", "/run/lab/001.sql", true},
		{"shop_dev", "-f", "/run/lab/001.sql", false},
		{"shop_lab", "-f", "/run/lab/../001.sql", false},
		{"shop_lab", "-f", "/run/lab/001Xsql", false},
		{"shop_lab", "-f", "/run/lab/001.sql.bak", false},
	} {
		args := []string{"-X", "-d", tc.db, tc.flag, tc.value}
		if got := rule.matches(args); got != tc.want {
			t.Errorf("%q: got %t, want %t", args, got, tc.want)
		}
		if HostExecSupported("/usr/bin/psql", args, false) {
			t.Fatal("unexpected psql support")
		}
	}
}

func TestHostExecMultiplePositions(t *testing.T) {
	const path = "/usr/bin/printf"
	const args = `[["%s\n","old"],[{regex: '%s\n'}, {regex: 'a|ab'}]]`
	data := []byte(execConfig(path, args))
	cfg, err := ParseSudoConfig(data, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"ab", "a", "old"} {
		if err := cfg.CheckHostExec("alice", path, []string{"%s\n", s}, false); err != nil {
			t.Fatal(err)
		}
	}
	for _, argv := range [][]string{{"%d\n", "ab"}, {"%s\n", "b"}} {
		if cfg.CheckHostExec("alice", path, argv, false) == nil {
			t.Errorf("accepted %q", argv)
		}
	}
}

func TestHostExecLegacyAndEmptyArgs(t *testing.T) {
	const path = "/usr/bin/id"
	cfg, err := ParseSudoConfig([]byte(execConfig(path, "[[], ['--user']]")), true)
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{}, {"--user"}} {
		if err := cfg.CheckHostExec("alice", path, args, false); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range []string{"[]", "[null]", "[['-u']]", "[[{regex: 'user'}]]"} {
		if _, err := ParseSudoConfig([]byte(execConfig(path, args)), true); err == nil {
			t.Errorf("accepted %s", args)
		}
	}
}

func TestHostExecGrantRoundTrip(t *testing.T) {
	const path = "/usr/bin/printf"
	const args = `
                - - regex: '%s\n'
                  - regex: 'shop_(dev|test) job-[0-9]{3}'
                - - "%s\n"
                  - "ready"
`
	cfg, err := ParseSudoConfig([]byte(execConfig(path, args)), true)
	if err != nil {
		t.Fatal(err)
	}
	output, err := yaml.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err = ParseSudoConfig(output, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"shop_dev job-042", "shop_test job-139", "ready"} {
		if err := cfg.CheckHostExec("alice", path, []string{"%s\n", value}, false); err != nil {
			t.Fatal(err)
		}
	}
	for _, value := range []string{"shop_prod job-042", "shop_test job-1", "shop_dev job-0000", ""} {
		if cfg.CheckHostExec("alice", path, []string{"%s\n", value}, false) == nil {
			t.Errorf("accepted %q after YAML round trip", value)
		}
	}
}
