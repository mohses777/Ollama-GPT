import {
  ChartColumn,
  FileText,
  Headphones,
  PanelLeft,
  RefreshCw,
  Search,
  Settings2,
  SquarePen,
  User,
  type LucideIcon,
} from 'lucide-react'
import type { RefObject } from 'react'
import { useActiveConversation, useContextPercent, useHealth } from '../hooks'
import { useActiveStore } from '../stores'
import { ChatList } from './ChatList'
import { IconButton, Icon, Logo } from './Common'

interface NavItemProps {
  icon: LucideIcon
  label: string
  active?: boolean
  soon?: boolean
  onClick?: () => void
}

function NavItem({ icon, label, active, soon, onClick }: NavItemProps) {
  const base = 'flex h-[30px] w-full items-center gap-3 rounded-sm px-2 text-left text-[12.5px]'
  if (soon) {
    return (
      <div aria-disabled="true" title="Coming soon" className={`${base} cursor-not-allowed text-ink-faint`}>
        <Icon as={icon} />
        <span className="flex-1">{label}</span>
        <span className="text-[10px]">soon</span>
      </div>
    )
  }
  return (
    <button
      type="button"
      onClick={onClick}
      aria-current={active ? 'page' : undefined}
      className={`${base} ${active ? 'brackets bg-raised text-ink' : 'text-ink-soft hover:bg-raised/70 hover:text-ink'}`}
    >
      <Icon as={icon} />
      <span className="flex-1 truncate">{label}</span>
    </button>
  )
}

function SectionLabel({ children }: { children: string }) {
  return <p className="px-2 pb-1 pt-4 text-[11px] text-ink-faint">{children}</p>
}

interface SidebarProps {
  query: string
  searchRef: RefObject<HTMLInputElement | null>
  onQuery: (value: string) => void
  onCollapse: () => void
}

const platform =
  (navigator as Navigator & { userAgentData?: { platform?: string } }).userAgentData?.platform ?? navigator.userAgent

const shortcut = /Mac|iPhone|iPad/i.test(platform) ? '⌘ K' : 'Ctrl K'

export function Sidebar({ query, searchRef, onQuery, onCollapse }: SidebarProps) {
  const healthQuery = useHealth()
  const health = healthQuery.data
  const percent = useContextPercent()
  const { newChat } = useActiveConversation()
  const view = useActiveStore((s) => s.view)
  const showSettings = useActiveStore((s) => s.showSettings)
  const ready = health?.ready ?? false
  return (
    <aside className="flex w-53 shrink-0 flex-col border-r border-line bg-canvas">
      <div className="flex h-12.5 shrink-0 items-center justify-between border-b border-line px-4">
        <div className="flex items-center gap-2.5">
          <Logo size={20} />
          <span className="text-[14px] font-semibold">Ollama GPT</span>
        </div>
        <IconButton label="Hide sidebar" onClick={onCollapse}>
          <Icon as={PanelLeft} size={16} />
        </IconButton>
      </div>

      <div className="px-3 pt-3">
        <label className="flex h-7.5 items-center gap-2 rounded-sm border border-line-strong bg-canvas px-2.5 text-ink-muted focus-within:border-ink-faint">
          <Icon as={Search} />
          <input
            ref={searchRef}
            value={query}
            onChange={(e) => onQuery(e.target.value)}
            onKeyDown={(e) => e.key === 'Escape' && (onQuery(''), e.currentTarget.blur())}
            placeholder="Search..."
            aria-label="Search conversations"
            className="min-w-0 flex-1 bg-transparent text-[12px] text-ink outline-none placeholder:text-ink-faint"
          />
          <kbd className="font-mono text-[10.5px] text-ink-faint">{shortcut}</kbd>
        </label>
      </div>

      <nav className="shrink-0 px-3 pt-3" aria-label="Main">
        <NavItem icon={SquarePen} label="New chat" onClick={newChat} />
        <NavItem icon={FileText} label="Documents" soon />
        <NavItem icon={ChartColumn} label="Data analysis" soon />
      </nav>

      <div className="min-h-0 flex-1 overflow-y-auto px-3 pb-2" aria-label="Chats">
        <SectionLabel>Chats</SectionLabel>
        <ChatList query={query} />
      </div>

      <div className="px-3 pb-3">
        <NavItem icon={Settings2} label="Settings" active={view === 'settings'} onClick={showSettings} />
        <NavItem icon={Headphones} label="Help & Support" soon />
      </div>

      <div className="px-3 pb-3">
        <div className="brackets bg-raised p-3">
          <div className="flex justify-between gap-3">
            <div className="min-w-0">
              <p className="text-[10.5px] text-ink-faint">Model</p>
              <p className="mt-1 flex items-center gap-1.5 truncate text-[13px] font-semibold">
                <span
                  aria-hidden="true"
                  className={`size-1.5 shrink-0 rounded-full ${ready ? 'bg-positive' : 'bg-danger'}`}
                />
                <span className="truncate">{health?.model || '—'}</span>
              </p>
            </div>
            <div className="shrink-0">
              <p className="text-[10.5px] text-ink-faint">Context</p>
              <p className="mt-1 text-[13px] font-semibold">{percent}</p>
            </div>
          </div>
          <div className="meter-track mt-3 h-1" aria-hidden="true">
            <div className="h-full bg-accent" style={{ width: percent }} />
          </div>
          <div className="mt-3 border-t border-line-strong pt-3">
            <button
              type="button"
              onClick={() => healthQuery.refetch()}
              className="flex h-6 w-full items-center justify-center gap-2 rounded-sm border border-line-strong bg-raised-2 text-[11px] hover:border-ink-faint"
            >
              <Icon as={RefreshCw} size={12} />
              {ready ? 'Check status' : 'Retry connection'}
            </button>
          </div>
        </div>
      </div>

      <div className="flex h-14 shrink-0 items-center gap-3 border-t border-line px-4">
        <div className="grid size-7 shrink-0 place-items-center rounded-full bg-raised-2 text-ink-soft">
          <Icon as={User} size={14} />
        </div>
        <div className="min-w-0">
          <p className="truncate text-[12px] font-semibold">Local user</p>
          <p className="truncate text-[10.5px] text-ink-faint">Private · on this device</p>
        </div>
      </div>
    </aside>
  )
}
