package config

import (
	"fmt"
	"slices"
	"strings"
)

const HostExecTool = "system/execute"

type ExecRule struct {
	Args [][]string `yaml:"args"`
}

// HostExecSupported limits this tool to diagnostics with understood arguments.
// Exact matching in the user's grant still applies to every invocation.
func HostExecSupported(path string, args []string, privileged bool) bool {
	switch path {
	case "/usr/bin/id":
		return len(args) == 0 || slices.Equal(args, []string{"--user"})
	case "/usr/bin/lsblk":
		return slices.Equal(args, []string{"--json"})
	case "/usr/sbin/nft":
		return slices.Equal(args, []string{"-j", "list", "ruleset"})
	case "/usr/bin/ls":
		return !privileged && slices.Equal(args, []string{"-l", "/var/log"})
	case "/usr/bin/printf":
		return !privileged && len(args) == 2 && args[0] == "%s\n" &&
			len(args[1]) <= 8192 && !strings.ContainsRune(args[1], 0)
	default:
		return false
	}
}

func (c *SudoConfig) CheckHostExec(user, path string, args []string, privileged bool) error {
	if c == nil {
		return fmt.Errorf("system/execute executable is not authorized in mcp-sudo.yaml")
	}
	grant := c.Users[user].Privileged.Tools[HostExecTool]
	rule, ok := grant.Executables[path]
	if !ok || (privileged && !grant.Allowed) {
		return fmt.Errorf("system/execute executable is not authorized in mcp-sudo.yaml")
	}
	if !slices.ContainsFunc(rule.Args, func(allowed []string) bool { return slices.Equal(allowed, args) }) {
		return fmt.Errorf("argument list does not match any allowed sequence in mcp-sudo.yaml")
	}
	if !HostExecSupported(path, args, privileged) {
		return fmt.Errorf("system/execute invocation is outside the supported diagnostics")
	}
	return nil
}
