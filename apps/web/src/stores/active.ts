import { create } from 'zustand'

export type View = 'chat' | 'settings'

interface ActiveState {
  activeId: number | null
  view: View
  open: (id: number) => void
  newChat: () => void
  showChat: () => void
  showSettings: () => void
}

export const useActiveStore = create<ActiveState>()((set) => ({
  activeId: null,
  view: 'chat',
  open: (id) => set({ activeId: id, view: 'chat' }),
  newChat: () => set({ activeId: null, view: 'chat' }),
  showChat: () => set({ view: 'chat' }),
  showSettings: () => set({ view: 'settings' }),
}))
