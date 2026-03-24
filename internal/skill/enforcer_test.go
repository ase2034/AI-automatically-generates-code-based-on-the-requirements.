package skill

import "testing"

func TestEnforcerCheckMaxFunctionLines(t *testing.T) {
	e := NewEnforcer()
	rules := []Rule{
		{ID: "max-function-lines", Severity: "warn", Value: 3},
	}

	shortCode := `package main

func hello() {
	fmt.Println("hi")
}
`
	violations := e.Check(shortCode, rules)
	if len(violations) != 0 {
		t.Errorf("expected 0 violations for short func, got %d", len(violations))
	}

	longCode := `package main

func hello() {
	a := 1
	b := 2
	c := 3
	d := 4
}
`
	violations = e.Check(longCode, rules)
	if len(violations) == 0 {
		t.Error("expected violations for long func")
	}
}

func TestEnforcerCheckNoSQLConcat(t *testing.T) {
	e := NewEnforcer()
	rules := []Rule{
		{ID: "no-sql-concat", Severity: "error"},
	}

	safeCode := `package main

func query() {
	db.Query("SELECT * FROM users WHERE id = ?", id)
}
`
	violations := e.Check(safeCode, rules)
	if len(violations) != 0 {
		t.Errorf("expected 0 violations, got %d", len(violations))
	}

	unsafeCode := `package main

func query() {
	db.Query("SELECT * FROM users WHERE id = " + id)
}
`
	violations = e.Check(unsafeCode, rules)
	if len(violations) == 0 {
		t.Error("expected violations for SQL concat")
	}
}
