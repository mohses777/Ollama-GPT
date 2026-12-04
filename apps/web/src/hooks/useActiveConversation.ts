import { useActiveStore } from '../stores'

export function useActiveConversation() {
  const activeId = useActiveStore((s) => s.activeId)
  const open = useActiveStore((s) => s.open)
  const newChat = useActiveStore((s) => s.newChat)
  return { activeId, open, newChat }
}
