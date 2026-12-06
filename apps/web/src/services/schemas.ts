import { z } from 'zod'

export const statusSchema = z.enum(['generating', 'complete', 'stopped', 'interrupted', 'error'])
export const stageSchema = z.enum(['queued', 'reading', 'thinking', 'writing'])

export const attachmentSchema = z.object({
  id: z.number(),
  name: z.string(),
  kind: z.string(),
  size: z.number(),
  pages: z.number().optional(),
  status: z.enum(['processing', 'ready', 'error']),
  error: z.string().optional(),
  done: z.number().optional(),
  total: z.number().optional(),
  note: z.string().optional(),
})

export const sourceSchema = z.object({
  n: z.number(),
  name: z.string(),
  page: z.number().optional(),
  text: z.string(),
})

export const conversationSchema = z.object({
  id: z.number(),
  title: z.string(),
  created_at: z.number(),
  updated_at: z.number(),
  preview: z.string().optional(),
  status: statusSchema.optional(),
})

export const messageSchema = z.object({
  id: z.number(),
  conversation_id: z.number(),
  role: z.enum(['user', 'assistant']),
  content: z.string(),
  thinking: z.string().optional(),
  thinking_ms: z.number().optional(),
  sources: z.array(sourceSchema).optional(),
  attachments: z.array(attachmentSchema).optional(),
  status: statusSchema,
  model: z.string().optional(),
  created_at: z.number(),
})

export const healthSchema = z.object({
  ready: z.boolean(),
  model: z.string(),
  data_dir: z.string(),
  data_in_onedrive: z.boolean(),
  problem: z.string().optional(),
})

export const streamEventSchema = z.discriminatedUnion('type', [
  z.object({
    type: z.literal('status'),
    stage: stageSchema,
    user_message: messageSchema.optional(),
    answer: messageSchema.optional(),
  }),
  z.object({ type: z.literal('token'), text: z.string() }),
  z.object({ type: z.literal('thinking'), text: z.string() }),
  z.object({ type: z.literal('sources'), sources: z.array(sourceSchema) }),
  z.object({ type: z.literal('done'), message_id: z.number(), status: statusSchema }),
  z.object({ type: z.literal('error'), message_id: z.number(), message: z.string() }),
])

export const modelsSchema = z.object({
  models: z.array(z.object({ name: z.string(), size: z.number(), thinking: z.boolean().default(false) })),
  active: z.string(),
})

export const systemSchema = z.object({
  version: z.string(),
  data_dir: z.string(),
  data_bytes: z.number(),
  conversations: z.number(),
  messages: z.number(),
  ollama_url: z.string(),
  data_in_onedrive: z.boolean(),
})

export type Attachment = z.infer<typeof attachmentSchema>
export type Source = z.infer<typeof sourceSchema>
export type Status = z.infer<typeof statusSchema>
export type Stage = z.infer<typeof stageSchema>
export type Conversation = z.infer<typeof conversationSchema>
export type Message = z.infer<typeof messageSchema>
export type Health = z.infer<typeof healthSchema>
export type StreamEvent = z.infer<typeof streamEventSchema>
export type ModelList = z.infer<typeof modelsSchema>
export type SystemInfo = z.infer<typeof systemSchema>
