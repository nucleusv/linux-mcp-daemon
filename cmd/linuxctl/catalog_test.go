//go:build linux

// The catalog (testdata/catalog.tsv) is every tool, resource and template with
// the linuxctl calls that reach it. It is generated from the daemon's own
// registry, so `git diff` on it shows what changed in the API.
// Rewrite it after an intended change: UPDATE_CATALOG=1 go test -run Catalog ./cmd/linuxctl
package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/nucleusv/linux-mcp-daemon/internal/config"
	"github.com/nucleusv/linux-mcp-daemon/internal/rpc"
)

const catalogFile = "testdata/catalog.tsv"

func TestCatalog(t *testing.T) {
	got := buildCatalog(t)
	if os.Getenv("UPDATE_CATALOG") != "" {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(catalogFile, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(catalogFile)
	if err != nil {
		t.Fatal(err)
	}
	old, cur := strings.Split(string(want), "\n"), strings.Split(got, "\n")
	for _, l := range old {
		if !slices.Contains(cur, l) {
			t.Errorf("- %s", l)
		}
	}
	for _, l := range cur {
		if !slices.Contains(old, l) {
			t.Errorf("+ %s", l)
		}
	}
	if t.Failed() {
		t.Log("registry differs from the catalog; if intended: UPDATE_CATALOG=1 go test -run Catalog ./cmd/linuxctl")
	}
}

func buildCatalog(t *testing.T) string {
	// The "privileged" block of the shipped mcp-sudo.yaml grants everything.
	sudo, err := config.LoadSudoConfig("../../configs/mcp-sudo.yaml")
	if err != nil {
		t.Fatal(err)
	}
	h := rpc.NewRPCHandler(sudo, 30, nil, nil, nil, nil, nil)
	list := func(key string, fill func(*rpc.JSONRPCResponse)) []interface{} {
		var resp rpc.JSONRPCResponse
		fill(&resp)
		b, err := json.Marshal(resp.Result)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string][]interface{}
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		return m[key]
	}
	tools := list("tools", func(r *rpc.JSONRPCResponse) { h.HandleToolsList(&rpc.Session{User: "privileged"}, r) })
	resources := list("resources", h.HandleResourcesList)
	templates := list("resourceTemplates", h.HandleResourcesTemplatesList)
	reg := BuildRegistry(tools, resources, templates)

	var rows []string
	row := func(kind, name string, calls []string, params string, raw interface{}) {
		slices.Sort(calls)
		c := strings.Join(slices.Compact(calls), "; ")
		if c == "" {
			c = "-"
		}
		b, _ := json.Marshal(raw) // map keys are sorted, so the hash is stable
		sum := sha256.Sum256(b)
		rows = append(rows, fmt.Sprintf("%s\t%s\t%s\t%s\t%x", kind, name, c, params, sum[:6]))
	}

	for i, tool := range reg.Tools {
		props, _ := tool.InputSchema["properties"].(map[string]interface{})
		required, _ := tool.InputSchema["required"].([]interface{})
		verbs := []string{"get", "update"}
		var actions []string // a required enum (services/manage's action) is the verb itself
		var params []string
		for name, p := range props {
			if slices.Contains(required, interface{}(name)) {
				if enum, ok := p.(map[string]interface{})["enum"].([]interface{}); ok {
					for _, v := range enum {
						actions = append(actions, fmt.Sprint(v))
					}
				}
				name += "*"
			}
			params = append(params, name)
		}
		slices.Sort(params)
		// The resolver also accepts `get <group> <command>` for tools that change
		// things; list the form the docs teach.
		switch {
		case tool.Name == "files/archive-extract":
			verbs = []string{"create"}
		case verbShaped[tool.LinuxctlVerb] || tool.LinuxctlVerb == "reload":
			verbs = []string{tool.LinuxctlVerb}
		case isMutationOnly(tool):
			verbs = actions
			if isFileCreationTool(tool) {
				verbs = append(verbs, "create")
			}
			if tool.Name == fileCompressionTool {
				verbs = append(verbs, "compress", "decompress", "gzip", "gunzip")
			}
		}
		_, command, _ := strings.Cut(tool.Name, "/")
		var calls []string
		for _, verb := range verbs {
			for _, rest := range [][]string{{tool.LinuxctlVerb}, nil, {command}} {
				if len(rest) == 1 && (rest[0] == "" || rest[0] == verb || rest[0] == "get") {
					continue
				}
				a, err := Resolve(reg, verb, tool.ToolsGroup, rest)
				if err == nil && a.Kind == "tool_call" && a.Tool.Name == tool.Name && len(a.Positional) == 0 {
					calls = append(calls, strings.Join(append([]string{verb, tool.ToolsGroup}, rest...), " "))
					break // the keyword form first, bare if that is all there is
				}
			}
		}
		row("tool", tool.Name, calls, strings.Join(params, ","), tools[i])
	}
	for i, r := range reg.Resources {
		var calls []string
		if a, err := Resolve(reg, "get", r.Group, []string{r.LinuxctlVerb}); err == nil && a.ResourceURI == r.URI {
			calls = []string{"get " + r.Group + " " + r.LinuxctlVerb}
		}
		row("resource", r.URI, calls, "", resources[i])
	}
	for i, tpl := range reg.Templates {
		var calls []string
		for _, verb := range []string{"get", "describe"} {
			rest := []string{"<name>"}
			if tpl.LinuxctlVerb != "" {
				rest = []string{tpl.LinuxctlVerb, "<name>"}
			}
			if a, err := Resolve(reg, verb, tpl.Group, rest); err == nil && a.Kind == "template_read" && a.Template.URITemplate == tpl.URITemplate {
				calls = append(calls, strings.Join(append([]string{verb, tpl.Group}, rest...), " "))
			}
		}
		row("template", tpl.URITemplate, calls, "", templates[i])
	}
	slices.Sort(rows)
	return "kind\tname\tlinuxctl\tparameters (* required)\tschema hash\n" + strings.Join(rows, "\n") + "\n"
}
