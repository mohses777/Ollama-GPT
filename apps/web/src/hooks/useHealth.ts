import { useQuery } from '@tanstack/react-query'
import { UNREACHABLE, getHealth, type Health } from '../services'
import { keys } from './keys'

const unreachable = (problem: string): Health => ({
  ready: false,
  model: '',
  data_dir: '',
  data_in_onedrive: false,
  problem,
})

export function useHealth() {
  return useQuery({
    queryKey: keys.health,
    queryFn: async () => {
      try {
        return await getHealth()
      } catch (e) {
        return unreachable(e instanceof Error ? e.message : UNREACHABLE)
      }
    },
    refetchInterval: 30_000,
    staleTime: 0,
  })
}
