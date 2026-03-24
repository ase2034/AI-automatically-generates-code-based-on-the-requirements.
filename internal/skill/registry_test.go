package skill

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRegistryLoadDir(t *testing.T) {
	dir := t.TempDir()
	yaml1 := `name: skill-a
trigger: generate_code
rules:
  - id: r1
    severity: error
    description: "rule 1"
`
	yaml2 := `name: skill-b
trigger: generate_test
rules:
  - id: r2
    severity: warn
    description: "rule 2"
`
	if err := os.WriteFile(filepath.Join(dir, "a.yaml"), []byte(yaml1), 0o644); err != nil {
		t.Fatalf("failed to write skill: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.yaml"), []byte(yaml2), 0o644); err != nil {
		t.Fatalf("failed to write skill: %v", err)
	}

	r := NewRegistry()
	if err := r.LoadDir(dir); err != nil {
		t.Fatalf("LoadDir failed: %v", err)
	}
	if r.Count() != 2 {
		t.Errorf("expected 2 skills, got %d", r.Count())
	}
}

func TestRegistryFindByTrigger(t *testing.T) {
	r := NewRegistry()
	r.Register(&Skill{Name: "s1", Trigger: "generate_code", Rules: []Rule{{ID: "r1", Severity: "error"}}})
	r.Register(&Skill{Name: "s2", Trigger: "generate_code", Rules: []Rule{{ID: "r2", Severity: "warn"}}})
	r.Register(&Skill{Name: "s3", Trigger: "generate_test", Rules: []Rule{{ID: "r3", Severity: "error"}}})

	matched := r.FindByTrigger("generate_code")
	if len(matched) != 2 {
		t.Errorf("expected 2 matched skills, got %d", len(matched))
	}

	matched = r.FindByTrigger("unknown")
	if len(matched) != 0 {
		t.Errorf("expected 0 matched skills, got %d", len(matched))
	}
}

func TestRegistryToPrompt(t *testing.T) {
	r := NewRegistry()
	r.Register(&Skill{
		Name:    "s1",
		Trigger: "generate_code",
		Rules: []Rule{
			{ID: "no-sql-concat", Severity: "error", Description: "no sql concat"},
			{ID: "max-lines", Severity: "warn", Description: "max 50 lines", Value: 50},
		},
	})

	prompt := r.ToPrompt("generate_code")
	if prompt == "" {
		t.Fatal("expected non-empty prompt")
	}
	if !strings.Contains(prompt, "no sql concat") {
		t.Error("expected prompt to contain rule description")
	}
}
