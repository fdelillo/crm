import { useCallback, useMemo, type Ref, type RefObject } from 'react'
import { messageForError } from '@/api/errorMessages'
import {
  flattenCurrencyChanges,
  flattenStageChanges,
  useProjectCurrencyHistory,
  useProjectStageHistory,
} from '@/api/projects'
import { formatDateTime } from '@/lib/format'
import { setRef } from '@/lib/setRef'
import { useListPaging } from '@/lib/useListPaging'
import type { ReadState } from '@/components/listState'
import {
  ProjectHistoryList,
  type HistoryRow,
} from './components/ProjectHistoryList'
import { stageTypeLabels } from './labels'

interface HistoryQuery {
  isPending: boolean
  isError: boolean
  isSuccess: boolean
  isFetching: boolean
  isFetchNextPageError: boolean
  isRefetchError: boolean
  error: unknown
  refetch: () => unknown
}

function readState(
  query: HistoryQuery,
  rows: HistoryRow[],
): ReadState<readonly HistoryRow[]> {
  const unavailable = {
    ...messageForError(query.error, 'project'),
    title: 'No pudimos cargar esta información.',
  }
  if (query.isPending) return { status: 'loading' }
  if (query.isError && rows.length === 0 && !query.isFetchNextPageError)
    return {
      status: 'error',
      message: unavailable,
      onRetry: () => void query.refetch(),
    }
  if (rows.length === 0 && !query.isFetchNextPageError)
    return { status: 'empty' }
  return {
    status: 'success',
    value: rows,
    refreshing: query.isFetching,
    ...(query.isRefetchError
      ? {
          refreshError: {
            title: 'No pudimos actualizar esta información.',
            retryable: true,
          },
        }
      : {}),
  }
}

// The heading is the focus target of the section choice and of the paging hand-off: one element, two refs.
function useJoinedHeading(
  outer: RefObject<HTMLHeadingElement | null>,
  inner: Ref<HTMLHeadingElement>,
) {
  return useCallback(
    (node: HTMLHeadingElement | null) => {
      setRef(outer, node)
      setRef(inner, node)
    },
    [outer, inner],
  )
}

const moreError = (failed: boolean) =>
  failed
    ? { title: 'No pudimos cargar más resultados.', retryable: true }
    : null

// T-004-F203 (004/C-22): the stage history of a project. The two histories are separate components
// with separate queries: they are never merged into one timeline.
export function ProjectStageHistory({
  projectId,
  timeZone,
  headingRef,
}: {
  projectId: string
  timeZone: string
  headingRef: RefObject<HTMLHeadingElement | null>
}) {
  const query = useProjectStageHistory(projectId)
  const rows = useMemo<HistoryRow[]>(
    () =>
      flattenStageChanges(query.data?.pages).map((change) => ({
        id: change.id,
        summary: change.from
          ? `De ${change.from.name} a ${change.to.name}`
          : `Creado en ${change.to.name}`,
        detail: stageTypeLabels[change.to.type],
        meta: `${change.author.name} · ${formatDateTime(change.created_at, timeZone)}`,
      })),
    [query.data, timeZone],
  )
  const paging = useListPaging({
    query,
    items: rows,
    settledKey: `stage:${projectId}`,
    moreError: moreError(query.isFetchNextPageError),
  })
  return (
    <ProjectHistoryList
      title="Historial de etapas"
      loadingLabel="Cargando historial de etapas"
      emptyText="No hay cambios de etapa para mostrar."
      headingRef={useJoinedHeading(headingRef, paging.headingRef)}
      state={readState(query, rows)}
      pages={paging}
    />
  )
}

export function ProjectCurrencyHistory({
  projectId,
  timeZone,
  headingRef,
}: {
  projectId: string
  timeZone: string
  headingRef: RefObject<HTMLHeadingElement | null>
}) {
  const query = useProjectCurrencyHistory(projectId)
  const rows = useMemo<HistoryRow[]>(
    () =>
      flattenCurrencyChanges(query.data?.pages).map((change) => ({
        id: change.id,
        summary: `De ${change.from_currency} a ${change.to_currency}`,
        detail: `Motivo: ${change.reason}`,
        meta: `${change.author.name} · ${formatDateTime(change.created_at, timeZone)}`,
      })),
    [query.data, timeZone],
  )
  const paging = useListPaging({
    query,
    items: rows,
    settledKey: `currency:${projectId}`,
    moreError: moreError(query.isFetchNextPageError),
  })
  return (
    <ProjectHistoryList
      title="Historial de moneda"
      loadingLabel="Cargando historial de moneda"
      emptyText="La moneda no cambió desde el alta."
      headingRef={useJoinedHeading(headingRef, paging.headingRef)}
      state={readState(query, rows)}
      pages={paging}
    />
  )
}
