import { ApiError, UNREACHABLE, errorText } from './http'
import { streamEventSchema, type StreamEvent } from './schemas'

function parseBlock(block: string): StreamEvent | null {
  let name = ''
  const data: string[] = []
  for (const line of block.split(/\r?\n/)) {
    if (line.startsWith('event:')) name = line.slice(6).trim()
    else if (line.startsWith('data:')) data.push(line.slice(5).replace(/^ /, ''))
  }
  if (!name || data.length === 0) return null
  try {
    const parsed = streamEventSchema.safeParse({ type: name, ...JSON.parse(data.join('\n')) })
    return parsed.success ? parsed.data : null
  } catch {
    return null
  }
}

export async function streamMessage(
  conversationId: number,
  content: string,
  attachmentIds: number[],
  signal: AbortSignal,
  onEvent: (event: StreamEvent) => void,
): Promise<void> {
  let res: Response
  try {
    res = await fetch(`/api/conversations/${conversationId}/messages`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ content, attachment_ids: attachmentIds }),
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
