import { Plus, Send, Square } from 'lucide-react'
import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { Icon } from './Common'
import { ModelPicker, ThinkToggle } from './ModelPicker'

interface ComposerProps {
  busy: boolean
  focusKey: number | null
  onSend: (text: string) => void
  onStop: () => void
}

export function Composer({ busy, focusKey, onSend, onStop }: ComposerProps) {
  const [value, setValue] = useState('')
  const field = useRef<HTMLTextAreaElement>(null)

  useEffect(() => {
    field.current?.focus()
  }, [focusKey])

  useLayoutEffect(() => {
    const el = field.current
    if (!el) return
    el.style.height = 'auto'
    el.style.height = `${Math.min(el.scrollHeight, 220)}px`
  }, [value])

  const submit = () => {
    const text = value.trim()
    if (!text || busy) return
    onSend(text)
    setValue('')
  }

  return (
    <div className="shrink-0 px-8 pb-4 pt-2">
      <div className="mx-auto w-full max-w-190">
        <div className="border border-line-strong bg-input focus-within:border-ink-faint">
          <textarea
            ref={field}
            id="composer"
            value={value}
            rows={1}
            onChange={(e) => setValue(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === 'Enter' && !e.shiftKey && !e.nativeEvent.isComposing) {
                e.preventDefault()
                submit()
              }
            }}
            placeholder="Ask anything..."
            aria-label="Message"
            className="block max-h-55 min-h-13 w-full resize-none bg-transparent px-4 pb-1 pt-4 text-[13px] leading-[1.6] text-ink outline-none placeholder:text-ink-muted"
          />
          <div className="flex items-center justify-between px-3 pb-3 pt-2">
            <div className="flex min-w-0 items-center gap-2">
              <button
                type="button"
                disabled
                title="Coming soon"
                className="flex h-7 items-center gap-1.5 rounded-sm bg-raised-2 px-3 text-[12px] text-ink-faint"
              >
                <Icon as={Plus} size={13} />
                Attach
              </button>
              <ModelPicker />
              <ThinkToggle />
            </div>
            {busy ? (
              <button
                type="button"
                onClick={onStop}
                aria-label="Stop generating"
                title="Stop generating"
                className="grid size-7 place-items-center rounded-sm bg-control text-ink hover:bg-control-hover"
              >
                <Square size={12} fill="currentColor" aria-hidden="true" />
              </button>
            ) : (
              <button
                type="button"
                onClick={submit}
                disabled={!value.trim()}
                aria-label="Send message"
                title="Send message"
                className="grid size-7 place-items-center rounded-sm bg-control text-ink hover:bg-control-hover disabled:text-ink-faint disabled:hover:bg-control"
              >
                <Icon as={Send} size={14} />
              </button>
            )}
          </div>
        </div>

        <div className="mt-3 flex gap-2 text-[10.5px] text-ink-faint">
          <span className="rounded-sm bg-raised-2 px-2.5 py-1.5">↵ to send</span>
          <span className="rounded-sm bg-raised-2 px-2.5 py-1.5">⇧ ↵ for new line</span>
        </div>
      </div>
    </div>
  )
}
