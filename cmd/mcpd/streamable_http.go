package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/nucleusv/linux-mcp-daemon/internal/rpc"
)

const (
	streamableProtocol  = "2025-06-18"
	initialHTTPProtocol = "2025-03-26"
	maxMCPRequestBytes  = 64 << 20
)

func handleStreamableHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	// This endpoint serves native clients. A browser origin is never trusted.
	if len(r.Header.Values("Origin")) != 0 {
		http.Error(w, "Browser origins are not allowed", http.StatusForbidden)
		return
	}
	username, ok := userFromContext(r.Context())
	if !ok {
		w.Header().Set("WWW-Authenticate", "Bearer")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	protocol := r.Header.Get("MCP-Protocol-Version")
	switch protocol {
	case "":
		protocol = initialHTTPProtocol
	case initialHTTPProtocol, streamableProtocol:
	default:
		http.Error(w, "Unsupported MCP-Protocol-Version", http.StatusBadRequest)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	if !limiterManager.Load().Allow(username) {
		http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
		return
	}
	if mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mediaType != "application/json" {
		http.Error(w, "Expected application/json", http.StatusUnsupportedMediaType)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxMCPRequestBytes))
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		http.Error(w, "MCP message too large", http.StatusRequestEntityTooLarge)
		return
	case err != nil || !utf8.Valid(body) || !json.Valid(body):
		http.Error(w, "Invalid JSON-RPC message", http.StatusBadRequest)
		return
	}

	var message struct {
		JSONRPC string          `json:"jsonrpc"`
		Method  string          `json:"method"`
		ID      json.RawMessage `json:"id"`
		Params  json.RawMessage `json:"params"`
		Result  json.RawMessage `json:"result"`
		Error   json.RawMessage `json:"error"`
	}
	if json.Unmarshal(body, &message) != nil || message.JSONRPC != "2.0" ||
		(len(message.ID) != 0 && !validMCPID(message.ID)) {
		http.Error(w, "Invalid JSON-RPC message", http.StatusBadRequest)
		return
	}
	if message.Method == "" {
		if len(message.ID) == 0 || (message.Result == nil) == (message.Error == nil) {
			http.Error(w, "Invalid JSON-RPC response", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusAccepted)
		return
	}
	if message.Result != nil || message.Error != nil {
		http.Error(w, "Invalid JSON-RPC request", http.StatusBadRequest)
		return
	}
	if len(message.ID) == 0 {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	if message.Method == "initialize" {
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		if json.Unmarshal(message.Params, &params) != nil || params.ProtocolVersion == "" {
			http.Error(w, "Missing initialize protocolVersion", http.StatusBadRequest)
			return
		}
		protocol = streamableProtocol
		if params.ProtocolVersion == initialHTTPProtocol {
			protocol = initialHTTPProtocol
		}
	}

	contentType := mcpResponseType(r.Header.Values("Accept"))
	if contentType == "" {
		http.Error(w, "Accept must allow application/json or text/event-stream", http.StatusNotAcceptable)
		return
	}
	w.Header().Set("Content-Type", contentType)
	if contentType == "text/event-stream" {
		// Open the request's own stream before a potentially long tool call.
		w.WriteHeader(http.StatusOK)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
	}

	reply := rpcHandler.DispatchJSONRPC(&rpc.Session{User: username, ID: "mcp-http"}, rpc.JSONRPCRequest{
		JSONRPC: message.JSONRPC,
		ID:      message.ID,
		Method:  message.Method,
		Params:  message.Params,
	}, protocol)
	if contentType == "text/event-stream" {
		fmt.Fprintf(w, "event: message\ndata: %s\n\n", reply)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		return
	}
	io.WriteString(w, reply)
}

func validMCPID(raw json.RawMessage) bool {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var id any
	if decoder.Decode(&id) != nil {
		return false
	}
	switch value := id.(type) {
	case string:
		return true
	case json.Number:
		return !strings.ContainsAny(value.String(), ".eE")
	default:
		return false
	}
}

func mcpResponseType(accept []string) string {
	var jsonQuality, sseQuality float64
	for _, field := range accept {
		for _, value := range strings.Split(field, ",") {
			mediaType, params, err := mime.ParseMediaType(strings.TrimSpace(value))
			if err != nil {
				continue
			}
			quality := 1.0
			if q, ok := params["q"]; ok {
				quality, err = strconv.ParseFloat(q, 64)
				if err != nil || !(quality > 0 && quality <= 1) {
					continue
				}
			}
			switch mediaType {
			case "application/json":
				jsonQuality = max(jsonQuality, quality)
			case "text/event-stream":
				sseQuality = max(sseQuality, quality)
			}
		}
	}
	if sseQuality > jsonQuality {
		return "text/event-stream"
	}
	if jsonQuality > 0 {
		return "application/json"
	}
	return ""
}
