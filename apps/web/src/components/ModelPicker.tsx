import { Brain, Check, ChevronUp } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { useHealth, useModels, useSetModel } from '../hooks'
import { useNoticeStore } from '../stores'
import { Icon } from './Common'

export function ModelPicker() {
  const models = useModels(60_000)
  const health = useHealth()
  const setModel = useSetModel()
  const [open, setOpen] = useState(false)
  const root = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!open) return
    const close = (e: MouseEvent) => {
      if (!root.current?.contains(e.target as Node)) setOpen(false)
    }
    const escape = (e: KeyboardEvent) => e.key === 'Escape' && setOpen(false)
    document.addEventListener('mousedown', close)
    document.addEventListener('keydown', escape)
    return () => {
      document.removeEventListener('mousedown', close)
      document.removeEventListener('keydown', escape)
    }
  }, [open])

  const list = models.data?.models ?? []
  const active = models.data?.active ?? health.data?.model ?? ''
  const label = active || 'No model'

  return (
    <div ref={root} className="relative">
      <button
        type="button"
        onClick={() => setOpen((o) => !o)}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-label={`Model: ${label}`}
        title="Choose the model for your next message"
        className="flex h-7 max-w-52 items-center gap-1.5 rounded-sm bg-raised-2 px-2.5 text-[12px] text-ink-soft hover:text-ink"
      >
        <span className="truncate">{label}</span>
        <Icon as={ChevronUp} size={12} />
      </button>
      {open && (
        <ul
          role="listbox"
          aria-label="Chat model"
          className="absolute bottom-full left-0 z-10 mb-2 min-w-56 border border-line-strong bg-raised py-1 shadow-lg"
        >
          {list.length === 0 && <li className="px-3 py-2 text-[12px] text-ink-muted">No models found</li>}
          {list.map((m) => (
            <li key={m.name} role="option" aria-selected={m.name === active}>
              <button
                type="button"
                onClick={() => {
                  if (m.name !== active) setModel.mutate(m.name)
                  setOpen(false)
                }}
                className="flex w-full items-center gap-2 px-3 py-1.5 text-left text-[12px] hover:bg-raised-2"
              >
                <span className="grid size-3 shrink-0 place-items-center text-accent">
                  {m.name === active && <Icon as={Check} size={12} />}
                </span>
                <span className="min-w-0 flex-1 truncate">{m.name}</span>
                {m.thinking && <Icon as={Brain} size={12} />}
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}

export function ThinkToggle() {
  const models = useModels(60_000)
  const showNotice = useNoticeStore((s) => s.show)
  const active = models.data?.active ?? ''
  const thinks = models.data?.models.find((m) => m.name === active)?.thinking ?? false
  return (
    <button
      type="button"
      onClick={() =>
        showNotice(
          thinks
            ? `${active} always thinks before answering. Reasoning can't be turned off for this model.`
            : `${active || 'This model'} doesn't support reasoning.`,
          'warn',
        )
      }
      aria-pressed={thinks}
      aria-label="Thinking"
      title={thinks ? 'This model always thinks before answering' : "This model doesn't support reasoning"}
      className={`flex h-7 items-center gap-1.5 rounded-sm px-2.5 text-[12px] ${
        thinks ? 'bg-accent/15 text-accent' : 'bg-raised-2 text-ink-faint'
      }`}
    >
      <Icon as={Brain} size={13} />
      Thinking
    </button>
  )
}
