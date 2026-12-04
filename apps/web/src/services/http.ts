import type { z } from 'zod'

export class ApiError extends Error {}

export const UNREACHABLE = 'Cannot reach the local server. Is it running?'
const UNEXPECTED = 'The server sent an unexpected response.'

export async function errorText(res: Response): Promise<string> {
  try {
    const body = await res.json()
    if (typeof body?.error === 'string') return body.error
  } catch {
    return res.statusText
  }
  return res.statusText
}

async function send(path: string, init?: RequestInit): Promise<Response> {
  let res: Response
  try {
    res = await fetch(`/api${path}`, {
      ...init,
      headers: init?.body instanceof FormData ? init.headers : { 'Content-Type': 'application/json', ...init?.headers },
    })
  } catch {
    throw new ApiError(UNREACHABLE)
  }
  if (!res.ok) throw new ApiError(await errorText(res))
  return res
}

export async function request<S extends z.ZodType>(
  path: string,
  schema: S,
  init?: RequestInit,
): Promise<z.infer<S>> {
  const res = await send(path, init)
  const parsed = schema.safeParse(await res.json().catch(() => undefined))
  if (!parsed.success) throw new ApiError(UNEXPECTED)
  return parsed.data
}

export async function requestVoid(path: string, init?: RequestInit): Promise<void> {
  await send(path, init)
}
