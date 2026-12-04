import { ChevronDown, Ellipsis, MessagesSquare, PanelRight, Search } from 'lucide-react'
import { useEffect, useMemo, useRef, useState } from 'react'
import type { Conversation, Health } from '../lib/api'
import { badgeFor, groupLabel, plainText, relative } from '../lib/format'
import type { Live } from '../state/useWorkspace'
import { IconButton, Icon, Logo, StatusBadge } from './Common'

interface ItemProps {
  conversation: Conversation
  active: boolean
  isLive: boolean
  onOpen: () => void
  onRename: (title: string) => void
  onDelete: () => void
}

function ThreadItem({ conversation, active, isLive, onOpen, onRename, onDelete }: ItemProps) {
  const [menu, setMenu] = useState(false)
  const [confirm, setConfirm] = useState(false)
  const [editing, setEditing] = useState(false)
  const [draft, setDraft] = useState(conversation.title)
  const menuRef = useRef<HTMLDivElement>(null)
  const badge = badgeFor(conversation.status, isLive)

  useEffect(() => {
    if (!menu) return
    const close = (e: PointerEvent) => {
      if (!menuRef.current?.contains(e.target as Node)) {
        setMenu(false)
        setConfirm(false)
      }
    }
    document.addEventListener('pointerdown', close)
    return () => document.removeEventListener('pointerdown', close)
  }, [menu])

  const commit = () => {
    const title = draft.trim()
    setEditing(false)
    if (title && title !== conversation.title) onRename(title)
  }

  return (
    <li className="group relative mx-2.25">
      {editing ? (
        <div className="brackets bg-raised px-3 py-3">
          <input
            autoFocus
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
            onBlur={commit}
            onKeyDown={(e) => {
              if (e.key === 'Enter') commit()
              if (e.key === 'Escape') setEditing(false)
            }}
            maxLength={200}
            aria-label="Conversation title"
            className="w-full border border-line-strong bg-canvas px-2 py-1 text-[12.5px] outline-none focus:border-ink-faint"
          />
        </div>
      ) : (
        <button
          type="button"
          onClick={onOpen}
          aria-current={active ? 'true' : undefined}
          className={`block w-full px-3 py-3 text-left ${active ? 'brackets bg-raised' : 'hover:bg-raised/50'}`}
        >
          <p className={`truncate pr-6 text-[12.5px] ${active ? 'font-semibold text-ink' : 'text-ink-soft'}`}>
            {conversation.title}
          </p>
          <p className="mt-1.5 truncate text-[11px] text-ink-muted">
            {plainText(conversation.preview ?? '') || 'No messages yet'}
          </p>
          <div className="mt-3 flex h-4 items-center justify-between">
            <span className={`text-[10.5px] ${active ? 'text-ink-soft' : 'text-ink-faint'}`}>
              {relative(conversation.updated_at)}
            </span>
            {badge && <StatusBadge kind={badge} />}
          </div>
        </button>
      )}

      {!editing && (
        <div ref={menuRef}>
          <button
            type="button"
            aria-label={`Options for ${conversation.title}`}
            aria-expanded={menu}
            onClick={() => setMenu((m) => !m)}
            className={`absolute right-2.5 top-2.5 grid size-6 place-items-center text-ink-muted hover:text-ink focus-visible:opacity-100 ${
              active || menu ? 'opacity-100' : 'opacity-0 group-hover:opacity-100'
            }`}
          >
            <Icon as={Ellipsis} />
          </button>
          {menu && (
            <div
              role="menu"
              className="absolute right-2.5 top-9 z-20 w-33 border border-line-strong bg-raised p-1 text-[12px] shadow-lg shadow-black/50"
            >
              <button
                type="button"
                role="menuitem"
                onClick={() => {
                  setMenu(false)
                  setDraft(conversation.title)
                  setEditing(true)
                }}
                className="block w-full px-2 py-1.5 text-left text-ink-soft hover:bg-raised-2 hover:text-ink"
              >
                Rename
              </button>
              <button
                type="button"
                role="menuitem"
                onClick={() => {
                  if (!confirm) return setConfirm(true)
                  setMenu(false)
                  setConfirm(false)
                  onDelete()
                }}
                className="block w-full px-2 py-1.5 text-left text-danger hover:bg-raised-2"
              >
                {confirm ? 'Confirm delete' : 'Delete'}
              </button>
            </div>
          )}
        </div>
      )}
    </li>
  )
}

interface PanelProps {
  conversations: Conversation[]
  activeId: number | null
  live: Record<number, Live>
  query: string
  health: Health | null
  onOpen: (id: number) => void
  onRename: (id: number, title: string) => void
  onDelete: (id: number) => void
  onSearch: () => void
  onClose: () => void
}

export function ThreadsPanel(props: PanelProps) {
  const { conversations, activeId, live, query, health, onOpen, onRename, onDelete, onSearch, onClose } = props

  const groups = useMemo(() => {
    const needle = query.trim().toLowerCase()
    const visible = needle
      ? conversations.filter((c) => `${c.title} ${plainText(c.preview ?? '')}`.toLowerCase().includes(needle))
      : conversations
    const result: { label: string; items: Conversation[] }[] = []
    for (const c of visible) {
      const label = groupLabel(c.updated_at)
      const last = result[result.length - 1]
      if (last?.label === label) last.items.push(c)
      else result.push({ label, items: [c] })
    }
    return result
  }, [conversations, query])

  return (
    <aside className="flex w-68.5 shrink-0 flex-col border-l border-line bg-panel">
      <div className="flex h-12.5 shrink-0 items-center justify-between border-b border-line px-5">
        <div className="flex items-center gap-2.5">
          <Icon as={MessagesSquare} />
          <h2 className="text-[13px] font-semibold">Threads</h2>
        </div>
        <div className="flex items-center gap-1">
          <IconButton label="Search threads" onClick={onSearch}>
            <Icon as={Search} size={16} />
          </IconButton>
          <IconButton label="Hide threads" onClick={onClose}>
            <Icon as={PanelRight} size={16} />
          </IconButton>
        </div>
      </div>

      <div className="flex-1 overflow-y-auto pb-4">
        {groups.length === 0 && (
          <p className="px-5 pt-6 text-[12px] text-ink-faint">
            {query ? 'No conversations match your search.' : 'No conversations yet.'}
          </p>
        )}
        {groups.map((group, i) => (
          <section key={group.label} className={i > 0 ? 'mx-4 mt-2 border-t border-line' : ''}>
            <h3 className={`text-[10.5px] tracking-[0.08em] text-ink-faint ${i > 0 ? 'px-1 pb-2 pt-5' : 'px-5 pb-2 pt-5'}`}>
              {group.label}
            </h3>
            <ul className={i > 0 ? '-mx-4' : ''}>
              {group.items.map((c) => (
                <ThreadItem
                  key={c.id}
                  conversation={c}
                  active={c.id === activeId}
                  isLive={c.id in live}
                  onOpen={() => onOpen(c.id)}
                  onRename={(title) => onRename(c.id, title)}
                  onDelete={() => onDelete(c.id)}
                />
              ))}
            </ul>
          </section>
        ))}
      </div>

      <div className="flex h-12.5 shrink-0 items-center justify-between border-t border-line px-5">
        <div className="flex min-w-0 items-center gap-2.5">
          <Logo size={16} />
          <p className="truncate text-[12px] font-semibold">Ollama GPT · {health?.model || '—'}</p>
        </div>
        <span className="text-ink-muted">
          <Icon as={ChevronDown} />
        </span>
      </div>
    </aside>
  )
}
