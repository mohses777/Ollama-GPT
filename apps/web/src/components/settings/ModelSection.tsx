import { useModels, useSetModel } from '../../hooks'
import { formatBytes } from '../../lib/format'
import { CopyButton } from '../Markdown'
import { Note, Section } from './Section'

export function ModelSection() {
  const models = useModels()
  const setModel = useSetModel()

  return (
    <Section
      title="Model"
      description="The language model that answers your messages. It must be installed in Ollama and run on this computer."
    >
      {models.isPending && <p className="text-[12px] text-ink-muted">Loading models...</p>}

      {models.isError && (
        <div className="space-y-3">
          <Note tone="warn">{models.error.message}</Note>
          <button
            type="button"
            onClick={() => models.refetch()}
            className="h-7 border border-line-strong bg-raised-2 px-3 text-[12px] hover:border-ink-faint"
          >
            Try again
          </button>
        </div>
      )}

      {models.data && models.data.models.length === 0 && (
        <div className="space-y-3">
          <Note>No chat models are installed yet. In a terminal, run:</Note>
          <div className="flex items-center justify-between gap-3 border border-line-strong bg-canvas/60 px-3 py-2">
            <code className="text-[12px]">ollama pull qwen3:4b</code>
            <CopyButton text="ollama pull qwen3:4b" />
          </div>
        </div>
      )}

      {models.data && models.data.models.length > 0 && (
        <>
          <div role="radiogroup" aria-label="Chat model" className="space-y-2">
            {models.data.models.map((m) => {
              const active = m.name === models.data.active
              return (
                <button
                  key={m.name}
                  type="button"
                  role="radio"
                  aria-checked={active}
                  disabled={setModel.isPending}
                  onClick={() => !active && setModel.mutate(m.name)}
                  className={`flex w-full items-center gap-3 border px-4 py-3 text-left text-[12.5px] ${
                    active ? 'brackets border-line-strong bg-raised-2' : 'border-line hover:border-line-strong'
                  }`}
                >
                  <span
                    aria-hidden="true"
                    className={`grid size-3.5 shrink-0 place-items-center rounded-full border ${
                      active ? 'border-accent' : 'border-ink-faint'
                    }`}
                  >
                    {active && <span className="size-1.5 rounded-full bg-accent" />}
                  </span>
                  <span className={`min-w-0 flex-1 truncate ${active ? 'font-semibold text-ink' : 'text-ink-soft'}`}>
                    {m.name}
                  </span>
                  {m.thinking && <span className="text-[10.5px] text-ink-faint">thinking</span>}
                  <span className="text-[11px] text-ink-faint">{formatBytes(m.size)}</span>
                  {active && (
                    <span className="rounded-sm bg-positive/10 px-1.5 py-[3px] text-[10px] leading-none text-positive">
                      active
                    </span>
                  )}
                </button>
              )
            })}
          </div>
          <Note>Smaller models answer faster and use less memory. A change applies to your next message.</Note>
        </>
      )}
    </Section>
  )
}
