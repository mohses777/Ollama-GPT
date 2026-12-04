import { PanelLeft } from 'lucide-react'
import type { ReactNode } from 'react'
import { Icon, IconButton } from './Common'

export interface PaneProps {
  leftOpen: boolean
  onShowSidebar: () => void
}

interface PaneHeaderProps extends PaneProps {
  title: string
  children?: ReactNode
}

export function PaneHeader({ title, leftOpen, onShowSidebar, children }: PaneHeaderProps) {
  return (
    <header className="flex h-[50px] shrink-0 items-center gap-2 px-4">
      {!leftOpen && (
        <IconButton label="Show sidebar" onClick={onShowSidebar}>
          <Icon as={PanelLeft} size={16} />
        </IconButton>
      )}
      <h2 className="min-w-0 flex-1 truncate text-[12px] text-ink-faint">{title}</h2>
      {children}
    </header>
  )
}
