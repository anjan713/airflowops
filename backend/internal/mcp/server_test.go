package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"strings"
	"testing"
)

func newTestServer() *Server {
	s := NewServer(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	s.Register(Tool{
		Name:        "echo",
		Description: "echo back the message argument",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"message": map[string]any{"type": "string"},
			},
			"required": []string{"message"},
		},
		Handler: func(_ context.Context, args map[string]any) (any, error) {
			msg, err := StringArg(args, "message")
			if err != nil {
				return nil, err
			}
			return map[string]string{"echoed": msg}, nil
		},
	})
	return s
}

func roundtrip(t *testing.T, s *Server, line string) map[string]any {
	t.Helper()
	in := strings.NewReader(line + "\n")
	var out bytes.Buffer
	if err := s.Serve(context.Background(), in, &out); err != nil {
		t.Fatalf("serve: %v", err)
	}
	var resp map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(out.Bytes()), &resp); err != nil {
		t.Fatalf("unmarshal resp %q: %v", out.String(), err)
	}
	return resp
}

func TestInitialize(t *testing.T) {
	s := newTestServer()
	resp := roundtrip(t, s, `{"jsonrpc":"2.0","id":1,"method":"initialize"}`)
	res, _ := resp["result"].(map[string]any)
	if res["protocolVersion"] == nil {
		t.Fatalf("missing protocolVersion: %+v", resp)
	}
}

func TestToolsListAndCall(t *testing.T) {
	s := newTestServer()

	list := roundtrip(t, s, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	res, _ := list["result"].(map[string]any)
	tools, _ := res["tools"].([]any)
	if len(tools) != 1 {
		t.Fatalf("expected 1 tool, got %d", len(tools))
	}

	call := roundtrip(t, s, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"echo","arguments":{"message":"hi"}}}`)
	cres, _ := call["result"].(map[string]any)
	content, _ := cres["content"].([]any)
	if len(content) == 0 {
		t.Fatalf("missing content: %+v", call)
	}
	first, _ := content[0].(map[string]any)
	text, _ := first["text"].(string)
	if !strings.Contains(text, "hi") {
		t.Fatalf("expected echoed message, got %q", text)
	}
}

func TestUnknownTool(t *testing.T) {
	s := newTestServer()
	resp := roundtrip(t, s, `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"nope","arguments":{}}}`)
	if _, ok := resp["error"]; !ok {
		t.Fatalf("expected error for unknown tool, got %+v", resp)
	}
}
