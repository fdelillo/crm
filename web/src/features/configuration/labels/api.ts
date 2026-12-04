import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '@/api/client'
import { unwrap, type ApiError } from '@/api/errors'
import { queryKeys } from '@/api/queryKeys'
import type { Labels } from '@/api/types'

/**
 * T-002-F502 (002/ADR-030, DD-F2, §15.3): PUT /settings/labels. The answer is written into the cache the
 * whole shell reads, so every screen changes without reloading. A read that left before the PUT and
 * answers after it would bring the old names back: it is cancelled first.
 */
export function useReplaceLabels() {
  const client = useQueryClient()
  return useMutation<Labels, ApiError, Labels>({
    mutationFn: async (body) =>
      unwrap(await api.PUT('/settings/labels', { body })),
    onSuccess: async (labels) => {
      await client.cancelQueries({
        queryKey: queryKeys.settings.labels,
        exact: true,
      })
      client.setQueryData(queryKeys.settings.labels, labels)
    },
  })
}
