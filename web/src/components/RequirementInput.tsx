import { useState } from 'react'

interface RequirementInputProps {
  loading: boolean
  onSubmit: (requirement: string) => void | Promise<void>
}

const starterTemplate = `# 用户订单系统

## 目标
- 用户可以注册、登录、查看个人资料
- 支持订单创建、支付状态更新、订单列表查询

## API
- POST /api/users
- POST /api/orders
- GET /api/orders

## 业务规则
- 用户邮箱唯一
- 订单金额必须大于 0
`

export function RequirementInput({ loading, onSubmit }: RequirementInputProps) {
  const [text, setText] = useState(starterTemplate)

  const handleSubmit = () => {
    const value = text.trim()
    if (!value || loading) {
      return
    }
    void onSubmit(value)
  }

  return (
    <section className="panel panel-strong rounded-[28px] p-8 md:p-10">
      <div className="mb-6 flex flex-wrap items-center justify-between gap-4">
        <div>
          <p className="text-xs font-semibold uppercase tracking-[0.35em] text-[var(--accent)]">GoForge</p>
          <h1 className="mt-3 text-4xl font-semibold tracking-tight text-[var(--ink)]">需求进来，项目出去。</h1>
        </div>
        <div className="rounded-full border border-[var(--line)] bg-white/70 px-4 py-2 text-sm text-[var(--muted)]">
          Markdown 输入，Go + React 输出
        </div>
      </div>

      <p className="mb-6 max-w-3xl text-sm leading-7 text-[var(--muted)]">
        粘贴需求文档后，后端会按设计文档中的流水线执行：需求分析、架构设计、代码生成、测试生成、校验、前端生成、项目预览与导出。
      </p>

      <div className="rounded-[24px] border border-[var(--line)] bg-white/75 p-3 shadow-inner">
        <textarea
          className="h-[360px] w-full resize-none rounded-[18px] border-0 bg-transparent p-5 font-mono text-sm leading-7 text-[var(--ink)] outline-none"
          value={text}
          onChange={(event) => setText(event.target.value)}
          placeholder="在这里粘贴你的需求文档（Markdown）..."
          disabled={loading}
        />
      </div>

      <div className="mt-6 flex flex-wrap items-center gap-4">
        <button
          type="button"
          onClick={handleSubmit}
          disabled={loading || text.trim() === ''}
          className="rounded-full bg-[var(--accent)] px-6 py-3 text-sm font-semibold text-white shadow-lg shadow-[rgba(189,95,52,0.24)] disabled:cursor-not-allowed disabled:opacity-50"
        >
          {loading ? '生成中…' : '开始生成'}
        </button>
        <button
          type="button"
          onClick={() => setText(starterTemplate)}
          disabled={loading}
          className="rounded-full border border-[var(--line)] bg-white/70 px-5 py-3 text-sm text-[var(--ink)] disabled:cursor-not-allowed disabled:opacity-50"
        >
          载入示例
        </button>
      </div>
    </section>
  )
}
