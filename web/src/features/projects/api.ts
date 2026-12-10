import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '@/api/client'
import { unwrap, type ApiError } from '@/api/errors'
import { queryKeys } from '@/api/queryKeys'
import type { ProjectCreate, ProjectResult } from '@/api/types'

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
