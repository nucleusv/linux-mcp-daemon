package config

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

const HostExecTool = "system/execute"

type ExecRule struct {
	Args []ExecSequence `yaml:"args"`
}

// ExecSequence matches a complete argv, excluding the executable.
type ExecSequence []ExecArg

type ExecArg struct {
	Literal string
	pattern *regexp.Regexp
}

// Decode each position explicitly: YAML null must never become an empty argument.
// Compile at load time so a bad grant fails before the daemon swaps configs.
func (seq *ExecSequence) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.SequenceNode {
		return fmt.Errorf("line %d: expected a system/execute argument list", node.Line)
	}
	args := make(ExecSequence, len(node.Content))
	for i, item := range node.Content {
		if item.Kind == yaml.ScalarNode && item.ShortTag() != "!!null" {
			if err := item.Decode(&args[i].Literal); err != nil {
				return err
			}
			continue
		}
		if item.Kind != yaml.MappingNode || len(item.Content) != 2 || item.Content[0].Value != "regex" || item.Content[1].ShortTag() != "!!str" || item.Content[1].Value == "" {
			return fmt.Errorf("line %d: system/execute argument %d needs a literal or a single nonempty regex string", item.Line, i+1)
		}
		pattern, err := regexp.Compile(item.Content[1].Value)
		if err != nil {
			return fmt.Errorf("line %d: invalid system/execute regex for argument %d: %w", item.Line, i+1, err)
		}
		// Prefer the longest alternative before checking both ends of the argument.
		pattern.Longest()
		args[i].pattern = pattern
	}
	*seq = args
	return nil
}

// MarshalYAML preserves regex objects when an operator edits an existing grant.
func (a ExecArg) MarshalYAML() (any, error) {
	if a.pattern != nil {
		return map[string]string{"regex": a.pattern.String()}, nil
	}
	return a.Literal, nil
}

func (a ExecArg) matches(value string) bool {
	if a.pattern != nil {
		span := a.pattern.FindStringIndex(value)
		return span != nil && span[0] == 0 && span[1] == len(value)
	}
	return a.Literal == value
}

func (seq ExecSequence) matches(args []string) bool {
	return slices.EqualFunc(seq, args, ExecArg.matches)
}

func (r ExecRule) matches(args []string) bool {
	return slices.ContainsFunc(r.Args, func(seq ExecSequence) bool { return seq.matches(args) })
}

// Both the grant loader and the worker enforce the same command shapes.
// A grant may narrow a built-in shape, but cannot add a program or a flag.
func supportedForm(path string, privileged bool, matches func([]string) bool) bool {
	switch path {
	case "/usr/bin/id":
		return matches(nil) || matches([]string{"--user"})
	case "/usr/bin/lsblk":
		return matches([]string{"--json"})
	case "/usr/sbin/nft":
		return matches([]string{"-j", "list", "ruleset"})
	case "/usr/bin/ls":
		return !privileged && matches([]string{"-l", "/var/log"})
	default:
		return false
	}
}

func validPrintValue(value string) bool {
	return len(value) <= 8192 && !strings.ContainsRune(value, 0)
}

func (seq ExecSequence) supported(path string) bool {
	if path == "/usr/bin/printf" {
		return len(seq) == 2 && seq[0].matches("%s\n") && (seq[1].pattern != nil || validPrintValue(seq[1].Literal))
	}
	return supportedForm(path, false, seq.matches)
}

// HostExecSupported checks the actual arguments again inside the worker.
func HostExecSupported(path string, args []string, privileged bool) bool {
	if path == "/usr/bin/printf" {
		return !privileged && len(args) == 2 && args[0] == "%s\n" && validPrintValue(args[1])
	}
	return supportedForm(path, privileged, func(form []string) bool { return slices.Equal(form, args) })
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
	if !rule.matches(args) {
		return fmt.Errorf("argument list does not match any allowed sequence in mcp-sudo.yaml")
	}
	if !HostExecSupported(path, args, privileged) {
		return fmt.Errorf("system/execute invocation is outside the supported diagnostics")
	}
	return nil
}
