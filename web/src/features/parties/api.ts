import {
  keepPreviousData,
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query'
import { api } from '@/api/client'
import { queryKeys } from '@/api/queryKeys'
import { unwrap, type ApiError } from '@/api/errors'
import type {
  Party,
  PartyCreate,
  PartyList,
  PartyListFilters,
  PartySummary,
} from '@/api/types'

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
    refetchOnMount: false,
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

// T-003-F203 (003/DD-F18): a successful create seeds the detail cache so its new card opens without a second request.
export function useCreateParty() {
  const client = useQueryClient()
  return useMutation<Party, ApiError, PartyCreate>({
    mutationFn: async (body) => unwrap(await api.POST('/parties', { body })),
    onSuccess: (party) => {
      client.setQueryData(queryKeys.parties.detail(party.id), party)
      void client.invalidateQueries({ queryKey: queryKeys.parties.lists })
    },
  })
}

export function useParty(id: string, initialParty?: Party, enabled = true) {
  const client = useQueryClient()
  return useQuery<Party, ApiError>({
    queryKey: queryKeys.parties.detail(id),
    enabled,
    queryFn: async ({ signal }) =>
      unwrap(
        await api.GET('/parties/{partyId}', {
          params: { path: { partyId: id } },
          signal,
        }),
      ),
    staleTime: 30_000,
    initialData: () =>
      initialParty?.id === id
        ? initialParty
        : client.getQueryData<Party>(queryKeys.parties.detail(id)),
    initialDataUpdatedAt: () =>
      initialParty?.id === id
        ? Date.now()
        : client.getQueryState(queryKeys.parties.detail(id))?.dataUpdatedAt,
  })
}
