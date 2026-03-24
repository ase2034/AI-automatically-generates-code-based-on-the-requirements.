package mcp

import (
	"context"
	"encoding/json"
	"fmt"
)

type ToolDeps struct {
	Analyze   ToolHandler
	Architect ToolHandler
	Codegen   ToolHandler
	Testgen   ToolHandler
	Validate  ToolHandler
	Frontend  ToolHandler
	Preview   ToolHandler
	Export    ToolHandler
}

func RegisterAllTools(s *Server, deps *ToolDeps) {
	if deps == nil {
		deps = &ToolDeps{}
	}

	s.Register("analyze_requirement", "解析需求文档，提取实体、API、业务规则", handlerOrDefault("analyze_requirement", deps.Analyze))
	s.Register("design_architecture", "根据结构化需求生成分层架构设计", handlerOrDefault("design_architecture", deps.Architect))
	s.Register("generate_code", "根据架构设计生成 Go 后端代码", handlerOrDefault("generate_code", deps.Codegen))
	s.Register("generate_test", "为 Go 代码生成测试文件", handlerOrDefault("generate_test", deps.Testgen))
	s.Register("validate_code", "编译、静态检查和运行测试", handlerOrDefault("validate_code", deps.Validate))
	s.Register("generate_frontend", "根据 API 定义生成 React 前端组件", handlerOrDefault("generate_frontend", deps.Frontend))
	s.Register("preview_project", "生成完整项目目录结构预览", handlerOrDefault("preview_project", deps.Preview))
	s.Register("export_project", "打包项目为 zip 文件下载", handlerOrDefault("export_project", deps.Export))
}

func handlerOrDefault(name string, handler ToolHandler) ToolHandler {
	if handler != nil {
		return handler
	}
	return func(ctx context.Context, input map[string]any) (any, error) {
		return map[string]string{
			"status": "not_implemented",
			"tool":   name,
		}, nil
	}
}

func toJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func getString(input map[string]any, key string) string {
	v, ok := input[key]
	if !ok {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return fmt.Sprintf("%v", v)
	}
	return s
}
