import {
  keepPreviousData,
  useInfiniteQuery,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query'
import { api } from './client'
import { unwrap, type ApiError } from './errors'
import { queryKeys } from './queryKeys'
import type {
  Project,
  ProjectFilters,
  ProjectList,
  ProjectResult,
} from './types'

const PAGE_SIZE = 20

// T-004-F101 (004/INV-F3, ui.md §11.2): each settled filter combination owns its pages; defaults are
// not sent, so the request is the exact intersection the person chose.
export function useProjects(
  filters: ProjectFilters,
  { enabled = true }: { enabled?: boolean } = {},
) {
  return useInfiniteQuery<ProjectList, ApiError>({
    queryKey: queryKeys.projects.list(filters),
    queryFn: async ({ pageParam, signal }) =>
      unwrap(
        await api.GET('/projects', {
          params: {
            query: {
              ...(filters.q ? { q: filters.q } : {}),
              ...(filters.customer_id
                ? { customer_id: filters.customer_id }
                : {}),
              ...(filters.stage_id ? { stage_id: filters.stage_id } : {}),
              ...(filters.status !== 'all' ? { status: filters.status } : {}),
              ...(filters.archived !== 'exclude'
                ? { archived: filters.archived }
                : {}),
              ...(filters.overdue ? { overdue: true } : {}),
              limit: PAGE_SIZE,
              offset: pageParam as number,
            },
          },
          signal,
        }),
      ),
    initialPageParam: 0,
    // The offset counts pages received, not rows kept after removing repeated ids.
    getNextPageParam: (lastPage, pages) =>
      lastPage.has_more ? pages.length * PAGE_SIZE : undefined,
    placeholderData: keepPreviousData,
    enabled,
    staleTime: 30_000,
  })
}

// Concurrent inserts can make offset pages overlap; keep the first appearance in server order.
export function flattenProjects(
  pages: readonly ProjectList[] | undefined,
): Project[] {
  const seen = new Set<string>()
  const items: Project[] = []
  for (const page of pages ?? []) {
    for (const item of page.items) {
      if (seen.has(item.id)) continue
      seen.add(item.id)
      items.push(item)
    }
  }
  return items
}

// T-004-F202 (004/INV-F5): a read that started before a confirmed write and ends after it must not
// bring the older revision back; the newer record already in the cache wins.
export function useProject(id: string) {
  const client = useQueryClient()
  return useQuery<ProjectResult, ApiError>({
    queryKey: queryKeys.projects.detail(id),
    queryFn: async ({ signal }) => {
      const read = unwrap(
        await api.GET('/projects/{projectId}', {
          params: { path: { projectId: id } },
          signal,
        }),
      )
      const cached = client.getQueryData<ProjectResult>(
        queryKeys.projects.detail(id),
      )
      return cached && cached.project.revision > read.project.revision
        ? cached
        : read
    },
    staleTime: 30_000,
  })
}
