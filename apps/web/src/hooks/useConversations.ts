import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { deleteConversation, getMessages, listConversations, renameConversation } from '../services'
import { keys } from './keys'

export const useConversations = () => useQuery({ queryKey: keys.conversations, queryFn: listConversations })

export const useMessages = (id: number | null) =>
  useQuery({
    queryKey: keys.messages(id ?? 0),
    queryFn: () => getMessages(id as number),
    enabled: id != null,
    staleTime: 0,
  })

export function useRenameConversation() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: ({ id, title }: { id: number; title: string }) => renameConversation(id, title),
    onSettled: () => client.invalidateQueries({ queryKey: keys.conversations }),
  })
}

export function useDeleteConversation() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => deleteConversation(id),
    onSuccess: (_, id) => client.removeQueries({ queryKey: keys.messages(id) }),
    onSettled: () => client.invalidateQueries({ queryKey: keys.conversations }),
  })
}
