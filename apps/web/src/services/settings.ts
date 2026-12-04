import { modelsSchema, systemSchema } from './schemas'
import { request, requestVoid } from './http'

export const getModels = () => request('/models', modelsSchema)

export const setModel = (model: string) =>
  requestVoid('/settings/model', { method: 'PUT', body: JSON.stringify({ model }) })

export const getSystem = () => request('/system', systemSchema)

export const deleteAllConversations = () => requestVoid('/conversations', { method: 'DELETE' })
