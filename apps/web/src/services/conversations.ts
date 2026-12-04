import { z } from 'zod'
import { conversationSchema, messageSchema } from './schemas'
import { request, requestVoid } from './http'

export const listConversations = () => request('/conversations', z.array(conversationSchema))

export const createConversation = () => request('/conversations', conversationSchema, { method: 'POST' })

export const getMessages = async (id: number) =>
  (await request(`/conversations/${id}`, z.object({ messages: z.array(messageSchema) }))).messages

export const renameConversation = (id: number, title: string) =>
  requestVoid(`/conversations/${id}`, { method: 'PATCH', body: JSON.stringify({ title }) })

export const deleteConversation = (id: number) => requestVoid(`/conversations/${id}`, { method: 'DELETE' })

export const stopMessage = (id: number) => requestVoid(`/messages/${id}/stop`, { method: 'POST' })
