package handlers

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

type AnalyzeHandler struct {
	LLM LLM
}

func (h *AnalyzeHandler) Handle(ctx context.Context, input map[string]any) (any, error) {
	requirement := strings.TrimSpace(readString(input, "requirement"))
	skillRules := readString(input, "skill_rules")
	fallback := fallbackAnalysis(requirement)

	result, err := callStructuredLLM(ctx, h.LLM, "analyze_requirement", buildAnalyzePrompt(requirement), skillRules)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return fallback, nil
	}

	if _, ok := result["entities"]; !ok {
		result["entities"] = fallback["entities"]
	}
	if _, ok := result["apis"]; !ok {
		result["apis"] = fallback["apis"]
	}
	if _, ok := result["business_rules"]; !ok {
		result["business_rules"] = fallback["business_rules"]
	}
	if _, ok := result["dependencies"]; !ok {
		result["dependencies"] = fallback["dependencies"]
	}

	return result, nil
}

type ArchitectHandler struct {
	LLM LLM
}

func (h *ArchitectHandler) Handle(ctx context.Context, input map[string]any) (any, error) {
	analysis, err := decodeBundle(input["analysis"])
	if err != nil {
		analysis = fallbackAnalysis(readString(input, "analysis"))
	}
	skillRules := readString(input, "skill_rules")
	fallback := fallbackArchitecture(analysis)

	result, err := callStructuredLLM(ctx, h.LLM, "design_architecture", buildArchitecturePrompt(analysis), skillRules)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return fallback, nil
	}

	if _, ok := result["layers"]; !ok {
		result["layers"] = fallback["layers"]
	}
	if _, ok := result["modules"]; !ok {
		result["modules"] = fallback["modules"]
	}
	if _, ok := result["interfaces"]; !ok {
		result["interfaces"] = fallback["interfaces"]
	}
	result["analysis"] = analysis

	return result, nil
}

type CodegenHandler struct {
	LLM LLM
}

func (h *CodegenHandler) Handle(ctx context.Context, input map[string]any) (any, error) {
	architecture, err := decodeBundle(input["architecture"])
	if err != nil {
		architecture = fallbackArchitecture(nil)
	}
	skillRules := readString(input, "skill_rules")
	fallbackFiles := fallbackBackendFiles(architecture)

	result, err := callStructuredLLM(ctx, h.LLM, "generate_code", buildCodegenPrompt(architecture), skillRules)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return map[string]any{
			"architecture": architecture,
			"files":        fallbackFiles,
		}, nil
	}

	result = ensureFiles(result, fallbackFiles)
	result["architecture"] = architecture
	return result, nil
}

type TestgenHandler struct {
	LLM LLM
}

func (h *TestgenHandler) Handle(ctx context.Context, input map[string]any) (any, error) {
	bundle, err := decodeBundle(input["input"])
	if err != nil {
		bundle = map[string]any{}
	}
	skillRules := readString(input, "skill_rules")

	baseFiles, err := extractFiles(bundle)
	if err != nil {
		baseFiles = fallbackBackendFiles(nil)
	}
	fallbackFiles := mergeFiles(baseFiles, fallbackTestFiles(baseFiles))

	result, err := callStructuredLLM(ctx, h.LLM, "generate_test", buildTestPrompt(baseFiles), skillRules)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return map[string]any{"files": fallbackFiles}, nil
	}

	result = ensureFiles(result, fallbackFiles)
	return result, nil
}

type FrontendHandler struct {
	LLM LLM
}

func (h *FrontendHandler) Handle(ctx context.Context, input map[string]any) (any, error) {
	bundle, err := decodeBundle(input["input"])
	if err != nil {
		bundle = map[string]any{}
	}
	skillRules := readString(input, "skill_rules")

	baseFiles, _ := extractFiles(bundle)
	fallbackFiles := mergeFiles(baseFiles, fallbackFrontendFiles())

	result, err := callStructuredLLM(ctx, h.LLM, "generate_frontend", buildFrontendPrompt(bundle), skillRules)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return map[string]any{"files": fallbackFiles}, nil
	}

	result = ensureFiles(result, fallbackFiles)
	return result, nil
}

type PreviewHandler struct{}

func (h *PreviewHandler) Handle(ctx context.Context, input map[string]any) (any, error) {
	files, err := extractFiles(input["input"])
	if err != nil {
		files = map[string]string{}
	}

	return map[string]any{
		"files": files,
		"tree":  fileTree(files),
	}, nil
}

func buildAnalyzePrompt(requirement string) string {
	return strings.TrimSpace(fmt.Sprintf(`
请分析下面的需求文档，并且只返回一个 JSON 对象。

要求：
1. 输出字段必须包含 entities, apis, business_rules, dependencies
2. entities 是字符串数组
3. apis 是对象数组，每个对象包含 method 和 path
4. business_rules 是字符串数组
5. dependencies 是字符串数组
6. 只输出 JSON，不要 markdown 代码块

需求文档：
%s
`, requirement))
}

func buildArchitecturePrompt(analysis map[string]any) string {
	return strings.TrimSpace(fmt.Sprintf(`
基于下面的需求分析结果，设计分层架构，并且只返回一个 JSON 对象。

要求：
1. 输出字段必须包含 layers, modules, interfaces
2. layers 固定体现 handler -> service -> dao -> model
3. modules 是对象数组，每个对象至少包含 name 和 responsibility
4. interfaces 是字符串数组
5. 只输出 JSON，不要 markdown 代码块

需求分析 JSON：
%s
`, compactJSON(analysis)))
}

func buildCodegenPrompt(architecture map[string]any) string {
	return strings.TrimSpace(fmt.Sprintf(`
基于下面的架构 JSON，生成一个最小但可编译的 Go 后端项目，并且只返回一个 JSON 对象。

要求：
1. 顶层字段必须包含 files
2. files 是对象，key 为相对文件路径，value 为完整文件内容
3. 必须包含 go.mod 和至少一个可编译运行的 Go 入口文件
4. 只输出 JSON，不要 markdown 代码块

架构 JSON：
%s
`, compactJSON(architecture)))
}

func buildTestPrompt(files map[string]string) string {
	return strings.TrimSpace(fmt.Sprintf(`
基于下面已有文件，补充测试代码，并且只返回一个 JSON 对象。

要求：
1. 顶层字段必须包含 files
2. files 必须包含原有文件以及新增/更新后的测试文件
3. 生成的测试必须能通过 go test
4. 只输出 JSON，不要 markdown 代码块

当前文件 JSON：
%s
`, compactJSON(map[string]any{"files": files})))
}

func buildFrontendPrompt(bundle map[string]any) string {
	return strings.TrimSpace(fmt.Sprintf(`
基于下面的项目上下文，补充前端文件，并且只返回一个 JSON 对象。

要求：
1. 顶层字段必须包含 files
2. files 必须保留现有文件并新增前端文件
3. 前端使用 TypeScript React
4. 只输出 JSON，不要 markdown 代码块

项目上下文 JSON：
%s
`, compactJSON(bundle)))
}

func fallbackAnalysis(requirement string) map[string]any {
	apiPattern := regexp.MustCompile(`(?m)\b(GET|POST|PUT|PATCH|DELETE)\s+(/\S+)`)
	apiMatches := apiPattern.FindAllStringSubmatch(requirement, -1)

	apis := make([]map[string]any, 0, len(apiMatches))
	for _, match := range apiMatches {
		apis = append(apis, map[string]any{
			"method": match[1],
			"path":   match[2],
		})
	}

	lines := strings.Split(requirement, "\n")
	businessRules := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(strings.TrimPrefix(line, "-"))
		if line != "" {
			businessRules = append(businessRules, line)
		}
	}

	entities := []string{"Project"}
	if strings.Contains(requirement, "用户") || strings.Contains(strings.ToLower(requirement), "user") {
		entities = append(entities, "User")
	}
	if strings.Contains(requirement, "订单") || strings.Contains(strings.ToLower(requirement), "order") {
		entities = append(entities, "Order")
	}
	entities = uniqueStrings(entities)

	return map[string]any{
		"entities":       entities,
		"apis":           apis,
		"business_rules": businessRules,
		"dependencies":   []string{},
	}
}

func fallbackArchitecture(analysis map[string]any) map[string]any {
	modules := []map[string]any{
		{
			"name":           "app",
			"responsibility": "application bootstrap and domain orchestration",
		},
	}

	for _, entity := range toStringSlice(analysis["entities"]) {
		modules = append(modules, map[string]any{
			"name":           strings.ToLower(entity),
			"responsibility": fmt.Sprintf("manage %s related use cases", entity),
		})
	}

	return map[string]any{
		"layers":     []string{"handler", "service", "dao", "model"},
		"modules":    modules,
		"interfaces": []string{"Service", "Repository"},
	}
}

func fallbackBackendFiles(architecture map[string]any) map[string]string {
	moduleName := "generated/project"

	return map[string]string{
		"go.mod": fmt.Sprintf("module %s\n\ngo 1.22\n", moduleName),
		"main.go": `package main

import "fmt"

func main() {
	fmt.Println("goforge generated application")
}
`,
	}
}

func fallbackTestFiles(existing map[string]string) map[string]string {
	return map[string]string{
		"main_test.go": `package main

import "testing"

func TestGeneratedEntrypoint(t *testing.T) {
	if 1+1 != 2 {
		t.Fatal("math is broken")
	}
}
`,
	}
}

func fallbackFrontendFiles() map[string]string {
	return map[string]string{
		"web/src/App.tsx": `export default function App() {
  return (
    <main>
      <h1>Generated by GoForge</h1>
    </main>
  )
}
`,
	}
}

func uniqueStrings(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	sort.Strings(out)
	return out
}
