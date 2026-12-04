import { Download, Eye, Pencil, X } from 'lucide-react'
import { useMemo, useState } from 'react'
import { fileName, highlight, previewDocument, previewKind } from '../lib/code'
import { useCanvasStore, type CanvasItem } from '../stores'
import { Icon, IconButton } from './Common'
import { CopyButton, Markdown } from './Markdown'

type Mode = 'code' | 'edit' | 'preview'

function download(name: string, text: string) {
  const url = URL.createObjectURL(new Blob([text], { type: 'text/plain;charset=utf-8' }))
  const link = document.createElement('a')
  link.href = url
  link.download = name
  link.click()
  URL.revokeObjectURL(url)
}

function tab(active: boolean) {
  return `flex h-6.5 items-center gap-1.5 px-2.5 text-[11.5px] ${
    active ? 'bg-raised-2 text-ink' : 'text-ink-muted hover:text-ink'
  }`
}

function CanvasBody({ item }: { item: CanvasItem }) {
  const close = useCanvasStore((s) => s.close)
  const kind = previewKind(item.language)
  const [mode, setMode] = useState<Mode>(kind ? 'preview' : 'code')
  const [draft, setDraft] = useState(item.code)
  const html = useMemo(() => highlight(draft, item.language.toLowerCase()), [draft, item.language])
  const lines = draft.split('\n').length

  return (
    <aside className="flex w-[min(46%,560px)] min-w-85 shrink-0 flex-col border-l border-line bg-canvas" aria-label="Canvas">
      <div className="flex h-12.5 shrink-0 items-center gap-2 border-b border-line px-4">
        <div className="min-w-0 flex-1">
          <p className="truncate text-[12.5px] font-semibold">{item.language}</p>
          <p className="text-[10.5px] text-ink-faint">
            {lines} {lines === 1 ? 'line' : 'lines'}
          </p>
        </div>
        <CopyButton text={draft} />
        <IconButton label="Download" onClick={() => download(fileName(item.language), draft)}>
          <Icon as={Download} />
        </IconButton>
        <IconButton label="Close canvas" onClick={close}>
          <Icon as={X} size={16} />
        </IconButton>
      </div>

      <div className="flex h-9 shrink-0 items-center gap-1 border-b border-line px-3">
        {kind && (
          <button type="button" className={tab(mode === 'preview')} onClick={() => setMode('preview')}>
            <Icon as={Eye} size={12} />
            Preview
          </button>
        )}
        <button type="button" className={tab(mode === 'code')} onClick={() => setMode('code')}>
          Code
        </button>
        <button type="button" className={tab(mode === 'edit')} onClick={() => setMode('edit')}>
          <Icon as={Pencil} size={12} />
          Edit
        </button>
      </div>

      <div className="min-h-0 flex-1 overflow-auto">
        {mode === 'edit' && (
          <textarea
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
            spellCheck={false}
            aria-label="Edit canvas content"
            className="block h-full min-h-full w-full resize-none bg-transparent p-4 text-[12px] leading-[1.6] text-ink outline-none"
          />
        )}
        {mode === 'code' && (
          <pre className="min-h-full p-4 text-[12px] leading-[1.6] text-ink-soft">
            <code className="hljs" dangerouslySetInnerHTML={{ __html: html }} />
          </pre>
        )}
        {mode === 'preview' && kind === 'markdown' && (
          <div className="p-5 text-[13px] leading-[1.65] text-ink-body">
            <Markdown text={draft} />
          </div>
        )}
        {mode === 'preview' && kind && kind !== 'markdown' && (
          <iframe
            title="Preview"
            sandbox={kind === 'html' ? 'allow-scripts' : ''}
            srcDoc={previewDocument(kind, draft)}
            className="h-full w-full border-0 bg-white"
          />
        )}
      </div>

      {mode === 'preview' && kind !== 'markdown' && (
        <p className="shrink-0 border-t border-line px-4 py-2 text-[10.5px] text-ink-faint">
          Preview runs in a sandbox with no network access.
        </p>
      )}
    </aside>
  )
}

export function CanvasPanel() {
  const item = useCanvasStore((s) => s.item)
  return item ? <CanvasBody key={item.serial} item={item} /> : null
}
