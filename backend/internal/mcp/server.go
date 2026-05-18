// Package mcp implements a minimal Model Context Protocol server over stdio.
// Supports JSON-RPC 2.0 framed as one JSON object per line.
// Methods: initialize, tools/list, tools/call.
package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
)

type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	Handler     ToolHandler    `json:"-"`
}

type ToolHandler func(ctx context.Context, args map[string]any) (any, error)

type Server struct {
	logger *slog.Logger
	tools  map[string]Tool
	audit  AuditRecorder
}

type AuditRecorder interface {
	Record(ctx context.Context, toolName string, input map[string]any, status, outputSummary string)
}

type nopAudit struct{}

func (nopAudit) Record(_ context.Context, _ string, _ map[string]any, _, _ string) {}

func NewServer(logger *slog.Logger, audit AuditRecorder) *Server {
	if audit == nil {
		audit = nopAudit{}
	}
	return &Server{logger: logger, tools: map[string]Tool{}, audit: audit}
}

func (s *Server) Register(t Tool) {
	s.tools[t.Name] = t
}

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (s *Server) Serve(ctx context.Context, in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	buf := make([]byte, 0, 1<<20)
	scanner.Buffer(buf, 1<<24)
	enc := json.NewEncoder(out)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var req request
		if err := json.Unmarshal(line, &req); err != nil {
			s.write(enc, response{JSONRPC: "2.0", Error: &rpcError{Code: -32700, Message: "parse error"}})
			continue
		}
		resp := s.handle(ctx, &req)
		if resp == nil {
			continue
		}
		s.write(enc, *resp)
	}
	return scanner.Err()
}

func (s *Server) write(enc *json.Encoder, r response) {
	if err := enc.Encode(r); err != nil {
		s.logger.Error("mcp write error", "err", err)
	}
}

func (s *Server) handle(ctx context.Context, req *request) *response {
	if req.ID == nil {
		return nil
	}
	switch req.Method {
	case "initialize":
		return &response{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{
			"protocolVersion": "2024-11-05",
			"serverInfo":      map[string]string{"name": "airflowops-mcp", "version": "0.1.0"},
			"capabilities":    map[string]any{"tools": map[string]any{}},
		}}
	case "tools/list":
		out := make([]map[string]any, 0, len(s.tools))
		for _, t := range s.tools {
			out = append(out, map[string]any{
				"name":        t.Name,
				"description": t.Description,
				"inputSchema": t.InputSchema,
			})
		}
		return &response{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{"tools": out}}
	case "tools/call":
		return s.handleToolCall(ctx, req)
	default:
		return &response{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32601, Message: "method not found"}}
	}
}

type toolCallParams struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

func (s *Server) handleToolCall(ctx context.Context, req *request) *response {
	var p toolCallParams
	if err := json.Unmarshal(req.Params, &p); err != nil {
		return &response{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32602, Message: "invalid params"}}
	}
	t, ok := s.tools[p.Name]
	if !ok {
		s.audit.Record(ctx, p.Name, p.Arguments, "error", "tool not found")
		return &response{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32601, Message: "tool not found: " + p.Name}}
	}

	result, err := t.Handler(ctx, p.Arguments)
	if err != nil {
		s.audit.Record(ctx, p.Name, p.Arguments, "error", err.Error())
		return &response{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{
			"isError": true,
			"content": []map[string]any{{"type": "text", "text": err.Error()}},
		}}
	}

	text, _ := json.MarshalIndent(result, "", "  ")
	summary := string(text)
	if len(summary) > 500 {
		summary = summary[:500] + "…"
	}
	s.audit.Record(ctx, p.Name, p.Arguments, "ok", summary)

	return &response{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{
		"content": []map[string]any{{"type": "text", "text": string(text)}},
	}}
}

func StringArg(args map[string]any, key string) (string, error) {
	v, ok := args[key]
	if !ok {
		return "", fmt.Errorf("missing argument %q", key)
	}
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("argument %q must be a string", key)
	}
	return s, nil
}

func IntArg(args map[string]any, key string, def int) int {
	v, ok := args[key]
	if !ok {
		return def
	}
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	}
	return def
}

func MapArg(args map[string]any, key string) map[string]any {
	v, ok := args[key]
	if !ok {
		return nil
	}
	m, _ := v.(map[string]any)
	return m
}
