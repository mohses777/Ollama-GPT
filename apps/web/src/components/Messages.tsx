import { memo, useEffect, useLayoutEffect, useRef } from 'react'
import type { Message, Stage } from '../services'
import { clock } from '../lib/format'
import type { Live } from '../stores'
import { Logo } from './Common'
import { FileChip, Sources, citedSources } from './Files'
import { Reasoning } from './Reasoning'
import { CopyButton, Markdown } from './Markdown'

const stageText: Partial<Record<Stage, string>> = {
  queued: 'Waiting for the model',
  reading: 'Reading',
  thinking: 'Thinking',
}

function Waiting({ stage }: { stage: Stage }) {
  return (
    <p className="flex items-center gap-1 text-[12px] text-ink-muted" role="status">
      {stageText[stage] ?? 'Writing'}
      <span className="dots" aria-hidden="true">
        <span>.</span>
        <span>.</span>
        <span>.</span>
      </span>
    </p>
  )
}

const UserMessage = memo(function UserMessage({ message }: { message: Message }) {
  return (
    <div className="flex flex-col items-end">
      <p className="mb-2 text-[10.5px] text-ink-faint">You • {clock(message.created_at)}</p>
      <div className="max-w-[88%] whitespace-pre-wrap wrap-break-word border border-accent/25 bg-bubble px-4 py-3.5 text-[13px] leading-[1.6]">
        {message.content}
      </div>
      {message.attachments && message.attachments.length > 0 && (
        <div className="mt-2 flex max-w-[88%] flex-wrap justify-end gap-1.5">
          {message.attachments.map((a) => (
            <FileChip key={a.id} name={a.name} detail={a.pages ? `${a.pages} pages` : undefined} />
          ))}
        </div>
      )}
    </div>
  )
})

interface AssistantProps {
  message: Message
  live?: Live
  failure?: string
}

const AssistantMessage = memo(function AssistantMessage({ message, live, failure }: AssistantProps) {
  const text = live ? live.text : message.content
  const generating = live != null || message.status === 'generating'
  const thinking = live ? live.thinking : (message.thinking ?? '')
  const thinkingNow = live != null && live.stage === 'thinking'
  const waiting = generating && text === '' && thinking === ''
  return (
    <div className="flex gap-3">
      <div className="w-5 shrink-0 pt-0.5">
        <Logo size={18} />
      </div>
      <div className="min-w-0 flex-1">
        {thinking !== '' && <Reasoning text={thinking} thinking={thinkingNow} ms={message.thinking_ms} />}
        {waiting ? (
          <Waiting stage={live?.stage ?? 'reading'} />
        ) : text === '' ? null : (
          <div className={`wrap-break-word text-[13px] leading-[1.65] text-ink-body ${generating ? 'caret' : ''}`}>
            <Markdown text={text} />
          </div>
        )}

        {failure && (
          <p role="alert" className="mt-3 border border-danger/30 bg-danger/10 px-3 py-2 text-[12px] text-danger">
            {failure}
          </p>
        )}
        {!generating && !failure && message.status === 'stopped' && (
          <p className="mt-3 text-[11px] text-ink-faint">Stopped</p>
        )}
        {!generating && !failure && message.status === 'interrupted' && (
          <p className="mt-3 text-[11px] text-ink-faint">Interrupted when the app closed</p>
        )}
        {!generating && message.status === 'error' && !failure && (
          <p className="mt-3 text-[11px] text-danger">This answer failed</p>
        )}

        <Sources sources={citedSources(live ? live.sources : (message.sources ?? []), text)} />

        {!generating && text && (
          <div className="mt-3 flex">
            <CopyButton text={text} label="copy answer" />
          </div>
        )}
      </div>
    </div>
  )
})

interface MessagesProps {
  conversationKey: number | null
  messages: Message[]
  live?: Live
  failures: Record<number, string>
}

export function Messages({ conversationKey, messages, live, failures }: MessagesProps) {
  const scroller = useRef<HTMLDivElement>(null)
  const pinned = useRef(true)

  useEffect(() => {
    pinned.current = true
  }, [conversationKey])

  useLayoutEffect(() => {
    const el = scroller.current
    if (el && pinned.current) el.scrollTop = el.scrollHeight
  }, [conversationKey, messages, live?.text, live?.thinking, live?.stage])

  return (
    <div
      ref={scroller}
      onScroll={(e) => {
        const el = e.currentTarget
        pinned.current = el.scrollHeight - el.scrollTop - el.clientHeight < 80
      }}
      className="min-h-0 flex-1 overflow-y-auto px-8"
    >
      <div className="mx-auto flex w-full max-w-190 flex-col gap-9 pb-8 pt-6">
        {messages.map((m) =>
          m.role === 'user' ? (
            <UserMessage key={m.id} message={m} />
          ) : (
            <AssistantMessage
              key={m.id}
              message={m}
              live={live?.answerId === m.id ? live : undefined}
              failure={failures[m.id]}
            />
          ),
        )}
      </div>
    </div>
  )
}

export function EmptyState() {
  return (
    <div className="grid min-h-0 flex-1 place-items-center px-8">
      <div className="flex max-w-sm flex-col items-center text-center">
        <Logo size={44} />
        <h1 className="mt-5 text-[16px] font-semibold">Ollama GPT</h1>
        <p className="mt-2 text-[12px] leading-[1.7] text-ink-muted">
          Private by design. Every conversation is answered and stored on this computer.
        </p>
      </div>
    </div>
  )
}
