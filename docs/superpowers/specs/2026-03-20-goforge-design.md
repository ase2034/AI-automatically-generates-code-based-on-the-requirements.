# GoForge - 设计规格文档

**日期**: 2026-03-20
**状态**: 草稿
**作者**: GoForge Team

## 概述

GoForge 是一个 AI 驱动的全栈代码生成 Agent。用户粘贴需求文档，Agent 自动生成完整的 Go 后端 + React 前端项目（含测试），开箱即用。

**目标用户**: 希望从自然语言需求快速生成全栈 Go 项目的开发者。

## 目标

1. 需求文档输入 → 可运行的全栈项目输出
2. 自研 MCP Server，暴露代码生成工具
3. 可插拔 Skill 系统，约束 Agent 行为并强制执行编码规范
4. 流式 UI 展示 Agent 多步推理过程
5. 一键导出生成项目为 zip 下载

## 非目标

- CI/CD 流水线集成（后续迭代）
- GitHub 仓库自动创建（后续迭代）
- 多语言后端支持（MVP 仅支持 Go）
- 认证/鉴权（MVP 为单用户自托管工具）
- 多租户并发（MVP 单次生成排队）

## 架构

```
┌─────────────────────────────────────────────┐
│              React 前端                      │
│  需求输入 → Agent 思考流 → 代码预览 → 下载   │
└──────────────────┬──────────────────────────┘
                   │ WebSocket（流式）
┌──────────────────▼──────────────────────────┐
│              Go 后端（API + MCP Host）       │
│  ┌──────────┐ ┌──────────┐ ┌─────────────┐  │
│  │ Agent    │ │ Skill    │ │ MCP Server  │  │
│  │ Engine   │ │ Registry │ │（进程内）     │  │
│  └────┬─────┘ └────┬─────┘ └──────┬──────┘  │
│       │            │              │          │
│  ┌────▼────────────▼──────────────▼───────┐  │
│  │         Claude API (Anthropic)         │  │
│  └────────────────────────────────────────┘  │
│  ┌────────────────────────────────────────┐  │
│  │         SQLite（项目持久化）            │  │
│  └────────────────────────────────────────┘  │
└──────────────────────────────────────────────┘
```

### MCP 拓扑说明

Go 后端同时扮演 **MCP Host** 和 **MCP Server** 两个角色：

- **MCP Host**: 调用 Claude API，将 MCP Tool 注册为 Claude 的可用工具
- **MCP Server**: Tool 的具体实现以进程内函数调用的方式执行（非 stdio 子进程）
- 对外也暴露标准 MCP SSE 端点，支持外部 MCP Client（如 Claude Desktop）直接连接

这样做的好处是 MVP 阶段无需管理子进程，同时保留了标准 MCP 协议的扩展能力。

### 核心模块

#### 1. Agent Engine（`internal/agent/`）

多步编排引擎，驱动代码生成流水线：

```
Step 1: analyze_requirement  → 结构化需求（实体、API、规则）
Step 2: design_architecture  → 架构设计（分层、模块划分）
Step 3: generate_code        → Go 后端代码（handler/service/dao/model）
Step 4: generate_test        → Go 测试文件（table-driven, mock 外部依赖）
Step 5: validate_code        → 编译检查 + go vet + 运行测试
Step 6: generate_frontend    → React 组件（对接后端 API）
Step 7: preview_project      → 完整目录结构预览
Step 8: export_project       → 打包为 zip 下载
```

如果 `validate_code` 发现错误，Agent 回退修复并重新校验（最多 3 次）。

每一步通过 WebSocket 流式推送进度到前端。

**关键类型**:

```go
type Step struct {
    Name     string
    Tool     string        // 对应的 MCP tool
    Input    any           // 每步有具体类型定义
    Output   any
    Status   StepStatus    // pending/running/completed/failed
    Duration time.Duration
}

type Engine struct {
    projectID string
    steps     []Step
    skills    *skill.Registry
    mcp       *mcp.Server
    claude    *anthropic.Client
    streamer  *stream.Writer
    store     *store.Store
}
```

Engine 按请求实例化，每个生成任务独立一个 Engine 实例。

#### 2. MCP Server（`internal/mcp/`）

GoForge 实现 MCP 协议，暴露以下工具供 Claude 调用：

| Tool | 输入 | 输出 |
|------|------|------|
| `analyze_requirement` | Markdown 需求文本 | 结构化 JSON：实体、API 端点、业务规则、依赖关系 |
| `design_architecture` | 结构化需求 | 分层架构定义、模块划分、接口设计 |
| `generate_code` | 模块定义 + 架构约束 | Go 源文件（handler, service, dao, model） |
| `generate_test` | Go 源代码 | `_test.go` 文件 |
| `validate_code` | Go 源代码 | 编译错误、vet 警告、lint 问题、测试结果 |
| `generate_frontend` | API schema（端点 + 类型） | React TSX 组件 + hooks |
| `preview_project` | 生成的模块列表 | 目录树结构 |
| `export_project` | 项目 ID | zip 下载链接 |

#### 3. Skill 系统（`internal/skill/`）

声明式 YAML 规则，约束 Agent 每一步的行为。

**Skill 文件格式**:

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

**内置 Skills**:

| Skill | 触发 | 核心规则 |
|-------|------|---------|
| `requirement-analyzer` | `analyze_requirement` | 输出必须包含：实体列表、API 列表、业务规则、依赖图 |
| `go-architect` | `design_architecture` | 强制分层：handler → service → dao → model，禁止跳层 |
| `go-codegen` | `generate_code` | 参数化查询、error wrapping、禁止裸 goroutine、函数 ≤50 行 |
| `test-writer` | `generate_test` | 覆盖率 ≥80%、table-driven tests、mock 外部依赖 |
| `react-codegen` | `generate_frontend` | TypeScript、Props 类型定义、hooks 不用 class |
| `code-reviewer` | `validate_code` | 自动审查违反 Skill 规则的代码，违反则要求重新生成 |

**自定义 Skills**: 用户在 `skills/custom/` 目录添加 `.yaml` 文件，启动时自动加载。

**执行机制（双重校验）**:

```
Agent 调用 MCP tool
  → Skill Registry 按 trigger 匹配 Skills
  → 第一层：Prompt 注入 — 将规则注入 Claude system prompt，引导生成
  → Claude 生成输出
  → 第二层：程序化校验 — Enforcer 对输出做静态检查
      ├─ 结构性规则（函数行数、命名规范）→ Go AST 分析
      ├─ 模式匹配规则（SQL 拼接检测）→ 正则匹配
      └─ 语义规则（架构分层）→ import 路径分析
  → 违反？→ 附带错误信息让 Agent 重新生成
  → 通过？→ 进入下一步
```

#### 4. 代码沙箱（`internal/sandbox/`）

隔离环境用于编译和校验生成的 Go 代码。

- 在临时目录执行 `go build`、`go vet`、`go test`
- **依赖解决**：沙箱内预置 Go 工具链 + 常用模块缓存（`GOMODCACHE`），支持标准库和常见第三方库（gin, gorm, sqlx 等），无需运行时下载
- 超时：每次操作 30 秒
- 返回结构化错误输出，供 Agent 自我修正

#### 5. 持久化（`internal/store/`）

使用 SQLite 存储项目数据，零配置部署。

```sql
-- 项目记录
CREATE TABLE projects (
    id          TEXT PRIMARY KEY,
    requirement TEXT NOT NULL,
    status      TEXT NOT NULL DEFAULT 'pending',  -- pending/generating/completed/failed
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 生成的文件
CREATE TABLE project_files (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    project_id TEXT NOT NULL REFERENCES projects(id),
    filepath   TEXT NOT NULL,
    content    TEXT NOT NULL,
    file_type  TEXT NOT NULL  -- go/test/tsx/yaml/other
);

-- Agent 步骤日志（支持 WebSocket 重连回放）
CREATE TABLE step_events (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    project_id TEXT NOT NULL REFERENCES projects(id),
    step_name  TEXT NOT NULL,
    event_type TEXT NOT NULL,  -- start/token/complete/error
    payload    TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

`step_events` 表支持 WebSocket 断线重连时的事件回放。

#### 6. API 层（`internal/api/`）

| 端点 | 方法 | 说明 |
|------|------|------|
| `/api/v1/generate` | POST | 提交需求文本，开始生成 |
| `/api/v1/projects/:id` | GET | 获取项目状态和生成的文件 |
| `/api/v1/projects/:id/export` | GET | 下载项目 zip |
| `/api/v1/skills` | GET | 列出活跃 Skills |
| `/api/v1/skills` | POST | 上传自定义 Skill |
| `/ws/v1/stream/:id` | WS | 流式推送 Agent 思考过程 |

## Claude API 使用策略

| 项目 | 选择 |
|------|------|
| 模型 | `claude-sonnet-4-20250514`（性价比最优，代码能力强） |
| Prompt 策略 | System prompt = 角色设定 + 当前步骤 Skill 规则；User message = 需求 + 上下文 |
| Token 预算 | 单步最大 8192 output tokens；总项目预算 ~50k tokens |
| 上下文管理 | 每步只传入该步所需的上下文（需求摘要 + 前一步输出），避免累积超窗口 |
| 流式输出 | 使用 streaming API，逐 token 推送到前端 |
| 预估成本 | 单次完整生成约 $0.05-0.15（取决于需求复杂度） |

## 前端设计

### 页面

1. **首页**: 需求输入文本框 + "生成"按钮
2. **生成视图**: 左右分栏 — 左侧 Agent 思考步骤（流式），右侧代码预览（语法高亮）
3. **项目浏览器**: 文件树 + 代码查看器 + 下载按钮
4. **Skill 管理**: 查看/添加/切换 Skills

### 核心组件

| 组件 | 用途 |
|------|------|
| `RequirementInput` | Markdown 编辑器，粘贴需求文档 |
| `AgentThinking` | 实时展示 Agent 推理步骤，流式 token 输出 |
| `CodePreview` | 语法高亮代码查看器，支持文件 tab 切换 |
| `ProjectTree` | 生成项目的目录树 |
| `SkillManager` | Skills 的增删改查界面 |

### 前端技术栈

- React 18 + TypeScript
- Tailwind CSS
- Monaco Editor（代码展示）
- WebSocket（流式通信）

## 数据流

```
1. 用户粘贴需求 → POST /api/v1/generate
2. 后端创建项目记录（SQLite），返回项目 ID
3. 前端通过 WebSocket 连接 /ws/v1/stream/:id
4. Agent Engine 逐步执行：
   a. 每步：匹配 MCP tool → 加载 Skill 规则 → 调用 Claude API
   b. 流式推送 Claude 响应 token 到前端
   c. Enforcer 校验输出是否符合 Skill 规则
   d. 校验失败 → 附带错误重试（最多 3 次）
   e. 步骤完成 → 存入 step_events + 推送结果
5. 全部完成 → 项目就绪
6. 用户预览代码，通过 /api/v1/projects/:id/export 下载 zip
```

## 错误处理

| 场景 | 处理方式 |
|------|---------|
| Claude API 限流 | 指数退避重试，最多 3 次，通知用户 |
| 代码校验失败 | Agent 自我修正最多 3 次，仍失败则展示错误给用户 |
| Skill 规则违反 | 阻止当前步骤，显示违反详情，Agent 重新生成 |
| WebSocket 断连 | 前端自动重连，从 step_events 回放错过的事件 |
| 沙箱超时 | 终止进程，返回超时错误给 Agent |

## 项目结构

```
goforge/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── agent/
│   │   ├── engine.go          # 多步编排引擎
│   │   ├── step.go            # 步骤定义
│   │   └── stream.go          # 流式输出
│   ├── mcp/
│   │   ├── server.go          # MCP 协议处理
│   │   ├── tools.go           # Tool 注册
│   │   └── handlers/
│   │       ├── analyze.go     # 需求分析
│   │       ├── architect.go   # 架构设计
│   │       ├── codegen.go     # 代码生成
│   │       ├── testgen.go     # 测试生成
│   │       ├── validate.go    # 代码校验 + 测试执行
│   │       ├── frontend.go    # 前端生成
│   │       └── export.go      # 项目导出
│   ├── skill/
│   │   ├── registry.go        # Skill 加载/匹配
│   │   ├── parser.go          # YAML 解析
│   │   └── enforcer.go        # 规则校验（AST + 正则）
│   ├── sandbox/
│   │   └── runner.go          # 编译沙箱
│   ├── store/
│   │   └── sqlite.go          # SQLite 持久化
│   └── api/
│       ├── router.go
│       ├── ws.go              # WebSocket + 事件回放
│       └── handlers.go
├── skills/
│   ├── builtin/
│   │   ├── requirement-analyzer.yaml
│   │   ├── go-architect.yaml
│   │   ├── go-codegen.yaml
│   │   ├── test-writer.yaml
│   │   ├── react-codegen.yaml
│   │   └── code-reviewer.yaml
│   └── custom/
├── web/
│   ├── src/
│   │   ├── components/
│   │   │   ├── RequirementInput.tsx
│   │   │   ├── AgentThinking.tsx
│   │   │   ├── CodePreview.tsx
│   │   │   ├── ProjectTree.tsx
│   │   │   └── SkillManager.tsx
│   │   ├── hooks/
│   │   │   └── useWebSocket.ts
│   │   └── App.tsx
│   └── package.json
├── Dockerfile
├── docker-compose.yaml
├── Makefile
├── README.md
└── go.mod
```

## 部署

| 方式 | 说明 |
|------|------|
| Docker Compose | `docker-compose up` — 前端 + 后端一起启动，沙箱在后端进程内以临时目录隔离 |
| GitHub Actions | push 自动跑测试 + 构建 Docker 镜像 |
| 云部署 | fly.io 或 Railway，README 放演示链接 |

## 测试策略

- **单元测试**: 每个 MCP tool handler、Skill parser、Skill enforcer
- **集成测试**: Agent Engine 端到端（mock Claude API）
- **E2E 测试**: Playwright 测前端 WebSocket 流程
- **覆盖率目标**: ≥80%

## 环境变量

| 变量 | 必需 | 说明 |
|------|------|------|
| `ANTHROPIC_API_KEY` | 是 | Claude API 密钥 |
| `PORT` | 否 | 服务端口（默认 8080） |
| `SANDBOX_TIMEOUT` | 否 | 代码校验超时秒数（默认 30） |
| `MAX_RETRIES` | 否 | Agent 每步重试上限（默认 3） |
| `DB_PATH` | 否 | SQLite 数据库路径（默认 `./data/goforge.db`） |

## 成功标准

1. 用户粘贴需求文档，能得到可运行的 Go + React 项目
2. Agent 思考过程通过流式 UI 实时可见
3. 生成的代码通过 `go build` 和 `go vet` 无错误
4. Skills 有效约束代码质量（无 SQL 拼接、正确 error handling 等）
5. 项目可导出为 zip，`go run` + `npm start` 即可运行
6. 部署到公网，可通过 URL 访问演示