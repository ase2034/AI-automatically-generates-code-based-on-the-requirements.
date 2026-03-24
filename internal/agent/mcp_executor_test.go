package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/goforge/goforge/internal/mcp"
	"github.com/goforge/goforge/internal/mcp/handlers"
	"github.com/goforge/goforge/internal/sandbox"
	"github.com/goforge/goforge/internal/skill"
)

func TestMCPExecutorRunWithSandboxValidation(t *testing.T) {
	server := mcp.NewServer()
	mcp.RegisterAllTools(server, &mcp.ToolDeps{
		Analyze:   (&handlers.AnalyzeHandler{}).Handle,
		Architect: (&handlers.ArchitectHandler{}).Handle,
		Codegen:   (&handlers.CodegenHandler{}).Handle,
		Testgen:   (&handlers.TestgenHandler{}).Handle,
		Validate:  (&handlers.ValidateHandler{Sandbox: sandbox.NewRunner(10 * time.Second)}).Handle,
		Frontend:  (&handlers.FrontendHandler{}).Handle,
		Preview:   (&handlers.PreviewHandler{}).Handle,
		Export:    (&handlers.ExportHandler{}).Handle,
	})

	executor := NewMCPExecutor(server, nil)
	engine := NewEngine(executor, func(event StepEvent) {}, 2)
	if err := engine.Run(context.Background(), "构建一个用户管理系统，提供 GET /users 和 POST /users"); err != nil {
		t.Fatalf("engine run failed: %v", err)
	}

	steps := engine.Steps()
	if len(steps) != 8 {
		t.Fatalf("expected 8 steps, got %d", len(steps))
	}
	if steps[stepValidateCode].Status != StepCompleted {
		t.Fatalf("validate step should complete, got %s", steps[stepValidateCode].Status)
	}
	if steps[stepGenerateCode].Output == "" {
		t.Fatal("expected code generation output")
	}
}

type retryingCodegenHandler struct {
	attempts int
}

func (h *retryingCodegenHandler) Handle(ctx context.Context, input map[string]any) (any, error) {
	h.attempts++
	code := `package main

func main() {}
`
	if h.attempts == 1 {
		code = `package main

// TODO: remove placeholder
func main() {}
`
	}

	return map[string]any{
		"files": map[string]string{
			"go.mod":  "module generated/project\n\ngo 1.22\n",
			"main.go": code,
		},
	}, nil
}

func TestMCPExecutorValidationRetriesOnEnforcerViolation(t *testing.T) {
	registry := skill.NewRegistry()
	registry.Register(&skill.Skill{
		Name:    "code-reviewer",
		Trigger: "validate_code",
		Rules: []skill.Rule{
			{ID: "no-todo-placeholder", Severity: "error", Description: "no todo"},
		},
	})

	codegen := &retryingCodegenHandler{}
	server := mcp.NewServer()
	mcp.RegisterAllTools(server, &mcp.ToolDeps{
		Analyze:   (&handlers.AnalyzeHandler{}).Handle,
		Architect: (&handlers.ArchitectHandler{}).Handle,
		Codegen:   codegen.Handle,
		Testgen: func(ctx context.Context, input map[string]any) (any, error) {
			var bundle map[string]any
			if err := json.Unmarshal([]byte(fmt.Sprintf("%v", input["input"])), &bundle); err != nil {
				return input, nil
			}
			return bundle, nil
		},
		Validate: (&handlers.ValidateHandler{Sandbox: sandbox.NewRunner(10 * time.Second)}).Handle,
		Frontend: func(ctx context.Context, input map[string]any) (any, error) {
			var bundle map[string]any
			if err := json.Unmarshal([]byte(fmt.Sprintf("%v", input["input"])), &bundle); err != nil {
				return input, nil
			}
			return bundle, nil
		},
		Preview: (&handlers.PreviewHandler{}).Handle,
		Export:  (&handlers.ExportHandler{}).Handle,
	})

	executor := NewMCPExecutor(server, registry)
	engine := NewEngine(executor, func(event StepEvent) {}, 2)
	engine.SetRuleProvider(registry)
	if err := engine.Run(context.Background(), "test"); err != nil {
		t.Fatalf("expected retry to recover, got: %v", err)
	}
	if codegen.attempts < 2 {
		t.Fatalf("expected codegen retry, got %d attempts", codegen.attempts)
	}
}
