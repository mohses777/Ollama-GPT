import type { ReactNode } from 'react'

interface SectionProps {
  title: string
  description: string
  children: ReactNode
}

export function Section({ title, description, children }: SectionProps) {
  return (
    <section className="border border-line-strong bg-raised">
      <div className="border-b border-line px-5 py-4">
        <h2 className="text-[13px] font-semibold">{title}</h2>
        <p className="mt-1 text-[11.5px] leading-[1.6] text-ink-muted">{description}</p>
      </div>
      <div className="space-y-4 p-5">{children}</div>
    </section>
  )
}

export function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="flex items-start justify-between gap-6 text-[12px]">
      <span className="w-[120px] shrink-0 text-ink-faint">{label}</span>
      <div className="min-w-0 flex-1 break-words text-right text-ink-soft">{children}</div>
    </div>
  )
}

export function Note({ tone = 'info', children }: { tone?: 'info' | 'warn'; children: ReactNode }) {
  const style = tone === 'warn' ? 'border-accent/30 bg-accent/10 text-accent' : 'border-line text-ink-muted'
  return <p className={`border px-3 py-2 text-[11.5px] leading-[1.6] ${style}`}>{children}</p>
}
