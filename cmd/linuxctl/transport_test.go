package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestTransportURLs(t *testing.T) {
	t.Setenv("MCP_TRANSPORT", "")
	if got := defaultTransport(); got != transportSSE {
		t.Fatalf("default transport = %q, want sse", got)
	}
	t.Setenv("MCP_TRANSPORT", transportStreamHTTP)
	if got := defaultTransport(); got != transportStreamHTTP {
		t.Fatalf("transport from environment = %q, want streamable-http", got)
	}
	for _, tc := range []struct {
		server, transport, wantEndpoint, wantBase string
	}{
		{"https://localhost:9091", transportSSE, "https://localhost:9091/sse", "https://localhost:9091"},
		{"https://localhost:9091/sse/", transportSSE, "https://localhost:9091/sse", "https://localhost:9091"},
		{"https://host/proxy", transportStreamHTTP, "https://host/proxy/mcp", "https://host/proxy"},
		{"https://host/proxy/mcp", transportStreamHTTP, "https://host/proxy/mcp", "https://host/proxy"},
		{"https://host/mcp", "unknown", "", ""},
		{"https://host/mcp", transportSSE, "", ""},
		{"https://host/sse", transportStreamHTTP, "", ""},
		{"https://user:pass@host", transportStreamHTTP, "", ""},
		{"/mcp", transportStreamHTTP, "", ""},
	} {
		endpoint, base, err := transportURLs(tc.server, tc.transport)
		if tc.wantEndpoint == "" {
			if err == nil {
				t.Errorf("%s %s produced %s, expected error", tc.server, tc.transport, endpoint)
			}
			continue
		}
		if err != nil || endpoint != tc.wantEndpoint || base != tc.wantBase {
			t.Errorf("%s %s: end=%s base=%s err=%v", tc.server, tc.transport, endpoint, base, err)
		}
	}
}

func TestNetworkCLIParity(t *testing.T) {
	for _, command := range [][]string{{"get", "mcp-api", "tools"}, {"get", "memory", "usage"}} {
		t.Run(strings.Join(command, " "), func(t *testing.T) {
			var previous string
			for _, tc := range []struct {
				name, selected string
				streamReply    bool
			}{
				{"default", "", false},
				{"legacy explicit", transportSSE, false},
				{"HTTP JSON", transportStreamHTTP, false},
				{"HTTP SSE", transportStreamHTTP, true},
			} {
				t.Run(tc.name, func(t *testing.T) {
					events := make(chan []byte, 4)
					var initialized atomic.Bool
					var initializes atomic.Int32
					handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						if r.Header.Get("Authorization") != "Bearer fixture-token" {
							t.Error("request missing token")
							http.Error(w, "unauthorized", http.StatusUnauthorized)
							return
						}
						if r.URL.Path == "/sse" {
							w.Header().Set("Content-Type", "text/event-stream")
							fmt.Fprint(w, "event: endpoint\ndata: /message\n\n")
							flusher := w.(http.Flusher)
							flusher.Flush()
							for {
								select {
								case body := <-events:
									fmt.Fprintf(w, "event: message\ndata: %s\n\n", body)
									flusher.Flush()
								case <-r.Context().Done():
									return
								}
							}
						}

						var req JSONRPCRequest
						if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
							http.Error(w, err.Error(), http.StatusBadRequest)
							t.Error(err)
							return
						}
						if r.URL.Path == "/mcp" {
							if accept := r.Header.Get("Accept"); accept != "application/json, text/event-stream" {
								t.Errorf("Accept = %q", accept)
							}
							if req.Method != "initialize" &&
								(r.Header.Get("MCP-Protocol-Version") != streamHTTPVersion || r.Header.Get("MCP-Session-Id") != "fixture-session") {
								t.Errorf("%s: missing protocol or session header", req.Method)
							}
							if req.Method == "notifications/initialized" {
								if req.ID != "" {
									t.Error("notification has a request ID")
								}
								initialized.Store(true)
								w.WriteHeader(http.StatusAccepted)
								return
							}
							if req.Method != "initialize" && !initialized.Load() {
								t.Error("client sent operation before initialization")
							}
						}

						var result any
						switch req.Method {
						case "initialize":
							initializes.Add(1)
							w.Header().Set("Mcp-Session-Id", "fixture-session")
							result = map[string]string{"protocolVersion": streamHTTPVersion}
						case "tools/list":
							result = map[string]any{"tools": []map[string]any{{
								"name": "memory/usage", "tools_group": "memory", "linuxctl_verb": "usage", "description": "Memory usage",
								"inputSchema": map[string]string{"type": "object"},
							}}}
						case "resources/list":
							result = map[string]any{"resources": []any{}}
						case "resources/templates/list":
							result = map[string]any{"resourceTemplates": []any{}}
						case "tools/call":
							result = map[string]any{"content": []map[string]string{{"type": "text", "text": "Memory usage: 42 MiB"}}}
						default:
							http.Error(w, "unexpected method", http.StatusBadRequest)
							t.Errorf("unexpected method %s", req.Method)
							return
						}
						body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
						if err != nil {
							t.Error(err)
							return
						}
						if r.URL.Path == "/message" {
							events <- body
							w.WriteHeader(http.StatusAccepted)
							return
						}
						if r.URL.Path != "/mcp" {
							t.Errorf("unexpected endpoint %q", r.URL.Path)
							http.NotFound(w, r)
							return
						}
						if tc.streamReply {
							w.Header().Set("Content-Type", "text/event-stream;charset=utf-8")
							fmt.Fprint(w, ": keepalive\n\nevent: message\ndata: {\"jsonrpc\":\"2.0\",\"method\":\"notifications/message\"}\n\n")
							// Split on a JSON token boundary to exercise multiline event data.
							fmt.Fprintf(w, "event: message\ndata: {\ndata: %s\n\n", body[1:])
							return
						}
						w.Header().Set("Content-Type", "application/json")
						w.Write(body)
					})
					server := httptest.NewServer(handler)
					defer server.Close()
					args := []string{"--server", server.URL}
					if tc.selected != "" {
						args = append(args, "--transport", tc.selected)
					}
					var out, stderr bytes.Buffer
					ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
					defer cancel()
					cmd := exec.CommandContext(ctx, os.Args[0], append([]string{"-test.run=^TestNetworkCLIHelper$", "--"}, append(args, command...)...)...)
					cmd.Env = append(os.Environ(), "LINUXCTL_NETWORK_TEST_HELPER=1", "MCP_TOKEN=fixture-token", "MCP_TRANSPORT=")
					cmd.Stdout, cmd.Stderr = &out, &stderr
					if err := cmd.Run(); err != nil || stderr.Len() != 0 {
						t.Fatalf("command failed: %v\nstdout: %s\nstderr: %s", err, out.String(), stderr.String())
					}
					if previous == "" {
						previous = out.String()
						want := "Memory usage"
						if len(command) == 3 && command[1] == "mcp-api" {
							want = "memory/usage"
						}
						if !strings.Contains(previous, want) {
							t.Errorf("legacy output %q does not contain %q", previous, want)
						}
					} else if out.String() != previous {
						t.Errorf("output %q differs from legacy output %q", out.String(), previous)
					}
					if tc.selected == transportStreamHTTP && initializes.Load() != 1 {
						t.Errorf("initialize used %d times", initializes.Load())
					}
				})
			}
		})
	}
}

func TestNetworkCLIHelper(t *testing.T) {
	if os.Getenv("LINUXCTL_NETWORK_TEST_HELPER") != "1" {
		return
	}
	for i, arg := range os.Args {
		if arg == "--" {
			os.Args = append([]string{os.Args[0]}, os.Args[i+1:]...)
			main()
			os.Exit(0)
		}
	}
	t.Fatal("missing arguments for linuxctl")
}

func TestStreamHTTPDoesNotReplayMutation(t *testing.T) {
	for _, failure := range []string{"interrupted", "redirect"} {
		t.Run(failure, func(t *testing.T) {
			var submissions atomic.Int32
			var redirected atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/elsewhere" {
					redirected.Add(1)
					w.WriteHeader(http.StatusNoContent)
					return
				}
				submissions.Add(1)
				if failure == "redirect" {
					http.Redirect(w, r, "/elsewhere", http.StatusTemporaryRedirect)
					return
				}
				w.Header().Set("Content-Type", "text/event-stream")
				fmt.Fprint(w, ": accepted\n\n")
				w.(http.Flusher).Flush()
				// Close the response without answering an already-submitted call.
			}))
			defer server.Close()
			s := &streamHTTP{client: server.Client(), endpoint: server.URL, token: "test"}
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			_, err := s.callContext(ctx, JSONRPCRequest{JSONRPC: "2.0", ID: "mutation", Method: "tools/call"})
			expected := "closed the response stream"
			if failure == "redirect" {
				expected = "HTTP 307"
			}
			if err == nil || !strings.Contains(err.Error(), expected) || submissions.Load() != 1 || redirected.Load() != 0 {
				t.Fatalf("err=%v submissions=%d redirects=%d", err, submissions.Load(), redirected.Load())
			}
		})
	}
}

func TestStreamHTTPCancellation(t *testing.T) {
	started := make(chan struct{})
	cancellation := make(chan JSONRPCRequest, 1)
	var submissions atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req JSONRPCRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			return
		}
		if req.Method == "notifications/cancelled" {
			cancellation <- req
			w.WriteHeader(http.StatusAccepted)
			return
		}
		submissions.Add(1)
		close(started)
		w.Header().Set("Content-Type", "text/event-stream")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer server.Close()
	s := &streamHTTP{client: server.Client(), endpoint: server.URL, token: "test"}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	go func() {
		select {
		case <-started:
			cancel()
		case <-ctx.Done():
		}
	}()
	_, err := s.callContext(ctx, JSONRPCRequest{JSONRPC: "2.0", ID: "long-call", Method: "tools/call"})
	if !errors.Is(err, context.Canceled) || submissions.Load() != 1 {
		t.Fatalf("err=%v submissions=%d", err, submissions.Load())
	}
	select {
	case req := <-cancellation:
		if req.ID != "" || !reflect.DeepEqual(req.Params, map[string]any{"requestId": "long-call", "reason": "context canceled"}) {
			t.Errorf("unexpected cancellation notification: %+v", req)
		}
	default:
		t.Error("cancelled request was not followed by a notification")
	}
}
