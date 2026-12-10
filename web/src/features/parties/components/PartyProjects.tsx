import { useMemo } from 'react'
import { messageForError } from '@/api/errorMessages'
import { useTerminology } from '@/api/labels'
import { flattenProjects, useProjects } from '@/api/projects'
import type { ReadState } from '@/components/listState'
import {
  ProjectSummaryList,
  type ProjectSummaryRow,
} from '@/components/ProjectSummaryList'
import { formatCalendarDate } from '@/lib/format'
import { stageTypeLabels } from '@/lib/stageTypeLabels'
import { byGender } from '@/lib/terminology'
import { useListPaging } from '@/lib/useListPaging'

// T-004-F203 (004/S-22, DD-F16, FR-014): the projects of a customer, from the same list as S-24.
// Nothing about money lives here, and nothing is added to the Party type.
export function PartyProjects({
  partyId,
  canCreate,
}: {
  partyId: string
  canCreate: boolean
}) {
  const t = useTerminology()
  const { project, customer } = t
  const filters = useMemo(
    () => ({
      q: '',
      customer_id: partyId,
      stage_id: null,
      status: 'all' as const,
      archived: 'exclude' as const,
      overdue: false,
    }),
    [partyId],
  )
  const query = useProjects(filters)
  const rows = useMemo<ProjectSummaryRow[]>(
    () =>
      flattenProjects(query.data?.pages).map((item) => ({
        id: item.id,
        href: `/projects/${item.id}`,
        title: `${item.number} · ${item.name}`,
        stageText: `${item.stage.name} · ${stageTypeLabels[item.stage.type]}`,
        deliveryText: item.estimated_delivery_date
          ? `Entrega estimada: ${formatCalendarDate(item.estimated_delivery_date)}`
          : 'Sin fecha de entrega',
        overdue: item.delivery_overdue,
        archivedText: item.archived
          ? byGender(project.gender, {
              masculine: 'Archivado',
              feminine: 'Archivada',
            })
          : null,
      })),
    [project.gender, query.data?.pages],
  )
  const paging = useListPaging({
    query,
    items: rows,
    settledKey: partyId,
    moreError: query.isFetchNextPageError
      ? { title: 'No pudimos cargar más resultados.', retryable: true }
      : null,
  })
  const state: ReadState<readonly ProjectSummaryRow[]> = query.isPending
    ? { status: 'loading' }
    : query.isError && rows.length === 0 && !query.isFetchNextPageError
      ? {
          status: 'error',
          message: {
            ...messageForError(query.error, 'project'),
            title: 'No pudimos cargar esta información.',
          },
          onRetry: () => void query.refetch(),
        }
      : rows.length === 0 && !query.isFetchNextPageError
        ? { status: 'empty' }
        : {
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
  const demonstrative = byGender(customer.gender, {
    masculine: 'este',
    feminine: 'esta',
  })
  return (
    <ProjectSummaryList
      title={project.plural}
      loadingLabel={`Cargando ${project.lower.plural}`}
      emptyText={`No hay ${project.lower.plural} para ${demonstrative} ${customer.lower.singular}.`}
      state={state}
      pages={paging}
      viewAll={{ to: `/projects?customer_id=${partyId}`, label: 'Ver todos' }}
      create={
        canCreate
          ? {
              to: `/projects/new?customer_id=${partyId}`,
              label: `${byGender(project.gender, { masculine: 'Nuevo', feminine: 'Nueva' })} ${project.lower.singular}`,
            }
          : null
      }
    />
  )
}
