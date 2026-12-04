import { TriangleAlert } from 'lucide-react'
import type { ReactNode } from 'react'
import { Icon } from './Common'

interface BannerProps {
  tone: 'danger' | 'warn'
  children: ReactNode
  action?: ReactNode
}

const tones = {
  danger: 'border-danger/30 bg-danger/10 text-danger',
  warn: 'border-accent/30 bg-accent/10 text-accent',
}

export function Banner({ tone, children, action }: BannerProps) {
  return (
    <div role="alert" className={`mx-8 mb-2 flex items-center gap-3 border px-3 py-2 text-[12px] ${tones[tone]}`}>
      <Icon as={TriangleAlert} />
      <span className="min-w-0 flex-1">{children}</span>
      {action}
    </div>
  )
}
