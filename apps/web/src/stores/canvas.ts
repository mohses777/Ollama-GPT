import { create } from 'zustand'

export interface CanvasItem {
  serial: number
  language: string
  code: string
}

interface CanvasState {
  item: CanvasItem | null
  open: (language: string, code: string) => void
  close: () => void
}

let serial = 0

export const useCanvasStore = create<CanvasState>()((set) => ({
  item: null,
  open: (language, code) => set({ item: { serial: ++serial, language, code } }),
  close: () => set({ item: null }),
}))
