import { useQuery } from '@tanstack/react-query'
import { api } from './client'
import { unwrap, type ApiError } from './errors'
import { queryKeys } from './queryKeys'
import type { Stage } from './types'

// T-004-F101 (004/ui.md §10.1): the stage list that 002 configures and 004 uses to filter and place work.
export function useStages({ enabled = true } = {}) {
  return useQuery<Stage[], ApiError>({
    queryKey: queryKeys.settings.stages,
    queryFn: async ({ signal }) =>
      unwrap(await api.GET('/stages', { signal })).items,
    enabled,
  })
}
