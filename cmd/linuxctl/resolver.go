package main

// Implements the verb/group grammar from plan/linuxctl-redesign.md:
//
//   linuxctl <verb> <group> [target-keyword] [name/args]
//
// The registry is built fresh from live tools/list, resources/list, and
// resources/templates/list responses on every invocation - there is no
// static per-tool table in this client. A new tool or resource added
// server-side (tools_group + linuxctl_verb, or group + linuxctl_verb for
// resources) is automatically reachable with zero client changes, the same
// way an MCP-speaking AI client can call it the moment it exists.

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type ToolDef struct {
	Name         string
	ToolsGroup   string
	LinuxctlVerb string
	Description  string
	InputSchema  map[string]interface{}
}

type ResourceDef struct {
	URI          string
	Name         string
	Group        string
	LinuxctlVerb string
	Description  string
}

type TemplateDef struct {
	URITemplate  string
	Name         string
	Group        string
	LinuxctlVerb string
	Description  string
}

type Registry struct {
	Tools     []ToolDef
	Resources []ResourceDef
	Templates []TemplateDef
}

// Action is what Resolve produces - main.go executes it without needing to
// know which of these three shapes it came from.
type Action struct {
	Kind        string // "tool_call", "resource_read", "template_read"
	Tool        ToolDef
	ResourceURI string
	Template    TemplateDef
	Args        map[string]interface{}
	Positional  []string // leftover positional args after keyword/preset consumption
}

func str(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func BuildRegistry(toolsRaw, resourcesRaw, templatesRaw []interface{}) Registry {
	var reg Registry
	for _, t := range toolsRaw {
		m, ok := t.(map[string]interface{})
		if !ok {
			continue
		}
		schema, _ := m["inputSchema"].(map[string]interface{})
		reg.Tools = append(reg.Tools, ToolDef{
			Name:         str(m, "name"),
			ToolsGroup:   str(m, "tools_group"),
			LinuxctlVerb: str(m, "linuxctl_verb"),
			Description:  str(m, "description"),
			InputSchema:  schema,
		})
	}
	for _, r := range resourcesRaw {
		m, ok := r.(map[string]interface{})
		if !ok {
			continue
		}
		reg.Resources = append(reg.Resources, ResourceDef{
			URI:          str(m, "uri"),
			Name:         str(m, "name"),
			Group:        str(m, "group"),
			LinuxctlVerb: str(m, "linuxctl_verb"),
			Description:  str(m, "description"),
		})
	}
	for _, tpl := range templatesRaw {
		m, ok := tpl.(map[string]interface{})
		if !ok {
			continue
		}
		reg.Templates = append(reg.Templates, TemplateDef{
			URITemplate:  str(m, "uriTemplate"),
			Name:         str(m, "name"),
			Group:        str(m, "group"),
			LinuxctlVerb: str(m, "linuxctl_verb"),
			Description:  str(m, "description"),
		})
	}
	return reg
}

// findEnumParamContaining scans a tool's inputSchema for a string-typed
// parameter whose "enum" array contains verb (case-insensitive). This is
// what makes `linuxctl restart system services nginx` work without
// hardcoding "restart" anywhere - a future fifth action added to
// services/manage's action enum works immediately, zero client changes.
func findEnumParamContaining(schema map[string]interface{}, verb string) (string, bool) {
	if schema == nil {
		return "", false
	}
	props, _ := schema["properties"].(map[string]interface{})
	for name, raw := range props {
		prop, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		enumRaw, ok := prop["enum"].([]interface{})
		if !ok {
			continue
		}
		for _, ev := range enumRaw {
			if s, ok := ev.(string); ok && strings.EqualFold(s, verb) {
				return name, true
			}
		}
	}
	return "", false
}

// isMutationOnly reports whether a tool can only be meaningfully invoked
// with an action already selected - i.e. one of its *required* parameters
// is enum-constrained (services/manage's required "action" enum). Such a
// tool must never be a candidate for Case B's "get" matching, even when its
// LinuxctlVerb (a plain target-keyword noun like "services") happens to
// collide with a genuine read-shaped tool's own keyword in the same group
// (services/list also uses "services", for `get system services`) - without
// this check, whichever of the two happened to be registered first would
// silently win every time, and callers would occasionally get "service
// argument is required" from a plain read. Tools like logs/logins also have
// an enum ("type": success/failed) but it's optional, not required, so
// they're correctly left eligible for Case B.
// verbShaped are the linuxctl_verb values that read as a verb rather than as
// a target keyword: `exec docker web-1`, not `get docker exec`. Only `explain`
// needs to tell them apart - resolution accepts either form.
var verbShaped = map[string]bool{
	"create": true, "update": true, "delete": true, "exec": true, "execute": true, "prune": true, "decompress": true,
}

func isMutationOnly(t ToolDef) bool {
	if isFileCreationTool(t) || t.Name == fileDecompressionTool {
		return true
	}
	if t.InputSchema == nil {
		return false
	}
	// JSON-decoded arrays are always []interface{}, never []string, even
	// though the server encodes "required" as a Go []string literal.
	reqRaw, ok := t.InputSchema["required"].([]interface{})
	if !ok || len(reqRaw) == 0 {
		return false
	}
	var required []string
	for _, r := range reqRaw {
		if s, ok := r.(string); ok {
			required = append(required, s)
		}
	}
	props, _ := t.InputSchema["properties"].(map[string]interface{})
	for _, reqField := range required {
		prop, ok := props[reqField].(map[string]interface{})
		if !ok {
			continue
		}
		if _, hasEnum := prop["enum"]; hasEnum {
			return true
		}
	}
	return false
}

// hasOptionalValueField reports whether a tool has a "value" property that
// is not in its required list - the dual-purpose read/write shape "update"
// resolves against (see the Case A comment above).
func hasOptionalValueField(t ToolDef) bool {
	if t.InputSchema == nil {
		return false
	}
	props, _ := t.InputSchema["properties"].(map[string]interface{})
	// The write field is "value" (kernel/system-control) or "content"
	// (cron/manage: a whole crontab); either one, when optional, makes the
	// tool dual-purpose: it reads without it and writes with it.
	field := ""
	for _, f := range []string{"value", "content"} {
		if _, ok := props[f]; ok {
			field = f
			break
		}
	}
	if field == "" {
		return false
	}
	if reqRaw, ok := t.InputSchema["required"].([]interface{}); ok {
		for _, r := range reqRaw {
			if s, ok := r.(string); ok && s == field {
				return false
			}
		}
	}
	return true
}

// matchToolExactKeyword finds the tool in group whose LinuxctlVerb literally
// equals rest[0] - a real, named keyword (`images`, `networks`, `logs`)
// always wins over the bare-reachable default, no ambiguity. No fallback:
// see matchBareTool for that half.
func matchToolExactKeyword(reg Registry, group string, rest []string) (ToolDef, []string, bool) {
	if len(rest) == 0 {
		return ToolDef{}, rest, false
	}
	for _, t := range reg.Tools {
		if t.ToolsGroup == group && !isMutationOnly(t) && t.LinuxctlVerb != "" && t.LinuxctlVerb == rest[0] {
			return t, rest[1:], true
		}
	}
	return ToolDef{}, rest, false
}

// canConsumePositional reports whether a tool's schema has somewhere to put
// a leftover positional word - a param in positionalFieldPriority (path,
// pid, device, ...) or any required field at all. This is what tells
// `get files /etc/hosts` and `get processes 1234` (the path/pid falls
// through to the bare tool, exactly as intended) apart from
// `get docker some-typo'd-word` (docker/containers has no positional slot
// for it at all, so it was never data - it was a keyword that didn't match
// anything, and must be refused rather than silently ignored).
func canConsumePositional(schema map[string]interface{}) bool {
	if schema == nil {
		return false
	}
	props, _ := schema["properties"].(map[string]interface{})
	for _, field := range positionalFieldPriority {
		if _, exists := props[field]; exists {
			return true
		}
	}
	reqRaw, _ := schema["required"].([]interface{})
	return len(reqRaw) > 0
}

// matchBareTool finds the group's bare-reachable ("get"-shaped) tool - used
// when no keyword was given, the keyword given is just that tool's own
// command name, or rest[0] isn't a keyword at all but data the tool's own
// schema can take (see canConsumePositional). Anything else - a word that
// matches no keyword anywhere in the group and that this tool has no
// positional slot for - is refused, not silently handed to it as an
// ignored, warned-about extra argument.
func matchBareTool(reg Registry, group string, rest []string) (ToolDef, []string, bool) {
	for _, t := range reg.Tools {
		if t.ToolsGroup != group || isMutationOnly(t) || t.LinuxctlVerb != "get" {
			continue
		}
		if len(rest) == 0 {
			return t, rest, true
		}
		if _, cmd, _ := strings.Cut(t.Name, "/"); rest[0] == cmd {
			return t, rest[1:], true
		}
		if canConsumePositional(t.InputSchema) {
			return t, rest, true
		}
		return ToolDef{}, rest, false
	}
	return ToolDef{}, rest, false
}

// matchToolByLinuxctlVerb composes the two halves above for callers (the
// "update" verb) that just need *some* tool match, with none of Case B's
// stricter "refuse an unmatched keyword" behavior - there's no template or
// resource competing for update's keyword space the way there is for get.
func matchToolByLinuxctlVerb(reg Registry, group string, rest []string) (ToolDef, []string, bool) {
	if t, remaining, ok := matchToolExactKeyword(reg, group, rest); ok {
		return t, remaining, true
	}
	return matchBareTool(reg, group, rest)
}

// matchTemplateByKeyword finds the template in group whose LinuxctlVerb
// literally equals rest[0]. Exact match only, unlike findTemplateByTarget's
// describe-only "one candidate, no keyword needed, or just guess the first"
// fallback (describe never competes with a same-named tool or resource, so
// guessing is safe there; get does, so an unmatched keyword must propagate
// as false here, not silently pick a template).
func matchTemplateByKeyword(reg Registry, group string, rest []string) (TemplateDef, []string, bool) {
	if len(rest) == 0 {
		return TemplateDef{}, rest, false
	}
	for _, t := range reg.Templates {
		if t.Group == group && t.LinuxctlVerb != "" && t.LinuxctlVerb == rest[0] {
			return t, rest[1:], true
		}
	}
	return TemplateDef{}, rest, false
}

func findResourceByTarget(reg Registry, group string, rest []string) (ResourceDef, bool) {
	if len(rest) == 0 {
		return ResourceDef{}, false
	}
	for _, r := range reg.Resources {
		if r.Group == group && r.LinuxctlVerb == rest[0] {
			return r, true
		}
	}
	return ResourceDef{}, false
}

func findTemplateByTarget(reg Registry, group string, rest []string) (TemplateDef, []string, bool) {
	var candidates []TemplateDef
	for _, t := range reg.Templates {
		if t.Group == group {
			candidates = append(candidates, t)
		}
	}
	if len(candidates) == 1 && (len(rest) == 0 || candidates[0].LinuxctlVerb == "" || candidates[0].LinuxctlVerb != rest[0]) {
		// Only one template in this group - no keyword needed to disambiguate.
		return candidates[0], rest, true
	}
	if len(rest) > 0 {
		for _, t := range candidates {
			if t.LinuxctlVerb == rest[0] {
				return t, rest[1:], true
			}
		}
	}
	if len(candidates) > 0 {
		return candidates[0], rest, true
	}
	return TemplateDef{}, rest, false
}

// Resolve implements the four resolution cases from
// plan/linuxctl-redesign.md's resolver algorithm.
func Resolve(reg Registry, verb, group string, rest []string) (Action, error) {
	if operation := fileCompressionOperations[verb]; operation != "" && group == "files" {
		if verb == "decompress" {
			for _, t := range reg.Tools {
				if t.Name == fileDecompressionTool {
					return Action{Kind: "tool_call", Tool: t, Positional: rest}, nil
				}
			}
		}
		for _, t := range reg.Tools {
			if t.Name == fileCompressionTool {
				return Action{Kind: "tool_call", Tool: t, Args: map[string]interface{}{"operation": operation}, Positional: rest}, nil
			}
		}
	}
	// Case A: mutation verb - direct linuxctl_verb match first, then
	// enum-value-as-verb scanning. Must never fire for the universal verbs
	// ("get", "describe") - "get" is deliberately also used as the
	// LinuxctlVerb sentinel for bare-reachable tools (see
	// matchToolByLinuxctlVerb), which would otherwise make this loop match
	// e.g. files/read immediately on *every* "get files ..." command,
	// short-circuiting Case B's keyword matching before it ever runs.
	if verb != "get" && verb != "describe" {
		if verb == "create" && group == "files" && len(rest) > 0 {
			for _, t := range reg.Tools {
				if isFileCreationTool(t) && t.LinuxctlVerb == rest[0] {
					return Action{Kind: "tool_call", Tool: t, Args: map[string]interface{}{}, Positional: rest[1:]}, nil
				}
			}
		}
		for _, t := range reg.Tools {
			if t.ToolsGroup == group && t.LinuxctlVerb == verb {
				return Action{Kind: "tool_call", Tool: t, Args: map[string]interface{}{}, Positional: rest}, nil
			}
		}
		for _, t := range reg.Tools {
			if t.ToolsGroup != group {
				continue
			}
			if param, ok := findEnumParamContaining(t.InputSchema, verb); ok {
				args := map[string]interface{}{param: verb}
				positional := rest
				if t.LinuxctlVerb != "" && len(rest) > 0 && rest[0] == t.LinuxctlVerb {
					positional = rest[1:]
				}
				return Action{Kind: "tool_call", Tool: t, Args: args, Positional: positional}, nil
			}
		}

		// A third mutation pattern, distinct from a direct verb match or an
		// enum-derived action: some tools (kernel/system-control) are
		// dual-purpose - the same tool reads when its "value" field is
		// omitted and writes when it's given, rather than having a separate
		// tool or an enum of named actions. "update" resolves to whichever
		// tool in this group has that shape, using the same keyword-matching
		// Case B uses for reads, since it's genuinely the same underlying
		// tool either way (`get kernel sysctl x` and `update kernel sysctl x
		// 1` are the same tool, just with or without a trailing value).
		if verb == "update" {
			if tool, remaining, ok := matchToolByLinuxctlVerb(reg, group, rest); ok && hasOptionalValueField(tool) {
				return Action{Kind: "tool_call", Tool: tool, Args: map[string]interface{}{}, Positional: remaining}, nil
			}
		}
	}

	// Case B: get - the sole universal read verb, one result or many.
	// Order matters: a real keyword always wins before the bare-reachable
	// default is even considered, so `get docker network appnet` reads the
	// docker-network template instead of docker/containers silently
	// swallowing "network" as an ignored extra argument (see matchBareTool's
	// doc comment). The static resource is checked *before* the template
	// for the same keyword (network's "interfaces" names both the plain
	// resource, all interfaces, and a {name}-taking template, one interface
	// - like kubectl's get-many/get-one pair): with no name left over there
	// is nothing to fill the template with, so the resource - the
	// unparameterized "list" form - is the one that must win when the
	// keyword is bare, and `explain`/docs never document a `get`-shaped way
	// to reach one interface by name here regardless.
	if verb == "get" {
		if tool, remaining, ok := matchToolExactKeyword(reg, group, rest); ok {
			return Action{Kind: "tool_call", Tool: tool, Args: map[string]interface{}{}, Positional: remaining}, nil
		}
		if res, ok := findResourceByTarget(reg, group, rest); ok {
			return Action{Kind: "resource_read", ResourceURI: res.URI}, nil
		}
		if tpl, remaining, ok := matchTemplateByKeyword(reg, group, rest); ok {
			return Action{Kind: "template_read", Template: tpl, Positional: remaining}, nil
		}
		if tool, remaining, ok := matchBareTool(reg, group, rest); ok {
			return Action{Kind: "tool_call", Tool: tool, Args: map[string]interface{}{}, Positional: remaining}, nil
		}
		if len(rest) > 0 {
			return Action{}, fmt.Errorf("no read target %q in group %q - try: linuxctl explain %s", rest[0], group, group)
		}
	}

	// Case C: describe - resource template aggregation.
	if verb == "describe" {
		if tpl, remaining, ok := findTemplateByTarget(reg, group, rest); ok {
			return Action{Kind: "template_read", Template: tpl, Positional: remaining}, nil
		}
	}

	if !groupExists(reg, group) {
		// tools/list only shows a user the tools they may call, so an
		// unknown group is often one this user just isn't granted.
		hint := ""
		if group == "daemon" {
			hint = " - `reload daemon` needs daemon/reload-config granted to your user in mcp-sudo.yaml"
		}
		return Action{}, fmt.Errorf("no group %q is available to your user%s (see: linuxctl get mcp-api tools)", group, hint)
	}
	return Action{}, fmt.Errorf("no verb %q in group %q - try: linuxctl explain %s", verb, group, group)
}

// fillTemplate substitutes {name}/{pid}/{path}/{type} placeholders in a
// uriTemplate with positional args, in order of appearance. Returns the
// filled URI and the positional words no placeholder consumed.
func fillTemplate(uriTemplate string, positional []string) (string, []string) {
	result := uriTemplate
	idx := 0
	for {
		start := strings.Index(result, "{")
		if start == -1 || idx >= len(positional) {
			break
		}
		end := strings.Index(result[start:], "}")
		if end == -1 {
			break
		}
		end += start
		result = result[:start] + positional[idx] + result[end+1:]
		idx++
	}
	return result, positional[idx:]
}

// mapPositionalArgs assigns leftover positional args to a tool's own
// single-target schema property, tried in priority order. This generalizes
// the "map first positional to path" heuristic the original client already
// used for files/list, extended to every other single-identifier tool
// param this schema surface actually uses.
var positionalFieldPriority = []string{"path", "source", "pid", "device", "host", "url", "key", "value", "service", "name", "user", "content"}

// hasUnsetRequired reports whether a required property of the schema has no
// value in args yet.
func hasUnsetRequired(schema, args map[string]interface{}) bool {
	reqRaw, _ := schema["required"].([]interface{})
	for _, r := range reqRaw {
		if name, ok := r.(string); ok {
			if _, set := args[name]; !set {
				return true
			}
		}
	}
	return false
}

func mapPositionalArgs(schema map[string]interface{}, args map[string]interface{}, positional []string) []string {
	if len(positional) == 0 || schema == nil {
		return positional
	}
	props, _ := schema["properties"].(map[string]interface{})
	for _, field := range positionalFieldPriority {
		if len(positional) == 0 {
			break
		}
		if _, exists := props[field]; !exists {
			continue
		}
		if _, alreadySet := args[field]; alreadySet {
			continue
		}
		// "user" is an optional filter or target on several tools, and for
		// docker/exec it is "run as this user inside the container": it must
		// not take the first word ahead of a required argument that is still
		// unset (the container), which the fill-in-order pass below handles.
		if field == "user" && hasUnsetRequired(schema, args) {
			continue
		}
		prop, _ := props[field].(map[string]interface{})
		val := positional[0]
		if str(prop, "type") == "integer" {
			if n, err := strconv.Atoi(val); err == nil {
				args[field] = n
				positional = positional[1:]
				continue
			}
		}
		args[field] = val
		positional = positional[1:]
	}
	// Then fill any still-unset required fields, in the schema's order - so
	// a new tool's positional arguments work with no client change (e.g.
	// `linuxctl chmod files /srv/app 0755` fills files/chmod's required
	// path, mode). The list above only fixes precedence for common names.
	reqRaw, _ := schema["required"].([]interface{})
	for _, r := range reqRaw {
		field, _ := r.(string)
		if len(positional) == 0 || field == "" {
			break
		}
		if _, alreadySet := args[field]; alreadySet {
			continue
		}
		prop, _ := props[field].(map[string]interface{})
		if str(prop, "type") == "array" {
			// A required array takes every remaining word, which is what an
			// argv is: `linuxctl exec docker web-1 sh -c "ls /app"` fills
			// docker/exec's command with ["sh", "-c", "ls /app"].
			args[field] = toArray(positional)
			return nil
		}
		if str(prop, "type") == "integer" {
			if n, err := strconv.Atoi(positional[0]); err == nil {
				args[field] = n
				positional = positional[1:]
				continue
			}
		}
		args[field] = positional[0]
		positional = positional[1:]
	}
	return positional
}

// coerceFlagTypes fixes flag values the parser had to guess at. It reads
// `--lines 100` as an int and `--stderr false` as a bool without knowing the
// schema, which is right for almost everything - but a string parameter whose
// value happens to look like a number then arrives as a number and the tool
// refuses to unmarshal it (docker/logs `--since 1759005000`: a unix timestamp
// is a perfectly good value for a `string` field). The schema is only
// available once the tool is resolved, so the correction happens here.
func coerceFlagTypes(schema map[string]interface{}, args map[string]interface{}) {
	props, _ := schema["properties"].(map[string]interface{})
	for field, v := range args {
		prop, _ := props[field].(map[string]interface{})
		switch str(prop, "type") {
		case "string":
			switch v.(type) {
			case string, nil:
			default:
				args[field] = fmt.Sprint(v)
			}
		case "object":
			if s, ok := v.(string); ok {
				var object map[string]interface{}
				if json.Unmarshal([]byte(s), &object) == nil && object != nil {
					args[field] = object
				}
			}
		case "array":
			// An array parameter has no flag syntax of its own, so it is
			// written as JSON: docker/exec --command '["sh","-c","ls /app"]'.
			// A single bare token is the one-element array it obviously means.
			if s, ok := v.(string); ok {
				args[field] = toArray([]string{s})
			}
		}
	}
}

// toArray builds an array parameter's value from the words given for it: the
// words themselves, unless a lone word is a JSON array - then it is that
// array. Both forms are needed. Bare words are how an argv reads
// (`exec docker web-1 sh -c "ls /app"`), and JSON is the form every tool
// description shows and the only one that survives a flag (`--command
// '["sh","-c","ls /app"]'`), where there is no second word to take.
func toArray(words []string) []interface{} {
	if len(words) == 1 {
		var parsed []interface{}
		if json.Unmarshal([]byte(words[0]), &parsed) == nil {
			return parsed
		}
	}
	out := make([]interface{}, len(words))
	for i, w := range words {
		out[i] = w
	}
	return out
}

// groupExists reports whether any tool, resource or template in reg - what
// this user's tools/list and resources lists returned - is in group.
func groupExists(reg Registry, group string) bool {
	for _, t := range reg.Tools {
		if t.ToolsGroup == group {
			return true
		}
	}
	for _, r := range reg.Resources {
		if r.Group == group {
			return true
		}
	}
	for _, t := range reg.Templates {
		if t.Group == group {
			return true
		}
	}
	return false
}

const fileCompressionTool = "files/compress"
const fileDecompressionTool = "files/decompress"

var fileCompressionOperations = map[string]string{"compress": "gzip", "decompress": "gunzip"}

func isFileCreationTool(t ToolDef) bool {
	return t.Name == fileCompressionTool || t.Name == "files/archive-create" || t.Name == "files/archive-extract"
}
