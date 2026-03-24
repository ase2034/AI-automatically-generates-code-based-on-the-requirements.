package agent

import (
	"context"
	"fmt"
	"testing"
)

func TestDefaultPipeline(t *testing.T) {
	steps := DefaultPipeline()
	if len(steps) != 8 {
		t.Errorf("expected 8 steps, got %d", len(steps))
	}
	for _, step := range steps {
		if step.Status != StepPending {
			t.Errorf("step %s should be pending, got %s", step.Name, step.Status)
		}
	}
}

type MockToolExecutor struct {
	results map[string]string
	callLog []string
}

func (m *MockToolExecutor) Execute(ctx context.Context, tool, input string) (string, error) {
	m.callLog = append(m.callLog, tool)
	if result, ok := m.results[tool]; ok {
		return result, nil
	}
	return `{"status":"ok"}`, nil
}

func TestEngineRunHappyPath(t *testing.T) {
	mock := &MockToolExecutor{
		results: map[string]string{
			"analyze_requirement": `{"entities":["User"]}`,
			"design_architecture": `{"layers":["handler","service"]}`,
			"generate_code":       `{"files":{"main.go":"package main"}}`,
			"generate_test":       `{"files":{"main_test.go":"package main"}}`,
			"validate_code":       `{"ok":true}`,
			"generate_frontend":   `{"files":{"App.tsx":"export default App"}}`,
			"preview_project":     `{"tree":"├── main.go"}`,
			"export_project":      `{"url":"/download/123.zip"}`,
		},
	}

	var events []StepEvent
	engine := NewEngine(mock, func(e StepEvent) { events = append(events, e) }, 3)
	if err := engine.Run(context.Background(), "构建用户管理系统"); err != nil {
		t.Fatalf("Engine.Run failed: %v", err)
	}

	for _, step := range engine.Steps() {
		if step.Status != StepCompleted {
			t.Errorf("step %s not completed, status: %s", step.Name, step.Status)
		}
	}
	if len(events) == 0 {
		t.Error("expected step events")
	}
}

type FailThenSucceedExecutor struct {
	validateCalls int
	failCount     int
}

func (f *FailThenSucceedExecutor) Execute(ctx context.Context, tool, input string) (string, error) {
	if tool == "validate_code" {
		f.validateCalls++
		if f.validateCalls <= f.failCount {
			return `{"ok":false,"errors":["syntax error"]}`, fmt.Errorf("validation failed")
		}
		return `{"ok":true}`, nil
	}
	return `{"status":"ok"}`, nil
}

func TestEngineRunRetryOnValidateFailure(t *testing.T) {
	executor := &FailThenSucceedExecutor{failCount: 2}
	engine := NewEngine(executor, func(e StepEvent) {}, 3)
	if err := engine.Run(context.Background(), "test"); err != nil {
		t.Fatalf("expected success after retry, got: %v", err)
	}
	if executor.validateCalls != 3 {
		t.Errorf("expected 3 validate calls, got %d", executor.validateCalls)
	}
}

func TestEngineRunMaxRetriesExceeded(t *testing.T) {
	executor := &FailThenSucceedExecutor{failCount: 10}
	engine := NewEngine(executor, func(e StepEvent) {}, 3)
	if err := engine.Run(context.Background(), "test"); err == nil {
		t.Fatal("expected error when max retries exceeded")
	}
}
