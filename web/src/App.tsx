import { useEffect, useState } from 'react'
import { AgentThinking } from './components/AgentThinking'
import { CodePreview } from './components/CodePreview'
import { ProjectTree } from './components/ProjectTree'
import { RequirementInput } from './components/RequirementInput'
import { SkillManager } from './components/SkillManager'
import { generateProject, getExportUrl, getProject, getSkills } from './api/client'
import { useWebSocket } from './hooks/useWebSocket'
import type { Project, Skill } from './types'

export default function App() {
  const [skills, setSkills] = useState<Skill[]>([])
  const [projectId, setProjectId] = useState<string | null>(null)
  const [project, setProject] = useState<Project | null>(null)
  const [loading, setLoading] = useState(false)
  const [selectedFile, setSelectedFile] = useState(0)
  const [error, setError] = useState<string | null>(null)
  const { events, connected } = useWebSocket(projectId)

  useEffect(() => {
    let cancelled = false

    const loadSkills = async () => {
      try {
        const next = await getSkills()
        if (!cancelled) {
          setSkills(next)
        }
      } catch (err) {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : '加载技能失败')
        }
      }
    }

    void loadSkills()
    return () => {
      cancelled = true
    }
  }, [])

  useEffect(() => {
    if (!projectId) {
      return
    }

    let cancelled = false
    const timer = window.setInterval(async () => {
      try {
        const next = await getProject(projectId)
        if (cancelled) {
          return
        }
        setProject(next)
        if (next.status !== 'generating') {
          setLoading(false)
          window.clearInterval(timer)
        }
      } catch (err) {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : '获取项目失败')
          setLoading(false)
        }
      }
    }, 1500)

    return () => {
      cancelled = true
      window.clearInterval(timer)
    }
  }, [projectId])

  useEffect(() => {
    if (project && selectedFile >= project.files.length) {
      setSelectedFile(0)
    }
  }, [project, selectedFile])

  const handleSubmit = async (requirement: string) => {
    setError(null)
    setLoading(true)
    setProject(null)
    setSelectedFile(0)

    try {
      const response = await generateProject(requirement)
      setProjectId(response.project_id)
      if (response.status !== 'generating') {
        setLoading(false)
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : '创建项目失败')
      setLoading(false)
    }
  }

  if (!projectId) {
    return (
      <main className="mx-auto min-h-screen max-w-[1480px] px-5 py-8 md:px-8">
        <div className="grid gap-6 xl:grid-cols-[minmax(0,1.35fr)_420px]">
          <RequirementInput loading={loading} onSubmit={handleSubmit} />
          <SkillManager skills={skills} />
        </div>
        {error ? (
          <div className="mt-6 rounded-2xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-700">{error}</div>
        ) : null}
      </main>
    )
  }

  return (
    <main className="mx-auto min-h-screen max-w-[1680px] px-5 py-8 md:px-8">
      <div className="mb-6 flex flex-wrap items-center justify-between gap-4">
        <div>
          <p className="text-xs font-semibold uppercase tracking-[0.35em] text-[var(--accent)]">Project Session</p>
          <h1 className="mt-2 text-3xl font-semibold text-[var(--ink)]">{projectId}</h1>
        </div>
        <div className="flex flex-wrap items-center gap-3">
          <span className="rounded-full border border-[var(--line)] bg-white/75 px-4 py-2 text-sm text-[var(--muted)]">
            WebSocket {connected ? '在线' : '离线'}
          </span>
          <span className="rounded-full border border-[var(--line)] bg-white/75 px-4 py-2 text-sm text-[var(--muted)]">
            状态 {project?.status ?? (loading ? 'generating' : 'pending')}
          </span>
          {project?.status === 'completed' ? (
            <a
              href={getExportUrl(projectId)}
              className="rounded-full bg-[var(--accent)] px-5 py-3 text-sm font-semibold text-white"
            >
              下载 ZIP
            </a>
          ) : null}
        </div>
      </div>

      {error ? (
        <div className="mb-6 rounded-2xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-700">{error}</div>
      ) : null}

      <div className="grid gap-6 xl:grid-cols-[340px_300px_minmax(0,1fr)]">
        <div className="space-y-6">
          <AgentThinking events={events} />
        </div>
        <ProjectTree activeIndex={selectedFile} files={project?.files ?? []} onSelect={setSelectedFile} />
        <CodePreview files={project?.files ?? []} activeIndex={selectedFile} onSelect={setSelectedFile} />
      </div>
    </main>
  )
}
