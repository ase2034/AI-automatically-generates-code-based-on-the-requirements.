# GoForge 当前实现说明

本文档描述的是当前仓库代码已经实现的系统结构，而不是最初设计稿中的理想形态。阅读时建议同时打开：

- `cmd/server/main.go`
- `internal/api/handlers.go`
- `internal/agent/engine.go`
- `internal/agent/mcp_executor.go`
- `internal/mcp/handlers/generate.go`
- `internal/mcp/handlers/validate.go`

## 1. 文档目标

这份文档回答四个问题：

1. 系统现在由哪些层组成
2. 一次生成请求是如何流转的
3. `validate_code` 现在如何做真实校验
4. 每个主要目录和文件在系统里承担什么职责

## 2. 总体结构

当前系统可以分成八层：

```text
1. 入口层
   cmd/server/main.go

2. 接口层
   internal/api/router.go
   internal/api/handlers.go
   internal/api/ws.go

3. 编排层
   internal/agent/step.go
   internal/agent/engine.go

4. 执行层
   internal/agent/mcp_executor.go
   internal/mcp/server.go
   internal/mcp/tools.go
   internal/mcp/handlers/*.go

5. 规则与校验层
   internal/skill/parser.go
   internal/skill/registry.go
   internal/skill/enforcer.go
   internal/sandbox/runner.go

6. 持久化层
   internal/store/sqlite.go

7. 前端层
   web/src/App.tsx
   web/src/api/client.ts
   web/src/hooks/useWebSocket.ts
   web/src/components/*.tsx

8. 配置与资源层
   internal/config/config.go
   skills/builtin/*.yaml
   Makefile
   Dockerfile
```

### 2.1 当前运行时主图

```text
[Browser / React]
    |
    | REST + WebSocket
    v
[API Layer]
    |
    +--> [Store / SQLite]
    |
    +--> [Agent Engine]
              |
              v
        [MCP Executor]
              |
              v
          [MCP Server]
              |
              +--> Analyze Handler
              +--> Architect Handler
              +--> Codegen Handler
              +--> Testgen Handler
              +--> Validate Handler
              +--> Frontend Handler
              +--> Preview Handler
              +--> Export Handler
                       |
                       +--> Claude Client (有 key 时)
                       +--> Skill Enforcer
                       +--> Sandbox Runner
```

## 3. 启动流程

入口在 `cmd/server/main.go`。

启动顺序如下：

1. 读取配置
2. 初始化 SQLite
3. 加载内置和自定义 skill
4. 初始化 WebSocket hub
5. 初始化 sandbox runner
6. 初始化 Claude client
7. 初始化 MCP server 并注册所有 handlers
8. 用 MCP server 创建 `MCPExecutor`
9. 初始化 API 并注入 store、skills、sandbox、executor
10. 注册 HTTP 和 WebSocket 路由
11. 若 `web/dist` 存在，则直接托管前端静态文件

当前已经不是 “Engine 直接调用 Claude” 的结构，而是：

```text
Engine -> MCPExecutor -> MCP Server -> MCP Handler
```

## 4. API 层职责

`internal/api/handlers.go` 负责：

- 接收生成请求
- 创建项目记录
- 启动后台任务
- 查询项目与文件
- 导出 ZIP
- 返回 skill 列表
- 把后台步骤事件写库并通过 WebSocket 推送给前端

### 4.1 关键接口

```text
POST /api/v1/generate
GET  /api/v1/projects/:id
GET  /api/v1/projects/:id/export
GET  /api/v1/skills
WS   /ws/v1/stream/:id
```

### 4.2 `POST /api/v1/generate` 的职责

`HandleGenerate` 的执行逻辑：

1. 解析 `requirement`
2. 校验 requirement 非空
3. 在 `projects` 表中创建一条记录
4. 如果存在 `Executor` 或 `Claude`，异步启动 `runGeneration`
5. 立即返回 `project_id` 和当前状态

设计上它只做“立项”和“启动任务”，不会同步等待项目生成完成。

## 5. Agent Engine 职责

`internal/agent/engine.go` 负责整个任务编排。

### 5.1 固定流水线

当前标准流水线定义在 `internal/agent/step.go`：

```text
1. analyze_requirement
2. design_architecture
3. generate_code
4. generate_test
5. validate_code
6. generate_frontend
7. preview_project
8. export_project
```

### 5.2 Engine 的核心职责

Engine 做四件事：

1. 顺序执行 step
2. 把上一步输出传给下一步输入
3. 发出 `start / complete / error / retry` 事件
4. 在 `validate_code` 失败时回退重试

### 5.3 数据流

Engine 的最核心规则是：

```text
step[i].Output -> step[i+1].Input
```

也就是说：

- requirement 进入 `analyze_requirement`
- analysis 输出进入 `design_architecture`
- architecture 输出进入 `generate_code`
- files bundle 继续流向 `generate_test`
- 然后进入 `validate_code`

### 5.4 回退重试

当 `validate_code` 失败时，Engine 会：

1. 增加重试计数
2. 发 `retry` 事件
3. 把错误信息追加到 `generate_code` 的输入
4. 把 `generate_code`、`generate_test`、`validate_code` 三步状态重置为 `pending`
5. 将执行指针回退到 `generate_code`

因此回退链是：

```text
generate_code -> generate_test -> validate_code
```

而不是只单独重跑校验。

## 6. MCP 执行层职责

`internal/agent/mcp_executor.go` 现在是 Engine 和具体 handler 之间的桥梁。

### 6.1 MCPExecutor 做什么

MCPExecutor 会把：

- `tool`
- `input`
- `skill_rules`
- `rules`

包装成 payload，然后调用 `mcp.Server.Call`。

这里有两个层次的规则：

1. `skill_rules`
   用于 prompt 注入，给 LLM 看
2. `rules`
   是结构化 `[]skill.Rule`，给 handler 和 Enforcer 做程序化检查

### 6.2 为什么现在要同时传两种规则

因为当前系统做的是“双层校验”：

```text
第一层：Prompt 注入
第二层：程序化校验
```

所以仅仅把规则变成 prompt 文本是不够的，Enforcer 还需要拿到结构化规则对象。

## 7. MCP Handlers 职责

### 7.1 `generate.go`

`internal/mcp/handlers/generate.go` 里放的是生成类 handler：

- `AnalyzeHandler`
- `ArchitectHandler`
- `CodegenHandler`
- `TestgenHandler`
- `FrontendHandler`
- `PreviewHandler`

### 7.2 这些 handler 的共同模式

它们基本都遵循同样的策略：

1. 尝试解析上一步输入 bundle
2. 读取 `skill_rules`
3. 如果有 LLM，则通过 `callStructuredLLM` 请求模型，要求只返回 JSON
4. 如果没有 LLM，或者输出缺字段，则走 fallback
5. 返回带结构的 JSON 结果

### 7.3 fallback 的意义

现在即使没有 `ANTHROPIC_API_KEY`，系统仍然可以跑完整条链路，因为：

- `AnalyzeHandler` 有 `fallbackAnalysis`
- `ArchitectHandler` 有 `fallbackArchitecture`
- `CodegenHandler` 有 `fallbackBackendFiles`
- `TestgenHandler` 有 `fallbackTestFiles`
- `FrontendHandler` 有 `fallbackFrontendFiles`

因此当前系统有两种运行模式：

```text
有 key   -> Claude 生成 + 本地校验
无 key   -> fallback 生成 + 本地校验
```

## 8. validate_code 的真实闭环

`internal/mcp/handlers/validate.go` 是当前系统里最关键的一个 handler。

它做的不是“让模型说自己通过了”，而是走真实本地校验。

### 8.1 validate 的执行顺序

```text
1. 从输入中提取 files
2. 读取结构化 rules
3. 用 Skill Enforcer 做静态规则检查
4. 如果存在 error 级违规，直接返回 ok=false
5. 如果规则通过，再调用 Sandbox.ValidateMulti(files)
6. 返回 ok/errors/output/files/violations
```

### 8.2 Enforcer 在哪里

规则检查器在：

`internal/skill/enforcer.go`

当前已实现的检查包括：

- `max-function-lines`
- `no-sql-concat`
- `no-todo-placeholder`

### 8.3 Sandbox 在哪里

真实编译校验在：

`internal/sandbox/runner.go`

当前 `ValidateMulti` 的顺序是：

1. 写临时目录和 `go.mod`
2. `go test ./... -run TestDoesNotExist -count=0`
3. `go vet ./...`
4. 如果存在 `_test.go`，再执行 `go test ./... -v`

所以 `validate_code` 已经从“逻辑占位”变成“真实静态检查 + 真实本地编译/测试”。

## 9. SQLite 数据流

`internal/store/sqlite.go` 当前维护三类核心数据：

### 9.1 `projects`

保存：

- `id`
- `requirement`
- `status`
- `created_at`
- `updated_at`

### 9.2 `project_files`

保存生成后的文件内容：

- `filepath`
- `content`
- `file_type`

### 9.3 `step_events`

保存步骤事件：

- `step_name`
- `event_type`
- `payload`

这些事件既用于前端实时展示，也可用于后续重连回放扩展。

## 10. 前端职责

前端主入口在 `web/src/App.tsx`。

### 10.1 前端做的事

1. 首屏拉取 skill 列表
2. 提交 requirement 到 `/api/v1/generate`
3. 拿到 `project_id`
4. 轮询 `/api/v1/projects/:id`
5. 连接 `/ws/v1/stream/:id`
6. 渲染步骤流、文件树、代码预览和导出按钮

### 10.2 前端的两条数据通路

```text
轮询 GET /projects/:id
  -> 获取项目状态和 files

WebSocket /ws/v1/stream/:id
  -> 获取步骤事件流
```

所以：

- 步骤进度主要来自 WebSocket
- 最终文件内容主要来自项目查询接口

## 11. 一次生成请求的时序

```text
用户提交 requirement
  -> POST /api/v1/generate
  -> API 创建 project
  -> API 起后台 goroutine
  -> Engine 启动 8 步流水线
  -> 每一步通过 MCPExecutor 调 MCP handler
  -> handler 调 Claude 或 fallback
  -> validate_code 先过 Enforcer，再过 Sandbox
  -> 事件写入 step_events，并通过 WebSocket 广播
  -> 生成出的 files 落入 project_files
  -> project 状态更新为 completed / failed
  -> 前端轮询拿到 files 并渲染
```

## 12. 当前和设计稿的差异

当前实现已经具备真实主链路，但仍然有边界：

### 12.1 已经实现的部分

- API 层
- WebSocket
- SQLite 存储
- Skill 加载
- Engine 多步编排
- MCP executor 和 handler 执行链
- Enforcer 检查
- Sandbox 本地校验
- 前端骨架和代码预览

### 12.2 还未完全达到设计稿的部分

1. Claude streaming 还不是完整流式 token 处理
2. 外部标准 MCP SSE 端点还未实现
3. 部分 handler 仍然依赖 fallback 策略兜底
4. WebSocket 重连后的历史事件回放还未补上
5. 前端对更复杂生成结果的展示还比较轻量

## 13. 推荐阅读顺序

如果要最快建立全局认知，建议按下面顺序阅读：

1. `cmd/server/main.go`
2. `internal/api/handlers.go`
3. `internal/agent/step.go`
4. `internal/agent/engine.go`
5. `internal/agent/mcp_executor.go`
6. `internal/mcp/handlers/generate.go`
7. `internal/mcp/handlers/validate.go`
8. `internal/skill/enforcer.go`
9. `internal/sandbox/runner.go`
10. `internal/store/sqlite.go`
11. `web/src/App.tsx`

## 14. 一句话总结

当前 GoForge 的实际实现已经形成下面这条闭环：

```text
前端请求
-> API 创建任务
-> Engine 驱动 8 步流水线
-> 每一步通过 MCP handler 执行
-> validate_code 先过 Skill Enforcer，再过本地 Sandbox
-> 成功后保存文件和事件
-> 前端通过轮询和 WebSocket 展示结果
```

它已经不是单纯的工程骨架，而是“可运行的 MCP 编排 + 本地真实校验”的当前实现版本。
