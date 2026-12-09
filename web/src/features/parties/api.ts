import { keepPreviousData, useInfiniteQuery } from '@tanstack/react-query'
import { api } from '@/api/client'
import { queryKeys } from '@/api/queryKeys'
import { unwrap, type ApiError } from '@/api/errors'
import type { PartyList, PartyListFilters, PartySummary } from '@/api/types'

// T-003-F202 (003/INV-F11, DD-F4): each settled term/filter combination owns its pages in query cache.
export function useParties(filters: PartyListFilters) {
  return useInfiniteQuery<PartyList, ApiError>({
    queryKey: queryKeys.parties.list(filters),
    queryFn: async ({ pageParam, signal }) =>
      unwrap(
        await api.GET('/parties', {
          params: {
            query: {
              ...(filters.q ? { q: filters.q } : {}),
              ...(filters.role ? { role: filters.role } : {}),
              limit: 20,
              offset: pageParam as number,
            },
          },
          signal,
        }),
      ),
    initialPageParam: 0,
    getNextPageParam: (lastPage, pages) =>
      lastPage.has_more ? pages.length * 20 : undefined,
    placeholderData: keepPreviousData,
    staleTime: 30_000,
  })
}

// Concurrent inserts can make offset pages overlap; preserve first-seen server order (003/INV-F8).
export function flattenParties(
  pages: readonly PartyList[] | undefined,
): PartySummary[] {
  const seen = new Set<string>()
  const items: PartySummary[] = []
  for (const page of pages ?? []) {
    for (const item of page.items) {
      if (seen.has(item.id)) continue
      seen.add(item.id)
      items.push(item)
    }
  }
  return items
}
