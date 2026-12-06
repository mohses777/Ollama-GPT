import { useCallback, useEffect, useRef, useState } from 'react'
import { MAX_FILE_BYTES, deleteAttachment, maxBytesFor, getAttachment, uploadAttachment, type Attachment } from '../services'

export interface Pending {
  key: number
  name: string
  size: number
  attachment?: Attachment
  error?: string
}

const messageOf = (e: unknown) => (e instanceof Error ? e.message : 'The file could not be attached.')

export function useAttachments() {
  const [items, setItems] = useState<Pending[]>([])
  const alive = useRef(true)
  const next = useRef(1)

  useEffect(() => {
    alive.current = true
    return () => {
      alive.current = false
    }
  }, [])

  const patch = useCallback((key: number, change: Partial<Pending>) => {
    if (alive.current) setItems((list) => list.map((i) => (i.key === key ? { ...i, ...change } : i)))
  }, [])

  const add = useCallback(
    async (files: File[]) => {
      for (const file of files) {
        const key = next.current++
        if (file.size > maxBytesFor(file.name)) {
          setItems((list) => [...list, { key, name: file.name, size: file.size, error: `This file is larger than ${maxBytesFor(file.name) > MAX_FILE_BYTES ? '1 GB' : '90 MB'}.` }])
          continue
        }
        setItems((list) => [...list, { key, name: file.name, size: file.size }])
        try {
          let attachment = await uploadAttachment(file)
          patch(key, { attachment })
          while (alive.current && attachment.status === 'processing') {
            await new Promise((r) => setTimeout(r, 500))
            attachment = await getAttachment(attachment.id)
            patch(key, { attachment })
          }
          if (attachment.status === 'error') patch(key, { error: attachment.error || 'The file could not be read.' })
        } catch (e) {
          patch(key, { error: messageOf(e) })
        }
      }
    },
    [patch],
  )

  const remove = useCallback((key: number) => {
    setItems((list) => {
      const item = list.find((i) => i.key === key)
      if (item?.attachment) deleteAttachment(item.attachment.id).catch(() => undefined)
      return list.filter((i) => i.key !== key)
    })
  }, [])

  const clear = useCallback(() => setItems([]), [])

  const busy = items.some((i) => !i.error && i.attachment?.status !== 'ready')
  const readyIds = items.filter((i) => !i.error && i.attachment?.status === 'ready').map((i) => i.attachment!.id)

  return { items, add, remove, clear, busy, readyIds }
}
