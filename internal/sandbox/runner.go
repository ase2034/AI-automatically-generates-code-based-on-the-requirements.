package sandbox

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Result struct {
	OK     bool     `json:"ok"`
	Errors []string `json:"errors"`
	Output string   `json:"output"`
}

type Runner struct {
	timeout time.Duration
}

func NewRunner(timeout time.Duration) *Runner {
	return &Runner{timeout: timeout}
}

func (r *Runner) Validate(ctx context.Context, code string, extraFiles map[string]string) (*Result, error) {
	files := map[string]string{"main.go": code}
	for name, content := range extraFiles {
		files[name] = content
	}
	return r.ValidateMulti(ctx, files)
}

func (r *Runner) ValidateMulti(ctx context.Context, files map[string]string) (*Result, error) {
	dir, err := os.MkdirTemp("", "goforge-sandbox-*")
	if err != nil {
		return nil, fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(dir)

	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module sandbox\n\ngo 1.22\n"), 0o644); err != nil {
		return nil, fmt.Errorf("write go.mod: %w", err)
	}

	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, fmt.Errorf("mkdir %s: %w", name, err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return nil, fmt.Errorf("write %s: %w", name, err)
		}
	}

	limitedCtx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	result := &Result{OK: true}

	for _, command := range [][]string{
		{"go", "test", "./...", "-run", "TestDoesNotExist", "-count=0"},
		{"go", "vet", "./..."},
	} {
		output, err := r.run(limitedCtx, dir, command[0], command[1:]...)
		if err != nil {
			result.OK = false
			result.Errors = append(result.Errors, normalizeRunFailure(err, output)...)
			result.Output = output
			return result, nil
		}
		result.Output += output
	}

	hasTests := false
	for name := range files {
		if strings.HasSuffix(name, "_test.go") {
			hasTests = true
			break
		}
	}
	if hasTests {
		output, err := r.run(limitedCtx, dir, "go", "test", "./...", "-v")
		result.Output += output
		if err != nil {
			result.OK = false
			result.Errors = append(result.Errors, normalizeRunFailure(err, output)...)
			return result, nil
		}
	}

	return result, nil
}

func (r *Runner) run(ctx context.Context, dir, name string, args ...string) (string, error) {
	cacheDir := filepath.Join(dir, ".gocache")
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return "", fmt.Errorf("mkdir cache: %w", err)
	}

	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(stripEnv(os.Environ(), "GOROOT"), "GOCACHE="+cacheDir)

	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	err := cmd.Run()
	return out.String(), err
}

func normalizeRunFailure(err error, output string) []string {
	if errors.Is(err, context.DeadlineExceeded) {
		return []string{"command timed out"}
	}
	trimmed := parseErrors(output)
	if len(trimmed) == 0 && err != nil {
		return []string{err.Error()}
	}
	return trimmed
}

func parseErrors(output string) []string {
	var errors []string
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			errors = append(errors, line)
		}
	}
	return errors
}

func stripEnv(env []string, key string) []string {
	prefix := key + "="
	filtered := make([]string, 0, len(env))
	for _, item := range env {
		if strings.HasPrefix(item, prefix) {
			continue
		}
		filtered = append(filtered, item)
	}
	return filtered
}
