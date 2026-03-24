package handlers

import (
	"context"
	"fmt"
	"strings"

	"github.com/goforge/goforge/internal/sandbox"
	"github.com/goforge/goforge/internal/skill"
)

type ValidateHandler struct {
	Sandbox *sandbox.Runner
}

func (h *ValidateHandler) Handle(ctx context.Context, input map[string]any) (any, error) {
	if h == nil || h.Sandbox == nil {
		return nil, fmt.Errorf("sandbox is not configured")
	}

	files, err := extractFiles(input["files"])
	if err != nil {
		files, err = extractFiles(input["input"])
	}
	if err != nil {
		return nil, err
	}

	rules, err := decodeRules(input["rules"])
	if err != nil {
		return nil, err
	}

	violations := checkViolations(files, rules)
	errorViolations, warningViolations := splitViolations(violations)
	if len(errorViolations) > 0 {
		return map[string]any{
			"ok":         false,
			"errors":     violationMessages(errorViolations),
			"violations": violations,
			"files":      files,
		}, nil
	}

	result, err := h.Sandbox.ValidateMulti(ctx, files)
	if err != nil {
		return nil, fmt.Errorf("sandbox validate: %w", err)
	}

	if len(warningViolations) > 0 {
		warnings := violationMessages(warningViolations)
		if result.Output != "" {
			result.Output += "\n"
		}
		result.Output += strings.Join(warnings, "\n")
	}

	return map[string]any{
		"ok":         result.OK,
		"errors":     result.Errors,
		"output":     result.Output,
		"files":      files,
		"violations": violations,
	}, nil
}

func checkViolations(files map[string]string, rules []skill.Rule) []skill.Violation {
	if len(rules) == 0 {
		return nil
	}

	enforcer := skill.NewEnforcer()
	var violations []skill.Violation
	for name, content := range files {
		fileViolations := enforcer.Check(content, rules)
		for _, violation := range fileViolations {
			violation.Detail = fmt.Sprintf("%s: %s", name, violation.Detail)
			violations = append(violations, violation)
		}
	}
	return violations
}

func splitViolations(violations []skill.Violation) ([]skill.Violation, []skill.Violation) {
	var errors []skill.Violation
	var warnings []skill.Violation
	for _, violation := range violations {
		if strings.EqualFold(violation.Severity, "error") {
			errors = append(errors, violation)
			continue
		}
		warnings = append(warnings, violation)
	}
	return errors, warnings
}

func violationMessages(violations []skill.Violation) []string {
	messages := make([]string, 0, len(violations))
	for _, violation := range violations {
		messages = append(messages, fmt.Sprintf("%s: %s", violation.RuleID, violation.Detail))
	}
	return messages
}
