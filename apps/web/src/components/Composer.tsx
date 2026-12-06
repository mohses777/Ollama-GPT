import { Plus, Send, Square } from 'lucide-react'
import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { useAttachments } from '../hooks'
import { ACCEPTED_FILES } from '../services'
import { formatBytes } from '../lib/format'
import { Icon } from './Common'
import { FileChip } from './Files'
import { ModelPicker, ThinkToggle } from './ModelPicker'

function fileDetail(item: { size: number; attachment?: { status: string; done?: number; total?: number; note?: string } }) {
  const a = item.attachment
  if (a?.status === 'processing' && a.total) return `Indexing ${(a.done ?? 0).toLocaleString()} / ${a.total.toLocaleString()}`
  if (a?.note) return `${formatBytes(item.size)} · ${a.note}`
  return formatBytes(item.size)
}

interface ComposerProps {
  busy: boolean
  focusKey: number | null
  onSend: (text: string, attachmentIds: number[]) => void
  onStop: () => void
}

export function Composer({ busy, focusKey, onSend, onStop }: ComposerProps) {
  const [value, setValue] = useState('')
  const [dragging, setDragging] = useState(false)
  const field = useRef<HTMLTextAreaElement>(null)
  const picker = useRef<HTMLInputElement>(null)
  const files = useAttachments()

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
    if ((!text && files.readyIds.length === 0) || busy || files.busy) return
    onSend(text, files.readyIds)
    setValue('')
    files.clear()
  }

  return (
    <div className="shrink-0 px-8 pb-4 pt-2">
      <div className="mx-auto w-full max-w-190">
        <div
          onDragOver={(e) => {
            if (e.dataTransfer.types.includes('Files')) {
              e.preventDefault()
              setDragging(true)
            }
          }}
          onDragLeave={() => setDragging(false)}
          onDrop={(e) => {
            e.preventDefault()
            setDragging(false)
            void files.add([...e.dataTransfer.files])
          }}
          className={`border bg-input focus-within:border-ink-faint ${
            dragging ? 'border-accent' : 'border-line-strong'
          }`}
        >
          {files.items.length > 0 && (
            <div className="flex flex-wrap gap-2 px-3 pt-3">
              {files.items.map((item) => (
                <FileChip
                  key={item.key}
                  name={item.name}
                  detail={item.error ?? fileDetail(item)}
                  state={item.error ? 'error' : item.attachment?.status === 'ready' ? 'ready' : 'processing'}
                  onRemove={() => files.remove(item.key)}
                />
              ))}
            </div>
          )}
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
              <input
                ref={picker}
                type="file"
                multiple
                hidden
                accept={ACCEPTED_FILES}
                onChange={(e) => {
                  void files.add([...(e.target.files ?? [])])
                  e.target.value = ''
                }}
              />
              <button
                type="button"
                onClick={() => picker.current?.click()}
                title="Attach PDF, Word, text or code files"
                className="flex h-7 items-center gap-1.5 rounded-sm bg-raised-2 px-3 text-[12px] text-ink-soft hover:text-ink"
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
                disabled={(!value.trim() && files.readyIds.length === 0) || files.busy}
                aria-label="Send message"
                title={files.busy ? 'Waiting for your files to be read' : 'Send message'}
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
