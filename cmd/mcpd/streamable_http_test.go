package main

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nucleusv/linux-mcp-daemon/internal/auth"
	"github.com/nucleusv/linux-mcp-daemon/internal/config"
	"github.com/nucleusv/linux-mcp-daemon/internal/rpc"
)

func TestStreamableHTTP(t *testing.T) {
	oldHandler := rpcHandler
	oldLimiter := limiterManager.Load()
	t.Cleanup(func() {
		rpcHandler = oldHandler
		limiterManager.Store(oldLimiter)
	})
	rpcHandler = rpc.NewRPCHandler(&config.SudoConfig{}, 30, nil, nil, nil, nil, resourceCache)
	limiterManager.Store(auth.NewLimiterManager(100, 100))
	const both = "application/json, text/event-stream"
	const init = `{"jsonrpc":"2.0","id":"init","method":"initialize","params":{"protocolVersion":"2025-11-25"}}`
	const ping = `{"jsonrpc":"2.0","id":9007199254740993,"method":"ping"}`

	for _, tc := range []struct {
		name, method, body, accept, version, origin, contentType string
		unauthenticated                                          bool
		status                                                   int
		want                                                     string
	}{
		{name: "negotiate", body: init, status: 200, want: `"protocolVersion":"2025-06-18"`},
		{name: "initial HTTP version", body: strings.ReplaceAll(init, "2025-11-25", initialHTTPProtocol), status: 200, want: `"protocolVersion":"2025-03-26"`},
		{name: "ping preserves id", body: ping, status: 200, want: `"id":9007199254740993,"result":{}`},
		{name: "tool discovery", body: `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`, version: streamableProtocol, status: 200, want: `"name":"disks/free"`},
		{name: "resource discovery", body: `{"jsonrpc":"2.0","id":1,"method":"resources/list"}`, status: 200, want: `"uri":"os://uname"`},
		{name: "resource rejection", body: `{"jsonrpc":"2.0","id":1,"method":"resources/read","params":{"uri":"devices://usb"}}`, status: 200, want: `"error":`},
		{name: "tool rejection", body: `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"disks/free","arguments":{"path":"/","privileged":true}}}`, status: 200, want: `"isError":true`},
		{name: "stream response", body: ping, accept: "application/json;q=0.5, text/event-stream", status: 200, want: `"id":9007199254740993`},
		{name: "notification", body: `{"jsonrpc":"2.0","method":"notifications/initialized"}`, status: 202},
		{name: "client response", body: `{"jsonrpc":"2.0","id":"client","result":{}}`, status: 202},
		{name: "get disabled", method: http.MethodGet, status: 405},
		{name: "delete disabled", method: http.MethodDelete, status: 405},
		{name: "requires auth", body: ping, unauthenticated: true, status: 401},
		{name: "rejects origin", body: ping, origin: "https://example.test", status: 403},
		{name: "unknown version", body: ping, version: "2024-11-05", status: 400},
		{name: "invalid response type", body: ping, accept: "text/plain", status: 406},
		{name: "invalid content type", body: ping, contentType: "text/plain", status: 415},
		{name: "malformed", body: "{", status: 400},
		{name: "batch", body: "[" + ping + "]", status: 400},
		{name: "null id", body: strings.ReplaceAll(ping, "9007199254740993", "null"), status: 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			method := tc.method
			if method == "" {
				method = http.MethodPost
			}
			req := httptest.NewRequest(method, "/mcp", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept", both)
			if tc.accept != "" {
				req.Header.Set("Accept", tc.accept)
			}
			if tc.contentType != "" {
				req.Header.Set("Content-Type", tc.contentType)
			}
			if tc.version != "" {
				req.Header.Set("MCP-Protocol-Version", tc.version)
			}
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if !tc.unauthenticated {
				req = req.WithContext(context.WithValue(req.Context(), userCtxKey, "nobody"))
			}

			out := httptest.NewRecorder()
			handleStreamableHTTP(out, req)
			if out.Code != tc.status {
				t.Fatalf("status %d, want %d: %s", out.Code, tc.status, out.Body)
			}
			if out.Header().Get("Mcp-Session-Id") != "" {
				t.Fatal("stateless transport issued a session ID")
			}
			if out.Code == http.StatusAccepted && out.Body.Len() != 0 {
				t.Fatalf("accepted a message with a response body: %s", out.Body)
			}
			if tc.want != "" {
				body := out.Body.String()
				if out.Header().Get("Content-Type") == "text/event-stream" {
					var ok bool
					body, ok = strings.CutPrefix(body, "event: message\ndata: ")
					if !ok || !strings.HasSuffix(body, "\n\n") || !out.Flushed {
						t.Fatalf("invalid SSE frame: %s", out.Body)
					}
				}
				if !json.Valid([]byte(body)) || !strings.Contains(body, tc.want) {
					t.Fatalf("response %s does not contain %s", body, tc.want)
				}
			}
		})
	}
}

func TestStreamableAndLegacyHTTPS(t *testing.T) {
	setupConfigDir(t, "users:\n"+userEntry("nobody", "tok-test"), "users: {}\n")
	mux := http.NewServeMux()
	mux.HandleFunc("/mcp", handleStreamableHTTP)
	mux.HandleFunc("/sse", handleSSE)
	mux.HandleFunc("/message", handleMessage)
	server := httptest.NewTLSServer(loggingMiddleware(mux))
	defer server.Close()
	client := server.Client()
	client.Timeout = 5 * time.Second

	request := func(method, path, body string, want int) *http.Response {
		t.Helper()
		req, err := http.NewRequest(method, server.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer tok-test")
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != want {
			resp.Body.Close()
			t.Fatalf("%s %s returned %s, want %d", method, path, resp.Status, want)
		}
		return resp
	}

	stream := request(http.MethodGet, "/sse", "", http.StatusOK)
	defer stream.Body.Close()
	lines := bufio.NewScanner(stream.Body)
	lines.Buffer(make([]byte, 64<<10), 4<<20)
	readEvent := func() string {
		t.Helper()
		for lines.Scan() {
			if data, ok := strings.CutPrefix(lines.Text(), "data: "); ok {
				return data
			}
		}
		t.Fatalf("missing SSE event: %v", lines.Err())
		return ""
	}
	post := readEvent()
	if !strings.HasPrefix(post, "/message?session_id=") {
		t.Fatalf("unexpected legacy endpoint %q", post)
	}

	for _, body := range []string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":2,"method":"resources/read","params":{"uri":"os://release"}}`,
		`{"jsonrpc":"2.0","id":3,"method":"resources/read","params":{"uri":"devices://usb"}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"disks/free","arguments":{"path":"/","privileged":true}}}`,
	} {
		request(http.MethodPost, post, body, http.StatusAccepted).Body.Close()
		legacy := readEvent()
		resp := request(http.MethodPost, "/mcp", body, http.StatusOK)
		modern, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil || string(modern) != legacy {
			t.Fatalf("responses differ for %s (read error: %v)", body, err)
		}
	}
}
