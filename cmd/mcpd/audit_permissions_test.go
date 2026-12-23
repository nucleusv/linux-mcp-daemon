package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/nucleusv/linux-mcp-daemon/internal/config"
	"github.com/nucleusv/linux-mcp-daemon/internal/rpc"
)

func TestPermissionAuditResources(t *testing.T) {
	account, _ := setupPermissionRecorder(t)
	if account == "" {
		return
	}
	const statusURI, rulesURI = "security://audit/status", "security://audit/rules"
	for _, tc := range []struct {
		name, uri, grant, worker string
	}{
		{name: "status without grant", uri: statusURI},
		{name: "rules require their own grant", uri: rulesURI, grant: statusURI},
		{name: "status requires its own grant", uri: statusURI, grant: rulesURI},
		{name: "scheme grant cannot read rules", uri: rulesURI, grant: "security://"},
		{name: "granted status", uri: statusURI, grant: statusURI, worker: "read_audit_status"},
		{name: "granted rules", uri: rulesURI, grant: rulesURI, worker: "read_audit_rules"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			grants := map[string][]string{}
			if tc.grant != "" {
				grants[tc.grant] = []string{"*"}
			}
			h := permissionHandler(&config.SudoConfig{Users: map[string]config.UserSudo{
				account: {Privileged: config.PrivilegedConfig{Resources: grants}},
			}})
			if tc.worker == "" {
				h.ResourceCache.Set(tc.uri, `{"must_remain_private":true}`, "application/json", time.Minute)
			}
			params, err := json.Marshal(map[string]string{"uri": tc.uri})
			if err != nil {
				t.Fatal(err)
			}
			var response rpc.JSONRPCResponse
			h.HandleResourcesRead(&rpc.Session{User: account}, rpc.JSONRPCRequest{Params: params}, &response)
			if tc.worker == "" || os.Geteuid() != 0 {
				reason := "requires an explicit resources grant"
				if tc.worker != "" {
					reason = "cannot start a worker"
				}
				if response.Result != nil || response.Error == nil || !strings.Contains(fmt.Sprint(response.Error), reason) {
					t.Fatalf("want denial containing %q, got %+v", reason, response)
				}
				return
			}
			if response.Error != nil {
				t.Fatal(response.Error)
			}
			contents := response.Result.(map[string]any)["contents"].([]any)
			item := contents[0].(map[string]any)
			var record workerRecord
			if err := json.Unmarshal([]byte(item["text"].(string)), &record); err != nil ||
				item["uri"] != tc.uri || item["mimeType"] != "application/json" || record.Tool != tc.worker || record.UID != 0 {
				t.Fatalf("wrong worker or response: %+v, %+v, %v", item, record, err)
			}
		})
	}
}
