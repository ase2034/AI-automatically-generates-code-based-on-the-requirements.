import type { ProjectFile } from '../types'

interface ProjectTreeProps {
  activeIndex: number
  files: ProjectFile[]
  onSelect: (index: number) => void
}

export function ProjectTree({ activeIndex, files, onSelect }: ProjectTreeProps) {
  return (
    <section className="panel rounded-[24px] p-5">
      <div className="mb-4 flex items-center justify-between">
        <h2 className="text-lg font-semibold text-[var(--ink)]">项目文件</h2>
        <span className="text-xs uppercase tracking-[0.25em] text-[var(--muted)]">{files.length} files</span>
      </div>

      <div className="space-y-2">
        {files.length === 0 ? (
          <p className="text-sm text-[var(--muted)]">等待生成结果…</p>
        ) : (
          files.map((file, index) => (
            <button
              key={file.filepath}
              type="button"
              onClick={() => onSelect(index)}
              className={`block w-full rounded-2xl border px-4 py-3 text-left font-mono text-xs ${
                activeIndex === index
                  ? 'border-[var(--accent)] bg-[var(--accent-soft)] text-[var(--accent-deep)]'
                  : 'border-[var(--line)] bg-white/65 text-[var(--ink)]'
              }`}
            >
              {file.filepath}
            </button>
          ))
        )}
      </div>
    </section>
  )
}
