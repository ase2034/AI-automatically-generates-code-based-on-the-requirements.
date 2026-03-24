package agent

import (
	"fmt"
	"strings"
)

type ToolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"input_schema"`
}

func BuildToolDefinitions() []ToolDef {
	return []ToolDef{
		{
			Name:        "analyze_requirement",
			Description: "解析需求文档，提取实体、API 端点、业务规则和依赖关系",
			InputSchema: requiredSchema(map[string]any{
				"requirement": map[string]any{"type": "string", "description": "Markdown 格式的需求文档"},
			}, "requirement"),
		},
		{
			Name:        "design_architecture",
			Description: "根据结构化需求生成分层架构设计",
			InputSchema: requiredSchema(map[string]any{
				"analysis": map[string]any{"type": "string", "description": "需求分析结果 JSON"},
			}, "analysis"),
		},
		{
			Name:        "generate_code",
			Description: "根据架构设计生成 Go 后端代码",
			InputSchema: requiredSchema(map[string]any{
				"architecture": map[string]any{"type": "string", "description": "架构设计 JSON"},
				"module":       map[string]any{"type": "string", "description": "要生成的模块名"},
			}, "architecture"),
		},
		{
			Name:        "generate_test",
			Description: "为 Go 代码生成测试文件",
			InputSchema: requiredSchema(map[string]any{
				"code": map[string]any{"type": "string", "description": "Go 源代码"},
			}, "code"),
		},
		{
			Name:        "validate_code",
			Description: "编译、静态检查和运行测试",
			InputSchema: requiredSchema(map[string]any{
				"files": map[string]any{"type": "string", "description": "JSON 格式的文件名-内容映射"},
			}, "files"),
		},
		{
			Name:        "generate_frontend",
			Description: "根据 API 定义生成 React 前端组件",
			InputSchema: requiredSchema(map[string]any{
				"api_schema": map[string]any{"type": "string", "description": "API schema JSON"},
			}, "api_schema"),
		},
		{
			Name:        "preview_project",
			Description: "生成完整项目目录结构预览",
			InputSchema: requiredSchema(map[string]any{
				"project_id": map[string]any{"type": "string", "description": "项目 ID"},
			}, "project_id"),
		},
		{
			Name:        "export_project",
			Description: "打包项目为 zip 文件下载",
			InputSchema: requiredSchema(map[string]any{
				"project_id": map[string]any{"type": "string", "description": "项目 ID"},
			}, "project_id"),
		},
	}
}

func BuildSystemPrompt(currentStep string, skillRules string) string {
	var b strings.Builder
	b.WriteString("你是 GoForge，一个专业的 Go 全栈代码生成 Agent。\n\n")
	b.WriteString("## 当前任务\n")
	fmt.Fprintf(&b, "你正在执行步骤: %s\n\n", currentStep)
	if skillRules != "" {
		b.WriteString(skillRules)
		b.WriteString("\n\n")
	}
	b.WriteString("## 输出要求\n")
	b.WriteString("- 输出结构化、可解析的结果\n")
	b.WriteString("- 生成的代码必须可编译、具备错误处理\n")
	b.WriteString("- 遵循 Go 和 React 的工程最佳实践\n")
	return b.String()
}

func requiredSchema(properties map[string]any, required ...string) map[string]any {
	return map[string]any{
		"type":       "object",
		"properties": properties,
		"required":   required,
	}
}
