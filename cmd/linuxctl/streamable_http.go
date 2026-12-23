package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/nucleusv/linux-mcp-daemon/internal/version"
)

const (
	streamHTTPVersion = "2025-06-18"
	maxRPCReplyBytes  = 64 << 20
)

type streamHTTP struct {
	client         *http.Client
	endpoint       string
	token          string
	protocol       string
	sessionID      string
	initialization JSONRPCResponse
}

// streamClient is present only after a successful Streamable HTTP handshake.
var streamClient *streamHTTP

func connectStreamHTTP(endpoint, token string) error {
	client, err := httpClient()
	if err != nil {
		return err
	}
	stream := &streamHTTP{client: client, endpoint: endpoint, token: token}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := stream.initialize(ctx, nextID()); err != nil {
		return err
	}
	streamClient = stream
	return nil
}

func (s *streamHTTP) initialize(ctx context.Context, id string) error {
	msg := JSONRPCRequest{JSONRPC: "2.0", ID: id, Method: "initialize", Params: initializeParams(streamHTTPVersion)}
	reply, headers, err := s.post(ctx, msg)
	if err != nil {
		return err
	}
	if reply.Error != nil {
		return fmt.Errorf("initialize failed: %s (code %d)", reply.Error.Message, reply.Error.Code)
	}
	var negotiated struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	if json.Unmarshal(reply.Result, &negotiated) != nil {
		return errors.New("mcpd returned an invalid initialize result")
	}
	switch negotiated.ProtocolVersion {
	case streamHTTPVersion, "2025-03-26":
		s.protocol = negotiated.ProtocolVersion
	default:
		return fmt.Errorf("unsupported mcpd protocol version %q", negotiated.ProtocolVersion)
	}
	s.sessionID = headers.Get("Mcp-Session-Id")
	if _, _, err := s.post(ctx, JSONRPCRequest{JSONRPC: "2.0", Method: "notifications/initialized"}); err != nil {
		return err
	}
	s.initialization = reply
	return nil
}

func initializeParams(protocol string) map[string]interface{} {
	return map[string]interface{}{
		"protocolVersion": protocol,
		"capabilities":    map[string]interface{}{},
		"clientInfo":      map[string]interface{}{"name": "linuxctl", "version": version.Version},
	}
}

func (s *streamHTTP) call(msg JSONRPCRequest, timeout time.Duration) (JSONRPCResponse, error) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	return s.callContext(ctx, msg)
}

func (s *streamHTTP) callContext(ctx context.Context, msg JSONRPCRequest) (JSONRPCResponse, error) {
	reply, _, err := s.post(ctx, msg)
	if err != nil && ctx.Err() != nil && msg.ID != "" {
		// Disconnecting alone does not cancel an MCP request. Ask the server
		// to cancel, if supported, without ever resending the request itself.
		cancelCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		_, _, _ = s.post(cancelCtx, JSONRPCRequest{
			JSONRPC: "2.0", Method: "notifications/cancelled",
			Params: map[string]string{"requestId": msg.ID, "reason": ctx.Err().Error()},
		})
		return JSONRPCResponse{}, fmt.Errorf("waiting for %s stopped: %w; the request may already have run", msg.Method, ctx.Err())
	}
	return reply, err
}

func (s *streamHTTP) post(ctx context.Context, msg JSONRPCRequest) (JSONRPCResponse, http.Header, error) {
	body, err := json.Marshal(msg)
	if err != nil {
		return JSONRPCResponse{}, nil, fmt.Errorf("encode %s request: %w", msg.Method, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, bytes.NewReader(body))
	if err != nil {
		return JSONRPCResponse{}, nil, fmt.Errorf("create %s request: %w", msg.Method, err)
	}
	req.Header.Set("Authorization", "Bearer "+s.token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if s.protocol != "" {
		req.Header.Set("MCP-Protocol-Version", s.protocol)
	}
	if s.sessionID != "" {
		req.Header.Set("Mcp-Session-Id", s.sessionID)
	}

	resp, err := submitRPC(s.client, req)
	if err != nil {
		return JSONRPCResponse{}, nil, fmt.Errorf("POST %s via Streamable HTTP did not complete: %w%s", msg.Method, err, tlsHint(err))
	}
	defer resp.Body.Close()
	if msg.ID == "" && resp.StatusCode == http.StatusAccepted {
		return JSONRPCResponse{}, resp.Header, nil
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return JSONRPCResponse{}, nil, fmt.Errorf("POST %s via Streamable HTTP (HTTP %d): %s", msg.Method, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	if msg.ID == "" {
		return JSONRPCResponse{}, nil, fmt.Errorf("POST %s via Streamable HTTP: expected HTTP 202", msg.Method)
	}

	reply, err := readStreamHTTPReply(resp, msg.ID)
	if err != nil {
		return JSONRPCResponse{}, nil, fmt.Errorf("read %s response via Streamable HTTP: %w; the request may already have run", msg.Method, err)
	}
	return reply, resp.Header, nil
}

func readStreamHTTPReply(resp *http.Response, id string) (JSONRPCResponse, error) {
	contentType := resp.Header.Get("Content-Type")
	mediaType, _, _ := mime.ParseMediaType(contentType)
	switch mediaType {
	case "text/event-stream":
		return readRPCEvents(resp.Body, id)
	case "application/json":
		body, err := io.ReadAll(io.LimitReader(resp.Body, maxRPCReplyBytes+1))
		if err != nil {
			return JSONRPCResponse{}, err
		}
		if len(body) > maxRPCReplyBytes {
			return JSONRPCResponse{}, errors.New("JSON-RPC response exceeds 64 MiB")
		}
		reply, matches, err := decodeRPCReply(body, id)
		if err == nil && !matches {
			err = errors.New("JSON-RPC response does not match the request ID")
		}
		return reply, err
	default:
		return JSONRPCResponse{}, fmt.Errorf("unexpected response Content-Type %q", contentType)
	}
}

func readRPCEvents(reader io.Reader, id string) (JSONRPCResponse, error) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 4096), maxRPCReplyBytes)
	var data bytes.Buffer
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			if data.Len() == 0 {
				continue
			}
			reply, matches, err := decodeRPCReply(data.Bytes(), id)
			if matches || err != nil {
				return reply, err
			}
			data.Reset()
			continue
		}
		value, ok := bytes.CutPrefix(line, []byte("data:"))
		if !ok {
			continue // event metadata and keepalive comments
		}
		value = bytes.TrimPrefix(value, []byte(" "))
		if data.Len()+len(value)+1 > maxRPCReplyBytes {
			return JSONRPCResponse{}, errors.New("JSON-RPC event exceeds 64 MiB")
		}
		data.Write(value)
		data.WriteByte('\n')
	}
	if err := scanner.Err(); err != nil {
		return JSONRPCResponse{}, err
	}
	return JSONRPCResponse{}, errors.New("mcpd closed the response stream before answering")
}

func decodeRPCReply(body []byte, id string) (JSONRPCResponse, bool, error) {
	var message struct {
		JSONRPCResponse
		ID     json.RawMessage `json:"id"`
		Method string          `json:"method"`
	}
	if err := json.Unmarshal(body, &message); err != nil {
		return JSONRPCResponse{}, false, fmt.Errorf("invalid JSON-RPC response: %w", err)
	}
	var responseID string
	if message.Method != "" || json.Unmarshal(message.ID, &responseID) != nil || responseID != id {
		return JSONRPCResponse{}, false, nil // an unrelated message in an SSE stream
	}
	if message.JSONRPC != "2.0" || (message.Result == nil) == (message.Error == nil) {
		return JSONRPCResponse{}, false, errors.New("invalid JSON-RPC response envelope")
	}
	message.JSONRPCResponse.ID = responseID
	return message.JSONRPCResponse, true, nil
}
