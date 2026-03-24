import type { StepEvent } from '../types'

interface AgentThinkingProps {
  events: StepEvent[]
}

const orderedSteps = ['需求分析', '架构设计', '代码生成', '测试生成', '代码校验', '前端生成', '项目预览', '项目导出']

export function AgentThinking({ events }: AgentThinkingProps) {
  const latestStart = [...events].reverse().find((event) => event.event_type === 'start')?.step_name
  const failed = new Set(events.filter((event) => event.event_type === 'error').map((event) => event.step_name))
  const completed = new Set(events.filter((event) => event.event_type === 'complete').map((event) => event.step_name))

  return (
    <section className="panel rounded-[24px] p-5">
      <div className="mb-5 flex items-center justify-between">
        <h2 className="text-lg font-semibold text-[var(--ink)]">Agent 执行流</h2>
        <span className="text-xs uppercase tracking-[0.25em] text-[var(--muted)]">{events.length} events</span>
      </div>

      <div className="space-y-3">
        {orderedSteps.map((step, index) => {
          const isDone = completed.has(step)
          const isFailed = failed.has(step)
          const isRunning = !isDone && !isFailed && latestStart === step
          const marker = isDone ? '完成' : isFailed ? '失败' : isRunning ? '运行中' : '等待'

          return (
            <div
              key={step}
              className="rounded-2xl border border-[var(--line)] bg-white/65 px-4 py-3"
            >
              <div className="flex items-center justify-between gap-4">
                <div>
                  <p className="text-xs uppercase tracking-[0.25em] text-[var(--muted)]">Step {index + 1}</p>
                  <p className="mt-1 text-sm font-semibold text-[var(--ink)]">{step}</p>
                </div>
                <span
                  className={`rounded-full px-3 py-1 text-xs font-medium ${
                    isDone
                      ? 'bg-emerald-100 text-emerald-700'
                      : isFailed
                        ? 'bg-rose-100 text-rose-700'
                        : isRunning
                          ? 'bg-amber-100 text-amber-700'
                          : 'bg-stone-100 text-stone-600'
                  }`}
                >
                  {marker}
                </span>
              </div>
            </div>
          )
        })}
      </div>
    </section>
  )
}
