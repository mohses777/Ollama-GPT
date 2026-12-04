import { create } from 'zustand'

export type Theme = 'dark' | 'light' | 'system'

const STORAGE_KEY = 'ollama-gpt-theme'

function readTheme(): Theme {
  const saved = localStorage.getItem(STORAGE_KEY)
  return saved === 'light' || saved === 'system' ? saved : 'dark'
}

export function resolveTheme(theme: Theme): 'dark' | 'light' {
  if (theme === 'system') return matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
  return theme
}

interface ThemeState {
  theme: Theme
  setTheme: (theme: Theme) => void
}

export const useThemeStore = create<ThemeState>()((set) => ({
  theme: readTheme(),
  setTheme: (theme) => {
    localStorage.setItem(STORAGE_KEY, theme)
    set({ theme })
  },
}))
