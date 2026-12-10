import {
  useIsMutating,
  useMutation,
  useQueryClient,
  type QueryClient,
} from '@tanstack/react-query'
import { api } from '@/api/client'
import { unwrap, type ApiError } from '@/api/errors'
import { queryKeys } from '@/api/queryKeys'
import type {
  ProjectCreate,
  ProjectResult,
  ProjectUpdate,
  StageMove,
} from '@/api/types'

// T-004-F103 (004/INV-F5, §11.3): a confirmed create seeds the record, so its screen opens without a
// second request, and every list is marked for rereading. The request is never retried by the library.
export function useCreateProject() {
  const client = useQueryClient()
  return useMutation<ProjectResult, ApiError, ProjectCreate>({
    mutationFn: async (body) => unwrap(await api.POST('/projects', { body })),
    onSuccess: async (result) => {
      const key = queryKeys.projects.detail(result.project.id)
      await client.cancelQueries({ queryKey: key, exact: true })
      client.setQueryData(key, result)
      void client.invalidateQueries({ queryKey: queryKeys.projects.lists })
    },
  })
}

// T-004-F202 (004/INV-F5, §11.3): a confirmed record replaces the cached one unless the cache already
// holds a newer revision; every list is marked for rereading.
async function applyConfirmedProject(
  client: QueryClient,
  result: ProjectResult,
) {
  const key = queryKeys.projects.detail(result.project.id)
  await client.cancelQueries({ queryKey: key, exact: true })
  const current = client.getQueryData<ProjectResult>(key)
  if (!current || result.project.revision >= current.project.revision)
    client.setQueryData(key, result)
  void client.invalidateQueries({ queryKey: queryKeys.projects.lists })
}

// What a failed write says about the cache: a project that is gone leaves it, a refused one is reread.
async function reconcileFailedWrite(
  client: QueryClient,
  id: string,
  error: ApiError,
) {
  if (error.code === 'not_found') {
    client.removeQueries({
      queryKey: queryKeys.projects.detail(id),
      exact: true,
    })
    void client.invalidateQueries({ queryKey: queryKeys.projects.lists })
  } else if (error.code === 'forbidden') {
    await client.invalidateQueries({
      queryKey: queryKeys.session,
      exact: true,
    })
    await client.invalidateQueries({
      queryKey: queryKeys.projects.detail(id),
      exact: true,
    })
  }
}

// T-004-F202 (004/INV-F4, DD-F7): every write of this project shares one queue and one mutation key.
// The queue only serializes the sending: a stale revision still travels as it is and may get a 409.
export function useUpdateProject(id: string) {
  const client = useQueryClient()
  return useMutation<ProjectResult, ApiError, ProjectUpdate>({
    scope: { id: `project:${id}` },
    mutationKey: queryKeys.projects.write(id),
    meta: { suppressForbiddenToast: true },
    mutationFn: async (body) =>
      unwrap(
        await api.PATCH('/projects/{projectId}', {
          params: { path: { projectId: id } },
          body,
        }),
      ),
    onSuccess: async (result) => {
      await applyConfirmedProject(client, result)
      void client.invalidateQueries({
        queryKey: queryKeys.projects.currencyHistory(id),
      })
      void client.invalidateQueries({
        queryKey: queryKeys.projects.finance(id),
      })
    },
    onError: (error) => reconcileFailedWrite(client, id, error),
  })
}

export function useProjectWritePending(id: string): boolean {
  return useIsMutating({ mutationKey: queryKeys.projects.write(id) }) > 0
}

// T-004-F203 (004/INV-F4, INV-F8): a stage move shares the queue of the project's other writes. It
// never touches debt or cash: it replaces the record and marks the lists and the stage history stale.
export function useMoveProjectStage(id: string) {
  const client = useQueryClient()
  return useMutation<ProjectResult, ApiError, StageMove>({
    scope: { id: `project:${id}` },
    mutationKey: queryKeys.projects.write(id),
    meta: { suppressForbiddenToast: true },
    mutationFn: async (body) =>
      unwrap(
        await api.PUT('/projects/{projectId}/stage', {
          params: { path: { projectId: id } },
          body,
        }),
      ),
    onSuccess: async (result) => {
      await applyConfirmedProject(client, result)
      void client.invalidateQueries({
        queryKey: queryKeys.projects.stageHistory(id),
      })
    },
    onError: (error) => reconcileFailedWrite(client, id, error),
  })
}
