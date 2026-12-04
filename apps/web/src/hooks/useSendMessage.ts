import { useQueryClient } from '@tanstack/react-query'
import { useCallback } from 'react'
import { createConversation, stopMessage, streamMessage, type Message } from '../services'
import { useActiveStore, useNoticeStore, useStreamStore } from '../stores'
import { keys } from './keys'

const messageOf = (e: unknown) => (e instanceof Error ? e.message : 'Something went wrong.')

export function useSendMessage() {
  const client = useQueryClient()

  const send = useCallback(
    async (text: string, attachmentIds: number[] = []) => {
      const { patchLive, addFailure } = useStreamStore.getState()
      const refreshList = () => client.invalidateQueries({ queryKey: keys.conversations })

      let id = useActiveStore.getState().activeId
      if (id == null) {
        try {
          id = (await createConversation()).id
        } catch (e) {
          useNoticeStore.getState().show(messageOf(e))
          return
        }
        client.setQueryData<Message[]>(keys.messages(id), [])
        useActiveStore.getState().open(id)
      }
      const conversationId = id

      try {
        await streamMessage(conversationId, text, attachmentIds, new AbortController().signal, (event) => {
          switch (event.type) {
            case 'status': {
              const { answer, user_message, stage } = event
              if (answer && user_message) {
                patchLive(conversationId, () => ({ answerId: answer.id, text: '', thinking: '', sources: [], stage }))
                client.cancelQueries({ queryKey: keys.messages(conversationId) }).then(() => {
                  client.setQueryData<Message[]>(keys.messages(conversationId), (m = []) => [
                    ...m,
                    user_message,
                    answer,
                  ])
                })
                refreshList()
              } else {
                patchLive(conversationId, (l) => (l ? { ...l, stage } : l))
              }
              break
            }
            case 'token':
              patchLive(conversationId, (l) => (l ? { ...l, text: l.text + event.text } : l))
              break
            case 'sources':
              patchLive(conversationId, (l) => (l ? { ...l, sources: event.sources } : l))
              break
            case 'thinking':
              patchLive(conversationId, (l) => (l ? { ...l, thinking: l.thinking + event.text } : l))
              break
            case 'error':
              addFailure(event.message_id, event.message)
              break
          }
        })
      } catch (e) {
        useNoticeStore.getState().show(messageOf(e))
      } finally {
        await client.invalidateQueries({ queryKey: keys.messages(conversationId) })
        patchLive(conversationId, () => undefined)
        refreshList()
        client.invalidateQueries({ queryKey: keys.health })
      }
    },
    [client],
  )

  const stop = useCallback((conversationId: number) => {
    const current = useStreamStore.getState().live[conversationId]
    if (current) stopMessage(current.answerId).catch(() => undefined)
  }, [])

  return { send, stop }
}
