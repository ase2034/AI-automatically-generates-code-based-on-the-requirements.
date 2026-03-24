package skill

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseSkillFile(t *testing.T) {
	dir := t.TempDir()
	content := `name: test-skill
trigger: generate_code
rules:
  - id: rule-1
    severity: error
    description: "test rule"
    value: 10
output_format:
  - filename: "path"
  - code: "source"
`
	path := filepath.Join(dir, "test.yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("failed to write yaml: %v", err)
	}

	s, err := ParseFile(path)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	if s.Name != "test-skill" {
		t.Errorf("expected test-skill, got %s", s.Name)
	}
	if s.Trigger != "generate_code" {
		t.Errorf("expected generate_code, got %s", s.Trigger)
	}
	if len(s.Rules) != 1 {
		t.Fatalf("expected 1 rule, got %d", len(s.Rules))
	}
	if s.Rules[0].ID != "rule-1" {
		t.Errorf("expected rule-1, got %s", s.Rules[0].ID)
	}
	if s.Rules[0].Value != 10 {
		t.Errorf("expected value 10, got %d", s.Rules[0].Value)
	}
	if len(s.OutputFormat) != 2 {
		t.Errorf("expected 2 output format fields, got %d", len(s.OutputFormat))
	}
}

func TestParseSkillFileInvalidYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(path, []byte("not: [valid yaml"), 0o644); err != nil {
		t.Fatalf("failed to write yaml: %v", err)
	}

	if _, err := ParseFile(path); err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}
