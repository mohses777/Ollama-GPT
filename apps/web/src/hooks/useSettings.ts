import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { deleteAllConversations, getModels, getSystem, setModel } from '../services'
import { useActiveStore } from '../stores'
import { keys } from './keys'

export const useModels = (staleTime = 0) =>
  useQuery({ queryKey: keys.models, queryFn: getModels, staleTime, meta: { silent: true } })

export const useSystem = () => useQuery({ queryKey: keys.system, queryFn: getSystem, staleTime: 0 })

export function useSetModel() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: setModel,
    onSettled: () => Promise.all([
      client.invalidateQueries({ queryKey: keys.models }),
      client.invalidateQueries({ queryKey: keys.health }),
    ]),
  })
}

export function useDeleteAllConversations() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: deleteAllConversations,
    onSuccess: () => {
      useActiveStore.getState().newChat()
      useActiveStore.getState().showSettings()
      client.removeQueries({ queryKey: ['messages'] })
    },
    onSettled: () => Promise.all([
      client.invalidateQueries({ queryKey: keys.conversations }),
      client.invalidateQueries({ queryKey: keys.system }),
    ]),
  })
}
