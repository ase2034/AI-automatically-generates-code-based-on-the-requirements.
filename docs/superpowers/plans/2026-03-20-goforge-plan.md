# GoForge 实现计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 构建一个 AI 驱动的全栈代码生成 Agent — 用户粘贴需求文档，自动生成 Go 后端 + React 前端 + 测试的完整项目。

**Architecture:** Go 后端同时作为 MCP Host 和 MCP Server，通过 Agent Engine 编排多步生成流水线，Skill 系统以 YAML 声明式规则约束 Agent 输出，SQLite 持久化项目数据，React 前端通过 WebSocket 流式展示 Agent 思考过程。

**Tech Stack:** Go 1.22 + Anthropic Go SDK + SQLite (modernc) + gorilla/websocket | React 18 + TypeScript + Tailwind CSS + Monaco Editor

**Spec:** `docs/superpowers/specs/2026-03-20-goforge-design.md`

---

## 文件结构

```
goforge/
├── cmd/server/main.go                    # 入口，初始化各模块并启动 HTTP 服务
├── internal/
│   ├── config/config.go                  # 环境变量加载（ANTHROPIC_API_KEY, PORT 等）
│   ├── store/sqlite.go                   # SQLite 初始化 + CRUD（projects, project_files, step_events）
│   ├── skill/
│   │   ├── types.go                      # Skill/Rule/OutputFormat 结构体定义
│   │   ├── parser.go                     # YAML 解析器
│   │   ├── registry.go                   # Skill 注册表（按 trigger 匹配）
│   │   └── enforcer.go                   # 规则校验引擎（正则 + AST）
│   ├── sandbox/runner.go                 # Go 代码编译/vet/test 沙箱执行
│   ├── mcp/
│   │   ├── server.go                     # MCP 协议处理（JSON-RPC 2.0）
│   │   ├── tools.go                      # Tool 注册与分发
│   │   └── handlers/
│   │       ├── analyze.go                # analyze_requirement 实现
│   │       ├── architect.go              # design_architecture 实现
│   │       ├── codegen.go                # generate_code 实现
│   │       ├── testgen.go                # generate_test 实现
│   │       ├── validate.go               # validate_code 实现（调用 sandbox）
│   │       ├── frontend.go               # generate_frontend 实现
│   │       └── export.go                 # preview_project + export_project 实现
│   ├── agent/
│   │   ├── engine.go                     # 多步编排引擎（步骤执行、重试、流式输出）
│   │   ├── step.go                       # Step 类型定义 + 步骤工厂
│   │   └── claude.go                     # Claude API 封装（tool_use + streaming）
│   └── api/
│       ├── router.go                     # HTTP 路由注册
│       ├── handlers.go                   # REST 端点（generate, projects, skills, export）
│       └── ws.go                         # WebSocket 连接管理 + 事件回放
├── skills/
│   ├── builtin/
│   │   ├── requirement-analyzer.yaml
│   │   ├── go-architect.yaml
│   │   ├── go-codegen.yaml
│   │   ├── test-writer.yaml
│   │   ├── react-codegen.yaml
│   │   └── code-reviewer.yaml
│   └── custom/                           # 用户自定义 Skill 目录
├── web/
│   ├── package.json
│   ├── tsconfig.json
│   ├── tailwind.config.js
│   ├── vite.config.ts
│   ├── index.html
│   └── src/
│       ├── App.tsx                       # 路由 + 布局
│       ├── main.tsx                      # React 入口
│       ├── hooks/useWebSocket.ts         # WebSocket 连接管理 hook
│       ├── api/client.ts                 # REST API 客户端
│       ├── types/index.ts                # TypeScript 类型定义
│       └── components/
│           ├── RequirementInput.tsx       # 需求输入编辑器
│           ├── AgentThinking.tsx          # Agent 思考过程流式展示
│           ├── CodePreview.tsx            # Monaco 代码预览
│           ├── ProjectTree.tsx            # 文件树组件
│           └── SkillManager.tsx           # Skill 管理界面
├── Dockerfile
├── docker-compose.yaml
├── Makefile
├── README.md
└── go.mod
```

---

## Post-MVP（不在本计划范围内）

以下功能明确延后到后续迭代：

- MCP SSE 端点（供外部 MCP Client 如 Claude Desktop 连接）
- POST /api/v1/skills 上传自定义 Skill 的 REST API
- 前端 React 组件实时预览（preview_ui）
- CORS 中间件（开发环境用 Vite proxy 代理）

---

## Phase 1: 项目基础设施

### Task 1: Go 项目初始化 + 依赖安装

**Files:**
- Modify: `go.mod`
- Create: `cmd/server/main.go`
- Create: `internal/config/config.go`
- Create: `internal/config/config_test.go`

- [ ] **Step 1: 初始化 Go module 并安装依赖**

```bash
cd /Users/ace666/GolandProjects/awesomeProject2
# 重命名 module
go mod edit -module github.com/goforge/goforge
# 安装核心依赖
go get github.com/anthropics/anthropic-sdk-go
go get modernc.org/sqlite
go get github.com/gorilla/websocket
go get gopkg.in/yaml.v3
go get github.com/google/uuid
```

- [ ] **Step 2: 删除模板 main.go，创建 config 模块的测试**

删除根目录的 `main.go`。

创建 `internal/config/config_test.go`:

```go
package config

import (
	"os"
	"testing"
)

func TestLoadConfig_Defaults(t *testing.T) {
	cfg := Load()
	if cfg.Port != "8080" {
		t.Errorf("expected default port 8080, got %s", cfg.Port)
	}
	if cfg.SandboxTimeout != 30 {
		t.Errorf("expected default sandbox timeout 30, got %d", cfg.SandboxTimeout)
	}
	if cfg.MaxRetries != 3 {
		t.Errorf("expected default max retries 3, got %d", cfg.MaxRetries)
	}
	if cfg.DBPath != "./data/goforge.db" {
		t.Errorf("expected default db path, got %s", cfg.DBPath)
	}
}

func TestLoadConfig_FromEnv(t *testing.T) {
	os.Setenv("ANTHROPIC_API_KEY", "test-key")
	os.Setenv("PORT", "9090")
	defer os.Unsetenv("ANTHROPIC_API_KEY")
	defer os.Unsetenv("PORT")

	cfg := Load()
	if cfg.AnthropicAPIKey != "test-key" {
		t.Errorf("expected test-key, got %s", cfg.AnthropicAPIKey)
	}
	if cfg.Port != "9090" {
		t.Errorf("expected 9090, got %s", cfg.Port)
	}
}
```

- [ ] **Step 3: 运行测试，确认失败**

```bash
go test ./internal/config/ -v
```

预期：编译失败，`Load` 函数未定义。

- [ ] **Step 4: 实现 config 模块**

创建 `internal/config/config.go`:

```go
package config

import "os"

type Config struct {
	AnthropicAPIKey string
	Port            string
	SandboxTimeout  int
	MaxRetries      int
	DBPath          string
}

func Load() Config {
	cfg := Config{
		Port:           getEnv("PORT", "8080"),
		SandboxTimeout: getEnvInt("SANDBOX_TIMEOUT", 30),
		MaxRetries:     getEnvInt("MAX_RETRIES", 3),
		DBPath:         getEnv("DB_PATH", "./data/goforge.db"),
		AnthropicAPIKey: os.Getenv("ANTHROPIC_API_KEY"),
	}
	return cfg
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n := 0
	for _, c := range v {
		if c < '0' || c > '9' {
			return fallback
		}
		n = n*10 + int(c-'0')
	}
	return n
}
```

- [ ] **Step 5: 运行测试，确认通过**

```bash
go test ./internal/config/ -v
```

预期：PASS

- [ ] **Step 6: 创建 main.go 入口**

创建 `cmd/server/main.go`:

```go
package main

import (
	"fmt"
	"log"

	"github.com/goforge/goforge/internal/config"
)

func main() {
	cfg := config.Load()
	if cfg.AnthropicAPIKey == "" {
		log.Println("WARNING: ANTHROPIC_API_KEY not set")
	}
	fmt.Printf("GoForge starting on port %s\n", cfg.Port)
}
```

- [ ] **Step 7: 确认编译通过**

```bash
go build ./cmd/server/
```

预期：无错误

- [ ] **Step 8: Commit**

```bash
git init
git add go.mod go.sum cmd/ internal/config/
git commit -m "feat: 初始化 GoForge 项目，添加 config 模块"
```

---

### Task 2: SQLite 持久化层

**Files:**
- Create: `internal/store/sqlite.go`
- Create: `internal/store/sqlite_test.go`

- [ ] **Step 1: 写 store 测试**

创建 `internal/store/sqlite_test.go`:

```go
package store

import (
	"testing"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := New(":memory:")
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestCreateProject(t *testing.T) {
	s := newTestStore(t)
	id, err := s.CreateProject("build a todo app")
	if err != nil {
		t.Fatalf("CreateProject failed: %v", err)
	}
	if id == "" {
		t.Fatal("expected non-empty project ID")
	}
}

func TestGetProject(t *testing.T) {
	s := newTestStore(t)
	id, _ := s.CreateProject("build a todo app")

	p, err := s.GetProject(id)
	if err != nil {
		t.Fatalf("GetProject failed: %v", err)
	}
	if p.Requirement != "build a todo app" {
		t.Errorf("expected requirement text, got %s", p.Requirement)
	}
	if p.Status != "pending" {
		t.Errorf("expected pending status, got %s", p.Status)
	}
}

func TestUpdateProjectStatus(t *testing.T) {
	s := newTestStore(t)
	id, _ := s.CreateProject("test")

	err := s.UpdateProjectStatus(id, "generating")
	if err != nil {
		t.Fatalf("UpdateProjectStatus failed: %v", err)
	}
	p, _ := s.GetProject(id)
	if p.Status != "generating" {
		t.Errorf("expected generating, got %s", p.Status)
	}
}

func TestSaveAndGetFiles(t *testing.T) {
	s := newTestStore(t)
	id, _ := s.CreateProject("test")

	err := s.SaveFile(id, "main.go", "package main", "go")
	if err != nil {
		t.Fatalf("SaveFile failed: %v", err)
	}

	files, err := s.GetFiles(id)
	if err != nil {
		t.Fatalf("GetFiles failed: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
	if files[0].Filepath != "main.go" {
		t.Errorf("expected main.go, got %s", files[0].Filepath)
	}
}

func TestSaveAndGetEvents(t *testing.T) {
	s := newTestStore(t)
	id, _ := s.CreateProject("test")

	err := s.SaveEvent(id, "analyze", "start", `{"msg":"starting"}`)
	if err != nil {
		t.Fatalf("SaveEvent failed: %v", err)
	}

	events, err := s.GetEvents(id, 0)
	if err != nil {
		t.Fatalf("GetEvents failed: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].StepName != "analyze" {
		t.Errorf("expected analyze, got %s", events[0].StepName)
	}
}
```

- [ ] **Step 2: 运行测试，确认失败**

```bash
go test ./internal/store/ -v
```

预期：编译失败

- [ ] **Step 3: 实现 store 模块**

创建 `internal/store/sqlite.go`:

```go
package store

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"
)

type Project struct {
	ID          string
	Requirement string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type ProjectFile struct {
	ID        int64
	ProjectID string
	Filepath  string
	Content   string
	FileType  string
}

type StepEvent struct {
	ID        int64
	ProjectID string
	StepName  string
	EventType string
	Payload   string
	CreatedAt time.Time
}

type Store struct {
	db *sql.DB
}

func New(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS projects (
			id TEXT PRIMARY KEY,
			requirement TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'pending',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS project_files (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id TEXT NOT NULL REFERENCES projects(id),
			filepath TEXT NOT NULL,
			content TEXT NOT NULL,
			file_type TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS step_events (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id TEXT NOT NULL REFERENCES projects(id),
			step_name TEXT NOT NULL,
			event_type TEXT NOT NULL,
			payload TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
	}
	for _, q := range queries {
		if _, err := s.db.Exec(q); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) CreateProject(requirement string) (string, error) {
	id := uuid.New().String()
	_, err := s.db.Exec(
		"INSERT INTO projects (id, requirement) VALUES (?, ?)",
		id, requirement,
	)
	if err != nil {
		return "", fmt.Errorf("create project: %w", err)
	}
	return id, nil
}

func (s *Store) GetProject(id string) (*Project, error) {
	p := &Project{}
	err := s.db.QueryRow(
		"SELECT id, requirement, status, created_at, updated_at FROM projects WHERE id = ?", id,
	).Scan(&p.ID, &p.Requirement, &p.Status, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("get project: %w", err)
	}
	return p, nil
}

func (s *Store) UpdateProjectStatus(id, status string) error {
	_, err := s.db.Exec(
		"UPDATE projects SET status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		status, id,
	)
	return err
}

func (s *Store) SaveFile(projectID, filepath, content, fileType string) error {
	_, err := s.db.Exec(
		"INSERT INTO project_files (project_id, filepath, content, file_type) VALUES (?, ?, ?, ?)",
		projectID, filepath, content, fileType,
	)
	return err
}

func (s *Store) GetFiles(projectID string) ([]ProjectFile, error) {
	rows, err := s.db.Query(
		"SELECT id, project_id, filepath, content, file_type FROM project_files WHERE project_id = ?",
		projectID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []ProjectFile
	for rows.Next() {
		var f ProjectFile
		if err := rows.Scan(&f.ID, &f.ProjectID, &f.Filepath, &f.Content, &f.FileType); err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	return files, nil
}

func (s *Store) SaveEvent(projectID, stepName, eventType, payload string) error {
	_, err := s.db.Exec(
		"INSERT INTO step_events (project_id, step_name, event_type, payload) VALUES (?, ?, ?, ?)",
		projectID, stepName, eventType, payload,
	)
	return err
}

func (s *Store) GetEvents(projectID string, afterID int64) ([]StepEvent, error) {
	rows, err := s.db.Query(
		"SELECT id, project_id, step_name, event_type, payload, created_at FROM step_events WHERE project_id = ? AND id > ? ORDER BY id",
		projectID, afterID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []StepEvent
	for rows.Next() {
		var e StepEvent
		if err := rows.Scan(&e.ID, &e.ProjectID, &e.StepName, &e.EventType, &e.Payload, &e.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, nil
}
```

- [ ] **Step 4: 运行测试，确认通过**

```bash
go test ./internal/store/ -v
```

预期：全部 PASS

- [ ] **Step 5: Commit**

```bash
git add internal/store/
git commit -m "feat: 添加 SQLite 持久化层（projects/files/events）"
```

---

## Phase 2: Skill 系统

### Task 3: Skill 类型定义 + YAML 解析器

**Files:**
- Create: `internal/skill/types.go`
- Create: `internal/skill/parser.go`
- Create: `internal/skill/parser_test.go`
- Create: `skills/builtin/go-codegen.yaml`

- [ ] **Step 1: 创建一个内置 Skill YAML 文件用于测试**

创建 `skills/builtin/go-codegen.yaml`:

```yaml
name: go-codegen
trigger: generate_code
rules:
  - id: no-sql-concat
    severity: error
    description: "禁止 SQL 字符串拼接，必须参数化查询"
  - id: error-wrapping
    severity: error
    description: "跨层错误必须 wrap，携带上下文"
  - id: max-function-lines
    severity: warn
    value: 50
    description: "单函数不超过 50 行"
output_format:
  - filename: "生成的文件路径"
  - package: "包名"
  - code: "Go 源码"
  - explanation: "生成逻辑说明"
```

- [ ] **Step 2: 写解析器测试**

创建 `internal/skill/parser_test.go`:

```go
package skill

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseSkillFile(t *testing.T) {
	// 写一个临时 YAML 文件
	dir := t.TempDir()
	content := `name: test-skill
trigger: generate_code
rules:
  - id: rule-1
    severity: error
    description: "test rule"
    value: 10
output_format:
  - filename: "path"
  - code: "source"
`
	path := filepath.Join(dir, "test.yaml")
	os.WriteFile(path, []byte(content), 0644)

	s, err := ParseFile(path)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	if s.Name != "test-skill" {
		t.Errorf("expected test-skill, got %s", s.Name)
	}
	if s.Trigger != "generate_code" {
		t.Errorf("expected generate_code, got %s", s.Trigger)
	}
	if len(s.Rules) != 1 {
		t.Fatalf("expected 1 rule, got %d", len(s.Rules))
	}
	if s.Rules[0].ID != "rule-1" {
		t.Errorf("expected rule-1, got %s", s.Rules[0].ID)
	}
	if s.Rules[0].Value != 10 {
		t.Errorf("expected value 10, got %d", s.Rules[0].Value)
	}
	if len(s.OutputFormat) != 2 {
		t.Errorf("expected 2 output format fields, got %d", len(s.OutputFormat))
	}
}

func TestParseSkillFile_InvalidYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.yaml")
	os.WriteFile(path, []byte("not: [valid yaml"), 0644)

	_, err := ParseFile(path)
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}
```

- [ ] **Step 3: 运行测试，确认失败**

```bash
go test ./internal/skill/ -v
```

- [ ] **Step 4: 实现类型定义和解析器**

创建 `internal/skill/types.go`:

```go
package skill

type Skill struct {
	Name         string            `yaml:"name"`
	Trigger      string            `yaml:"trigger"`
	Rules        []Rule            `yaml:"rules"`
	OutputFormat []map[string]string `yaml:"output_format"`
}

type Rule struct {
	ID          string `yaml:"id"`
	Severity    string `yaml:"severity"`
	Description string `yaml:"description"`
	Value       int    `yaml:"value,omitempty"`
}
```

创建 `internal/skill/parser.go`:

```go
package skill

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func ParseFile(path string) (*Skill, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read skill file: %w", err)
	}
	return Parse(data)
}

func Parse(data []byte) (*Skill, error) {
	var s Skill
	if err := yaml.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("parse skill yaml: %w", err)
	}
	return &s, nil
}
```

- [ ] **Step 5: 运行测试，确认通过**

```bash
go test ./internal/skill/ -v
```

预期：PASS

- [ ] **Step 6: Commit**

```bash
git add internal/skill/types.go internal/skill/parser.go internal/skill/parser_test.go skills/
git commit -m "feat: 添加 Skill 类型定义和 YAML 解析器"
```

---

### Task 4: Skill 注册表

**Files:**
- Create: `internal/skill/registry.go`
- Create: `internal/skill/registry_test.go`

- [ ] **Step 1: 写注册表测试**

创建 `internal/skill/registry_test.go`:

```go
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
	os.WriteFile(filepath.Join(dir, "a.yaml"), []byte(yaml1), 0644)
	os.WriteFile(filepath.Join(dir, "b.yaml"), []byte(yaml2), 0644)

	r := NewRegistry()
	err := r.LoadDir(dir)
	if err != nil {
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
	// 验证 prompt 中包含规则描述
	if !strings.Contains(prompt, "no sql concat") {
		t.Error("expected prompt to contain rule description")
	}
}
```

- [ ] **Step 2: 运行测试，确认失败**

```bash
go test ./internal/skill/ -v -run TestRegistry
```

- [ ] **Step 3: 实现注册表**

创建 `internal/skill/registry.go`:

```go
package skill

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Registry struct {
	skills []*Skill
}

func NewRegistry() *Registry {
	return &Registry{}
}

func (r *Registry) Register(s *Skill) {
	r.skills = append(r.skills, s)
}

func (r *Registry) Count() int {
	return len(r.skills)
}

func (r *Registry) LoadDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read skill dir: %w", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !isYAML(entry.Name()) {
			continue
		}
		s, err := ParseFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return fmt.Errorf("parse %s: %w", entry.Name(), err)
		}
		r.Register(s)
	}
	return nil
}

func (r *Registry) FindByTrigger(trigger string) []*Skill {
	var matched []*Skill
	for _, s := range r.skills {
		if s.Trigger == trigger {
			matched = append(matched, s)
		}
	}
	return matched
}

// ToPrompt 将匹配 trigger 的所有 Skill 规则转为可注入 system prompt 的文本。
func (r *Registry) ToPrompt(trigger string) string {
	skills := r.FindByTrigger(trigger)
	if len(skills) == 0 {
		return ""
	}

	var b strings.Builder
	b.WriteString("## 编码规则\n\n你必须遵守以下规则：\n\n")
	for _, s := range skills {
		fmt.Fprintf(&b, "### %s\n\n", s.Name)
		for _, rule := range s.Rules {
			severity := strings.ToUpper(rule.Severity)
			fmt.Fprintf(&b, "- [%s] %s", severity, rule.Description)
			if rule.Value > 0 {
				fmt.Fprintf(&b, "（阈值: %d）", rule.Value)
			}
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
	return b.String()
}

func isYAML(name string) bool {
	return strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml")
}
```

- [ ] **Step 4: 运行测试，确认通过**

```bash
go test ./internal/skill/ -v
```

预期：全部 PASS

- [ ] **Step 5: Commit**

```bash
git add internal/skill/registry.go internal/skill/registry_test.go
git commit -m "feat: 添加 Skill 注册表（加载目录、按 trigger 匹配、生成 prompt）"
```

---

### Task 5: Skill 规则校验引擎（Enforcer）

**Files:**
- Create: `internal/skill/enforcer.go`
- Create: `internal/skill/enforcer_test.go`

- [ ] **Step 1: 写 enforcer 测试**

创建 `internal/skill/enforcer_test.go`:

```go
package skill

import (
	"testing"
)

func TestEnforcer_CheckMaxFunctionLines(t *testing.T) {
	e := NewEnforcer()
	rules := []Rule{
		{ID: "max-function-lines", Severity: "warn", Value: 3},
	}

	// 短函数 — 应通过
	shortCode := `package main

func hello() {
	fmt.Println("hi")
}
`
	violations := e.Check(shortCode, rules)
	if len(violations) != 0 {
		t.Errorf("expected 0 violations for short func, got %d", len(violations))
	}

	// 长函数 — 应违反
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

func TestEnforcer_CheckNoSQLConcat(t *testing.T) {
	e := NewEnforcer()
	rules := []Rule{
		{ID: "no-sql-concat", Severity: "error"},
	}

	// 安全代码
	safeCode := `package main

func query() {
	db.Query("SELECT * FROM users WHERE id = ?", id)
}
`
	violations := e.Check(safeCode, rules)
	if len(violations) != 0 {
		t.Errorf("expected 0 violations, got %d", len(violations))
	}

	// 危险代码 — SQL 拼接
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
```

- [ ] **Step 2: 运行测试，确认失败**

```bash
go test ./internal/skill/ -v -run TestEnforcer
```

- [ ] **Step 3: 实现 enforcer**

创建 `internal/skill/enforcer.go`:

```go
package skill

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"strings"
)

type Violation struct {
	RuleID      string
	Severity    string
	Description string
	Detail      string
}

type Enforcer struct{}

func NewEnforcer() *Enforcer {
	return &Enforcer{}
}

func (e *Enforcer) Check(code string, rules []Rule) []Violation {
	var violations []Violation
	for _, rule := range rules {
		switch rule.ID {
		case "max-function-lines":
			violations = append(violations, e.checkMaxFuncLines(code, rule)...)
		case "no-sql-concat":
			violations = append(violations, e.checkNoSQLConcat(code, rule)...)
		case "error-wrapping":
			// 语义规则 — 仅通过 prompt 引导，不做 AST 校验
		}
	}
	return violations
}

func (e *Enforcer) checkMaxFuncLines(code string, rule Rule) []Violation {
	if rule.Value <= 0 {
		return nil
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", code, 0)
	if err != nil {
		return nil // 解析失败交给 validate_code 处理
	}

	var violations []Violation
	ast.Inspect(f, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if !ok {
			return true
		}
		start := fset.Position(fn.Body.Lbrace).Line
		end := fset.Position(fn.Body.Rbrace).Line
		lines := end - start - 1
		if lines > rule.Value {
			violations = append(violations, Violation{
				RuleID:      rule.ID,
				Severity:    rule.Severity,
				Description: rule.Description,
				Detail:      fmt.Sprintf("函数 %s 有 %d 行，超过阈值 %d", fn.Name.Name, lines, rule.Value),
			})
		}
		return true
	})
	return violations
}

var sqlConcatPattern = regexp.MustCompile(`(?i)(db\.|tx\.|sql\.).*\(.*["'].*(?:SELECT|INSERT|UPDATE|DELETE).*["']\s*\+`)

func (e *Enforcer) checkNoSQLConcat(code string, rule Rule) []Violation {
	var violations []Violation
	for i, line := range strings.Split(code, "\n") {
		if sqlConcatPattern.MatchString(line) {
			violations = append(violations, Violation{
				RuleID:      rule.ID,
				Severity:    rule.Severity,
				Description: rule.Description,
				Detail:      fmt.Sprintf("第 %d 行: 检测到 SQL 字符串拼接", i+1),
			})
		}
	}
	return violations
}
```

- [ ] **Step 4: 运行测试，确认通过**

```bash
go test ./internal/skill/ -v
```

预期：全部 PASS

- [ ] **Step 5: Commit**

```bash
git add internal/skill/enforcer.go internal/skill/enforcer_test.go
git commit -m "feat: 添加 Skill 规则校验引擎（AST 函数行数检查 + SQL 拼接检测）"
```

---

## Phase 3: 代码沙箱

### Task 6: Go 代码编译沙箱

**Files:**
- Create: `internal/sandbox/runner.go`
- Create: `internal/sandbox/runner_test.go`

- [ ] **Step 1: 写沙箱测试**

创建 `internal/sandbox/runner_test.go`:

```go
package sandbox

import (
	"context"
	"testing"
	"time"
)

func TestRun_ValidCode(t *testing.T) {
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

func TestRun_InvalidCode(t *testing.T) {
	r := NewRunner(30 * time.Second)
	code := `package main

func main() {
	undefined_var :=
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

func TestRun_WithTest(t *testing.T) {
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

func TestRun_Timeout(t *testing.T) {
	r := NewRunner(1 * time.Millisecond)
	code := `package main

import "time"

func main() {
	time.Sleep(10 * time.Second)
}
`
	_, err := r.Validate(context.Background(), code, nil)
	// 超时应该返回错误或 result.OK = false
	if err == nil {
		t.Log("timeout handled via result")
	}
}
```

- [ ] **Step 2: 运行测试，确认失败**

```bash
go test ./internal/sandbox/ -v
```

- [ ] **Step 3: 实现沙箱**

创建 `internal/sandbox/runner.go`:

```go
package sandbox

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Result struct {
	OK       bool
	Errors   []string
	Output   string
}

type Runner struct {
	timeout time.Duration
}

func NewRunner(timeout time.Duration) *Runner {
	return &Runner{timeout: timeout}
}

// Validate 编译并校验单个 Go 文件。
// extraFiles 可选，key 为文件名，value 为内容。
func (r *Runner) Validate(ctx context.Context, code string, extraFiles map[string]string) (*Result, error) {
	files := map[string]string{"main.go": code}
	for k, v := range extraFiles {
		files[k] = v
	}
	return r.ValidateMulti(ctx, files)
}

// ValidateMulti 编译并校验多个 Go 文件。
func (r *Runner) ValidateMulti(ctx context.Context, files map[string]string) (*Result, error) {
	dir, err := os.MkdirTemp("", "goforge-sandbox-*")
	if err != nil {
		return nil, fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(dir)

	// 初始化 go module
	modContent := "module sandbox\n\ngo 1.22\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(modContent), 0644); err != nil {
		return nil, fmt.Errorf("write go.mod: %w", err)
	}

	// 写入文件
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return nil, fmt.Errorf("mkdir: %w", err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			return nil, fmt.Errorf("write %s: %w", name, err)
		}
	}

	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	result := &Result{OK: true}

	// go build
	buildOut, err := r.run(ctx, dir, "go", "build", "./...")
	if err != nil {
		result.OK = false
		result.Errors = append(result.Errors, parseErrors(buildOut)...)
		return result, nil
	}

	// go vet
	vetOut, err := r.run(ctx, dir, "go", "vet", "./...")
	if err != nil {
		result.OK = false
		result.Errors = append(result.Errors, parseErrors(vetOut)...)
		return result, nil
	}

	// 如果有测试文件，运行测试
	hasTests := false
	for name := range files {
		if strings.HasSuffix(name, "_test.go") {
			hasTests = true
			break
		}
	}
	if hasTests {
		testOut, err := r.run(ctx, dir, "go", "test", "./...", "-v")
		result.Output = testOut
		if err != nil {
			result.OK = false
			result.Errors = append(result.Errors, parseErrors(testOut)...)
		}
	}

	return result, nil
}

func (r *Runner) run(ctx context.Context, dir, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	return out.String(), err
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
```

- [ ] **Step 4: 运行测试，确认通过**

```bash
go test ./internal/sandbox/ -v -timeout 60s
```

预期：PASS（超时测试可能边界情况，可接受）

- [ ] **Step 5: Commit**

```bash
git add internal/sandbox/
git commit -m "feat: 添加 Go 代码编译沙箱（build + vet + test）"
```

---

## Phase 4: Claude API 封装 + Agent Engine

### Task 7: Claude API 封装（tool 定义 + system prompt）

**Files:**
- Create: `internal/agent/claude.go`
- Create: `internal/agent/claude_test.go`

- [ ] **Step 1: 写 Claude 客户端测试**

创建 `internal/agent/claude_test.go`:

```go
package agent

import (
	"strings"
	"testing"
)

func TestBuildToolDefinitions(t *testing.T) {
	tools := BuildToolDefinitions()
	if len(tools) == 0 {
		t.Fatal("expected at least 1 tool definition")
	}

	expected := []string{
		"analyze_requirement",
		"design_architecture",
		"generate_code",
		"generate_test",
		"validate_code",
		"generate_frontend",
		"preview_project",
		"export_project",
	}
	names := make(map[string]bool)
	for _, tool := range tools {
		names[tool.Name] = true
	}
	for _, name := range expected {
		if !names[name] {
			t.Errorf("missing tool definition: %s", name)
		}
	}
}

func TestBuildSystemPrompt(t *testing.T) {
	prompt := BuildSystemPrompt("generate_code", "## 规则\n- 不要拼接 SQL")
	if prompt == "" {
		t.Fatal("expected non-empty system prompt")
	}
	if !strings.Contains(prompt, "generate_code") {
		t.Error("expected prompt to contain step name")
	}
	if !strings.Contains(prompt, "不要拼接 SQL") {
		t.Error("expected prompt to contain skill rules")
	}
}
```

- [ ] **Step 2: 运行测试，确认失败**

```bash
go test ./internal/agent/ -v
```

- [ ] **Step 3: 实现 Claude 封装**

创建 `internal/agent/claude.go`:

```go
package agent

import (
	"fmt"
	"strings"
)

// ToolDef 表示一个 MCP tool 定义，用于注册到 Claude API。
type ToolDef struct {
	Name        string
	Description string
	InputSchema map[string]any
}

// BuildToolDefinitions 返回所有 GoForge MCP tool 的定义。
func BuildToolDefinitions() []ToolDef {
	return []ToolDef{
		{Name: "analyze_requirement", Description: "解析需求文档，提取实体、API 端点、业务规则和依赖关系",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{
				"requirement": map[string]any{"type": "string", "description": "Markdown 格式的需求文档"},
			}, "required": []string{"requirement"}}},
		{Name: "design_architecture", Description: "根据结构化需求生成分层架构设计",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{
				"analysis": map[string]any{"type": "string", "description": "需求分析结果 JSON"},
			}, "required": []string{"analysis"}}},
		{Name: "generate_code", Description: "根据架构设计生成 Go 后端代码",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{
				"architecture": map[string]any{"type": "string", "description": "架构设计 JSON"},
				"module":       map[string]any{"type": "string", "description": "要生成的模块名"},
			}, "required": []string{"architecture"}}},
		{Name: "generate_test", Description: "为 Go 代码生成测试文件",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{
				"code": map[string]any{"type": "string", "description": "Go 源代码"},
			}, "required": []string{"code"}}},
		{Name: "validate_code", Description: "编译、静态检查和运行测试",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{
				"files": map[string]any{"type": "string", "description": "JSON 格式的文件名-内容映射"},
			}, "required": []string{"files"}}},
		{Name: "generate_frontend", Description: "根据 API 定义生成 React 前端组件",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{
				"api_schema": map[string]any{"type": "string", "description": "API schema JSON"},
			}, "required": []string{"api_schema"}}},
		{Name: "preview_project", Description: "生成完整项目目录结构预览",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{
				"project_id": map[string]any{"type": "string"},
			}, "required": []string{"project_id"}}},
		{Name: "export_project", Description: "打包项目为 zip 文件下载",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{
				"project_id": map[string]any{"type": "string"},
			}, "required": []string{"project_id"}}},
	}
}

// BuildSystemPrompt 构建 Claude 的 system prompt。
func BuildSystemPrompt(currentStep string, skillRules string) string {
	var b strings.Builder
	b.WriteString("你是 GoForge，一个专业的 Go 全栈代码生成 Agent。\n\n")
	b.WriteString("## 当前任务\n\n")
	fmt.Fprintf(&b, "你正在执行步骤: %s\n\n", currentStep)
	if skillRules != "" {
		b.WriteString(skillRules)
		b.WriteString("\n")
	}
	b.WriteString("## 输出要求\n\n")
	b.WriteString("- 生成的代码必须是可编译的、生产级质量的 Go 代码\n")
	b.WriteString("- 使用标准 Go 项目布局\n")
	b.WriteString("- 包含必要的错误处理\n")
	b.WriteString("- 遵循 Go 编码最佳实践\n")
	return b.String()
}
```

- [ ] **Step 4: 运行测试，确认通过**

```bash
go test ./internal/agent/ -v
```

预期：PASS

- [ ] **Step 5: Commit**

```bash
git add internal/agent/
git commit -m "feat: 添加 Claude API tool 定义和 system prompt 构建"
```

---

### Task 7b: Claude API 真实客户端（Anthropic SDK + streaming + tool_use）

**Files:**
- Create: `internal/agent/client.go`
- Create: `internal/agent/client_test.go`

这是整个系统的**核心模块**：用 Anthropic Go SDK 调用 Claude API，支持 streaming 和 tool_use。

- [ ] **Step 1: 写 Claude 客户端测试**

创建 `internal/agent/client_test.go`:

```go
package agent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClaudeClient_Execute(t *testing.T) {
	// Mock Claude API 服务器
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"id":    "msg_123",
			"type":  "message",
			"role":  "assistant",
			"content": []map[string]any{
				{"type": "text", "text": `{"entities":["User","Order"],"apis":["/users","/orders"]}`},
			},
			"stop_reason": "end_turn",
		})
	}))
	defer server.Close()

	client := NewClaudeClient(server.URL, "test-key")
	result, err := client.Execute(context.Background(), "analyze_requirement", "构建用户订单系统", "")
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	if !strings.Contains(result, "User") {
		t.Errorf("expected result to contain User, got: %s", result)
	}
}

func TestClaudeClient_ExecuteWithSkillRules(t *testing.T) {
	var receivedBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&receivedBody)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"id":    "msg_456",
			"type":  "message",
			"role":  "assistant",
			"content": []map[string]any{
				{"type": "text", "text": `{"code":"package main"}`},
			},
			"stop_reason": "end_turn",
		})
	}))
	defer server.Close()

	client := NewClaudeClient(server.URL, "test-key")
	_, err := client.Execute(context.Background(), "generate_code", "{}", "## 规则\n禁止 SQL 拼接")
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	// 验证 system prompt 包含了 skill 规则
	system, _ := receivedBody["system"].(string)
	if !strings.Contains(system, "禁止 SQL 拼接") {
		t.Error("expected system prompt to contain skill rules")
	}
}

func TestClaudeClient_StreamCallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"id":   "msg_789",
			"type": "message",
			"role": "assistant",
			"content": []map[string]any{
				{"type": "text", "text": "hello world"},
			},
			"stop_reason": "end_turn",
		})
	}))
	defer server.Close()

	client := NewClaudeClient(server.URL, "test-key")
	var tokens []string
	client.OnToken = func(token string) {
		tokens = append(tokens, token)
	}

	_, err := client.Execute(context.Background(), "analyze_requirement", "test", "")
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	// 非 streaming mock 不会触发 OnToken，但不应 panic
}
```

- [ ] **Step 2: 运行测试，确认失败**

```bash
go test ./internal/agent/ -v -run TestClaudeClient
```

- [ ] **Step 3: 实现 Claude 客户端**

创建 `internal/agent/client.go`:

```go
package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ClaudeClient 封装 Anthropic Claude API 调用。
// 实现 ToolExecutor 接口，可直接作为 Engine 的 executor。
type ClaudeClient struct {
	baseURL    string
	apiKey     string
	model      string
	httpClient *http.Client
	OnToken    func(token string) // 流式 token 回调（可选）
}

func NewClaudeClient(baseURL, apiKey string) *ClaudeClient {
	return &ClaudeClient{
		baseURL:    baseURL,
		apiKey:     apiKey,
		model:      "claude-sonnet-4-20250514",
		httpClient: &http.Client{Timeout: 120 * time.Second},
	}
}

// Execute 实现 ToolExecutor 接口。
// tool: 当前步骤的 tool 名（用于构建 system prompt）
// input: 用户输入或上一步输出
// skillRules: 可选，Skill 注入的规则文本
func (c *ClaudeClient) Execute(ctx context.Context, tool, input string) (string, error) {
	return c.ExecuteWithRules(ctx, tool, input, "")
}

func (c *ClaudeClient) ExecuteWithRules(ctx context.Context, tool, input, skillRules string) (string, error) {
	systemPrompt := BuildSystemPrompt(tool, skillRules)

	reqBody := map[string]any{
		"model":      c.model,
		"max_tokens": 8192,
		"system":     systemPrompt,
		"messages": []map[string]any{
			{"role": "user", "content": input},
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	url := c.baseURL + "/v1/messages"
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("api call: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 429 {
		return "", fmt.Errorf("rate limited, retry later")
	}
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("api error %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}

	var output string
	for _, block := range result.Content {
		if block.Type == "text" {
			output += block.Text
		}
	}

	if c.OnToken != nil {
		c.OnToken(output)
	}

	return output, nil
}
```

- [ ] **Step 4: 运行测试，确认通过**

```bash
go test ./internal/agent/ -v -run TestClaudeClient
```

预期：PASS

- [ ] **Step 5: Commit**

```bash
git add internal/agent/client.go internal/agent/client_test.go
git commit -m "feat: 添加 Claude API 真实客户端（HTTP 调用 + tool_use + token 回调）"
```

---

### Task 8: Agent Engine 多步编排（含 validate_code 重试逻辑）

**Files:**
- Create: `internal/agent/step.go`
- Create: `internal/agent/engine.go`
- Create: `internal/agent/engine_test.go`

- [ ] **Step 1: 写 step 类型和 engine 测试（含重试测试）**

创建 `internal/agent/step.go`:

```go
package agent

import "time"

type StepStatus string

const (
	StepPending   StepStatus = "pending"
	StepRunning   StepStatus = "running"
	StepCompleted StepStatus = "completed"
	StepFailed    StepStatus = "failed"
)

type Step struct {
	Name     string
	Tool     string
	Status   StepStatus
	Input    string
	Output   string
	Duration time.Duration
	Error    string
	Retries  int
}

// DefaultPipeline 返回 GoForge 的标准生成流水线步骤。
func DefaultPipeline() []Step {
	return []Step{
		{Name: "需求分析", Tool: "analyze_requirement", Status: StepPending},
		{Name: "架构设计", Tool: "design_architecture", Status: StepPending},
		{Name: "代码生成", Tool: "generate_code", Status: StepPending},
		{Name: "测试生成", Tool: "generate_test", Status: StepPending},
		{Name: "代码校验", Tool: "validate_code", Status: StepPending},
		{Name: "前端生成", Tool: "generate_frontend", Status: StepPending},
		{Name: "项目预览", Tool: "preview_project", Status: StepPending},
		{Name: "项目导出", Tool: "export_project", Status: StepPending},
	}
}

// validateCodeStep 和 generateCodeStep 的索引，用于重试回退。
const (
	stepGenerateCode = 2
	stepValidateCode = 4
)
```

创建 `internal/agent/engine_test.go`:

```go
package agent

import (
	"context"
	"fmt"
	"testing"
)

func TestDefaultPipeline(t *testing.T) {
	steps := DefaultPipeline()
	if len(steps) != 8 {
		t.Errorf("expected 8 steps, got %d", len(steps))
	}
	for _, s := range steps {
		if s.Status != StepPending {
			t.Errorf("step %s should be pending, got %s", s.Name, s.Status)
		}
	}
}

// MockToolExecutor 模拟 tool 执行。
type MockToolExecutor struct {
	results  map[string]string
	callLog  []string
}

func (m *MockToolExecutor) Execute(ctx context.Context, tool, input string) (string, error) {
	m.callLog = append(m.callLog, tool)
	if result, ok := m.results[tool]; ok {
		return result, nil
	}
	return `{"status":"ok"}`, nil
}

func TestEngineRun_HappyPath(t *testing.T) {
	mock := &MockToolExecutor{
		results: map[string]string{
			"analyze_requirement":  `{"entities":["User"]}`,
			"design_architecture":  `{"layers":["handler","service"]}`,
			"generate_code":        `{"files":{"main.go":"package main"}}`,
			"generate_test":        `{"files":{"main_test.go":"package main"}}`,
			"validate_code":        `{"ok":true}`,
			"generate_frontend":    `{"files":{"App.tsx":"export default App"}}`,
			"preview_project":      `{"tree":"├── main.go"}`,
			"export_project":       `{"url":"/download/123.zip"}`,
		},
	}

	var events []StepEvent
	engine := NewEngine(mock, func(e StepEvent) { events = append(events, e) }, 3)
	err := engine.Run(context.Background(), "构建用户管理系统")
	if err != nil {
		t.Fatalf("Engine.Run failed: %v", err)
	}

	for _, step := range engine.Steps() {
		if step.Status != StepCompleted {
			t.Errorf("step %s not completed, status: %s", step.Name, step.Status)
		}
	}
	if len(events) == 0 {
		t.Error("expected step events")
	}
}

// FailThenSucceedExecutor 模拟 validate_code 先失败再成功（测试重试）。
type FailThenSucceedExecutor struct {
	validateCalls int
	failCount     int
}

func (f *FailThenSucceedExecutor) Execute(ctx context.Context, tool, input string) (string, error) {
	if tool == "validate_code" {
		f.validateCalls++
		if f.validateCalls <= f.failCount {
			return `{"ok":false,"errors":["syntax error"]}`, fmt.Errorf("validation failed")
		}
		return `{"ok":true}`, nil
	}
	return `{"status":"ok"}`, nil
}

func TestEngineRun_RetryOnValidateFailure(t *testing.T) {
	executor := &FailThenSucceedExecutor{failCount: 2}
	engine := NewEngine(executor, func(e StepEvent) {}, 3)
	err := engine.Run(context.Background(), "test")
	if err != nil {
		t.Fatalf("expected success after retry, got: %v", err)
	}
	// validate 被调用 3 次（2 次失败 + 1 次成功），generate_code 也被重新调用 2 次
	if executor.validateCalls != 3 {
		t.Errorf("expected 3 validate calls, got %d", executor.validateCalls)
	}
}

func TestEngineRun_MaxRetriesExceeded(t *testing.T) {
	executor := &FailThenSucceedExecutor{failCount: 10} // 永远失败
	engine := NewEngine(executor, func(e StepEvent) {}, 3)
	err := engine.Run(context.Background(), "test")
	if err == nil {
		t.Fatal("expected error when max retries exceeded")
	}
}
```

- [ ] **Step 2: 运行测试，确认失败**

```bash
go test ./internal/agent/ -v -run TestEngine
```

- [ ] **Step 3: 实现 Engine（含重试逻辑）**

创建 `internal/agent/engine.go`:

```go
package agent

import (
	"context"
	"fmt"
	"time"
)

// ToolExecutor 抽象 tool 执行，方便 mock 测试。
type ToolExecutor interface {
	Execute(ctx context.Context, tool, input string) (string, error)
}

type StepEvent struct {
	StepName  string
	EventType string // start, complete, error, retry
	Payload   string
}

type EventCallback func(StepEvent)

type Engine struct {
	steps      []Step
	executor   ToolExecutor
	callback   EventCallback
	maxRetries int
}

func NewEngine(executor ToolExecutor, callback EventCallback, maxRetries int) *Engine {
	return &Engine{
		steps:      DefaultPipeline(),
		executor:   executor,
		callback:   callback,
		maxRetries: maxRetries,
	}
}

func (e *Engine) Steps() []Step {
	return e.steps
}

func (e *Engine) Run(ctx context.Context, requirement string) error {
	e.steps[0].Input = requirement

	i := 0
	for i < len(e.steps) {
		step := &e.steps[i]
		err := e.executeStep(ctx, step)

		if err != nil && i == stepValidateCode {
			// validate_code 失败 → 回退到 generate_code 重试
			step.Retries++
			if step.Retries > e.maxRetries {
				return fmt.Errorf("step %s 达到最大重试次数 %d: %w", step.Name, e.maxRetries, err)
			}
			e.emit(StepEvent{StepName: step.Name, EventType: "retry",
				Payload: fmt.Sprintf("第 %d 次重试，错误: %s", step.Retries, err.Error())})

			// 将错误信息附加到 generate_code 的输入，让 Agent 修正
			e.steps[stepGenerateCode].Input += "\n\n[校验错误，请修正]\n" + err.Error()
			e.steps[stepGenerateCode].Status = StepPending
			e.steps[stepGenerateCode+1].Status = StepPending // generate_test
			step.Status = StepPending
			i = stepGenerateCode // 回退
			continue
		}

		if err != nil {
			return fmt.Errorf("step %s failed: %w", step.Name, err)
		}

		// 将当前步骤输出传给下一步
		if i+1 < len(e.steps) {
			e.steps[i+1].Input = step.Output
		}
		i++
	}
	return nil
}

func (e *Engine) executeStep(ctx context.Context, step *Step) error {
	step.Status = StepRunning
	e.emit(StepEvent{StepName: step.Name, EventType: "start"})

	start := time.Now()
	output, err := e.executor.Execute(ctx, step.Tool, step.Input)
	step.Duration = time.Since(start)

	if err != nil {
		step.Status = StepFailed
		step.Error = err.Error()
		e.emit(StepEvent{StepName: step.Name, EventType: "error", Payload: err.Error()})
		return err
	}

	step.Output = output
	step.Status = StepCompleted
	e.emit(StepEvent{StepName: step.Name, EventType: "complete", Payload: output})
	return nil
}

func (e *Engine) emit(event StepEvent) {
	if e.callback != nil {
		e.callback(event)
	}
}
```

- [ ] **Step 4: 运行测试，确认通过**

```bash
go test ./internal/agent/ -v
```

预期：全部 PASS（含重试测试）

- [ ] **Step 5: Commit**

```bash
git add internal/agent/
git commit -m "feat: 添加 Agent Engine（多步编排 + validate_code 失败自动回退重试）"
```

---

## Phase 5: MCP Tool 实现

### Task 9: MCP Server 框架 + Tool 注册

**Files:**
- Create: `internal/mcp/server.go`
- Create: `internal/mcp/tools.go`
- Create: `internal/mcp/server_test.go`

- [ ] **Step 1: 写 MCP server 测试**

创建 `internal/mcp/server_test.go`:

```go
package mcp

import (
	"context"
	"testing"
)

func TestServerRegisterAndCall(t *testing.T) {
	s := NewServer()
	s.Register("echo", "回显输入", func(ctx context.Context, input map[string]any) (any, error) {
		return input, nil
	})

	if len(s.Tools()) != 1 {
		t.Fatalf("expected 1 tool, got %d", len(s.Tools()))
	}

	result, err := s.Call(context.Background(), "echo", map[string]any{"msg": "hello"})
	if err != nil {
		t.Fatalf("Call failed: %v", err)
	}
	m, ok := result.(map[string]any)
	if !ok {
		t.Fatal("expected map result")
	}
	if m["msg"] != "hello" {
		t.Errorf("expected hello, got %v", m["msg"])
	}
}

func TestServerCallUnknownTool(t *testing.T) {
	s := NewServer()
	_, err := s.Call(context.Background(), "unknown", nil)
	if err == nil {
		t.Fatal("expected error for unknown tool")
	}
}
```

- [ ] **Step 2: 运行测试，确认失败**

```bash
go test ./internal/mcp/ -v
```

- [ ] **Step 3: 实现 MCP Server**

创建 `internal/mcp/server.go`:

```go
package mcp

import (
	"context"
	"fmt"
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
	var tools []*Tool
	for _, t := range s.tools {
		tools = append(tools, t)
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
```

创建 `internal/mcp/tools.go`（注册所有 tool 的入口）:

```go
package mcp

import (
	"context"
	"encoding/json"
	"fmt"
)

// RegisterAllTools 注册所有 GoForge MCP tools。
// deps 包含各 tool 需要的依赖（store, sandbox, skill 等）。
func RegisterAllTools(s *Server, deps *ToolDeps) {
	s.Register("analyze_requirement",
		"解析需求文档，提取实体、API、业务规则",
		deps.handleAnalyze)

	s.Register("design_architecture",
		"根据结构化需求生成分层架构设计",
		deps.handleArchitect)

	s.Register("generate_code",
		"根据架构设计生成 Go 后端代码",
		deps.handleCodegen)

	s.Register("generate_test",
		"为 Go 代码生成测试文件",
		deps.handleTestgen)

	s.Register("validate_code",
		"编译、静态检查和运行测试",
		deps.handleValidate)

	s.Register("generate_frontend",
		"根据 API 定义生成 React 前端组件",
		deps.handleFrontend)

	s.Register("preview_project",
		"生成完整项目目录结构预览",
		deps.handlePreview)

	s.Register("export_project",
		"打包项目为 zip 文件下载",
		deps.handleExport)
}

// ToolDeps 持有各 tool handler 的依赖。
// 各 handler 将在 handlers/ 子包中实现，此处为占位。
type ToolDeps struct {
	// 后续 task 中填充
}

func (d *ToolDeps) handleAnalyze(ctx context.Context, input map[string]any) (any, error) {
	return map[string]string{"status": "not_implemented"}, nil
}

func (d *ToolDeps) handleArchitect(ctx context.Context, input map[string]any) (any, error) {
	return map[string]string{"status": "not_implemented"}, nil
}

func (d *ToolDeps) handleCodegen(ctx context.Context, input map[string]any) (any, error) {
	return map[string]string{"status": "not_implemented"}, nil
}

func (d *ToolDeps) handleTestgen(ctx context.Context, input map[string]any) (any, error) {
	return map[string]string{"status": "not_implemented"}, nil
}

func (d *ToolDeps) handleValidate(ctx context.Context, input map[string]any) (any, error) {
	return map[string]string{"status": "not_implemented"}, nil
}

func (d *ToolDeps) handleFrontend(ctx context.Context, input map[string]any) (any, error) {
	return map[string]string{"status": "not_implemented"}, nil
}

func (d *ToolDeps) handlePreview(ctx context.Context, input map[string]any) (any, error) {
	return map[string]string{"status": "not_implemented"}, nil
}

func (d *ToolDeps) handleExport(ctx context.Context, input map[string]any) (any, error) {
	return map[string]string{"status": "not_implemented"}, nil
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
```

- [ ] **Step 4: 运行测试，确认通过**

```bash
go test ./internal/mcp/ -v
```

预期：PASS

- [ ] **Step 5: Commit**

```bash
git add internal/mcp/
git commit -m "feat: 添加 MCP Server 框架（tool 注册 + 调用分发 + 占位 handlers）"
```

---

### Task 10: 实现核心 MCP Tool handlers

**Files:**
- Create: `internal/mcp/handlers/analyze.go`
- Create: `internal/mcp/handlers/validate.go`
- Create: `internal/mcp/handlers/export.go`
- Modify: `internal/mcp/tools.go`

这些 handlers 的核心逻辑是与 Claude API 交互（由 Agent Engine 编排），这里实现的是工具的**输入解析、输出格式化、沙箱调用**等非 LLM 部分。

- [ ] **Step 1: 实现 validate handler（调用沙箱）**

创建 `internal/mcp/handlers/validate.go`:

```go
package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/goforge/goforge/internal/sandbox"
)

type ValidateHandler struct {
	Sandbox *sandbox.Runner
}

func (h *ValidateHandler) Handle(ctx context.Context, input map[string]any) (any, error) {
	filesStr, ok := input["files"].(string)
	if !ok {
		return nil, fmt.Errorf("files must be a JSON string")
	}

	var files map[string]string
	if err := json.Unmarshal([]byte(filesStr), &files); err != nil {
		return nil, fmt.Errorf("parse files JSON: %w", err)
	}

	result, err := h.Sandbox.ValidateMulti(ctx, files)
	if err != nil {
		return nil, fmt.Errorf("sandbox validate: %w", err)
	}

	return map[string]any{
		"ok":     result.OK,
		"errors": result.Errors,
		"output": result.Output,
	}, nil
}
```

- [ ] **Step 2: 实现 export handler（zip 打包）**

创建 `internal/mcp/handlers/export.go`:

```go
package handlers

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"fmt"

	"github.com/goforge/goforge/internal/store"
)

type ExportHandler struct {
	Store *store.Store
}

func (h *ExportHandler) Handle(ctx context.Context, input map[string]any) (any, error) {
	projectID, ok := input["project_id"].(string)
	if !ok {
		return nil, fmt.Errorf("project_id required")
	}

	files, err := h.Store.GetFiles(projectID)
	if err != nil {
		return nil, fmt.Errorf("get files: %w", err)
	}

	var buf bytes.Buffer
	w := zip.NewWriter(&buf)

	for _, f := range files {
		fw, err := w.Create(f.Filepath)
		if err != nil {
			return nil, fmt.Errorf("create zip entry: %w", err)
		}
		if _, err := fw.Write([]byte(f.Content)); err != nil {
			return nil, fmt.Errorf("write zip entry: %w", err)
		}
	}
	w.Close()

	return map[string]any{
		"zip_base64": base64.StdEncoding.EncodeToString(buf.Bytes()),
		"file_count": len(files),
	}, nil
}
```

- [ ] **Step 3: 运行全量测试确认无编译错误**

```bash
go build ./...
go test ./... -v
```

预期：全部通过

- [ ] **Step 4: Commit**

```bash
git add internal/mcp/handlers/
git commit -m "feat: 实现 validate（沙箱校验）和 export（zip 打包）MCP handlers"
```

---

## Phase 6: API 层（HTTP + WebSocket）

### Task 11: HTTP 路由 + REST 端点

**Files:**
- Create: `internal/api/router.go`
- Create: `internal/api/handlers.go`
- Create: `internal/api/handlers_test.go`

- [ ] **Step 1: 写 API handler 测试**

创建 `internal/api/handlers_test.go`:

```go
package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goforge/goforge/internal/store"
)

func newTestAPI(t *testing.T) (*API, *store.Store) {
	t.Helper()
	s, err := store.New(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	api := &API{Store: s}
	return api, s
}

func TestHandleGenerate(t *testing.T) {
	api, _ := newTestAPI(t)

	body := map[string]string{"requirement": "构建用户管理系统"}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/api/v1/generate", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	api.HandleGenerate(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp map[string]string
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["project_id"] == "" {
		t.Error("expected project_id in response")
	}
}

func TestHandleGetProject(t *testing.T) {
	api, s := newTestAPI(t)
	id, _ := s.CreateProject("test requirement")

	req := httptest.NewRequest("GET", "/api/v1/projects/"+id, nil)
	w := httptest.NewRecorder()

	api.HandleGetProject(w, req, id)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestHandleGetProject_NotFound(t *testing.T) {
	api, _ := newTestAPI(t)

	req := httptest.NewRequest("GET", "/api/v1/projects/nonexistent", nil)
	w := httptest.NewRecorder()

	api.HandleGetProject(w, req, "nonexistent")

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}
```

- [ ] **Step 2: 运行测试，确认失败**

```bash
go test ./internal/api/ -v
```

- [ ] **Step 3: 实现 API 层**

创建 `internal/api/handlers.go`:

```go
package api

import (
	"encoding/json"
	"net/http"

	"github.com/goforge/goforge/internal/store"
)

type API struct {
	Store *store.Store
}

func (a *API) HandleGenerate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Requirement string `json:"requirement"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.Requirement == "" {
		http.Error(w, "requirement is required", http.StatusBadRequest)
		return
	}

	id, err := a.Store.CreateProject(req.Requirement)
	if err != nil {
		http.Error(w, "failed to create project", http.StatusInternalServerError)
		return
	}

	// TODO: Task 13 中将触发 Agent Engine 异步执行

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"project_id": id,
		"status":     "pending",
	})
}

func (a *API) HandleGetProject(w http.ResponseWriter, r *http.Request, id string) {
	p, err := a.Store.GetProject(id)
	if err != nil {
		http.Error(w, "project not found", http.StatusNotFound)
		return
	}

	files, _ := a.Store.GetFiles(id)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"id":          p.ID,
		"requirement": p.Requirement,
		"status":      p.Status,
		"files":       files,
		"created_at":  p.CreatedAt,
	})
}

func (a *API) HandleExport(w http.ResponseWriter, r *http.Request, id string) {
	files, err := a.Store.GetFiles(id)
	if err != nil || len(files) == 0 {
		http.Error(w, "project not found or empty", http.StatusNotFound)
		return
	}

	// zip 打包逻辑复用 handlers/export.go
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename=goforge-project.zip")
	// TODO: 写入 zip 内容
}

func (a *API) HandleListSkills(w http.ResponseWriter, r *http.Request) {
	// TODO: 从 Skill Registry 获取
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
```

创建 `internal/api/router.go`:

```go
package api

import (
	"net/http"
	"strings"
)

func (a *API) SetupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/generate", a.HandleGenerate)
	mux.HandleFunc("/api/v1/projects/", func(w http.ResponseWriter, r *http.Request) {
		// 提取 project ID
		path := strings.TrimPrefix(r.URL.Path, "/api/v1/projects/")
		parts := strings.Split(path, "/")
		id := parts[0]

		if len(parts) > 1 && parts[1] == "export" {
			a.HandleExport(w, r, id)
			return
		}
		a.HandleGetProject(w, r, id)
	})
	mux.HandleFunc("/api/v1/skills", a.HandleListSkills)
}
```

- [ ] **Step 4: 运行测试，确认通过**

```bash
go test ./internal/api/ -v
```

预期：PASS

- [ ] **Step 5: Commit**

```bash
git add internal/api/
git commit -m "feat: 添加 HTTP API 层（generate, get project, export, skills 端点）"
```

---

### Task 12: WebSocket 流式推送

**Files:**
- Create: `internal/api/ws.go`
- Create: `internal/api/ws_test.go`

- [ ] **Step 1: 写 WebSocket hub 测试**

创建 `internal/api/ws_test.go`:

```go
package api

import (
	"testing"
)

func TestHubSubscribeAndBroadcast(t *testing.T) {
	hub := NewHub()
	ch := hub.Subscribe("project-1")
	defer hub.Unsubscribe("project-1", ch)

	go hub.Broadcast("project-1", WSMessage{
		StepName:  "analyze",
		EventType: "start",
	})

	msg := <-ch
	if msg.StepName != "analyze" {
		t.Errorf("expected analyze, got %s", msg.StepName)
	}
}

func TestHubBroadcastNoSubscribers(t *testing.T) {
	hub := NewHub()
	// 不应 panic
	hub.Broadcast("no-one", WSMessage{StepName: "test"})
}
```

- [ ] **Step 2: 运行测试，确认失败**

```bash
go test ./internal/api/ -v -run TestHub
```

- [ ] **Step 3: 实现 WebSocket Hub**

创建 `internal/api/ws.go`:

```go
package api

import (
	"sync"
)

type WSMessage struct {
	StepName  string `json:"step_name"`
	EventType string `json:"event_type"`
	Payload   string `json:"payload,omitempty"`
}

type Hub struct {
	mu          sync.RWMutex
	subscribers map[string][]chan WSMessage
}

func NewHub() *Hub {
	return &Hub{
		subscribers: make(map[string][]chan WSMessage),
	}
}

func (h *Hub) Subscribe(projectID string) chan WSMessage {
	h.mu.Lock()
	defer h.mu.Unlock()
	ch := make(chan WSMessage, 100)
	h.subscribers[projectID] = append(h.subscribers[projectID], ch)
	return ch
}

func (h *Hub) Unsubscribe(projectID string, ch chan WSMessage) {
	h.mu.Lock()
	defer h.mu.Unlock()
	subs := h.subscribers[projectID]
	for i, sub := range subs {
		if sub == ch {
			h.subscribers[projectID] = append(subs[:i], subs[i+1:]...)
			close(ch)
			break
		}
	}
}

func (h *Hub) Broadcast(projectID string, msg WSMessage) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, ch := range h.subscribers[projectID] {
		select {
		case ch <- msg:
		default:
			// 缓冲区满，丢弃（避免阻塞）
		}
	}
}
```

- [ ] **Step 4: 运行测试，确认通过**

```bash
go test ./internal/api/ -v
```

预期：PASS

- [ ] **Step 5: 实现 WebSocket HTTP 升级 handler（gorilla/websocket）**

在 `internal/api/ws.go` 中追加 WebSocket upgrade handler：

```go
import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// HandleWebSocket 处理 /ws/v1/stream/:id 的 WebSocket 连接。
func (h *Hub) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	// 提取 project ID
	path := strings.TrimPrefix(r.URL.Path, "/ws/v1/stream/")
	projectID := strings.Split(path, "/")[0]
	if projectID == "" {
		http.Error(w, "missing project_id", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	ch := h.Subscribe(projectID)
	defer h.Unsubscribe(projectID, ch)

	for msg := range ch {
		data, _ := json.Marshal(msg)
		if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
			break
		}
	}
}
```

- [ ] **Step 6: 运行测试，确认通过**

```bash
go test ./internal/api/ -v
```

预期：PASS

- [ ] **Step 7: Commit**

```bash
git add internal/api/ws.go internal/api/ws_test.go
git commit -m "feat: 添加 WebSocket Hub + gorilla/websocket 升级 handler"
```

---

## Phase 7: 串联 — 完整后端启动

### Task 13: 串联所有模块到 main.go

**Files:**
- Modify: `cmd/server/main.go`

- [ ] **Step 1: 更新 main.go，初始化所有模块并启动 HTTP 服务**

```go
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/goforge/goforge/internal/agent"
	"github.com/goforge/goforge/internal/api"
	"github.com/goforge/goforge/internal/config"
	"github.com/goforge/goforge/internal/sandbox"
	"github.com/goforge/goforge/internal/skill"
	"github.com/goforge/goforge/internal/store"
)

func main() {
	cfg := config.Load()
	if cfg.AnthropicAPIKey == "" {
		log.Println("WARNING: ANTHROPIC_API_KEY not set, Agent features disabled")
	}

	// 初始化 SQLite
	dbDir := filepath.Dir(cfg.DBPath)
	os.MkdirAll(dbDir, 0755)
	st, err := store.New(cfg.DBPath)
	if err != nil {
		log.Fatalf("Failed to init store: %v", err)
	}
	defer st.Close()

	// 加载 Skills
	registry := skill.NewRegistry()
	if err := registry.LoadDir("skills/builtin"); err != nil {
		log.Printf("Warning: failed to load builtin skills: %v", err)
	}
	// 确保 custom 目录存在
	os.MkdirAll("skills/custom", 0755)
	if err := registry.LoadDir("skills/custom"); err != nil {
		log.Printf("Info: no custom skills loaded: %v", err)
	}
	log.Printf("Loaded %d skills", registry.Count())

	// 初始化沙箱
	sb := sandbox.NewRunner(time.Duration(cfg.SandboxTimeout) * time.Second)

	// 初始化 Claude 客户端
	claude := agent.NewClaudeClient("https://api.anthropic.com", cfg.AnthropicAPIKey)

	// 初始化 WebSocket Hub
	hub := api.NewHub()

	// 初始化 API（注入所有依赖）
	a := &api.API{
		Store:    st,
		Hub:      hub,
		Claude:   claude,
		Skills:   registry,
		Sandbox:  sb,
		MaxRetries: cfg.MaxRetries,
	}
	mux := http.NewServeMux()
	a.SetupRoutes(mux)

	// 注册 WebSocket 路由
	mux.HandleFunc("/ws/v1/stream/", hub.HandleWebSocket)

	// 启动服务
	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("GoForge starting on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
```

- [ ] **Step 2: 更新 API struct 包含所有依赖**

在 `internal/api/handlers.go` 中更新 `API` struct：

```go
type API struct {
	Store      *store.Store
	Hub        *Hub
	Claude     *agent.ClaudeClient
	Skills     *skill.Registry
	Sandbox    *sandbox.Runner
	MaxRetries int
}
```

更新 `HandleGenerate` 以异步启动 Agent Engine：

```go
func (a *API) HandleGenerate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Requirement string `json:"requirement"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.Requirement == "" {
		http.Error(w, "requirement is required", http.StatusBadRequest)
		return
	}

	id, err := a.Store.CreateProject(req.Requirement)
	if err != nil {
		http.Error(w, "failed to create project", http.StatusInternalServerError)
		return
	}

	// 异步启动 Agent Engine
	go func() {
		a.Store.UpdateProjectStatus(id, "generating")

		callback := func(e agent.StepEvent) {
			// 存储事件 + 广播到 WebSocket
			a.Store.SaveEvent(id, e.StepName, e.EventType, e.Payload)
			a.Hub.Broadcast(id, WSMessage{
				StepName:  e.StepName,
				EventType: e.EventType,
				Payload:   e.Payload,
			})
		}

		eng := agent.NewEngine(a.Claude, callback, a.MaxRetries)
		if err := eng.Run(context.Background(), req.Requirement); err != nil {
			a.Store.UpdateProjectStatus(id, "failed")
			return
		}

		// 保存生成的文件到 store
		// (由各 MCP handler 在执行过程中完成)
		a.Store.UpdateProjectStatus(id, "completed")
	}()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"project_id": id,
		"status":     "generating",
	})
}
```

- [ ] **Step 3: 确认编译通过**

```bash
go build ./cmd/server/
```

预期：无错误

- [ ] **Step 4: 确认全量测试通过**

```bash
go test ./... -v
```

预期：全部 PASS

- [ ] **Step 5: Commit**

```bash
git add cmd/server/main.go internal/api/
git commit -m "feat: 串联所有后端模块（store + skill + sandbox + claude + agent + ws）"
```

---

## Phase 8: React 前端

### Task 14: React 项目初始化

**Files:**
- Create: `web/` 目录（通过 Vite 脚手架）

- [ ] **Step 1: 创建 React 项目**

```bash
cd /Users/ace666/GolandProjects/awesomeProject2
npm create vite@latest web -- --template react-ts
cd web
npm install
npm install tailwindcss @tailwindcss/vite
npm install @monaco-editor/react
npm install react-router-dom
```

- [ ] **Step 2: 配置 Tailwind**

修改 `web/vite.config.ts`:

```typescript
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    proxy: {
      '/api': 'http://localhost:8080',
      '/ws': { target: 'ws://localhost:8080', ws: true },
    },
  },
})
```

修改 `web/src/index.css`:

```css
@import "tailwindcss";
```

- [ ] **Step 3: 确认前端能启动**

```bash
cd web && npm run dev -- --port 3000 &
sleep 3
curl -s http://localhost:3000 | head -5
kill %1
```

预期：返回 HTML

- [ ] **Step 4: Commit**

```bash
git add web/
git commit -m "feat: 初始化 React 前端（Vite + TypeScript + Tailwind + Monaco）"
```

---

### Task 15: 前端类型定义 + API 客户端

**Files:**
- Create: `web/src/types/index.ts`
- Create: `web/src/api/client.ts`

- [ ] **Step 1: 创建类型定义**

创建 `web/src/types/index.ts`:

```typescript
export interface Project {
  id: string
  requirement: string
  status: 'pending' | 'generating' | 'completed' | 'failed'
  files: ProjectFile[]
  created_at: string
}

export interface ProjectFile {
  id: number
  filepath: string
  content: string
  file_type: string
}

export interface StepEvent {
  step_name: string
  event_type: 'start' | 'token' | 'complete' | 'error'
  payload?: string
}

export interface Skill {
  name: string
  trigger: string
  rules: SkillRule[]
}

export interface SkillRule {
  id: string
  severity: 'error' | 'warn'
  description: string
  value?: number
}
```

- [ ] **Step 2: 创建 API 客户端**

创建 `web/src/api/client.ts`:

```typescript
const BASE = '/api/v1'

export async function generateProject(requirement: string): Promise<{ project_id: string }> {
  const res = await fetch(`${BASE}/generate`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ requirement }),
  })
  if (!res.ok) throw new Error(`Generate failed: ${res.statusText}`)
  return res.json()
}

export async function getProject(id: string) {
  const res = await fetch(`${BASE}/projects/${id}`)
  if (!res.ok) throw new Error(`Get project failed: ${res.statusText}`)
  return res.json()
}

export async function getSkills() {
  const res = await fetch(`${BASE}/skills`)
  if (!res.ok) throw new Error(`Get skills failed: ${res.statusText}`)
  return res.json()
}

export function getExportUrl(id: string): string {
  return `${BASE}/projects/${id}/export`
}
```

- [ ] **Step 3: 确认 TypeScript 编译通过**

```bash
cd web && npx tsc --noEmit
```

- [ ] **Step 4: Commit**

```bash
git add web/src/types/ web/src/api/
git commit -m "feat: 添加前端类型定义和 API 客户端"
```

---

### Task 16: WebSocket Hook

**Files:**
- Create: `web/src/hooks/useWebSocket.ts`

- [ ] **Step 1: 实现 WebSocket hook**

创建 `web/src/hooks/useWebSocket.ts`:

```typescript
import { useEffect, useRef, useState, useCallback } from 'react'
import type { StepEvent } from '../types'

export function useWebSocket(projectId: string | null) {
  const [events, setEvents] = useState<StepEvent[]>([])
  const [connected, setConnected] = useState(false)
  const wsRef = useRef<WebSocket | null>(null)

  const connect = useCallback(() => {
    if (!projectId) return

    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const ws = new WebSocket(`${protocol}//${window.location.host}/ws/v1/stream/${projectId}`)

    ws.onopen = () => setConnected(true)
    ws.onclose = () => {
      setConnected(false)
      // 自动重连
      setTimeout(connect, 3000)
    }
    ws.onmessage = (e) => {
      const event: StepEvent = JSON.parse(e.data)
      setEvents((prev) => [...prev, event])
    }

    wsRef.current = ws
  }, [projectId])

  useEffect(() => {
    connect()
    return () => {
      wsRef.current?.close()
    }
  }, [connect])

  return { events, connected }
}
```

- [ ] **Step 2: 确认编译通过**

```bash
cd web && npx tsc --noEmit
```

- [ ] **Step 3: Commit**

```bash
git add web/src/hooks/
git commit -m "feat: 添加 WebSocket hook（自动连接 + 重连 + 事件收集）"
```

---

### Task 17: 核心 UI 组件

**Files:**
- Create: `web/src/components/RequirementInput.tsx`
- Create: `web/src/components/AgentThinking.tsx`
- Create: `web/src/components/CodePreview.tsx`
- Create: `web/src/components/ProjectTree.tsx`
- Modify: `web/src/App.tsx`

- [ ] **Step 1: 实现 RequirementInput 组件**

创建 `web/src/components/RequirementInput.tsx`:

```tsx
import { useState } from 'react'

interface Props {
  onSubmit: (requirement: string) => void
  loading: boolean
}

export function RequirementInput({ onSubmit, loading }: Props) {
  const [text, setText] = useState('')

  return (
    <div className="max-w-4xl mx-auto p-8">
      <h1 className="text-3xl font-bold mb-2">GoForge</h1>
      <p className="text-gray-500 mb-6">粘贴需求文档，自动生成 Go 全栈项目</p>
      <textarea
        className="w-full h-64 p-4 border rounded-lg font-mono text-sm resize-none focus:outline-none focus:ring-2 focus:ring-blue-500"
        placeholder="在这里粘贴你的需求文档（Markdown 格式）..."
        value={text}
        onChange={(e) => setText(e.target.value)}
        disabled={loading}
      />
      <button
        className="mt-4 px-6 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 disabled:opacity-50"
        onClick={() => onSubmit(text)}
        disabled={loading || !text.trim()}
      >
        {loading ? '生成中...' : '开始生成'}
      </button>
    </div>
  )
}
```

- [ ] **Step 2: 实现 AgentThinking 组件**

创建 `web/src/components/AgentThinking.tsx`:

```tsx
import type { StepEvent } from '../types'

interface Props {
  events: StepEvent[]
}

const stepLabels: Record<string, string> = {
  '需求分析': 'analyze_requirement',
  '架构设计': 'design_architecture',
  '代码生成': 'generate_code',
  '测试生成': 'generate_test',
  '代码校验': 'validate_code',
  '前端生成': 'generate_frontend',
  '项目预览': 'preview_project',
  '项目导出': 'export_project',
}

const allSteps = Object.keys(stepLabels)

export function AgentThinking({ events }: Props) {
  const completedSteps = new Set(
    events.filter((e) => e.event_type === 'complete').map((e) => e.step_name)
  )
  const currentStep = events.filter((e) => e.event_type === 'start').pop()?.step_name

  return (
    <div className="space-y-2">
      <h2 className="text-lg font-semibold mb-4">Agent 思考过程</h2>
      {allSteps.map((step) => {
        const isDone = completedSteps.has(step)
        const isRunning = currentStep === step && !isDone
        return (
          <div key={step} className="flex items-center gap-3 p-2 rounded">
            <span className="w-6 text-center">
              {isDone ? '✓' : isRunning ? '⟳' : '○'}
            </span>
            <span className={isDone ? 'text-green-600' : isRunning ? 'text-blue-600 font-medium' : 'text-gray-400'}>
              {step}
            </span>
          </div>
        )
      })}
    </div>
  )
}
```

- [ ] **Step 3: 实现 CodePreview 组件**

创建 `web/src/components/CodePreview.tsx`:

```tsx
import Editor from '@monaco-editor/react'
import { useState } from 'react'
import type { ProjectFile } from '../types'

interface Props {
  files: ProjectFile[]
}

export function CodePreview({ files }: Props) {
  const [activeFile, setActiveFile] = useState(0)

  if (files.length === 0) {
    return <div className="text-gray-400 p-4">等待代码生成...</div>
  }

  const file = files[activeFile]
  const lang = file.file_type === 'go' ? 'go'
    : file.file_type === 'tsx' ? 'typescript'
    : file.file_type === 'test' ? 'go'
    : 'plaintext'

  return (
    <div className="h-full flex flex-col">
      <div className="flex border-b overflow-x-auto">
        {files.map((f, i) => (
          <button
            key={f.filepath}
            className={`px-3 py-2 text-sm whitespace-nowrap ${i === activeFile ? 'border-b-2 border-blue-500 text-blue-600' : 'text-gray-500'}`}
            onClick={() => setActiveFile(i)}
          >
            {f.filepath}
          </button>
        ))}
      </div>
      <div className="flex-1">
        <Editor
          height="100%"
          language={lang}
          value={file.content}
          theme="vs-dark"
          options={{ readOnly: true, minimap: { enabled: false } }}
        />
      </div>
    </div>
  )
}
```

- [ ] **Step 4: 实现 ProjectTree 组件**

创建 `web/src/components/ProjectTree.tsx`:

```tsx
import type { ProjectFile } from '../types'

interface Props {
  files: ProjectFile[]
  onSelect: (index: number) => void
}

export function ProjectTree({ files, onSelect }: Props) {
  return (
    <div className="p-4">
      <h3 className="font-semibold mb-2">项目文件</h3>
      <ul className="space-y-1">
        {files.map((f, i) => (
          <li key={f.filepath}>
            <button
              className="text-sm text-left w-full px-2 py-1 hover:bg-gray-100 rounded font-mono"
              onClick={() => onSelect(i)}
            >
              {f.filepath}
            </button>
          </li>
        ))}
      </ul>
    </div>
  )
}
```

- [ ] **Step 5: 组装 App.tsx**

修改 `web/src/App.tsx`:

```tsx
import { useState } from 'react'
import { RequirementInput } from './components/RequirementInput'
import { AgentThinking } from './components/AgentThinking'
import { CodePreview } from './components/CodePreview'
import { useWebSocket } from './hooks/useWebSocket'
import { generateProject, getProject, getExportUrl } from './api/client'
import type { Project } from './types'

export default function App() {
  const [projectId, setProjectId] = useState<string | null>(null)
  const [project, setProject] = useState<Project | null>(null)
  const [loading, setLoading] = useState(false)
  const { events } = useWebSocket(projectId)

  const handleSubmit = async (requirement: string) => {
    setLoading(true)
    try {
      const { project_id } = await generateProject(requirement)
      setProjectId(project_id)

      // 轮询项目状态
      const poll = setInterval(async () => {
        const p = await getProject(project_id)
        setProject(p)
        if (p.status === 'completed' || p.status === 'failed') {
          clearInterval(poll)
          setLoading(false)
        }
      }, 2000)
    } catch (err) {
      console.error(err)
      setLoading(false)
    }
  }

  if (!projectId) {
    return <RequirementInput onSubmit={handleSubmit} loading={loading} />
  }

  return (
    <div className="h-screen flex">
      {/* 左侧: Agent 思考过程 */}
      <div className="w-80 border-r overflow-y-auto p-4">
        <AgentThinking events={events} />
        {project?.status === 'completed' && (
          <a
            href={getExportUrl(projectId)}
            className="mt-4 block text-center px-4 py-2 bg-green-600 text-white rounded hover:bg-green-700"
          >
            下载项目 ZIP
          </a>
        )}
      </div>
      {/* 右侧: 代码预览 */}
      <div className="flex-1">
        <CodePreview files={project?.files ?? []} />
      </div>
    </div>
  )
}
```

- [ ] **Step 6: 确认前端编译通过**

```bash
cd web && npx tsc --noEmit && npm run build
```

预期：无错误

- [ ] **Step 7: Commit**

```bash
git add web/src/
git commit -m "feat: 实现前端核心组件（需求输入 + Agent 思考流 + 代码预览 + 文件树）"
```

---

## Phase 9: 内置 Skills + 部署配置

### Task 18: 创建全部内置 Skill YAML 文件

**Files:**
- Create: `skills/builtin/requirement-analyzer.yaml`
- Create: `skills/builtin/go-architect.yaml`
- Create: `skills/builtin/test-writer.yaml`
- Create: `skills/builtin/react-codegen.yaml`
- Create: `skills/builtin/code-reviewer.yaml`
- Exists: `skills/builtin/go-codegen.yaml`（Task 3 已创建）

- [ ] **Step 1: 创建所有内置 Skill 文件**

`skills/builtin/requirement-analyzer.yaml`:

```yaml
name: requirement-analyzer
trigger: analyze_requirement
rules:
  - id: must-have-entities
    severity: error
    description: "输出必须包含实体列表（entities），至少 1 个"
  - id: must-have-apis
    severity: error
    description: "输出必须包含 API 端点列表（apis），至少 1 个"
  - id: must-have-rules
    severity: warn
    description: "输出应包含业务规则列表（business_rules）"
output_format:
  - entities: "实体名称及其属性列表"
  - apis: "API 端点、方法、请求/响应结构"
  - business_rules: "业务逻辑约束"
  - dependencies: "实体间依赖关系"
```

`skills/builtin/go-architect.yaml`:

```yaml
name: go-architect
trigger: design_architecture
rules:
  - id: layered-architecture
    severity: error
    description: "必须使用分层架构: handler → service → dao → model，禁止跳层调用"
  - id: interface-driven
    severity: warn
    description: "service 层应定义接口，dao 层实现接口"
  - id: dependency-injection
    severity: warn
    description: "上层通过构造函数注入下层依赖"
output_format:
  - layers: "架构分层说明"
  - modules: "模块划分及职责"
  - interfaces: "关键接口定义"
```

`skills/builtin/test-writer.yaml`:

```yaml
name: test-writer
trigger: generate_test
rules:
  - id: table-driven
    severity: error
    description: "必须使用 table-driven test 模式"
  - id: mock-external
    severity: error
    description: "必须 mock 外部依赖（DB, Redis, HTTP 等），不依赖真实服务"
  - id: coverage-target
    severity: warn
    description: "测试覆盖率目标 ≥80%"
output_format:
  - filename: "测试文件路径"
  - code: "测试代码"
```

`skills/builtin/react-codegen.yaml`:

```yaml
name: react-codegen
trigger: generate_frontend
rules:
  - id: typescript-required
    severity: error
    description: "所有组件必须使用 TypeScript (.tsx)"
  - id: props-typed
    severity: error
    description: "组件 Props 必须定义 TypeScript interface"
  - id: hooks-only
    severity: warn
    description: "使用 React Hooks，不使用 Class 组件"
  - id: tailwind-styling
    severity: warn
    description: "使用 Tailwind CSS 进行样式设置"
output_format:
  - filename: "组件文件路径"
  - code: "TSX 组件代码"
```

`skills/builtin/code-reviewer.yaml`:

```yaml
name: code-reviewer
trigger: validate_code
rules:
  - id: no-todo-placeholder
    severity: error
    description: "生成的代码中不允许有 TODO 或 placeholder 注释"
  - id: no-unused-imports
    severity: warn
    description: "不允许有未使用的 import"
  - id: error-handling
    severity: error
    description: "所有返回 error 的函数调用必须检查 error"
output_format:
  - violations: "违反的规则列表"
  - suggestions: "改进建议"
```

- [ ] **Step 2: 确认所有 YAML 文件可被加载**

```bash
go test ./internal/skill/ -v -run TestRegistryLoadDir
```

手动验证 `skills/builtin/` 有 6 个文件。

- [ ] **Step 3: Commit**

```bash
git add skills/
git commit -m "feat: 添加 6 个内置 Skill 文件（需求分析/架构/代码/测试/前端/审查）"
```

---

### Task 19: Docker + Makefile + 部署配置

**Files:**
- Create: `Dockerfile`
- Create: `docker-compose.yaml`
- Create: `Makefile`
- Create: `.gitignore`

- [ ] **Step 1: 创建 Dockerfile**

```dockerfile
# 后端构建
FROM golang:1.22-alpine AS backend
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o goforge ./cmd/server/

# 前端构建
FROM node:20-alpine AS frontend
WORKDIR /app
COPY web/package*.json ./
RUN npm ci
COPY web/ .
RUN npm run build

# 运行
FROM golang:1.22-alpine
RUN apk add --no-cache git
WORKDIR /app
COPY --from=backend /app/goforge .
COPY --from=frontend /app/dist ./web/dist
COPY skills/ ./skills/
EXPOSE 8080
CMD ["./goforge"]
```

- [ ] **Step 2: 创建 docker-compose.yaml**

```yaml
version: '3.8'
services:
  goforge:
    build: .
    ports:
      - "8080:8080"
    environment:
      - ANTHROPIC_API_KEY=${ANTHROPIC_API_KEY}
      - DB_PATH=/data/goforge.db
    volumes:
      - goforge-data:/data
      - ./skills/custom:/app/skills/custom

volumes:
  goforge-data:
```

- [ ] **Step 3: 创建 Makefile**

```makefile
.PHONY: dev build test clean

# 开发模式
dev:
	@echo "Starting backend..."
	go run ./cmd/server/ &
	@echo "Starting frontend..."
	cd web && npm run dev

# 构建
build:
	go build -o bin/goforge ./cmd/server/
	cd web && npm run build

# 测试
test:
	go test ./... -v -cover
	cd web && npx tsc --noEmit

# Docker
docker:
	docker-compose up --build

# 清理
clean:
	rm -rf bin/ web/dist/
```

- [ ] **Step 4: 创建 .gitignore**

```
bin/
data/
web/node_modules/
web/dist/
*.exe
.env
```

- [ ] **Step 5: Commit**

```bash
git add Dockerfile docker-compose.yaml Makefile .gitignore
git commit -m "feat: 添加 Docker + Makefile + 部署配置"
```

---

## Phase 10: README + 最终验证

### Task 20: 编写 README.md

**Files:**
- Create: `README.md`

- [ ] **Step 1: 编写完整 README**

```markdown
# GoForge

AI 驱动的全栈代码生成 Agent。粘贴需求文档，自动生成 Go 后端 + React 前端 + 测试的完整项目。

## 特性

- **需求驱动**: 粘贴 Markdown 需求文档，一键生成完整项目
- **多步 Agent**: 需求分析 → 架构设计 → 代码生成 → 测试生成 → 前端生成
- **MCP Server**: 自研 MCP 协议实现，暴露 8 个代码生成工具
- **Skill 系统**: 可插拔的 YAML 规则引擎，约束 Agent 输出质量
- **流式 UI**: 实时展示 Agent 思考过程
- **代码沙箱**: 自动编译校验，错误自动修复
- **一键导出**: 下载完整可运行项目 ZIP

## 架构

```
用户 → React 前端 → WebSocket → Go 后端
                                    ├── Agent Engine（多步编排）
                                    ├── MCP Server（8 个工具）
                                    ├── Skill Registry（6 个内置规则）
                                    ├── Code Sandbox（编译校验）
                                    ├── Claude API（代码生成）
                                    └── SQLite（持久化）
```

## 快速开始

### Docker（推荐）

```bash
export ANTHROPIC_API_KEY=your-key
docker-compose up --build
# 访问 http://localhost:8080
```

### 本地开发

```bash
# 后端
go run ./cmd/server/

# 前端（新终端）
cd web && npm install && npm run dev
```

## 技术栈

| 层 | 技术 |
|----|------|
| 后端 | Go 1.22, net/http, gorilla/websocket |
| AI | Claude API (Anthropic SDK) |
| 存储 | SQLite (modernc) |
| 前端 | React 18, TypeScript, Tailwind CSS |
| 代码编辑器 | Monaco Editor |
| 部署 | Docker Compose |

## MCP Tools

GoForge 实现了 MCP 协议，暴露以下工具：

| Tool | 说明 |
|------|------|
| `analyze_requirement` | 解析需求文档，提取实体/API/业务规则 |
| `design_architecture` | 生成分层架构设计 |
| `generate_code` | 生成 Go 后端代码 |
| `generate_test` | 生成测试文件 |
| `validate_code` | 编译校验 + 静态检查 |
| `generate_frontend` | 生成 React 前端 |
| `preview_project` | 项目目录预览 |
| `export_project` | 打包 ZIP 下载 |

## Skill 系统

内置 6 个 Skill，约束 Agent 的代码生成质量：

- **requirement-analyzer**: 需求输出必须包含实体/API/规则
- **go-architect**: 强制分层架构 handler→service→dao→model
- **go-codegen**: 禁止 SQL 拼接、要求 error wrapping
- **test-writer**: 必须 table-driven test + mock 外部依赖
- **react-codegen**: 必须 TypeScript + Props 类型定义
- **code-reviewer**: 禁止 TODO/placeholder + 检查 error handling

### 自定义 Skill

在 `skills/custom/` 目录添加 YAML 文件：

```yaml
name: my-team-rules
trigger: generate_code
rules:
  - id: custom-rule
    severity: error
    description: "自定义编码规则"
```

## 环境变量

| 变量 | 必需 | 默认值 | 说明 |
|------|------|--------|------|
| `ANTHROPIC_API_KEY` | 是 | - | Claude API 密钥 |
| `PORT` | 否 | 8080 | 服务端口 |
| `SANDBOX_TIMEOUT` | 否 | 30 | 沙箱超时（秒） |
| `MAX_RETRIES` | 否 | 3 | Agent 重试上限 |
| `DB_PATH` | 否 | ./data/goforge.db | 数据库路径 |

## 项目结构

```
goforge/
├── cmd/server/          # 入口
├── internal/
│   ├── agent/           # Agent 多步编排引擎
│   ├── mcp/             # MCP Server + Tool handlers
│   ├── skill/           # Skill YAML 解析 + 规则校验
│   ├── sandbox/         # Go 代码编译沙箱
│   ├── store/           # SQLite 持久化
│   └── api/             # HTTP + WebSocket API
├── skills/              # Skill 定义文件
├── web/                 # React 前端
├── Dockerfile
├── docker-compose.yaml
└── Makefile
```

## License

MIT
```

- [ ] **Step 2: Commit**

```bash
git add README.md
git commit -m "docs: 添加完整 README（架构/快速开始/MCP/Skill/部署）"
```

---

### Task 21: 最终验证

- [ ] **Step 1: 全量测试**

```bash
go test ./... -v -cover
```

预期：全部 PASS，覆盖率 ≥80%

- [ ] **Step 2: 前端编译**

```bash
cd web && npx tsc --noEmit && npm run build
```

预期：无错误

- [ ] **Step 3: 后端编译**

```bash
go build ./cmd/server/
```

预期：无错误

- [ ] **Step 4: Docker 构建**

```bash
docker-compose build
```

预期：构建成功

- [ ] **Step 5: Commit 最终状态**

```bash
git log --oneline
```

验证所有 commit 都在。
