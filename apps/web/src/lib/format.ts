import type { Message, Status } from '../services'

const PROMPT_BYTES = 18432

function startOfDay(ts: number): number {
  const d = new Date(ts)
  d.setHours(0, 0, 0, 0)
  return d.getTime()
}

export function clock(ts: number): string {
  return new Date(ts).toLocaleTimeString('en-US', { hour: '2-digit', minute: '2-digit' })
}

export function groupLabel(ts: number, now = Date.now()): string {
  const day = startOfDay(ts)
  const today = startOfDay(now)
  if (day === today) return 'TODAY'
  const yesterday = new Date(today)
  yesterday.setDate(yesterday.getDate() - 1)
  if (day === yesterday.getTime()) return 'YESTERDAY'
  const sameYear = new Date(ts).getFullYear() === new Date(now).getFullYear()
  return new Date(ts)
    .toLocaleDateString('en-US', { month: 'long', day: 'numeric', ...(sameYear ? {} : { year: 'numeric' }) })
    .toUpperCase()
}

export function relative(ts: number, now = Date.now()): string {
  if (startOfDay(ts) !== startOfDay(now)) return clock(ts)
  const minutes = Math.floor((now - ts) / 60000)
  if (minutes < 1) return 'Just now'
  if (minutes < 60) return `${minutes}m ago`
  return `${Math.floor(minutes / 60)}h ago`
}

export function contextPercent(messages: Message[], liveText: string): string {
  const used = messages.reduce((sum, m) => sum + m.content.length, 0) + liveText.length
  return `${Math.min(100, (used / PROMPT_BYTES) * 100).toFixed(1)}%`
}

export type Badge = 'live' | 'done' | 'err' | 'stop'

export function badgeFor(status: Status | undefined, isLive: boolean): Badge | null {
  if (isLive || status === 'generating') return 'live'
  if (status === 'complete') return 'done'
  if (status === 'error') return 'err'
  if (status === 'stopped' || status === 'interrupted') return 'stop'
  return null
}

export function plainText(markdown: string): string {
  return markdown
    .replace(/```[\s\S]*?(```|$)/g, ' ')
    .replace(/!?\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/^\s*[-+*•]\s+/gm, '')
    .replace(/[`*#>|~]/g, '')
    .replace(/\s+/g, ' ')
    .trim()
}

export function formatBytes(bytes: number): string {
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let value = bytes
  let unit = 0
  while (value >= 1000 && unit < units.length - 1) {
    value /= 1000
    unit++
  }
  return `${unit === 0 ? value : value.toFixed(1)} ${units[unit]}`
}
