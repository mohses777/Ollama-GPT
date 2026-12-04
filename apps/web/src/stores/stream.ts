import { create } from 'zustand'
import type { Source, Stage } from '../services'

export interface Live {
  answerId: number
  text: string
  thinking: string
  sources: Source[]
  stage: Stage
}

interface StreamState {
  live: Record<number, Live>
  failures: Record<number, string>
  patchLive: (conversationId: number, change: (current: Live | undefined) => Live | undefined) => void
  addFailure: (messageId: number, message: string) => void
}

export const useStreamStore = create<StreamState>()((set) => ({
  live: {},
  failures: {},
  patchLive: (conversationId, change) =>
    set((state) => {
      const live = { ...state.live }
      const value = change(live[conversationId])
      if (value) live[conversationId] = value
      else delete live[conversationId]
      return { live }
    }),
  addFailure: (messageId, message) => set((state) => ({ failures: { ...state.failures, [messageId]: message } })),
}))
