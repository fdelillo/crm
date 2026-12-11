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
  CurrencyChange,
  CurrencyChangeList,
  FinanceSummary,
  Note,
  NoteList,
  Project,
  ProjectFilters,
  ProjectList,
  ProjectResult,
  StageChange,
  StageChangeList,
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
export function useProject(id: string, { enabled = true } = {}) {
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
    enabled,
    staleTime: 30_000,
  })
}

function flattenById<T extends { id: string }>(
  pages: ReadonlyArray<{ items: readonly T[] }> | undefined,
): T[] {
  const seen = new Set<string>()
  const items: T[] = []
  for (const page of pages ?? [])
    for (const item of page.items) {
      if (seen.has(item.id)) continue
      seen.add(item.id)
      items.push(item)
    }
  return items
}

export function flattenStageChanges(
  pages: readonly StageChangeList[] | undefined,
): StageChange[] {
  return flattenById(pages)
}

export function flattenCurrencyChanges(
  pages: readonly CurrencyChangeList[] | undefined,
): CurrencyChange[] {
  return flattenById(pages)
}

// T-004-F203 (004/C-22, DD-F15): each history is its own list, newest first, pages of 20 and an
// offset of pages received. They are never merged into one timeline.
export function useProjectStageHistory(id: string) {
  return useInfiniteQuery<StageChangeList, ApiError>({
    queryKey: queryKeys.projects.stageHistory(id),
    queryFn: async ({ pageParam, signal }) =>
      unwrap(
        await api.GET('/projects/{projectId}/stage-history', {
          params: {
            path: { projectId: id },
            query: { limit: PAGE_SIZE, offset: pageParam as number },
          },
          signal,
        }),
      ),
    initialPageParam: 0,
    getNextPageParam: (lastPage, pages) =>
      lastPage.has_more ? pages.length * PAGE_SIZE : undefined,
    staleTime: 30_000,
  })
}

export function useProjectCurrencyHistory(id: string) {
  return useInfiniteQuery<CurrencyChangeList, ApiError>({
    queryKey: queryKeys.projects.currencyHistory(id),
    queryFn: async ({ pageParam, signal }) =>
      unwrap(
        await api.GET('/projects/{projectId}/currency-history', {
          params: {
            path: { projectId: id },
            query: { limit: PAGE_SIZE, offset: pageParam as number },
          },
          signal,
        }),
      ),
    initialPageParam: 0,
    getNextPageParam: (lastPage, pages) =>
      lastPage.has_more ? pages.length * PAGE_SIZE : undefined,
    staleTime: 30_000,
  })
}

// T-004-F203 (004/P-F4 A, INV-F7): the balance is read only to warn before a closing, and only when
// the project says the summary exists and the session may see balances. Never as zero when absent.
export function useProjectFinance(
  id: string,
  { enabled }: { enabled: boolean },
) {
  return useQuery<FinanceSummary, ApiError>({
    queryKey: queryKeys.projects.finance(id),
    queryFn: async ({ signal }) =>
      unwrap(
        await api.GET('/projects/{projectId}/finance', {
          params: { path: { projectId: id } },
          signal,
        }),
      ),
    enabled,
    staleTime: 30_000,
  })
}

export function flattenNotes(pages: readonly NoteList[] | undefined): Note[] {
  return flattenById(pages)
}

// T-004-F301 (004/C-23, §11.2): the log of one project, newest first, pages of 20 and an offset of
// pages received. A note confirmed by the server is not inserted by hand: the first page is read again.
export function useProjectNotes(
  id: string,
  { enabled = true }: { enabled?: boolean } = {},
) {
  return useInfiniteQuery<NoteList, ApiError>({
    queryKey: queryKeys.projects.notes(id),
    queryFn: async ({ pageParam, signal }) =>
      unwrap(
        await api.GET('/projects/{projectId}/notes', {
          params: {
            path: { projectId: id },
            query: { limit: PAGE_SIZE, offset: pageParam as number },
          },
          signal,
        }),
      ),
    initialPageParam: 0,
    getNextPageParam: (lastPage, pages) =>
      lastPage.has_more ? pages.length * PAGE_SIZE : undefined,
    enabled,
    staleTime: 30_000,
  })
}
