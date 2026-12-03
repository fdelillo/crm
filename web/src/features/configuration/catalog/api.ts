import {
  useMutation,
  useMutationState,
  useQuery,
  useQueryClient,
  type QueryClient,
} from '@tanstack/react-query'
import { api } from '@/api/client'
import { isApiError, unwrap, type ApiError } from '@/api/errors'
import { isListUnconfirmed } from '@/api/listConfirmation'
import { queryKeys } from '@/api/queryKeys'
import type {
  CatalogItem,
  CatalogItemCreate,
  CatalogItemUpdate,
} from '@/api/types'

// T-002-F402 (002/§11.1, §11.3, §12.1, §16.4, DD-F7): one read with the archived ones; the screen splits it.
export function useCatalogItems() {
  return useQuery<CatalogItem[], ApiError>({
    queryKey: queryKeys.settings.catalogItems,
    queryFn: async ({ signal }) =>
      unwrap(
        await api.GET('/catalog-items', {
          params: { query: { include_archived: true } },
          signal,
        }),
      ).items,
  })
}

/**
 * S-17 reads one item. With the list in the cache AND confirmed, the item of the list seeds it (the form
 * opens at once). With no list, or one that is not confirmed (a failed read kept an old one), it is not
 * seeded: the item is read, so the form never starts from a price the server may have changed (INV-F13, DD-F17).
 */
export function useCatalogItem(id: string) {
  const client = useQueryClient()
  return useQuery<CatalogItem, ApiError>({
    queryKey: queryKeys.settings.catalogItem(id),
    queryFn: async ({ signal }) => {
      try {
        return unwrap(
          await api.GET('/catalog-items/{catalogItemId}', {
            params: { path: { catalogItemId: id } },
            signal,
          }),
        )
      } catch (error) {
        // The list that still has it is old.
        if (isApiError(error) && error.code === 'not_found')
          void reloadCatalog(client)
        throw error
      }
    },
    initialData: () =>
      isListUnconfirmed(client, queryKeys.settings.catalogItems)
        ? undefined
        : client
            .getQueryData<CatalogItem[]>(queryKeys.settings.catalogItems)
            ?.find((item) => item.id === id),
    initialDataUpdatedAt: () =>
      client.getQueryState(queryKeys.settings.catalogItems)?.dataUpdatedAt,
  })
}

// INV-F13: the mutation stays pending until the read that follows ends, well or badly. The key is the
// exact one of the list: the entry of the item (`catalogItem(id)`, which has the response) is not read
// again. With no observers (S-16, S-17) the invalidation does not read and resolves at once; restoring
// from S-15 does read, and waits. If that read fails the list stays unconfirmed and this still
// resolves: the write was done.
const reloadCatalog = (client: QueryClient) =>
  client.invalidateQueries({
    queryKey: queryKeys.settings.catalogItems,
    exact: true,
  })

// BR-F12, INV-F13: the writes of ONE item (PATCH, archive, restore) go out one at a time, in the order
// they were sent, from any screen or instance. TanStack's `scope` is fixed per hook and the id is only
// known in the variables, so the queue is a chain of promises per id. The response is written in the cache
// inside the queue, so two responses never overwrite each other in another order. The queues belong to
// a QueryClient: a write held in one client (a test that ends with it pending) never blocks another one.
const queuesByClient = new WeakMap<QueryClient, Map<string, Promise<unknown>>>()

async function inItemQueue(
  client: QueryClient,
  id: string,
  send: () => Promise<CatalogItem>,
): Promise<CatalogItem> {
  let itemQueues = queuesByClient.get(client)
  if (!itemQueues) {
    itemQueues = new Map()
    queuesByClient.set(client, itemQueues)
  }
  const queues = itemQueues
  const run = (queues.get(id) ?? Promise.resolve()).then(async () => {
    const item = await send()
    client.setQueryData(queryKeys.settings.catalogItem(item.id), item)
    return item
  })
  const tail = run.catch(() => undefined)
  queues.set(id, tail)
  void tail.then(() => {
    if (queues.get(id) === tail) queues.delete(id)
  })
  return run
}

/** The three writes of an item carry this key plus their action (create has no item yet). */
export const CATALOG_ITEM_MUTATION_KEY = [
  'settings',
  'catalog-items',
  'write',
] as const
export type CatalogItemWrite = 'update' | 'archive' | 'restore'
const writeKey = (action: CatalogItemWrite) =>
  [...CATALOG_ITEM_MUTATION_KEY, action] as const

/**
 * The write of this item that is pending (in flight or waiting in its queue), wherever it was sent from,
 * or null. It reads the mutation cache, not the state of a screen, so a reopened S-17 sees it and says
 * "Archivando…" or "Guardando…" (BR-F12, §14.5).
 */
export function useCatalogItemWriting(id: string): CatalogItemWrite | null {
  const pending = useMutationState({
    filters: {
      mutationKey: CATALOG_ITEM_MUTATION_KEY,
      status: 'pending',
      predicate: (mutation) =>
        (mutation.state.variables as { id?: string } | undefined)?.id === id,
    },
    select: (mutation) => mutation.options.mutationKey?.[3] as CatalogItemWrite,
  })
  return pending[0] ?? null
}

export function useCatalogItemWritePending(id: string): boolean {
  return useCatalogItemWriting(id) !== null
}

// 002/§11.3: a 404 on an item says the entry we had is gone.
async function forgetWhenGone(
  client: QueryClient,
  id: string | null,
  error: unknown,
) {
  if (!isApiError(error) || error.code !== 'not_found') return
  if (id) client.removeQueries({ queryKey: queryKeys.settings.catalogItem(id) })
  await reloadCatalog(client)
}

export function useCreateCatalogItem() {
  const client = useQueryClient()
  return useMutation<CatalogItem, ApiError, CatalogItemCreate>({
    mutationFn: async (body) =>
      unwrap(await api.POST('/catalog-items', { body })),
    onSuccess: (item) => {
      client.setQueryData(queryKeys.settings.catalogItem(item.id), item)
      return reloadCatalog(client)
    },
  })
}

export function useUpdateCatalogItem() {
  const client = useQueryClient()
  return useMutation<
    CatalogItem,
    ApiError,
    { id: string; changes: CatalogItemUpdate }
  >({
    mutationKey: writeKey('update'),
    mutationFn: ({ id, changes }) =>
      inItemQueue(client, id, async () =>
        unwrap(
          await api.PATCH('/catalog-items/{catalogItemId}', {
            params: { path: { catalogItemId: id } },
            body: changes,
          }),
        ),
      ),
    onSuccess: () => reloadCatalog(client),
    onError: (error, { id }) => forgetWhenGone(client, id, error),
  })
}

export function useArchiveCatalogItem() {
  const client = useQueryClient()
  return useMutation<CatalogItem, ApiError, { id: string }>({
    mutationKey: writeKey('archive'),
    mutationFn: ({ id }) =>
      inItemQueue(client, id, async () =>
        unwrap(
          await api.POST('/catalog-items/{catalogItemId}/archive', {
            params: { path: { catalogItemId: id } },
          }),
        ),
      ),
    onSuccess: () => reloadCatalog(client),
    onError: (error, { id }) => forgetWhenGone(client, id, error),
  })
}

export function useRestoreCatalogItem() {
  const client = useQueryClient()
  return useMutation<CatalogItem, ApiError, { id: string }>({
    mutationKey: writeKey('restore'),
    mutationFn: ({ id }) =>
      inItemQueue(client, id, async () =>
        unwrap(
          await api.POST('/catalog-items/{catalogItemId}/restore', {
            params: { path: { catalogItemId: id } },
          }),
        ),
      ),
    onSuccess: () => reloadCatalog(client),
    onError: (error, { id }) => forgetWhenGone(client, id, error),
  })
}
