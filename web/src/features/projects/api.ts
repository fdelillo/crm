import {
  useIsMutating,
  useMutation,
  useQueryClient,
  type InfiniteData,
  type QueryClient,
} from '@tanstack/react-query'
import { api } from '@/api/client'
import { unwrap, type ApiError } from '@/api/errors'
import { queryKeys } from '@/api/queryKeys'
import type {
  AttachmentList,
  AttachmentResult,
  NoteCreate,
  NoteResult,
  ProjectCreate,
  ProjectResult,
  ProjectUpdate,
  RevisionRequest,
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
    // T-004-F501 (004/ui.md §13.1, 404): the 404 of a write confirms the access is gone, so the cached
    // record leaves at once; if the reread fails too the screen shows the load error, never its name.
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

// T-004-F501 (004/C-25, INV-F4, INV-F8, §11.3): archive (PUT) and restore (DELETE, which carries the
// revision in its body like the archive) share the queue of the project's other writes. Neither looks at
// money: they replace the record, mark every list stale and mark stale what an archive turns read-only,
// without touching the notes, the files or the commercial caches they leave in place.
function useProjectArchiveCommand(
  id: string,
  operation: 'archive' | 'restore',
) {
  const client = useQueryClient()
  return useMutation<ProjectResult, ApiError, RevisionRequest>({
    scope: { id: `project:${id}` },
    mutationKey: queryKeys.projects.write(id),
    meta: { suppressForbiddenToast: true },
    mutationFn: async (body) =>
      unwrap(
        operation === 'archive'
          ? await api.PUT('/projects/{projectId}/archive', {
              params: { path: { projectId: id } },
              body,
            })
          : await api.DELETE('/projects/{projectId}/archive', {
              params: { path: { projectId: id } },
              body,
            }),
      ),
    onSuccess: async (result) => {
      await applyConfirmedProject(client, result)
      void client.invalidateQueries({ queryKey: queryKeys.projects.notes(id) })
      void client.invalidateQueries({
        queryKey: queryKeys.projects.attachmentsAll(id),
      })
    },
    onError: async (error) => {
      await reconcileFailedWrite(client, id, error)
      // A refusal does not say why: the next decision starts from the record as it is now.
      if (error.code === 'invalid_state')
        void client.invalidateQueries({
          queryKey: queryKeys.projects.detail(id),
          exact: true,
        })
    },
  })
}

export function useArchiveProject(id: string) {
  return useProjectArchiveCommand(id, 'archive')
}

export function useRestoreProject(id: string) {
  return useProjectArchiveCommand(id, 'restore')
}

// T-004-F301 (004/INV-F4, INV-F5, INV-F6, §11.3): a note shares the queue of the project's other writes.
// Its answer carries a revision and no Project, so nothing is written to the cache: the record, the
// lists and the log are marked stale and read again. The library never repeats the request; the
// screen resends the same request_id by its own decision.
export function useCreateProjectNote(id: string) {
  const client = useQueryClient()
  return useMutation<NoteResult, ApiError, NoteCreate>({
    scope: { id: `project:${id}` },
    mutationKey: queryKeys.projects.write(id),
    meta: { suppressForbiddenToast: true },
    mutationFn: async (body) =>
      unwrap(
        await api.POST('/projects/{projectId}/notes', {
          params: { path: { projectId: id } },
          body,
        }),
      ),
    onSuccess: () => {
      void client.invalidateQueries({
        queryKey: queryKeys.projects.detail(id),
        exact: true,
      })
      void client.invalidateQueries({ queryKey: queryKeys.projects.notes(id) })
      void client.invalidateQueries({ queryKey: queryKeys.projects.lists })
    },
    onError: async (error) => {
      await reconcileFailedWrite(client, id, error)
      // A refusal does not say why: the next decision starts from the record as it is now.
      if (error.code === 'invalid_state')
        void client.invalidateQueries({
          queryKey: queryKeys.projects.detail(id),
          exact: true,
        })
    },
  })
}

// T-004-F401 (004/INV-F4, INV-F5, INV-F6, ADR-036, §11.3): one file per request, with its request_id, in the
// queue of the project's other writes. The body is multipart with only those two parts; the browser
// writes the boundary. The answer carries a revision and no Project, so nothing is written to the cache:
// the record, the lists and the files are read again. The library never repeats the request; the screen
// resends the same request_id and File by its own decision.
export function useUploadProjectAttachment(id: string) {
  const client = useQueryClient()
  return useMutation<AttachmentResult, ApiError, AttachmentUploadAttempt>({
    scope: { id: `project:${id}` },
    mutationKey: queryKeys.projects.write(id),
    meta: { suppressForbiddenToast: true },
    // The attempt holds the File: once settled and unobserved it leaves the mutation cache at once.
    gcTime: 0,
    mutationFn: async ({ request_id, file, signal }) =>
      unwrap(
        await api.POST('/projects/{projectId}/attachments', {
          params: { path: { projectId: id } },
          // The generated type models the binary part as a string; the serializer sends the File.
          body: { request_id, file: file as unknown as string },
          bodySerializer: (body) => {
            const form = new FormData()
            form.append('request_id', body.request_id)
            // A neutral name: the server ignores it and the original one never leaves the device.
            form.append('file', body.file as unknown as Blob, 'file')
            return form
          },
          signal,
        }),
      ),
    onSuccess: () => {
      void client.invalidateQueries({
        queryKey: queryKeys.projects.detail(id),
        exact: true,
      })
      void client.invalidateQueries({
        queryKey: queryKeys.projects.attachmentsAll(id),
      })
      void client.invalidateQueries({ queryKey: queryKeys.projects.lists })
    },
    onError: async (error) => {
      await reconcileFailedWrite(client, id, error)
      // A refusal does not say why: the next decision starts from the record as it is now.
      if (error.code === 'invalid_state')
        void client.invalidateQueries({
          queryKey: queryKeys.projects.detail(id),
          exact: true,
        })
    },
  })
}

export interface AttachmentUploadAttempt {
  request_id: string
  file: File
  signal?: AbortSignal
}

// A confirmed retirement (or a file that is gone) leaves the active list at once; the view with the
// retired files keeps its row until it is read again, because a 204 says nothing about removed_at or
// cleanup_pending.
function dropActiveAttachment(
  client: QueryClient,
  id: string,
  attachmentId: string,
) {
  client.setQueryData<InfiniteData<AttachmentList>>(
    queryKeys.projects.attachments(id, false),
    (data) =>
      data && {
        ...data,
        pages: data.pages.map((page) => ({
          ...page,
          items: page.items.filter((item) => item.id !== attachmentId),
        })),
      },
  )
}

// T-004-F402 (004/US-6.4, US-7.2, INV-F4, BR-F17, §11.3): retiring a file has no revision to send, but it
// shares the queue of the project's writes. A 204 removes the active row and marks the files, the record
// and the lists stale; it is also the answer to a repeated cleanup of a file already retired.
export function useRemoveProjectAttachment(id: string) {
  const client = useQueryClient()
  const stale = () => {
    void client.invalidateQueries({
      queryKey: queryKeys.projects.attachmentsAll(id),
    })
    void client.invalidateQueries({
      queryKey: queryKeys.projects.detail(id),
      exact: true,
    })
  }
  return useMutation<void, ApiError, { attachmentId: string }>({
    scope: { id: `project:${id}` },
    mutationKey: queryKeys.projects.write(id),
    meta: { suppressForbiddenToast: true },
    mutationFn: async ({ attachmentId }) => {
      unwrap<void>(
        await api.DELETE('/projects/{projectId}/attachments/{attachmentId}', {
          params: { path: { projectId: id, attachmentId } },
        }),
      )
    },
    onSuccess: (_result, { attachmentId }) => {
      dropActiveAttachment(client, id, attachmentId)
      stale()
      void client.invalidateQueries({ queryKey: queryKeys.projects.lists })
    },
    // A 404 may be the file or the project: the record read again tells which. Any other failure
    // (refused, lost, store down) is resolved by reading again, never by repeating the command.
    onError: (error, { attachmentId }) => {
      if (error.code === 'not_found')
        dropActiveAttachment(client, id, attachmentId)
      stale()
    },
  })
}
