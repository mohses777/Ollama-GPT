import { MutationCache, QueryCache, QueryClient } from '@tanstack/react-query'
import { useNoticeStore } from '../stores'

const report = (error: Error) => useNoticeStore.getState().show(error.message)

export const queryClient = new QueryClient({
  queryCache: new QueryCache({ onError: (error, query) => !query.meta?.silent && report(error) }),
  mutationCache: new MutationCache({ onError: report }),
  defaultOptions: {
    queries: { retry: false, refetchOnWindowFocus: false, staleTime: 5000 },
  },
})
