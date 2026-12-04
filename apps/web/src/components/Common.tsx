import type { LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import type { Badge } from '../lib/format'

export function Logo({ size = 18 }: { size?: number }) {
  return <img src="/logo.png" alt="" aria-hidden="true" height={size} style={{ height: size, width: 'auto' }} />
}

interface IconButtonProps {
  label: string
  onClick: () => void
  children: ReactNode
  boxed?: boolean
  disabled?: boolean
}

export function IconButton({ label, onClick, children, boxed, disabled }: IconButtonProps) {
  return (
    <button
      type="button"
      aria-label={label}
      title={label}
      disabled={disabled}
      onClick={onClick}
      className={`grid size-6.5 shrink-0 place-items-center rounded-sm text-ink-muted transition-colors hover:text-ink ${
        boxed ? 'border border-line-strong bg-raised hover:bg-raised-2' : 'hover:bg-raised'
      }`}
    >
      {children}
    </button>
  )
}

const badgeStyles: Record<Badge, string> = {
  live: 'bg-info/10 text-info',
  done: 'bg-positive/10 text-positive',
  err: 'bg-danger/10 text-danger',
  stop: 'bg-ink-faint/15 text-ink-muted',
}

export function StatusBadge({ kind }: { kind: Badge }) {
  return (
    <span className={`rounded-sm px-1.5 py-0.75 text-[10px] leading-none ${badgeStyles[kind]}`}>{kind}</span>
  )
}

export function Icon({ as: Component, size = 15 }: { as: LucideIcon; size?: number }) {
  return <Component size={size} strokeWidth={1.5} aria-hidden="true" />
}
