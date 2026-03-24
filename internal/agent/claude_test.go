package agent

import (
	"strings"
	"testing"
)

func TestBuildToolDefinitions(t *testing.T) {
	tools := BuildToolDefinitions()
	if len(tools) == 0 {
		t.Fatal("expected at least 1 tool definition")
	}

	expected := []string{
		"analyze_requirement",
		"design_architecture",
		"generate_code",
		"generate_test",
		"validate_code",
		"generate_frontend",
		"preview_project",
		"export_project",
	}

	names := make(map[string]bool)
	for _, tool := range tools {
		names[tool.Name] = true
	}
	for _, name := range expected {
		if !names[name] {
			t.Errorf("missing tool definition: %s", name)
		}
	}
}

func TestBuildSystemPrompt(t *testing.T) {
	prompt := BuildSystemPrompt("generate_code", "## 规则\n- 不要拼接 SQL")
	if prompt == "" {
		t.Fatal("expected non-empty system prompt")
	}
	if !strings.Contains(prompt, "generate_code") {
		t.Error("expected prompt to contain step name")
	}
	if !strings.Contains(prompt, "不要拼接 SQL") {
		t.Error("expected prompt to contain skill rules")
	}
}
