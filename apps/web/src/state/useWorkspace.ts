import { useCallback, useEffect, useRef, useState } from 'react'
import * as api from '../lib/api'

export interface Live {
  answerId: number
  text: string
  stage: api.Stage
}

const message = (e: unknown) => (e instanceof Error ? e.message : 'Something went wrong.')

export function useWorkspace() {
  const [conversations, setConversations] = useState<api.Conversation[]>([])
  const [activeId, setActiveId] = useState<number | null>(null)
  const [messages, setMessages] = useState<api.Message[]>([])
  const [live, setLive] = useState<Record<number, Live>>({})
  const [failures, setFailures] = useState<Record<number, string>>({})
  const [health, setHealth] = useState<api.Health | null>(null)
  const [notice, setNotice] = useState<string | null>(null)

  const activeRef = useRef<number | null>(null)
  const liveRef = useRef<Record<number, Live>>({})
  const loadToken = useRef(0)

  const patchLive = useCallback((id: number, change: (l: Live | undefined) => Live | undefined) => {
    const next = { ...liveRef.current }
    const value = change(next[id])
    if (value) next[id] = value
    else delete next[id]
    liveRef.current = next
    setLive(next)
  }, [])

  const refreshList = useCallback(async () => {
    try {
      setConversations(await api.listConversations())
    } catch (e) {
      setNotice(message(e))
    }
  }, [])

  const refreshHealth = useCallback(async () => {
    try {
      setHealth(await api.getHealth())
    } catch (e) {
      setHealth({ ready: false, model: '', data_dir: '', data_in_onedrive: false, problem: message(e) })
    }
  }, [])

  const loadMessages = useCallback(async (id: number) => {
    const token = ++loadToken.current
    try {
      const data = await api.getConversation(id)
      if (token === loadToken.current && activeRef.current === id) setMessages(data.messages)
    } catch (e) {
      if (token === loadToken.current) setNotice(message(e))
    }
  }, [])

  useEffect(() => {
    refreshList()
    refreshHealth()
    const timer = setInterval(refreshHealth, 30000)
    return () => clearInterval(timer)
  }, [refreshList, refreshHealth])

  useEffect(() => {
    if (!notice) return
    const timer = setTimeout(() => setNotice(null), 8000)
    return () => clearTimeout(timer)
  }, [notice])

  const open = useCallback(
    (id: number) => {
      activeRef.current = id
      setActiveId(id)
      setMessages([])
      loadMessages(id)
    },
    [loadMessages],
  )

  const newChat = useCallback(() => {
    activeRef.current = null
    loadToken.current++
    setActiveId(null)
    setMessages([])
  }, [])

  const rename = useCallback(
    async (id: number, title: string) => {
      try {
        await api.renameConversation(id, title)
        await refreshList()
      } catch (e) {
        setNotice(message(e))
      }
    },
    [refreshList],
  )

  const remove = useCallback(
    async (id: number) => {
      try {
        await api.deleteConversation(id)
        if (activeRef.current === id) newChat()
        await refreshList()
      } catch (e) {
        setNotice(message(e))
      }
    },
    [newChat, refreshList],
  )

  const stop = useCallback((id: number) => {
    const current = liveRef.current[id]
    if (current) api.stopMessage(current.answerId).catch(() => undefined)
  }, [])

  const send = useCallback(
    async (text: string) => {
      let id = activeRef.current
      if (id == null) {
        try {
          const created = await api.createConversation()
          id = created.id
          activeRef.current = id
          setActiveId(id)
          setMessages([])
        } catch (e) {
          setNotice(message(e))
          return
        }
      }
      const convId = id
      const controller = new AbortController()

      try {
        await api.sendMessage(convId, text, controller.signal, (event) => {
          switch (event.type) {
            case 'status': {
              const { answer, user_message, stage } = event
              if (answer && user_message) {
                patchLive(convId, () => ({ answerId: answer.id, text: '', stage }))
                if (activeRef.current === convId) setMessages((m) => [...m, user_message, answer])
                refreshList()
              } else {
                patchLive(convId, (l) => (l ? { ...l, stage } : l))
              }
              break
            }
            case 'token':
              patchLive(convId, (l) => (l ? { ...l, text: l.text + event.text } : l))
              break
            case 'error':
              setFailures((f) => ({ ...f, [event.message_id]: event.message }))
              break
          }
        })
      } catch (e) {
        if (!(e instanceof DOMException && e.name === 'AbortError')) setNotice(message(e))
      } finally {
        patchLive(convId, () => undefined)
        refreshList()
        if (activeRef.current === convId) loadMessages(convId)
        refreshHealth()
      }
    },
    [patchLive, refreshList, loadMessages, refreshHealth],
  )

  return {
    conversations,
    activeId,
    messages,
    live,
    failures,
    health,
    notice,
    dismissNotice: () => setNotice(null),
    refreshHealth,
    open,
    newChat,
    rename,
    remove,
    stop,
    send,
  }
}
