import { contextPercent } from '../lib/format'
import { useActiveStore, useStreamStore } from '../stores'
import { useMessages } from './useConversations'

export function useContextPercent() {
  const activeId = useActiveStore((s) => s.activeId)
  const messages = useMessages(activeId).data
  const liveText = useStreamStore((s) => (activeId != null ? (s.live[activeId]?.text ?? '') : ''))
  return contextPercent(messages ?? [], liveText)
}
