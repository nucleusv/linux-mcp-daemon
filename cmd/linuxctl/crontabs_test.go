package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func cronFixture() Registry {
	return Registry{
		Tools: []ToolDef{
			{Name: "cron/manage", ToolsGroup: "crontabs", LinuxctlVerb: "get", InputSchema: map[string]interface{}{
				"properties": map[string]interface{}{
					"user": map[string]interface{}{"type": "string"}, "content": map[string]interface{}{"type": "string"},
					"if_match": map[string]interface{}{"type": "string"}, "privileged": map[string]interface{}{"type": "boolean"},
				}, "required": []interface{}{}}},
			// a tool with both pid and user: pid must still win the positional word
			{Name: "processes/list", ToolsGroup: "processes", LinuxctlVerb: "get", InputSchema: map[string]interface{}{
				"properties": map[string]interface{}{"pid": map[string]interface{}{"type": "integer"}, "user": map[string]interface{}{"type": "string"}}}},
		},
		Templates: []TemplateDef{{URITemplate: "crontab://{user}/{view}", Name: "User Crontab", Group: "crontabs", LinuxctlVerb: "crontab"}},
	}
}

func TestCrontabsGetReadsOwnOrNamedUser(t *testing.T) {
	reg := cronFixture()
	for _, c := range []struct {
		words []string
		user  interface{}
	}{{nil, nil}, {[]string{"test_user"}, "test_user"}} {
		a, err := Resolve(reg, "get", "crontabs", c.words)
		if err != nil || a.Kind != "tool_call" || a.Tool.Name != "cron/manage" {
			t.Fatalf("get crontabs %v: %+v %v", c.words, a, err)
		}
		args := map[string]interface{}{}
		if rest := mapPositionalArgs(a.Tool.InputSchema, args, a.Positional); len(rest) != 0 || args["user"] != c.user {
			t.Errorf("get crontabs %v: args %v rest %v", c.words, args, rest)
		}
	}
}

func TestCrontabsUpdateIsTheWrite(t *testing.T) {
	reg := cronFixture()
	for _, words := range [][]string{nil, {"test_user"}} {
		a, err := Resolve(reg, "update", "crontabs", words)
		if err != nil || a.Tool.Name != "cron/manage" {
			t.Fatalf("update crontabs %v: %+v %v", words, a, err)
		}
		// with --content already set from a flag, the positional word is the user
		args := map[string]interface{}{"content": "0 3 * * * x"}
		rest := mapPositionalArgs(a.Tool.InputSchema, args, a.Positional)
		if len(rest) != 0 || (len(words) > 0 && args["user"] != "test_user") || args["content"] != "0 3 * * * x" {
			t.Errorf("update crontabs %v: %v %v", words, args, rest)
		}
	}
}

func TestCrontabsDescribeAggregatesInfoAndText(t *testing.T) {
	reg := cronFixture()
	a, err := Resolve(reg, "describe", "crontabs", []string{"test_user"})
	if err != nil || a.Kind != "template_read" {
		t.Fatalf("describe crontabs: %+v %v", a, err)
	}
	uris, extra := buildDescribeURIs(a.Template, a.Positional)
	if !reflect.DeepEqual(uris, []string{"crontab://test_user/info", "crontab://test_user/text"}) || len(extra) != 0 {
		t.Errorf("uris %v extra %v", uris, extra)
	}
	_, extra = buildDescribeURIs(a.Template, []string{"test_user", "oops"})
	if !reflect.DeepEqual(extra, []string{"oops"}) {
		t.Errorf("an extra word must be reported, got %v", extra)
	}
}

func TestPositionalUserDoesNotStealOtherTools(t *testing.T) {
	reg := cronFixture()
	a, err := Resolve(reg, "get", "processes", []string{"1234"})
	if err != nil {
		t.Fatal(err)
	}
	args := map[string]interface{}{}
	mapPositionalArgs(a.Tool.InputSchema, args, a.Positional)
	if args["pid"] != "1234" && args["pid"] != 1234 || args["user"] != nil {
		t.Errorf("get processes 1234 must fill pid, got %v", args)
	}
}

// 0.5.0 regression: adding "user" to the positional priority list made
// `exec docker web-1 -- echo hello` put web-1 into docker/exec's optional
// `user` and treat "echo" as the container.
func TestExecDockerKeepsContainerAheadOfUser(t *testing.T) {
	schema := map[string]interface{}{
		"properties": map[string]interface{}{
			"container": map[string]interface{}{"type": "string"},
			"command":   map[string]interface{}{"type": "array"},
			"user":      map[string]interface{}{"type": "string"},
		},
		"required": []interface{}{"container", "command"},
	}
	args := map[string]interface{}{}
	rest := mapPositionalArgs(schema, args, []string{"web-1", "echo", "hello"})
	if len(rest) != 0 || args["container"] != "web-1" || !reflect.DeepEqual(args["command"], []interface{}{"echo", "hello"}) {
		t.Errorf("args %v rest %v", args, rest)
	}
	if _, set := args["user"]; set {
		t.Errorf("user must stay unset: %v", args)
	}
	// an explicit --user is kept and the positionals still fill the required ones
	args = map[string]interface{}{"user": "root"}
	mapPositionalArgs(schema, args, []string{"web-1", "id"})
	if args["container"] != "web-1" || args["user"] != "root" {
		t.Errorf("explicit user: %v", args)
	}
}

func TestCrontabCLIHelper(t *testing.T) {
	if os.Getenv("LINUXCTL_CRONTAB_TEST_HELPER") != "1" {
		return
	}
	for i, arg := range os.Args {
		if arg == "--" {
			os.Args = append([]string{"linuxctl"}, os.Args[i+1:]...)
			main()
			os.Exit(0)
		}
	}
	t.Fatal("missing CLI arguments")
}

func TestCrontabCLI(t *testing.T) {
	const original = "# original\n"
	const edited = "# edited\n"
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(original)))
	dir := t.TempDir()
	editor := filepath.Join(dir, "editor")
	if err := os.WriteFile(editor, []byte("#!/bin/sh\nprintf '# edited\\n' > \"$1\"\n"), 0700); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name         string
		args         []string
		status       int
		stdout       string
		stderr       string
		uris         []string
		write        bool
		writeContent string
		readMetadata bool
		offline      bool
		conflict     bool
		denied       bool
		unchanged    bool
	}{
		{name: "missing user is offline", args: []string{"describe", "crontabs", "--output", "text"}, status: 1, stderr: "usage: linuxctl describe crontabs <user>", offline: true},
		{name: "create points to write commands", args: []string{"create", "crontabs"}, status: 1, stderr: "linuxctl edit crontabs [user]", offline: true},
		{name: "explain", args: []string{"explain", "crontabs"}, stdout: "update crontabs [user] --content <text>"},
		{name: "empty read", args: []string{"get", "crontabs"}, stderr: "No crontab"},
		{name: "empty JSON stays structured", args: []string{"get", "crontabs", "-o", "json"}, stdout: `"exists": false`, readMetadata: true},
		{name: "describe", args: []string{"describe", "crontabs", "alice"}, stdout: "=== info ===", uris: []string{"crontab://alice/info", "crontab://alice/text"}},
		{name: "describe denial", args: []string{"describe", "crontabs", "alice"}, status: 1, stderr: "not authorized", denied: true, uris: []string{"crontab://alice/info"}},
		{name: "update requires content", args: []string{"update", "crontabs"}, status: 1, stderr: "requires --content"},
		{name: "clear", args: []string{"update", "crontabs", "--content="}, stdout: "replaced", write: true},
		{name: "edit", args: []string{"edit", "crontabs", "alice", "--privileged", "true"}, stdout: "replaced", write: true, readMetadata: true, writeContent: edited},
		{name: "unchanged edit", args: []string{"edit", "crontabs"}, stdout: "No changes", readMetadata: true, unchanged: true},
		{name: "edit conflict", args: []string{"edit", "crontabs"}, status: 1, stderr: "Your edit is kept in", conflict: true, write: true, readMetadata: true, writeContent: edited},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests atomic.Int32
			events := make(chan []byte, 8)
			type trace struct {
				uri  string
				args map[string]any
			}
			traces := make(chan trace, 8)
			tool := cronFixture().Tools[0]
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				if r.URL.Path == "/sse" {
					w.Header().Set("Content-Type", "text/event-stream")
					fmt.Fprint(w, "event: endpoint\ndata: /message\n\n")
					flush := w.(http.Flusher)
					flush.Flush()
					for {
						select {
						case msg := <-events:
							fmt.Fprintf(w, "event: message\ndata: %s\n\n", msg)
							flush.Flush()
						case <-r.Context().Done():
							return
						}
					}
				}
				var req JSONRPCRequest
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					http.Error(w, err.Error(), 400)
					return
				}
				resp := map[string]any{"jsonrpc": "2.0", "id": req.ID}
				textResult := func(key, text string, isError bool) {
					resp["result"] = map[string]any{key: []any{map[string]any{"type": "text", "text": text}}, "isError": isError}
				}
				switch req.Method {
				case "tools/list":
					resp["result"] = map[string]any{"tools": []any{map[string]any{"name": tool.Name, "tools_group": tool.ToolsGroup, "linuxctl_verb": tool.LinuxctlVerb, "inputSchema": tool.InputSchema}}}
				case "resources/list":
					resp["result"] = map[string]any{"resources": []any{}}
				case "resources/templates/list":
					resp["result"] = map[string]any{"resourceTemplates": []any{map[string]any{"uriTemplate": crontabTemplate, "group": "crontabs", "linuxctl_verb": "crontab"}}}
				case "resources/read":
					uri, _ := req.Params.(map[string]any)["uri"].(string)
					traces <- trace{uri: uri}
					if tc.denied {
						resp["error"] = map[string]any{"code": -32603, "message": "not authorized"}
					} else if strings.HasSuffix(uri, "/info") {
						textResult("contents", fmt.Sprintf(`{"sha256":%q}`, hash), false)
					} else {
						textResult("contents", original, false)
					}
				case "tools/call":
					args := req.Params.(map[string]any)["arguments"].(map[string]any)
					traces <- trace{args: args}
					if _, write := args["content"]; write {
						if tc.conflict {
							textResult("content", "the crontab changed since you read it", true)
						} else {
							textResult("content", "Crontab replaced", false)
						}
					} else if args["output_format"] == "json" {
						content, exists := original, true
						if tc.name == "empty JSON stays structured" {
							content, exists = "", false
						}
						textResult("content", fmt.Sprintf(`{"user":"alice","exists":%t,"sha256":%q,"content":%q}`, exists, fmt.Sprintf("%x", sha256.Sum256([]byte(content))), content), false)
					} else {
						textResult("content", "", false)
					}
				default:
					http.Error(w, "unexpected RPC", 400)
					return
				}
				data, _ := json.Marshal(resp)
				events <- data
				w.WriteHeader(http.StatusAccepted)
			}))
			defer server.Close()

			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0], append([]string{"-test.run=^TestCrontabCLIHelper$", "--", "-server", server.URL}, tc.args...)...)
			token := "test-token"
			if tc.offline {
				token = ""
			}
			visual := editor
			if tc.unchanged {
				visual = "true"
			}
			tmpDir := t.TempDir()
			cmd.Env = append(os.Environ(), "LINUXCTL_CRONTAB_TEST_HELPER=1", "MCP_TOKEN="+token, "VISUAL="+visual, "TMPDIR="+tmpDir)
			var out, errOut bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &errOut
			status := 0
			if err := cmd.Run(); err != nil {
				var exit *exec.ExitError
				if !errors.As(err, &exit) {
					t.Fatal(err)
				}
				status = exit.ExitCode()
			}
			if status != tc.status || (tc.stdout == "" && out.Len() != 0) || !strings.Contains(out.String(), tc.stdout) ||
				(tc.stderr == "" && errOut.Len() != 0) || !strings.Contains(errOut.String(), tc.stderr) {
				t.Fatalf("status=%d stdout=%q stderr=%q", status, out.String(), errOut.String())
			}
			if tc.name == "explain" {
				for _, invocation := range []string{"get crontabs", "edit crontabs [user]", "describe crontabs <user>"} {
					if !strings.Contains(out.String(), invocation) {
						t.Errorf("explain missing %q", invocation)
					}
				}
			}
			if tc.offline && requests.Load() != 0 {
				t.Fatal("usage error contacted the server")
			}

			var uris []string
			var reads, writes int
			for len(traces) != 0 {
				tr := <-traces
				if tr.uri != "" {
					uris = append(uris, tr.uri)
					continue
				}
				if content, present := tr.args["content"]; present {
					writes++
					if !tc.write || content != tc.writeContent {
						t.Errorf("unexpected write %v", tr.args)
					}
					if tc.readMetadata && tr.args["if_match"] != hash {
						t.Errorf("edit did not send the original hash: %v", tr.args)
					}
					if tc.name == "edit" && (tr.args["user"] != "alice" || tr.args["privileged"] != true) {
						t.Errorf("edit lost target or privileges: %v", tr.args)
					}
				} else {
					if tr.args["output_format"] == "json" {
						reads++
					}
				}
			}
			if !reflect.DeepEqual(uris, tc.uris) || (writes == 1) != tc.write || writes > 1 || (reads == 1) != tc.readMetadata {
				t.Fatalf("unexpected calls: uris=%v metadata reads=%d writes=%d", uris, reads, writes)
			}
			drafts, err := filepath.Glob(filepath.Join(tmpDir, "crontab-*.txt"))
			if err != nil {
				t.Fatal(err)
			}
			if tc.conflict {
				if len(drafts) != 1 {
					t.Fatalf("expected one draft, got %v", drafts)
				}
				got, err := os.ReadFile(drafts[0])
				if err != nil || string(got) != edited || !strings.Contains(errOut.String(), drafts[0]) {
					t.Fatal("conflicting edit was not retained as reported")
				}
			} else if len(drafts) > 0 {
				t.Fatalf("temporary files left behind: %v", drafts)
			}
		})
	}
}
