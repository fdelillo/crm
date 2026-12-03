import { useMemo } from 'react'
import { queryOptions, useQuery } from '@tanstack/react-query'
import {
  DEFAULT_LABELS,
  terminologyFrom,
  type Terminology,
} from '@/lib/terminology'
import { api } from './client'
import { unwrap, type ApiError } from './errors'
import { queryKeys } from './queryKeys'
import type { Labels } from './types'

// T-002-F501 (002/ADR-030, DD-F2, §9.2): the names of the company, one query for the shell and every
// feature. The shell's guard preloads it; PUT /settings/labels writes the answer into this cache.
export const labelsQuery = queryOptions<Labels, ApiError>({
  queryKey: queryKeys.settings.labels,
  queryFn: async ({ signal }) =>
    unwrap(await api.GET('/settings/labels', { signal })),
  staleTime: 300_000,
})

export function useLabels({ enabled = true }: { enabled?: boolean } = {}) {
  return useQuery({ ...labelsQuery, enabled })
}

const defaultTerminology = terminologyFrom(DEFAULT_LABELS)

/**
 * Always a terminology: the cached names, or the defaults when the read failed. Meant for screens
 * below AppShell, which does not paint <main> until the read finished (DD-F2).
 */
export function useTerminology(): Terminology {
  const { data } = useLabels()
  return useMemo(
    () => (data ? terminologyFrom(data) : defaultTerminology),
    [data],
  )
}
