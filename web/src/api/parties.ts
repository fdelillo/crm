import {
  keepPreviousData,
  useInfiniteQuery,
  useQuery,
} from '@tanstack/react-query'
import { api } from './client'
import { unwrap, type ApiError } from './errors'
import { queryKeys } from './queryKeys'
import type { Party, PartyList, PartyListFilters, PartySummary } from './types'

// T-004-F101 (004/ui.md §10.1, DD-F6): the party reads that 003 and 004 share, with the same keys.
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
              ...(filters.includeArchived ? { include_archived: true } : {}),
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

export function useParty(id: string, { enabled = true } = {}) {
  return useQuery<Party, ApiError>({
    queryKey: queryKeys.parties.detail(id),
    queryFn: async ({ signal }) =>
      unwrap(
        await api.GET('/parties/{partyId}', {
          params: { path: { partyId: id } },
          signal,
        }),
      ),
    enabled,
    staleTime: 30_000,
  })
}
