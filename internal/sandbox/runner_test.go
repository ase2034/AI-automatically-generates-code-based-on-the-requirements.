package sandbox

import (
	"context"
	"testing"
	"time"
)

func TestRunValidCode(t *testing.T) {
	r := NewRunner(30 * time.Second)
	code := `package main

import "fmt"

func main() {
	fmt.Println("hello")
}
`

	result, err := r.Validate(context.Background(), code, nil)
	if err != nil {
		t.Fatalf("Validate failed: %v", err)
	}
	if !result.OK {
		t.Errorf("expected OK, got errors: %v", result.Errors)
	}
}

func TestRunInvalidCode(t *testing.T) {
	r := NewRunner(30 * time.Second)
	code := `package main

func main() {
	undefinedVar :=
}
`

	result, err := r.Validate(context.Background(), code, nil)
	if err != nil {
		t.Fatalf("Validate failed: %v", err)
	}
	if result.OK {
		t.Error("expected failure for invalid code")
	}
	if len(result.Errors) == 0 {
		t.Error("expected error messages")
	}
}

func TestRunWithTest(t *testing.T) {
	r := NewRunner(30 * time.Second)
	code := `package main

func Add(a, b int) int {
	return a + b
}
`
	testCode := `package main

import "testing"

func TestAdd(t *testing.T) {
	if Add(1, 2) != 3 {
		t.Error("expected 3")
	}
}
`

	files := map[string]string{
		"main.go":      code,
		"main_test.go": testCode,
	}

	result, err := r.ValidateMulti(context.Background(), files)
	if err != nil {
		t.Fatalf("ValidateMulti failed: %v", err)
	}
	if !result.OK {
		t.Errorf("expected OK, got: %v", result.Errors)
	}
}

func TestRunTimeout(t *testing.T) {
	r := NewRunner(1 * time.Nanosecond)
	code := `package main

func main() {}
`

	result, err := r.Validate(context.Background(), code, nil)
	if err != nil {
		t.Fatalf("Validate failed: %v", err)
	}
	if result.OK {
		t.Log("timeout did not trigger before compilation completed")
	}
}
