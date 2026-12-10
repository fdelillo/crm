import type { ProjectFilters } from '@/api/types'

// T-004-F102 (004/§6.1): the shareable part of the filters lives in the URL; the search text never does.
export type ProjectUrlFilters = Omit<ProjectFilters, 'q'>
export type ProjectView = 'board' | 'list'

const uuid = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/iu
const statuses = ['all', 'open', 'closed'] as const
const archivedModes = ['exclude', 'include', 'only'] as const

function oneOf<T extends string>(
  value: string | null,
  options: readonly T[],
  fallback: T,
): T {
  return options.find((option) => option === value) ?? fallback
}

export function parseProjectFilters(
  params: URLSearchParams,
): ProjectUrlFilters {
  const customer = params.get('customer_id')
  const stage = params.get('stage_id')
  return {
    customer_id: customer && uuid.test(customer) ? customer : null,
    stage_id: stage && uuid.test(stage) ? stage : null,
    status: oneOf(params.get('status'), statuses, 'all'),
    archived: oneOf(params.get('archived'), archivedModes, 'exclude'),
    overdue: params.get('overdue') === '1',
  }
}

export function parseProjectView(params: URLSearchParams): ProjectView | null {
  const view = params.get('view')
  return view === 'board' || view === 'list' ? view : null
}

/** The canonical query: fixed order, defaults omitted, so equal filters always make an equal URL. */
export function projectSearchParams(
  filters: ProjectUrlFilters,
  view: ProjectView | null = null,
): URLSearchParams {
  const next = new URLSearchParams()
  if (view) next.set('view', view)
  if (filters.customer_id) next.set('customer_id', filters.customer_id)
  if (filters.stage_id) next.set('stage_id', filters.stage_id)
  if (filters.status !== 'all') next.set('status', filters.status)
  if (filters.archived !== 'exclude') next.set('archived', filters.archived)
  if (filters.overdue) next.set('overdue', '1')
  return next
}

export function activeFilterCount(filters: ProjectUrlFilters): number {
  return [
    filters.customer_id !== null,
    filters.stage_id !== null,
    filters.status !== 'all',
    filters.archived !== 'exclude',
    filters.overdue,
  ].filter(Boolean).length
}
