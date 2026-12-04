import { create } from 'zustand'

export type NoticeTone = 'danger' | 'warn'

interface NoticeState {
  notice: string | null
  tone: NoticeTone
  show: (message: string, tone?: NoticeTone) => void
  dismiss: () => void
}

export const useNoticeStore = create<NoticeState>()((set) => ({
  notice: null,
  tone: 'danger',
  show: (message, tone = 'danger') => set({ notice: message, tone }),
  dismiss: () => set({ notice: null }),
}))
