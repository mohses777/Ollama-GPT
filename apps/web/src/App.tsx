import { MessagesSquare, PanelLeft, SquarePen, TriangleAlert, X } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { IconButton, Icon } from './components/Common'
import { Composer } from './components/Composer'
import { EmptyState, Messages } from './components/Messages'
import { Sidebar } from './components/Sidebar'
import { ThreadsPanel } from './components/ThreadsPanel'
import { contextPercent } from './lib/format'
import { useWorkspace } from './state/useWorkspace'

function Banner({ tone, children, action }: { tone: 'danger' | 'warn'; children: string; action?: React.ReactNode }) {
  const color = tone === 'danger' ? 'border-danger/30 bg-danger/10 text-danger' : 'border-accent/30 bg-accent/10 text-accent'
  return (
    <div role="alert" className={`mx-8 mb-2 flex items-center gap-3 border px-3 py-2 text-[12px] ${color}`}>
      <Icon as={TriangleAlert} />
      <span className="min-w-0 flex-1">{children}</span>
      {action}
    </div>
  )
}

export default function App() {
  const ws = useWorkspace()
  const [leftOpen, setLeftOpen] = useState(() => window.innerWidth >= 800)
  const [rightOpen, setRightOpen] = useState(() => window.innerWidth >= 1100)
  const [query, setQuery] = useState('')
  const searchRef = useRef<HTMLInputElement>(null)

  const live = ws.activeId != null ? ws.live[ws.activeId] : undefined
  const active = ws.conversations.find((c) => c.id === ws.activeId)
  const title = active?.title ?? 'New chat'

  const focusSearch = () => {
    setLeftOpen(true)
    setRightOpen(true)
    setTimeout(() => searchRef.current?.focus(), 0)
  }

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault()
        focusSearch()
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [])

  const focusChat = () => document.querySelector<HTMLTextAreaElement>('textarea')?.focus()

  return (
    <div className="flex h-full overflow-hidden bg-canvas text-ink">
      {leftOpen && (
        <Sidebar
          health={ws.health}
          percent={contextPercent(ws.messages, live?.text ?? '')}
          query={query}
          searchRef={searchRef}
          onQuery={setQuery}
          onNewChat={ws.newChat}
          onFocusChat={focusChat}
          onCollapse={() => setLeftOpen(false)}
          onRecheck={ws.refreshHealth}
        />
      )}

      <main className="flex min-w-0 flex-1 flex-col bg-panel">
        <header className="flex h-[50px] shrink-0 items-center gap-2 px-4">
          {!leftOpen && (
            <IconButton label="Show sidebar" onClick={() => setLeftOpen(true)}>
              <Icon as={PanelLeft} size={16} />
            </IconButton>
          )}
          <h2 className="min-w-0 flex-1 truncate text-[12px] text-ink-faint">{title}</h2>
          {!rightOpen && (
            <button
              type="button"
              onClick={() => setRightOpen(true)}
              className="flex h-[26px] items-center gap-2 border border-line-strong bg-raised px-2.5 text-[11.5px] hover:bg-raised-2"
            >
              <Icon as={MessagesSquare} size={13} />
              Threads
            </button>
          )}
          <IconButton label="New chat" boxed onClick={ws.newChat}>
            <Icon as={SquarePen} />
          </IconButton>
        </header>

        {ws.messages.length === 0 && !live ? (
          <EmptyState />
        ) : (
          <Messages conversationKey={ws.activeId} messages={ws.messages} live={live} failures={ws.failures} />
        )}

        {ws.health && !ws.health.ready && (
          <Banner
            tone="danger"
            action={
              <button type="button" onClick={ws.refreshHealth} className="underline underline-offset-2">
                Retry
              </button>
            }
          >
            {ws.health.problem ?? 'The model is not ready.'}
          </Banner>
        )}
        {ws.health?.data_in_onedrive && (
          <Banner tone="warn">Your data folder is inside OneDrive, so conversations may be uploaded.</Banner>
        )}
        {ws.notice && (
          <Banner
            tone="danger"
            action={
              <button type="button" aria-label="Dismiss" onClick={ws.dismissNotice}>
                <Icon as={X} />
              </button>
            }
          >
            {ws.notice}
          </Banner>
        )}

        <Composer
          busy={live != null}
          focusKey={ws.activeId}
          onSend={ws.send}
          onStop={() => ws.activeId != null && ws.stop(ws.activeId)}
        />
      </main>

      {rightOpen && (
        <ThreadsPanel
          conversations={ws.conversations}
          activeId={ws.activeId}
          live={ws.live}
          query={query}
          health={ws.health}
          onOpen={ws.open}
          onRename={ws.rename}
          onDelete={ws.remove}
          onSearch={focusSearch}
          onClose={() => setRightOpen(false)}
        />
      )}
    </div>
  )
}
