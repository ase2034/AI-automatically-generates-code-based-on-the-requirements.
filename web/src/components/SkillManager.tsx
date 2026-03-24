import type { Skill } from '../types'

interface SkillManagerProps {
  skills: Skill[]
}

export function SkillManager({ skills }: SkillManagerProps) {
  return (
    <section className="panel rounded-[28px] p-6">
      <div className="mb-5 flex items-center justify-between">
        <div>
          <p className="text-xs font-semibold uppercase tracking-[0.35em] text-[var(--accent)]">Built-in Skills</p>
          <h2 className="mt-2 text-2xl font-semibold text-[var(--ink)]">规则面板</h2>
        </div>
        <div className="rounded-full bg-[var(--accent-soft)] px-3 py-1 text-xs font-medium text-[var(--accent-deep)]">
          {skills.length} loaded
        </div>
      </div>

      <div className="space-y-3">
        {skills.map((skill) => (
          <div key={skill.name} className="rounded-2xl border border-[var(--line)] bg-white/65 p-4">
            <div className="flex items-center justify-between gap-3">
              <h3 className="text-sm font-semibold text-[var(--ink)]">{skill.name}</h3>
              <span className="rounded-full border border-[var(--line)] px-2 py-1 text-[10px] uppercase tracking-[0.25em] text-[var(--muted)]">
                {skill.trigger}
              </span>
            </div>
            <ul className="mt-3 space-y-2 text-sm text-[var(--muted)]">
              {skill.rules.map((rule) => (
                <li key={rule.id}>
                  <span className="font-medium text-[var(--ink)]">{rule.severity.toUpperCase()}</span> {rule.description}
                </li>
              ))}
            </ul>
          </div>
        ))}
      </div>
    </section>
  )
}
