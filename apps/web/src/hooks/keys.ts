export const keys = {
  health: ['health'] as const,
  conversations: ['conversations'] as const,
  models: ['models'] as const,
  system: ['system'] as const,
  messages: (id: number) => ['messages', id] as const,
}
