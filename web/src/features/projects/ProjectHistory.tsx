import { useMemo, type RefObject } from 'react'
import { useTerminology } from '@/api/labels'
import {
  flattenCurrencyChanges,
  flattenStageChanges,
  useProjectCurrencyHistory,
  useProjectStageHistory,
} from '@/api/projects'
import { formatDateTime } from '@/lib/format'
import { useListPaging } from '@/lib/useListPaging'
import {
  ProjectHistoryList,
  type HistoryRow,
} from './components/ProjectHistoryList'
import { projectLabels, stageTypeLabels } from './labels'
import { listReadState, moreError, useJoinedHeading } from './listReading'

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
  const terminology = useTerminology()
  const labels = useMemo(() => projectLabels(terminology), [terminology])
  const rows = useMemo<HistoryRow[]>(
    () =>
      flattenStageChanges(query.data?.pages).map((change) => ({
        id: change.id,
        summary: change.from
          ? `De ${change.from.name} a ${change.to.name}`
          : labels.createdIn(change.to.name),
        detail: stageTypeLabels[change.to.type],
        meta: `${change.author.name} · ${formatDateTime(change.created_at, timeZone)}`,
      })),
    [query.data, timeZone, labels],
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
      state={listReadState(query, rows)}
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
      state={listReadState(query, rows)}
      pages={paging}
    />
  )
}
