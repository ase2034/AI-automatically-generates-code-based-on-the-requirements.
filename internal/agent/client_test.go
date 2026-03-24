package agent

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestClaudeClientExecute(t *testing.T) {
	client := NewClaudeClient("https://example.test", "test-key")
	client.httpClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			body, err := json.Marshal(map[string]any{
				"id":   "msg_123",
				"type": "message",
				"role": "assistant",
				"content": []map[string]any{
					{"type": "text", "text": `{"entities":["User","Order"],"apis":["/users","/orders"]}`},
				},
				"stop_reason": "end_turn",
			})
			if err != nil {
				return nil, err
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(string(body))),
			}, nil
		}),
	}

	result, err := client.Execute(context.Background(), "analyze_requirement", "构建用户订单系统")
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	if !strings.Contains(result, "User") {
		t.Errorf("expected result to contain User, got: %s", result)
	}
}

func TestClaudeClientExecuteWithSkillRules(t *testing.T) {
	var receivedBody map[string]any

	client := NewClaudeClient("https://example.test", "test-key")
	client.httpClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if err := json.NewDecoder(r.Body).Decode(&receivedBody); err != nil {
				return nil, err
			}
			body, err := json.Marshal(map[string]any{
				"id":   "msg_456",
				"type": "message",
				"role": "assistant",
				"content": []map[string]any{
					{"type": "text", "text": `{"code":"package main"}`},
				},
				"stop_reason": "end_turn",
			})
			if err != nil {
				return nil, err
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(string(body))),
			}, nil
		}),
	}

	if _, err := client.ExecuteWithRules(context.Background(), "generate_code", "{}", "## 规则\n禁止 SQL 拼接"); err != nil {
		t.Fatalf("ExecuteWithRules failed: %v", err)
	}

	system, _ := receivedBody["system"].(string)
	if !strings.Contains(system, "禁止 SQL 拼接") {
		t.Error("expected system prompt to contain skill rules")
	}
}

func TestClaudeClientStreamCallback(t *testing.T) {
	client := NewClaudeClient("https://example.test", "test-key")
	client.httpClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			body, err := json.Marshal(map[string]any{
				"id":   "msg_789",
				"type": "message",
				"role": "assistant",
				"content": []map[string]any{
					{"type": "text", "text": "hello "},
					{"type": "text", "text": "world"},
				},
				"stop_reason": "end_turn",
			})
			if err != nil {
				return nil, err
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(string(body))),
			}, nil
		}),
	}

	var tokens []string
	client.OnToken = func(token string) {
		tokens = append(tokens, token)
	}

	result, err := client.Execute(context.Background(), "analyze_requirement", "test")
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	if result != "hello world" {
		t.Fatalf("unexpected result: %s", result)
	}
	if len(tokens) != 2 {
		t.Fatalf("expected 2 callbacks, got %d", len(tokens))
	}
}
