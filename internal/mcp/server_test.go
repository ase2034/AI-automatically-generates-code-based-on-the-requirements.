package mcp

import (
	"context"
	"testing"
)

func TestServerRegisterAndCall(t *testing.T) {
	s := NewServer()
	s.Register("echo", "回显输入", func(ctx context.Context, input map[string]any) (any, error) {
		return input, nil
	})

	if len(s.Tools()) != 1 {
		t.Fatalf("expected 1 tool, got %d", len(s.Tools()))
	}

	result, err := s.Call(context.Background(), "echo", map[string]any{"msg": "hello"})
	if err != nil {
		t.Fatalf("Call failed: %v", err)
	}
	m, ok := result.(map[string]any)
	if !ok {
		t.Fatal("expected map result")
	}
	if m["msg"] != "hello" {
		t.Errorf("expected hello, got %v", m["msg"])
	}
}

func TestServerCallUnknownTool(t *testing.T) {
	s := NewServer()
	if _, err := s.Call(context.Background(), "unknown", nil); err == nil {
		t.Fatal("expected error for unknown tool")
	}
}
