# GoForge

GoForge 是一个 AI 驱动的全栈代码生成 Agent。用户粘贴需求文档，系统按多步流水线生成 Go 后端、React 前端和测试代码，并通过 WebSocket 持续回传执行过程。

## 特性

- 需求驱动：从 Markdown 需求出发，串联需求分析、架构设计、代码生成、测试生成和导出。
- Agent Pipeline：内置 8 个步骤，支持 `validate_code` 失败后的自动回退重试。
- Skill 系统：YAML 声明式规则，可按 trigger 注入约束并做静态校验。
- SQLite 持久化：保存项目、文件和步骤事件，便于回放和导出。
- WebSocket 推送：前端可实时查看 Agent 执行进度。
- 项目导出：后端可将已保存文件打包成 ZIP 下载。

## 架构

```text
React UI
  ├── RequirementInput / SkillManager
  ├── AgentThinking / ProjectTree / CodePreview
  └── WebSocket + REST

Go Backend
  ├── API Layer (HTTP + WebSocket)
  ├── Agent Engine
  ├── Claude Client
  ├── Skill Registry + Enforcer
  ├── Sandbox Runner
  ├── SQLite Store
  └── MCP Server Skeleton + Handlers
```

## 快速开始

### 后端

```bash
make backend
```

或直接运行：

```bash
env -u GOROOT GOCACHE=$PWD/.cache/go-build go run ./cmd/server/
```

### 前端

```bash
cd web
npm install
npm run dev
```

默认情况下：

- 后端监听 `http://localhost:8080`
- 前端监听 `http://localhost:5173`

### 一键开发

```bash
make dev
```

## 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `ANTHROPIC_API_KEY` | 空 | Claude API Key，为空时不会真正发起生成请求 |
| `PORT` | `8080` | HTTP 服务端口 |
| `SANDBOX_TIMEOUT` | `30` | 沙箱校验超时秒数 |
| `MAX_RETRIES` | `3` | `validate_code` 失败后的最大重试次数 |
| `DB_PATH` | `./data/goforge.db` | SQLite 数据库路径 |

## Skill 系统

`skills/builtin/` 里提供 6 个内置 skill：

- `requirement-analyzer`
- `go-architect`
- `go-codegen`
- `test-writer`
- `react-codegen`
- `code-reviewer`

用户可以将自定义 `.yaml` 放入 `skills/custom/`，服务启动时会自动加载。

## 主要目录

```text
cmd/server/          入口和依赖初始化
internal/agent/      Claude 客户端与多步编排引擎
internal/api/        REST 与 WebSocket
internal/mcp/        MCP Server 框架与 handlers
internal/sandbox/    Go 代码编译/校验沙箱
internal/skill/      YAML 解析、注册表、规则校验
internal/store/      SQLite 持久化
skills/              内置与自定义 skills
web/                 React + TypeScript + Vite 前端
```

## 构建与测试

```bash
make test
make build
```

## Docker

```bash
docker compose up --build
```

## 说明

- `Makefile` 默认会在命令里移除外部 `GOROOT` 并使用项目内 `GOCACHE`，避免本地 Homebrew Go 环境污染构建。
- 前端依赖需要通过 `npm install` 安装后才能执行 `npm run build`。
