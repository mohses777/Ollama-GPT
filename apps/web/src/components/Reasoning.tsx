import { Brain, ChevronRight } from 'lucide-react'
import { useState } from 'react'
import { Icon } from './Common'

interface ReasoningProps {
  text: string
  thinking: boolean
  ms?: number
}

function duration(ms: number): string {
  const seconds = Math.max(1, Math.round(ms / 1000))
  if (seconds < 60) return `${seconds}s`
  return `${Math.floor(seconds / 60)}m ${seconds % 60}s`
}

export function Reasoning({ text, thinking, ms }: ReasoningProps) {
  const [choice, setChoice] = useState<boolean | null>(null)
  const open = choice ?? thinking
  const label = thinking ? 'Thinking' : ms ? `Thought for ${duration(ms)}` : 'Thoughts'
  return (
    <div className="mb-3">
      <button
        type="button"
        onClick={() => setChoice(!open)}
        aria-expanded={open}
        className="flex items-center gap-1.5 text-[12px] text-ink-muted hover:text-ink"
      >
        <Icon as={Brain} size={13} />
        <span>{label}</span>
        {thinking && (
          <span className="dots" aria-hidden="true">
            <span>.</span>
            <span>.</span>
            <span>.</span>
          </span>
        )}
        <span className={`transition-transform ${open ? 'rotate-90' : ''}`}>
          <Icon as={ChevronRight} size={12} />
        </span>
      </button>
      {open && (
        <div className="mt-2 max-h-60 overflow-y-auto whitespace-pre-wrap wrap-break-word border-l border-line-strong pl-3 text-[12px] leading-[1.65] text-ink-muted">
          {text}
        </div>
      )}
    </div>
  )
}
