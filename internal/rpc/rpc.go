package rpc

import (
	"encoding/json"

	"github.com/nucleusv/linux-mcp-daemon/internal/logging"
	"github.com/nucleusv/linux-mcp-daemon/internal/version"
)

func (h *RPCHandler) ProcessJSONRPC(session *Session, req JSONRPCRequest) {
	if req.ID == nil {
		return
	}
	resp := h.DispatchJSONRPC(session, req, "2024-11-05")
	select {
	case session.Event <- resp:
	case <-session.Done:
	}
}

// DispatchJSONRPC executes one request and returns its encoded response.
// The transport handles notifications and delivers the reply.
func (h *RPCHandler) DispatchJSONRPC(session *Session, req JSONRPCRequest, protocolVersion string) string {
	resp := JSONRPCResponse{JSONRPC: "2.0", ID: req.ID}

	switch req.Method {
	case "initialize":
		h.handleInitialize(&resp, protocolVersion)
	case "ping":
		resp.Result = map[string]interface{}{}
	case "resources/list":
		h.HandleResourcesList(&resp)
	case "resources/templates/list":
		h.HandleResourcesTemplatesList(&resp)
	case "resources/read":
		h.HandleResourcesRead(session, req, &resp)
	case "tools/list":
		h.HandleToolsList(session, &resp)
	case "tools/call":
		h.HandleToolsCall(session, req, &resp)
	default:
		resp.Error = map[string]interface{}{"code": -32601, "message": "Method not found"}
	}
	respBytes, _ := json.Marshal(resp)
	// Size only: response bodies are tool output - file contents read as
	// root, process environments, journal lines - and the daemon's own log
	// is readable by anyone in the adm/systemd-journal groups.
	logging.Debug("JSON-RPC response", "method", req.Method, "id", req.ID, "bytes", len(respBytes), "error", resp.Error != nil)
	return string(respBytes)
}

func (h *RPCHandler) handleInitialize(resp *JSONRPCResponse, protocolVersion string) {
	resp.Result = map[string]interface{}{
		"protocolVersion": protocolVersion,
		"capabilities": map[string]interface{}{
			"tools":     map[string]interface{}{},
			"resources": map[string]interface{}{},
		},
		"serverInfo": map[string]interface{}{
			"name":    "linux-mcp-daemon",
			"version": version.Version,
		},
	}
}
