import { CircleAlert, FileText, LoaderCircle, X } from 'lucide-react'
import { useState } from 'react'
import type { Source } from '../services'
import { Icon } from './Common'

interface FileChipProps {
  name: string
  detail?: string
  state?: 'processing' | 'ready' | 'error'
  onRemove?: () => void
}

export function FileChip({ name, detail, state = 'ready', onRemove }: FileChipProps) {
  const failed = state === 'error'
  return (
    <span
      title={detail ? `${name} - ${detail}` : name}
      className={`inline-flex h-7 max-w-80 items-center gap-1.5 rounded-sm border px-2 text-[11.5px] ${
        failed ? 'border-danger/40 bg-danger/10 text-danger' : 'border-line-strong bg-raised-2 text-ink-soft'
      }`}
    >
      {state === 'processing' ? (
        <span className="animate-spin">
          <Icon as={LoaderCircle} size={12} />
        </span>
      ) : (
        <Icon as={failed ? CircleAlert : FileText} size={12} />
      )}
      <span className="min-w-10 truncate">{name}</span>
      {detail && <span className="shrink-0 text-ink-faint">{detail}</span>}
      {onRemove && (
        <button
          type="button"
          onClick={onRemove}
          aria-label={`Remove ${name}`}
          className="-mr-0.5 grid size-4 shrink-0 place-items-center text-ink-muted hover:text-ink"
        >
          <Icon as={X} size={11} />
        </button>
      )}
    </span>
  )
}

export function citedSources(sources: Source[], answer: string): Source[] {
  const prose = answer.replace(/```[\s\S]*?(```|$)/g, ' ').replace(/`[^`\n]*`/g, ' ')
  const cited = new Set<number>()
  for (const m of prose.matchAll(/(^|[^\w\])])\[(\d{1,2})(?:\s*,\s*(\d{1,2}))?\]/g)) {
    for (const n of [m[2], m[3]]) if (n) cited.add(Number(n))
  }
  return sources.filter((s) => cited.has(s.n))
}

export function Sources({ sources }: { sources: Source[] }) {
  const [open, setOpen] = useState<number | null>(null)
  if (sources.length === 0) return null
  const current = sources.find((s) => s.n === open)
  return (
    <div className="mt-3">
      <p className="mb-2 text-[10.5px] text-ink-faint">Sources</p>
      <div className="flex flex-wrap gap-1.5">
        {sources.map((s) => (
          <button
            key={s.n}
            type="button"
            aria-expanded={open === s.n}
            onClick={() => setOpen(open === s.n ? null : s.n)}
            className={`flex h-6.5 max-w-80 items-center gap-1.5 rounded-sm border px-2 text-[11px] ${
              open === s.n ? 'border-accent text-ink' : 'border-line-strong text-ink-soft hover:text-ink'
            }`}
          >
            <span className="text-accent">[{s.n}]</span>
            <span className="truncate">{s.name}</span>
            {s.page ? <span className="shrink-0 text-ink-faint">p. {s.page}</span> : null}
          </button>
        ))}
      </div>
      {current && (
        <blockquote className="mt-2 max-h-48 overflow-y-auto whitespace-pre-wrap border-l border-line-strong pl-3 text-[11.5px] leading-[1.6] text-ink-muted">
          {current.text}
        </blockquote>
      )}
    </div>
  )
}
