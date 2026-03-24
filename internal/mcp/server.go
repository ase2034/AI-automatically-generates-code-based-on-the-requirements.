package mcp

import (
	"context"
	"fmt"
	"sort"
)

type ToolHandler func(ctx context.Context, input map[string]any) (any, error)

type Tool struct {
	Name        string
	Description string
	Handler     ToolHandler
}

type Server struct {
	tools map[string]*Tool
}

func NewServer() *Server {
	return &Server{tools: make(map[string]*Tool)}
}

func (s *Server) Register(name, description string, handler ToolHandler) {
	s.tools[name] = &Tool{
		Name:        name,
		Description: description,
		Handler:     handler,
	}
}

func (s *Server) Tools() []*Tool {
	names := make([]string, 0, len(s.tools))
	for name := range s.tools {
		names = append(names, name)
	}
	sort.Strings(names)

	tools := make([]*Tool, 0, len(names))
	for _, name := range names {
		tools = append(tools, s.tools[name])
	}
	return tools
}

func (s *Server) Call(ctx context.Context, name string, input map[string]any) (any, error) {
	tool, ok := s.tools[name]
	if !ok {
		return nil, fmt.Errorf("unknown tool: %s", name)
	}
	return tool.Handler(ctx, input)
}
