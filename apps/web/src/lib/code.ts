import hljs from 'highlight.js/lib/core'
import bash from 'highlight.js/lib/languages/bash'
import c from 'highlight.js/lib/languages/c'
import cpp from 'highlight.js/lib/languages/cpp'
import css from 'highlight.js/lib/languages/css'
import go from 'highlight.js/lib/languages/go'
import java from 'highlight.js/lib/languages/java'
import javascript from 'highlight.js/lib/languages/javascript'
import json from 'highlight.js/lib/languages/json'
import markdown from 'highlight.js/lib/languages/markdown'
import python from 'highlight.js/lib/languages/python'
import rust from 'highlight.js/lib/languages/rust'
import sql from 'highlight.js/lib/languages/sql'
import typescript from 'highlight.js/lib/languages/typescript'
import xml from 'highlight.js/lib/languages/xml'
import yaml from 'highlight.js/lib/languages/yaml'

const registered = {
  bash,
  c,
  cpp,
  css,
  go,
  java,
  javascript,
  json,
  markdown,
  python,
  rust,
  sql,
  typescript,
  xml,
  yaml,
}
for (const [name, definition] of Object.entries(registered)) hljs.registerLanguage(name, definition)

const escapeHtml = (text: string) =>
  text.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;')

export function highlight(code: string, language: string): string {
  if (code.length > 200_000 || !hljs.getLanguage(language)) return escapeHtml(code)
  try {
    return hljs.highlight(code, { language, ignoreIllegals: true }).value
  } catch {
    return escapeHtml(code)
  }
}

const extensions: Record<string, string> = {
  bash: 'sh',
  sh: 'sh',
  shell: 'sh',
  c: 'c',
  cpp: 'cpp',
  css: 'css',
  go: 'go',
  java: 'java',
  javascript: 'js',
  js: 'js',
  json: 'json',
  markdown: 'md',
  md: 'md',
  python: 'py',
  py: 'py',
  rust: 'rs',
  sql: 'sql',
  typescript: 'ts',
  ts: 'ts',
  tsx: 'tsx',
  jsx: 'jsx',
  html: 'html',
  xml: 'xml',
  svg: 'svg',
  yaml: 'yaml',
  yml: 'yml',
}

export function fileName(language: string): string {
  return `snippet.${extensions[language.toLowerCase()] ?? 'txt'}`
}

export type PreviewKind = 'html' | 'svg' | 'markdown'

export function previewKind(language: string): PreviewKind | null {
  switch (language.toLowerCase()) {
    case 'html':
      return 'html'
    case 'svg':
      return 'svg'
    case 'markdown':
    case 'md':
      return 'markdown'
    default:
      return null
  }
}

const csp: Record<PreviewKind, string> = {
  html: "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src data:; font-src data:; form-action 'none'",
  svg: "default-src 'none'; style-src 'unsafe-inline'; img-src data:; form-action 'none'",
  markdown: "default-src 'none'",
}

export function previewDocument(kind: PreviewKind, source: string): string {
  const policy = `<meta http-equiv="Content-Security-Policy" content="${csp[kind]}">`
  return `<!doctype html><html><head><meta charset="utf-8">${policy}<style>body{margin:0;font-family:sans-serif}</style></head><body>${source}</body></html>`
}
