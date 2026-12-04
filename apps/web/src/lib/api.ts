export type Status = 'generating' | 'complete' | 'stopped' | 'interrupted' | 'error'
export type Stage = 'queued' | 'reading' | 'thinking' | 'writing'

export interface Conversation {
  id: number
  title: string
  created_at: number
  updated_at: number
  preview?: string
  status?: Status
}

export interface Message {
  id: number
  conversation_id: number
  role: 'user' | 'assistant'
  content: string
  status: Status
  model?: string
  created_at: number
}

export interface Health {
  ready: boolean
  model: string
  data_dir: string
  data_in_onedrive: boolean
  problem?: string
}

export type StreamEvent =
  | { type: 'status'; stage: Stage; user_message?: Message; answer?: Message }
  | { type: 'token'; text: string }
  | { type: 'done'; message_id: number; status: Status }
  | { type: 'error'; message_id: number; message: string }

export class ApiError extends Error {}

const UNREACHABLE = 'Cannot reach the local server. Is it running?'

async function errorText(res: Response): Promise<string> {
  try {
    const body = await res.json()
    if (typeof body?.error === 'string') return body.error
  } catch {
    return res.statusText
  }
  return res.statusText
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let res: Response
  try {
    res = await fetch(`/api${path}`, {
      ...init,
      headers: { 'Content-Type': 'application/json', ...init?.headers },
    })
  } catch {
    throw new ApiError(UNREACHABLE)
  }
  if (!res.ok) throw new ApiError(await errorText(res))
  return res.status === 204 ? (undefined as T) : ((await res.json()) as T)
}

export const getHealth = () => request<Health>('/health')
export const listConversations = () => request<Conversation[]>('/conversations')
export const createConversation = () => request<Conversation>('/conversations', { method: 'POST' })
export const getConversation = (id: number) =>
  request<{ conversation: Conversation; messages: Message[] }>(`/conversations/${id}`)
export const renameConversation = (id: number, title: string) =>
  request<void>(`/conversations/${id}`, { method: 'PATCH', body: JSON.stringify({ title }) })
export const deleteConversation = (id: number) =>
  request<void>(`/conversations/${id}`, { method: 'DELETE' })
export const stopMessage = (id: number) => request<void>(`/messages/${id}/stop`, { method: 'POST' })

function parseBlock(block: string): StreamEvent | null {
  let name = ''
  const data: string[] = []
  for (const line of block.split(/\r?\n/)) {
    if (line.startsWith('event:')) name = line.slice(6).trim()
    else if (line.startsWith('data:')) data.push(line.slice(5).replace(/^ /, ''))
  }
  if (!name || data.length === 0) return null
  try {
    return { type: name, ...JSON.parse(data.join('\n')) } as StreamEvent
  } catch {
    return null
  }
}

export async function sendMessage(
  conversationId: number,
  content: string,
  signal: AbortSignal,
  onEvent: (event: StreamEvent) => void,
): Promise<void> {
  let res: Response
  try {
    res = await fetch(`/api/conversations/${conversationId}/messages`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ content }),
      signal,
    })
  } catch (e) {
    if (signal.aborted) throw e
    throw new ApiError(UNREACHABLE)
  }
  if (!res.ok) throw new ApiError(await errorText(res))
  if (!res.body) throw new ApiError('The server sent no answer.')

  const reader = res.body.pipeThrough(new TextDecoderStream()).getReader()
  const separator = /\r?\n\r?\n/
  let buffer = ''
  for (;;) {
    const { done, value } = await reader.read()
    if (done) break
    buffer += value
    let match: RegExpExecArray | null
    while ((match = separator.exec(buffer))) {
      const event = parseBlock(buffer.slice(0, match.index))
      buffer = buffer.slice(match.index + match[0].length)
      if (event) onEvent(event)
    }
  }
}
