import Editor from '@monaco-editor/react'
import type { ProjectFile } from '../types'

interface CodePreviewProps {
  files: ProjectFile[]
  activeIndex: number
  onSelect: (index: number) => void
}

export function CodePreview({ files, activeIndex, onSelect }: CodePreviewProps) {
  if (files.length === 0) {
    return (
      <section className="panel flex h-full min-h-[420px] items-center justify-center rounded-[28px] p-10 text-center text-sm leading-7 text-[var(--muted)]">
        项目文件会在 Agent 完成 `generate_code`、`generate_test` 和 `generate_frontend` 后显示在这里。
      </section>
    )
  }

  const safeIndex = Math.min(activeIndex, files.length - 1)
  const file = files[safeIndex]
  const language =
    file.file_type === 'go' || file.file_type === 'test'
      ? 'go'
      : file.file_type === 'tsx'
        ? 'typescript'
        : file.file_type === 'yaml'
          ? 'yaml'
          : 'plaintext'

  return (
    <section className="panel flex h-full min-h-[620px] flex-col overflow-hidden rounded-[28px]">
      <div className="flex items-center justify-between border-b border-[var(--line)] px-5 py-4">
        <div>
          <p className="text-xs uppercase tracking-[0.25em] text-[var(--muted)]">Code Preview</p>
          <p className="mt-1 text-sm font-semibold text-[var(--ink)]">{file.filepath}</p>
        </div>
        <div className="flex max-w-[40%] gap-2 overflow-x-auto">
          {files.map((item, index) => (
            <button
              key={item.filepath}
              type="button"
              onClick={() => onSelect(index)}
              className={`rounded-full px-3 py-1 text-xs ${
                index === safeIndex
                  ? 'bg-[var(--accent)] text-white'
                  : 'border border-[var(--line)] bg-white/70 text-[var(--muted)]'
              }`}
            >
              {item.filepath.split('/').pop()}
            </button>
          ))}
        </div>
      </div>
      <div className="flex-1">
        <Editor
          height="100%"
          language={language}
          theme="vs"
          value={file.content}
          options={{
            readOnly: true,
            minimap: { enabled: false },
            fontSize: 13,
            smoothScrolling: true,
          }}
        />
      </div>
    </section>
  )
}
