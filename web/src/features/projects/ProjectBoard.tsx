import { setRef } from '@/lib/setRef'
import { useId, useMemo, useState } from 'react'
import { flattenProjects, useProjects } from '@/api/projects'
import type { Project, ProjectFilters, Stage } from '@/api/types'
import { ErrorState } from '@/components/ErrorState'
import { LiveRegion } from '@/components/LiveRegion'
import type { ReadState } from '@/components/listState'
import { Skeleton } from '@/components/ui/skeleton'
import { useListPaging } from '@/lib/useListPaging'
import { useWideLayout } from '@/lib/useWideLayout'
import {
  ProjectStageColumn,
  type BoardStage,
} from './components/ProjectStageColumn'
import type { ProjectLabels } from './labels'

// How many stages ask for their first page on their own; the rest wait for "Cargar etapa" (§11.2).
const AUTO_LOADED_COLUMNS = 3
const selectClass =
  'min-h-11 w-full min-w-0 rounded-md border border-input bg-background px-3 text-base outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50'

interface BoardProps {
  // The settled search and URL filters; each column adds its own stage_id.
  filters: ProjectFilters
  stages: { status: 'pending' | 'error' | 'success'; items: readonly Stage[] }
  onRetryStages: () => void
  labels: ProjectLabels
  filtered: boolean
  onClearFilters: () => void
  // Changing the stage of a card arrives with the dialog (T-004-F203); without it no button shows.
  onChangeStage?: (project: Project, trigger: HTMLButtonElement) => void
  // Router state of every link to a record or to the form: the way back to this board.
  linkState?: unknown
  // The dialog that moves a project needs the stable heading of the column the card leaves.
  registerHeading: (stageId: string, element: HTMLHeadingElement | null) => void
}

// T-004-F201 (004/S-24, C-20, INV-F3, DD-F4, DD-F5, P-F1/P-F2 A): columns by stage, one query per
// requested stage. On a narrow screen only the stage chosen above is shown; that choice is
// presentation (mobileStageId), not the stage_id filter, and it never touches the URL.
export function ProjectBoard({
  filters,
  stages,
  onRetryStages,
  labels,
  filtered,
  onClearFilters,
  onChangeStage,
  linkState,
  registerHeading,
}: BoardProps) {
  const wide = useWideLayout()
  const selectId = useId()
  const [mobileStageId, setMobileStageId] = useState<string | null>(null)
  const [requested, setRequested] = useState<ReadonlySet<string>>(
    () => new Set(),
  )
  const [announcement, setAnnouncement] = useState('')

  const columns = useMemo<BoardStage[]>(() => {
    const ordered = [...stages.items].sort((a, b) => a.position - b.position)
    if (!filters.stage_id) return ordered
    const chosen = ordered.find((stage) => stage.id === filters.stage_id)
    // A stage that the list no longer knows still filters; it is named in general terms.
    return [chosen ?? { id: filters.stage_id, name: 'Etapa elegida' }]
  }, [filters.stage_id, stages.items])
  const initialStage = useMemo(
    () => [...stages.items].sort((a, b) => a.position - b.position)[0],
    [stages.items],
  )

  const known = columns.some((column) => column.id === mobileStageId)
  const shownMobile = known
    ? (columns.find((column) => column.id === mobileStageId) ?? columns[0])
    : columns[0]
  // A chosen stage that disappears (retired by someone else) falls back to the first valid one.
  const retiredNotice =
    stages.status === 'success' && mobileStageId !== null && !known
      ? shownMobile
        ? `La etapa elegida ya no está disponible. Mostramos «${shownMobile.name}».`
        : 'La etapa elegida ya no está disponible.'
      : ''

  if (stages.status === 'pending')
    return (
      <section
        aria-label="Cargando etapas"
        aria-busy="true"
        className="grid gap-4 md:grid-cols-2 lg:grid-cols-3"
      >
        {[0, 1, 2].map((index) => (
          <Skeleton key={index} className="h-32" />
        ))}
        <span className="sr-only">Cargando etapas</span>
      </section>
    )
  if (stages.status === 'error')
    return (
      <ErrorState
        message={{
          title: 'No pudimos cargar esta información.',
          description: 'Podés ver los resultados en Lista mientras tanto.',
          retryable: true,
        }}
        onRetry={onRetryStages}
      />
    )

  const visible = wide ? columns : shownMobile ? [shownMobile] : []
  return (
    <div className="space-y-4">
      <LiveRegion>{retiredNotice || announcement}</LiveRegion>
      {!wide && columns.length > 1 && shownMobile && (
        <div className="space-y-1">
          <label htmlFor={selectId} className="block font-medium">
            Etapa del tablero
          </label>
          <select
            id={selectId}
            className={selectClass}
            value={shownMobile.id}
            onChange={(event) => {
              const next = columns.find(
                (column) => column.id === event.currentTarget.value,
              )
              setMobileStageId(event.currentTarget.value)
              setAnnouncement(next ? `Mostrando «${next.name}».` : '')
            }}
          >
            {columns.map((column) => (
              <option key={column.id} value={column.id}>
                {column.name}
              </option>
            ))}
          </select>
        </div>
      )}
      <div
        className={
          wide
            ? 'grid min-w-0 items-start gap-4 md:grid-cols-2 lg:grid-cols-3'
            : 'space-y-4'
        }
      >
        {visible.map((column) => {
          const index = columns.indexOf(column)
          return (
            <BoardColumn
              key={column.id}
              stage={column}
              filters={filters}
              loaded={
                !wide || index < AUTO_LOADED_COLUMNS || requested.has(column.id)
              }
              isInitial={initialStage?.id === column.id}
              initialStageName={initialStage?.name ?? null}
              labels={labels}
              filtered={filtered}
              onLoad={() =>
                setRequested((current) => new Set(current).add(column.id))
              }
              onClearFilters={onClearFilters}
              {...(onChangeStage ? { onChangeStage } : {})}
              linkState={linkState}
              registerHeading={registerHeading}
            />
          )
        })}
      </div>
    </div>
  )
}

function BoardColumn({
  stage,
  filters,
  loaded,
  isInitial,
  initialStageName,
  labels,
  filtered,
  onLoad,
  onClearFilters,
  onChangeStage,
  linkState,
  registerHeading,
}: {
  stage: BoardStage
  filters: ProjectFilters
  loaded: boolean
  isInitial: boolean
  initialStageName: string | null
  labels: ProjectLabels
  filtered: boolean
  onLoad: () => void
  onClearFilters: () => void
  onChangeStage?: BoardProps['onChangeStage']
  linkState?: unknown
  registerHeading: BoardProps['registerHeading']
}) {
  const columnFilters = useMemo<ProjectFilters>(
    () => ({ ...filters, stage_id: stage.id }),
    [filters, stage.id],
  )
  const query = useProjects(columnFilters, { enabled: loaded })
  const projects = useMemo(
    () => flattenProjects(query.data?.pages),
    [query.data?.pages],
  )
  const pages = useListPaging({
    query,
    items: projects,
    settledKey: JSON.stringify(columnFilters),
    label: stage.name,
    moreError: query.isFetchNextPageError
      ? { title: 'No pudimos cargar más resultados.', retryable: true }
      : null,
  })
  const reading = query.isFetching && !query.isFetchingNextPage
  let state: ReadState<readonly Project[]>
  if (!loaded) state = { status: 'idle' }
  else if (query.isPending) state = { status: 'loading' }
  else if (query.isError && !query.data)
    state = {
      status: 'error',
      message: {
        title: 'No pudimos cargar esta información.',
        retryable: true,
      },
      onRetry: () => void query.refetch(),
    }
  else if (projects.length === 0 && !query.isFetchNextPageError)
    state = { status: 'empty' }
  else
    state = {
      status: 'success',
      value: projects,
      refreshing: reading,
      ...(query.isRefetchError
        ? {
            refreshError: {
              title: 'No pudimos actualizar esta información.',
              retryable: true,
            },
          }
        : {}),
    }
  return (
    <ProjectStageColumn
      stage={stage}
      headingRef={(element) => {
        setRef(pages.headingRef, element)
        registerHeading(stage.id, element)
      }}
      state={state}
      pages={pages}
      labels={labels}
      filtered={filtered}
      isInitial={isInitial}
      initialStageName={initialStageName}
      busy={query.isPlaceholderData || reading}
      onLoad={onLoad}
      onClearFilters={onClearFilters}
      {...(onChangeStage ? { onChangeStage } : {})}
      linkState={linkState}
    />
  )
}
