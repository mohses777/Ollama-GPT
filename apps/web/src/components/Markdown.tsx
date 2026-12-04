import { Check, Copy, PanelRight } from 'lucide-react'
import { isValidElement, memo, useState, type ReactNode } from 'react'
import ReactMarkdown, { type Components } from 'react-markdown'
import remarkGfm from 'remark-gfm'
import { highlight } from '../lib/code'
import { useCanvasStore } from '../stores'
import { Icon } from './Common'

export function CopyButton({ text, label = 'copy' }: { text: string; label?: string }) {
  const [copied, setCopied] = useState(false)
  return (
    <button
      type="button"
      onClick={async () => {
        try {
          await navigator.clipboard.writeText(text)
          setCopied(true)
          setTimeout(() => setCopied(false), 1500)
        } catch {
          setCopied(false)
        }
      }}
      className="flex items-center gap-1.5 rounded-sm bg-positive/10 px-2 py-1 text-[11px] text-positive hover:bg-positive/20"
    >
      <Icon as={copied ? Check : Copy} size={11} />
      {copied ? 'copied' : label}
    </button>
  )
}

function CodeBlock({ children }: { children?: ReactNode }) {
  const code = isValidElement<{ className?: string; children?: ReactNode }>(children) ? children.props : {}
  const text = String(code.children ?? '').replace(/\n$/, '')
  const language = /language-([\w-]+)/.exec(code.className ?? '')?.[1] ?? 'code'
  const openCanvas = useCanvasStore((s) => s.open)
  return (
    <div className="my-3 border border-line-strong bg-canvas/60">
      <div className="flex h-9 items-center justify-between border-b border-line-strong px-3">
        <span className="text-[11.5px] text-ink-soft">{language}</span>
        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={() => openCanvas(language, text)}
            className="flex items-center gap-1.5 rounded-sm bg-raised-2 px-2 py-1 text-[11px] text-ink-soft hover:text-ink"
          >
            <Icon as={PanelRight} size={11} />
            canvas
          </button>
          <CopyButton text={text} />
        </div>
      </div>
      <div className="m-3 overflow-x-auto border border-line-strong bg-raised p-3">
        <pre className="text-[12px] leading-[1.6] text-ink-soft">
          <code className="hljs" dangerouslySetInnerHTML={{ __html: highlight(text, language.toLowerCase()) }} />
        </pre>
      </div>
    </div>
  )
}

const components: Components = {
  p: ({ children }) => <p className="my-2.5 first:mt-0 last:mb-0">{children}</p>,
  h1: ({ children }) => <h3 className="mb-2 mt-5 text-[14px] font-semibold first:mt-0">{children}</h3>,
  h2: ({ children }) => <h3 className="mb-2 mt-5 text-[14px] font-semibold first:mt-0">{children}</h3>,
  h3: ({ children }) => <h4 className="mb-2 mt-4 text-[13px] font-semibold first:mt-0">{children}</h4>,
  h4: ({ children }) => <h4 className="mb-2 mt-4 text-[13px] font-semibold first:mt-0">{children}</h4>,
  ul: ({ children }) => (
    <ul className="my-2.5 space-y-2 [&>li]:relative [&>li]:pl-4 [&>li]:before:absolute [&>li]:before:left-0.5 [&>li]:before:text-ink-faint [&>li]:before:content-['•']">
      {children}
    </ul>
  ),
  ol: ({ children }) => <ol className="my-2.5 list-decimal space-y-2 pl-5 marker:text-ink-faint">{children}</ol>,
  a: ({ href, children }) => (
    <a href={href} target="_blank" rel="noopener noreferrer" className="text-violet underline underline-offset-2">
      {children}
    </a>
  ),
  img: ({ alt }) => <span className="text-ink-faint">{alt ? `[image: ${alt}]` : '[image blocked]'}</span>,
  blockquote: ({ children }) => <blockquote className="my-3 border-l border-line-strong pl-3 text-ink-muted">{children}</blockquote>,
  hr: () => <hr className="my-4 border-line-strong" />,
  strong: ({ children }) => <strong className="font-semibold text-ink">{children}</strong>,
  table: ({ children }) => (
    <div className="my-3 overflow-x-auto border border-line-strong">
      <table className="w-full border-collapse text-left text-[12px]">{children}</table>
    </div>
  ),
  th: ({ children }) => <th className="border-b border-line-strong bg-raised px-3 py-2 font-semibold">{children}</th>,
  td: ({ children }) => <td className="border-b border-line px-3 py-2 text-ink-soft">{children}</td>,
  pre: CodeBlock,
  code: ({ children }) => <code className="rounded-sm bg-raised-2 px-1 py-0.5 text-[12px] text-violet">{children}</code>,
}

export const Markdown = memo(function Markdown({ text }: { text: string }) {
  return (
    <ReactMarkdown remarkPlugins={[remarkGfm]} components={components}>
      {text}
    </ReactMarkdown>
  )
})
