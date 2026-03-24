package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/goforge/goforge/internal/mcp"
	"github.com/goforge/goforge/internal/skill"
)

type SkillSetProvider interface {
	FindByTrigger(trigger string) []*skill.Skill
}

type MCPExecutor struct {
	server *mcp.Server
	skills SkillSetProvider
}

func NewMCPExecutor(server *mcp.Server, skills SkillSetProvider) *MCPExecutor {
	return &MCPExecutor{
		server: server,
		skills: skills,
	}
}

func (e *MCPExecutor) Execute(ctx context.Context, tool, input string) (string, error) {
	return e.ExecuteWithRules(ctx, tool, input, "")
}

func (e *MCPExecutor) ExecuteWithRules(ctx context.Context, tool, input, skillRules string) (string, error) {
	if e == nil || e.server == nil {
		return "", fmt.Errorf("mcp server is not configured")
	}

	payload := map[string]any{
		"input":       input,
		"skill_rules": skillRules,
		"rules":       e.rulesForTool(tool),
	}

	switch tool {
	case "analyze_requirement":
		payload["requirement"] = input
	case "design_architecture":
		payload["analysis"] = input
	case "generate_code":
		payload["architecture"] = input
	case "validate_code":
		payload["files"] = input
	case "export_project":
		if trimmed := strings.TrimSpace(input); trimmed != "" && !strings.HasPrefix(trimmed, "{") {
			payload["project_id"] = trimmed
		}
	}

	result, err := e.server.Call(ctx, tool, payload)
	if err != nil {
		return "", err
	}

	if text, ok := result.(string); ok {
		return text, nil
	}

	body, err := json.Marshal(result)
	if err != nil {
		return "", fmt.Errorf("marshal tool result: %w", err)
	}
	return string(body), nil
}

func (e *MCPExecutor) rulesForTool(tool string) []skill.Rule {
	if e == nil || e.skills == nil {
		return nil
	}

	var skills []*skill.Skill
	skills = append(skills, e.skills.FindByTrigger(tool)...)
	if tool == "validate_code" {
		skills = append(skills, e.skills.FindByTrigger("generate_code")...)
	}

	ruleMap := make(map[string]skill.Rule)
	for _, matched := range skills {
		for _, rule := range matched.Rules {
			key := rule.ID + ":" + rule.Severity
			ruleMap[key] = rule
		}
	}

	rules := make([]skill.Rule, 0, len(ruleMap))
	for _, rule := range ruleMap {
		rules = append(rules, rule)
	}
	return rules
}
