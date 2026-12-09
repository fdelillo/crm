import {
  keepPreviousData,
  useInfiniteQuery,
  useMutation,
  useIsMutating,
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
  PartyUpdate,
  PartyRole,
  PossibleDuplicates,
  PossibleDuplicatesQuery,
  RoleAssign,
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

// T-003-F203 (003/DD-F18): a successful create seeds the detail cache so its new card opens without a second request.
export function useCreateParty() {
  const client = useQueryClient()
  return useMutation<Party, ApiError, PartyCreate>({
    mutationFn: async (body) => unwrap(await api.POST('/parties', { body })),
    onSuccess: (party) => {
      client.setQueryData(queryKeys.parties.detail(party.id), party)
      void client.invalidateQueries({ queryKey: queryKeys.parties.lists })
      void client.removeQueries({ queryKey: queryKeys.parties.duplicatesAll })
    },
  })
}

export function useParty(id: string) {
  return useQuery<Party, ApiError>({
    queryKey: queryKeys.parties.detail(id),
    queryFn: async ({ signal }) =>
      unwrap(
        await api.GET('/parties/{partyId}', {
          params: { path: { partyId: id } },
          signal,
        }),
      ),
    staleTime: 30_000,
  })
}

// T-003-F301 (003/DD-F9): duplicate checks are idempotent server state keyed by normalized criteria.
export function usePossibleDuplicates(probe: PossibleDuplicatesQuery | null) {
  return useQuery<PossibleDuplicates, ApiError>({
    queryKey: probe
      ? queryKeys.parties.duplicates(probe)
      : queryKeys.parties.duplicatesAll,
    queryFn: async ({ signal }) => {
      if (!probe)
        throw new Error('Duplicate query requires comparable criteria')
      return unwrap(
        await api.POST('/parties/possible-duplicates', { body: probe, signal }),
      )
    },
    enabled: probe !== null,
    staleTime: 30_000,
    gcTime: 300_000,
    placeholderData: (previous) => previous,
  })
}

// T-003-F204 (003/INV-F4, INV-F5): every write for this party shares its serialized queue.
export function useUpdateParty(id: string) {
  const client = useQueryClient()
  return useMutation<Party, ApiError, PartyUpdate>({
    scope: { id: `party:${id}` },
    mutationKey: queryKeys.parties.write(id),
    mutationFn: async (body) =>
      unwrap(
        await api.PATCH('/parties/{partyId}', {
          params: { path: { partyId: id } },
          body,
        }),
      ),
    onSuccess: async (party) => {
      await client.cancelQueries({
        queryKey: queryKeys.parties.detail(id),
        exact: true,
      })
      client.setQueryData(queryKeys.parties.detail(id), party)
      void client.invalidateQueries({ queryKey: queryKeys.parties.lists })
      void client.removeQueries({ queryKey: queryKeys.parties.duplicatesAll })
    },
  })
}

// T-003-F401 (003/INV-F4): assigning roles uses the same per-party write queue as contact edits.
export function useAssignPartyRole(id: string) {
  const client = useQueryClient()
  return useMutation<Party, ApiError, { role: PartyRole; body: RoleAssign }>({
    scope: { id: `party:${id}` },
    mutationKey: queryKeys.parties.write(id),
    mutationFn: async ({ role, body }) =>
      unwrap(
        await api.PUT('/parties/{partyId}/roles/{role}', {
          params: { path: { partyId: id, role } },
          body,
        }),
      ),
    onSuccess: async (party) => {
      await client.cancelQueries({
        queryKey: queryKeys.parties.detail(id),
        exact: true,
      })
      client.setQueryData(queryKeys.parties.detail(id), party)
      void client.invalidateQueries({ queryKey: queryKeys.parties.lists })
    },
    onError: async (error) => {
      if (error.code === 'not_found') {
        client.removeQueries({
          queryKey: queryKeys.parties.detail(id),
          exact: true,
        })
        void client.invalidateQueries({ queryKey: queryKeys.parties.lists })
      } else if (error.code === 'forbidden') {
        await client.invalidateQueries({
          queryKey: queryKeys.session,
          exact: true,
        })
        await client.invalidateQueries({
          queryKey: queryKeys.parties.detail(id),
          exact: true,
        })
      }
    },
  })
}

// T-003-F401 (003/DD-F8): a 204 removes a visible role from cache without waiting for the background refetch.
export function useRemovePartyRole(id: string) {
  const client = useQueryClient()
  return useMutation<void, ApiError, { role: PartyRole }>({
    scope: { id: `party:${id}` },
    mutationKey: queryKeys.parties.write(id),
    mutationFn: async ({ role }) =>
      unwrap(
        await api.DELETE('/parties/{partyId}/roles/{role}', {
          params: { path: { partyId: id, role } },
        }),
      ),
    onSuccess: async (_result, { role }) => {
      const key = queryKeys.parties.detail(id)
      const current = client.getQueryData<Party>(key)
      const remaining = current?.roles.filter(
        (assignment) => assignment.role !== role,
      )
      if (current && remaining && remaining.length > 0) {
        await client.cancelQueries({ queryKey: key, exact: true })
        client.setQueryData<Party>(key, { ...current, roles: remaining })
        void client.invalidateQueries({ queryKey: key, exact: true })
      } else {
        await client.invalidateQueries({ queryKey: key, exact: true })
      }
      void client.invalidateQueries({ queryKey: queryKeys.parties.lists })
    },
    onError: async (error) => {
      if (error.code === 'not_found') {
        client.removeQueries({
          queryKey: queryKeys.parties.detail(id),
          exact: true,
        })
        void client.invalidateQueries({ queryKey: queryKeys.parties.lists })
      } else if (error.code === 'invalid_state') {
        await client.invalidateQueries({
          queryKey: queryKeys.parties.detail(id),
          exact: true,
        })
      } else if (error.code === 'forbidden') {
        await client.invalidateQueries({
          queryKey: queryKeys.session,
          exact: true,
        })
        await client.invalidateQueries({
          queryKey: queryKeys.parties.detail(id),
          exact: true,
        })
      }
    },
  })
}

// T-003-F501 (003/INV-F4): archive and restore share the party write queue and update the same server-state cache.
function usePartyArchiveMutation(id: string, operation: 'archive' | 'restore') {
  const client = useQueryClient()
  return useMutation<Party, ApiError, void>({
    scope: { id: `party:${id}` },
    mutationKey: queryKeys.parties.write(id),
    mutationFn: async () =>
      operation === 'archive'
        ? unwrap(
            await api.POST('/parties/{partyId}/archive', {
              params: { path: { partyId: id } },
            }),
          )
        : unwrap(
            await api.POST('/parties/{partyId}/restore', {
              params: { path: { partyId: id } },
            }),
          ),
    onSuccess: async (party) => {
      const key = queryKeys.parties.detail(id)
      await client.cancelQueries({ queryKey: key, exact: true })
      client.setQueryData(key, party)
      void client.invalidateQueries({ queryKey: queryKeys.parties.lists })
      void client.removeQueries({ queryKey: queryKeys.parties.duplicatesAll })
    },
    onError: async (error) => {
      if (error.code === 'not_found') {
        client.removeQueries({
          queryKey: queryKeys.parties.detail(id),
          exact: true,
        })
        void client.invalidateQueries({ queryKey: queryKeys.parties.lists })
      } else if (error.code === 'forbidden') {
        await client.invalidateQueries({
          queryKey: queryKeys.session,
          exact: true,
        })
        await client.invalidateQueries({
          queryKey: queryKeys.parties.detail(id),
          exact: true,
        })
      }
    },
  })
}

export function useArchiveParty(id: string) {
  return usePartyArchiveMutation(id, 'archive')
}

export function useRestoreParty(id: string) {
  return usePartyArchiveMutation(id, 'restore')
}

export function usePartyWritePending(id: string): boolean {
  return useIsMutating({ mutationKey: queryKeys.parties.write(id) }) > 0
}
