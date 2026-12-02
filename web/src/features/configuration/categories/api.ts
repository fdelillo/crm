import {
  useMutation,
  useQuery,
  useQueryClient,
  type QueryClient,
} from '@tanstack/react-query'
import { api } from '@/api/client'
import { isApiError, unwrap, type ApiError } from '@/api/errors'
import { queryKeys } from '@/api/queryKeys'
import type { Category, CategoryCreate } from '@/api/types'

// T-002-F302 (002/§11.3, DD-F7): one read with the archived ones; the screen splits it.
export function useCategories() {
  return useQuery<Category[], ApiError>({
    queryKey: queryKeys.settings.categories,
    queryFn: async ({ signal }) =>
      unwrap(
        await api.GET('/categories', {
          params: { query: { include_archived: true } },
          signal,
        }),
      ).items,
  })
}

// INV-F13: the mutation stays pending until the read that follows ends, well or badly. If it fails,
// TanStack Query keeps the old list (unconfirmed) and this still resolves: the write was done.
const reloadCategories = (client: QueryClient) =>
  client.invalidateQueries({
    queryKey: queryKeys.settings.categories,
    exact: true,
  })

// 002/§11.3: a 404, an invalid_state or a name_taken says the list we had was old.
async function reloadWhenListWasOld(client: QueryClient, error: unknown) {
  if (!isApiError(error)) return
  if (['not_found', 'invalid_state', 'name_taken'].includes(error.code ?? ''))
    await reloadCategories(client)
}

export function useCreateCategory() {
  const client = useQueryClient()
  return useMutation<Category, ApiError, CategoryCreate>({
    mutationFn: async (body) => unwrap(await api.POST('/categories', { body })),
    onSuccess: () => reloadCategories(client),
    onError: (error) => reloadWhenListWasOld(client, error),
  })
}

export function useRenameCategory() {
  const client = useQueryClient()
  return useMutation<Category, ApiError, { categoryId: string; name: string }>({
    mutationFn: async ({ categoryId, name }) =>
      unwrap(
        await api.PATCH('/categories/{categoryId}', {
          params: { path: { categoryId } },
          body: { name },
        }),
      ),
    onSuccess: () => reloadCategories(client),
    onError: (error) => reloadWhenListWasOld(client, error),
  })
}

export function useArchiveCategory() {
  const client = useQueryClient()
  return useMutation<Category, ApiError, { categoryId: string }>({
    mutationFn: async ({ categoryId }) =>
      unwrap(
        await api.POST('/categories/{categoryId}/archive', {
          params: { path: { categoryId } },
        }),
      ),
    onSuccess: () => reloadCategories(client),
    onError: (error) => reloadWhenListWasOld(client, error),
  })
}

export function useRestoreCategory() {
  const client = useQueryClient()
  return useMutation<Category, ApiError, { categoryId: string }>({
    mutationFn: async ({ categoryId }) =>
      unwrap(
        await api.POST('/categories/{categoryId}/restore', {
          params: { path: { categoryId } },
        }),
      ),
    onSuccess: () => reloadCategories(client),
    onError: (error) => reloadWhenListWasOld(client, error),
  })
}
