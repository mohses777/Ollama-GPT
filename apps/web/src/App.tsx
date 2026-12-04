import { useEffect, useRef, useState } from 'react'
import { CanvasPanel } from './components/CanvasPanel'
import { ChatPane } from './components/ChatPane'
import { SettingsPane } from './components/SettingsPane'
import { Sidebar } from './components/Sidebar'
import { useApplyTheme } from './hooks'
import { useActiveStore } from './stores'

export default function App() {
  useApplyTheme()
  const view = useActiveStore((s) => s.view)
  const [leftOpen, setLeftOpen] = useState(() => window.innerWidth >= 800)
  const [query, setQuery] = useState('')
  const searchRef = useRef<HTMLInputElement>(null)

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault()
        focusSearch()
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [])

  const focusSearch = () => {
    setLeftOpen(true)
    setTimeout(() => searchRef.current?.focus(), 0)
  }

  const pane = {
    leftOpen,
    onShowSidebar: () => setLeftOpen(true),
  }

  return (
    <div className="flex h-full overflow-hidden bg-canvas text-ink">
      {leftOpen && (
        <Sidebar query={query} searchRef={searchRef} onQuery={setQuery} onCollapse={() => setLeftOpen(false)} />
      )}
      {view === 'chat' ? <ChatPane {...pane} /> : <SettingsPane {...pane} />}
      <CanvasPanel />
    </div>
  )
}
