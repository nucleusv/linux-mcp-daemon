package main

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/nucleusv/linux-mcp-daemon/internal/rpc"
)

const permissionToken = "fixture-permission-token"

type permissionReply struct {
	Result struct {
		rpc.ToolResult
		Contents []struct {
			Text string `json:"text"`
		} `json:"contents"`
	} `json:"result"`
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

func TestPermissionReloadOverTransports(t *testing.T) {
	account, uid := setupPermissionRecorder(t)
	if account == "" {
		return
	}
	oldConfig, oldUsersPath, oldHandler := daemonConfig, usersPath, rpcHandler
	oldLimiter := limiterManager.Load()
	t.Cleanup(func() {
		daemonConfig, usersPath, rpcHandler = oldConfig, oldUsersPath, oldHandler
		limiterManager.Store(oldLimiter)
	})
	grantPrefix := "users:\n  " + account + ":\n    privileged:\n      tools:\n        daemon/reload-config: {allowed: true}\n"
	setupConfigDir(t, "users:\n"+userEntry(account, permissionToken), grantPrefix+
		"        disks/usage: {allowed: true, paths: [/mcp-fixture]}\n      resources:\n        devices://usb: ['*']\n")

	mux := http.NewServeMux()
	mux.HandleFunc("/sse", handleSSE)
	mux.HandleFunc("/message", handleMessage)
	mux.HandleFunc("/mcp", handleStreamableHTTP)
	server := httptest.NewTLSServer(loggingMiddleware(mux))
	t.Cleanup(server.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	client := server.Client()
	get := permissionRequest(t, ctx, http.MethodGet, server.URL+"/sse", "")
	stream, err := client.Do(get)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { stream.Body.Close() })
	if stream.StatusCode != http.StatusOK {
		t.Fatalf("opening SSE returned %d", stream.StatusCode)
	}
	events := bufio.NewReader(stream.Body)
	endpoint := nextPermissionEvent(t, events)
	if !strings.HasPrefix(endpoint, "/message?session_id=") {
		t.Fatal("SSE did not return a message endpoint")
	}

	streamableCall := func(body string) permissionReply {
		req := permissionRequest(t, ctx, http.MethodPost, server.URL+"/mcp", body)
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Fatalf("Streamable HTTP returned %d", res.StatusCode)
		}
		return decodePermissionReply(t, res.Body)
	}
	legacyCall := func(body string) permissionReply {
		req := permissionRequest(t, ctx, http.MethodPost, server.URL+endpoint, body)
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusAccepted {
			t.Fatalf("legacy /message returned %d", res.StatusCode)
		}
		return decodePermissionReply(t, strings.NewReader(nextPermissionEvent(t, events)))
	}
	calls := []struct {
		name string
		call func(string) permissionReply
	}{{"Streamable HTTP", streamableCall}, {"legacy SSE", legacyCall}}

	const ordinary = `{"jsonrpc":"2.0","id":"ordinary","method":"tools/call","params":{"name":"disks/usage","arguments":{"path":"/mcp-fixture/example"}}}`
	const elevated = `{"jsonrpc":"2.0","id":"root","method":"tools/call","params":{"name":"disks/usage","arguments":{"path":"/mcp-fixture/example","privileged":true}}}`
	const protected = `{"jsonrpc":"2.0","id":"resource","method":"resources/read","params":{"uri":"devices://usb"}}`
	const reload = `{"jsonrpc":"2.0","id":"reload","method":"tools/call","params":{"name":"daemon/reload-config","arguments":{}}}`
	const forged = `{"jsonrpc":"2.0","id":"outside","method":"tools/call","params":{"name":"disks/usage","arguments":{"path":"/mcp-fixture/../outside","privileged":true}}}`

	for _, transport := range calls {
		t.Run(transport.name+" before reload", func(t *testing.T) {
			requireRecordedReply(t, transport.call(ordinary), "disks/usage", uid)
			deny := transport.call(forged)
			if !deny.Result.IsError || !strings.Contains(deny.Result.Content[0].Text, "not authorized") {
				t.Fatal("out-of-scope path was not refused")
			}
			root := transport.call(elevated)
			resource := transport.call(protected)
			if os.Geteuid() == 0 {
				requireRecordedReply(t, root, "disks/usage", 0)
				var record workerRecord
				if resource.Error.Message != "" || len(resource.Result.Contents) != 1 ||
					json.Unmarshal([]byte(resource.Result.Contents[0].Text), &record) != nil || record.Tool != "read_usb" || record.UID != 0 {
					t.Fatal("granted resource did not return the elevated worker record")
				}
			} else {
				if !root.Result.IsError || !strings.Contains(root.Result.Content[0].Text, "cannot start a worker") ||
					!strings.Contains(resource.Error.Message, "cannot start a worker") {
					t.Fatal("rootless fixture did not reach the OS credential boundary")
				}
				t.Log("Root execution and positive cache fill require a root Linux test runner")
			}
		})
	}

	if err := os.WriteFile(sudoConfigPath(), []byte(grantPrefix), 0600); err != nil {
		t.Fatal(err)
	}
	reloaded := streamableCall(reload)
	if reloaded.Result.IsError || len(reloaded.Result.Content) != 1 ||
		!strings.Contains(reloaded.Result.Content[0].Text, "- disks/usage") {
		t.Fatal("fixture reload did not revoke the configured grants")
	}
	for _, transport := range calls {
		t.Run(transport.name+" after reload", func(t *testing.T) {
			requireRecordedReply(t, transport.call(ordinary), "disks/usage", uid)
			deny := transport.call(elevated)
			if !deny.Result.IsError || !strings.Contains(deny.Result.Content[0].Text, "not authorized") {
				t.Fatal("revoked tool grant still allowed a call")
			}
			resource := transport.call(protected)
			if !strings.Contains(resource.Error.Message, "strictly accessible") {
				t.Fatal("revoked resource grant still allowed a read")
			}
		})
	}
}

func permissionRequest(t *testing.T, ctx context.Context, method, target, body string) *http.Request {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, method, target, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+permissionToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	return req
}

func nextPermissionEvent(t *testing.T, reader *bufio.Reader) string {
	t.Helper()
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatalf("read permission SSE event: %v", err)
		}
		if data, ok := strings.CutPrefix(line, "data: "); ok {
			return strings.TrimSpace(data)
		}
	}
}

func decodePermissionReply(t *testing.T, body io.Reader) permissionReply {
	t.Helper()
	var reply permissionReply
	if err := json.NewDecoder(body).Decode(&reply); err != nil {
		t.Fatal(err)
	}
	return reply
}

func requireRecordedReply(t *testing.T, reply permissionReply, tool string, uid int) {
	t.Helper()
	if reply.Error.Message != "" || reply.Result.IsError || len(reply.Result.Content) != 1 {
		t.Fatalf("want %s worker response, got %+v", tool, reply)
	}
	var record workerRecord
	if err := json.Unmarshal([]byte(reply.Result.Content[0].Text), &record); err != nil || record.Tool != tool || record.UID != uid {
		t.Fatalf("want %s worker with UID %d, got %+v", tool, uid, record)
	}
}
