import { Ellipsis } from 'lucide-react'
import { useEffect, useMemo, useRef, useState } from 'react'
import { useShallow } from 'zustand/react/shallow'
import {
  useActiveConversation,
  useConversations,
  useDeleteConversation,
  useRenameConversation,
} from '../hooks'
import type { Conversation } from '../services'
import { badgeFor, groupLabel, plainText } from '../lib/format'
import { useStreamStore } from '../stores'
import { Icon, StatusBadge } from './Common'
import { ConfirmDialog } from './ConfirmDialog'

interface ItemProps {
  conversation: Conversation
  active: boolean
  isLive: boolean
  onOpen: () => void
  onRename: (title: string) => void
  onDelete: () => void
}

function ChatItem({ conversation, active, isLive, onOpen, onRename, onDelete }: ItemProps) {
  const [menu, setMenu] = useState(false)
  const [asking, setAsking] = useState(false)
  const [editing, setEditing] = useState(false)
  const [draft, setDraft] = useState(conversation.title)
  const menuRef = useRef<HTMLDivElement>(null)
  const badge = badgeFor(conversation.status, isLive)
  const flagged = badge === 'live' || badge === 'err'

  useEffect(() => {
    if (!menu) return
    const close = (e: PointerEvent) => {
      if (!menuRef.current?.contains(e.target as Node)) {
        setMenu(false)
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

  if (editing) {
    return (
      <li className="mb-0.5">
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
          className="h-7.5 w-full border border-line-strong bg-canvas px-2 text-[12.5px] outline-none focus:border-ink-faint"
        />
      </li>
    )
  }

  return (
    <li className="group relative mb-0.5">
      <button
        type="button"
        onClick={onOpen}
        aria-current={active ? 'true' : undefined}
        title={plainText(conversation.preview ?? '') || conversation.title}
        className={`flex h-7.5 w-full items-center gap-2 rounded-sm px-2 text-left text-[12.5px] ${
          active ? 'brackets bg-raised font-semibold text-ink' : 'text-ink-soft hover:bg-raised/70 hover:text-ink'
        }`}
      >
        <span className="min-w-0 flex-1 truncate">{conversation.title}</span>
        {flagged && !menu && <StatusBadge kind={badge} />}
      </button>

      <div ref={menuRef}>
        <button
          type="button"
          aria-label={`Options for ${conversation.title}`}
          aria-expanded={menu}
          onClick={() => setMenu((m) => !m)}
          className={`absolute right-1 top-1 grid size-5.5 place-items-center bg-raised text-ink-muted hover:text-ink focus-visible:opacity-100 ${
            menu ? 'opacity-100' : 'opacity-0 group-hover:opacity-100'
          }`}
        >
          <Icon as={Ellipsis} />
        </button>
        {menu && (
          <div
            role="menu"
            className="absolute right-1 top-8 z-20 w-33 border border-line-strong bg-raised p-1 text-[12px] shadow-lg shadow-black/50"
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
                setMenu(false)
                setAsking(true)
              }}
              className="block w-full px-2 py-1.5 text-left text-danger hover:bg-raised-2"
            >
              Delete
            </button>
          </div>
        )}
      </div>
      {asking && (
        <ConfirmDialog
          title="Delete this chat?"
          confirmLabel="Delete"
          onCancel={() => setAsking(false)}
          onConfirm={() => {
            setAsking(false)
            onDelete()
          }}
        >
          <p>
            <span className="font-semibold text-ink">{conversation.title}</span> and all its messages will be
            permanently deleted from this computer. This cannot be undone.
          </p>
        </ConfirmDialog>
      )}
    </li>
  )
}

export function ChatList({ query }: { query: string }) {
  const conversations = useConversations().data ?? []
  const { activeId, open, newChat } = useActiveConversation()
  const rename = useRenameConversation()
  const remove = useDeleteConversation()
  const liveIds = useStreamStore(useShallow((s) => Object.keys(s.live)))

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

  if (groups.length === 0) {
    return (
      <p className="px-2 pt-1 text-[12px] text-ink-faint">
        {query ? 'No chats match your search.' : 'No chats yet.'}
      </p>
    )
  }

  return (
    <>
      {groups.map((group) => (
        <section key={group.label}>
          <h3 className="px-2 pb-1.5 pt-3 text-[10.5px] tracking-[0.08em] text-ink-faint">{group.label}</h3>
          <ul>
            {group.items.map((c) => (
              <ChatItem
                key={c.id}
                conversation={c}
                active={c.id === activeId}
                isLive={liveIds.includes(String(c.id))}
                onOpen={() => open(c.id)}
                onRename={(title) => rename.mutate({ id: c.id, title })}
                onDelete={() => {
                  if (c.id === activeId) newChat()
                  remove.mutate(c.id)
                }}
              />
            ))}
          </ul>
        </section>
      ))}
    </>
  )
}
