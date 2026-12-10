import { useId, type Ref } from 'react'
import { LoaderCircle } from 'lucide-react'
import { Link } from 'react-router'
import type { Project } from '@/api/types'
import { ErrorState } from '@/components/ErrorState'
import { FormAlert } from '@/components/FormAlert'
import { LiveRegion } from '@/components/LiveRegion'
import type { PageActions, ReadState } from '@/components/listState'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import type { ProjectLabels } from '../labels'
import { ProjectCard } from './ProjectCard'

export interface BoardStage {
  id: string
  name: string
}

// T-004-F201 (004/C-20, §14.1, INV-F9, BR-F5): one stage of the board. It says how many rows are
// loaded, never how many exist, and an unrequested column says "Cargar etapa", never zero.
export function ProjectStageColumn({
  stage,
  headingRef,
  state,
  pages,
  labels,
  filtered,
  isInitial,
  initialStageName,
  busy,
  onLoad,
  onClearFilters,
  onChangeStage,
  linkState,
}: {
  stage: BoardStage
  headingRef: Ref<HTMLHeadingElement>
  state: ReadState<readonly Project[]>
  pages: PageActions
  labels: ProjectLabels
  filtered: boolean
  isInitial: boolean
  initialStageName: string | null
  busy: boolean
  onLoad: () => void
  onClearFilters: () => void
  onChangeStage?: (project: Project, trigger: HTMLButtonElement) => void
  linkState?: unknown
}) {
  const headingId = useId()
  const {
    buttonRef,
    retryRef,
    firstNewRef,
    firstNewId,
    hasMore,
    pending,
    error,
    announcement,
    onMore,
    onRetry,
  } = pages
  return (
    <section
      aria-labelledby={headingId}
      aria-busy={
        state.status === 'loading' ||
        (state.status === 'success' && state.refreshing) ||
        undefined
      }
      className="min-w-0 space-y-3 rounded-lg border bg-card p-3"
    >
      <h2
        id={headingId}
        ref={headingRef}
        tabIndex={-1}
        className="text-lg font-semibold [overflow-wrap:anywhere]"
      >
        {stage.name}
      </h2>
      <LiveRegion>{announcement}</LiveRegion>
      {state.status === 'idle' && (
        <Button
          type="button"
          variant="outline"
          className="min-h-11"
          aria-label={`Cargar etapa ${stage.name}`}
          onClick={onLoad}
        >
          Cargar etapa
        </Button>
      )}
      {state.status === 'loading' && (
        <div
          role="group"
          aria-label={`Cargando ${stage.name}`}
          aria-busy="true"
          className="space-y-3"
        >
          <Skeleton className="h-24" />
          <Skeleton className="h-24" />
          <span className="sr-only">Cargando {stage.name}</span>
        </div>
      )}
      {state.status === 'error' && (
        <ErrorState message={state.message} onRetry={state.onRetry} />
      )}
      {state.status === 'empty' &&
        (filtered ? (
          <div className="space-y-3">
            <p>No encontramos resultados con estos filtros.</p>
            <Button
              type="button"
              variant="outline"
              className="min-h-11"
              onClick={onClearFilters}
            >
              Limpiar filtros
            </Button>
          </div>
        ) : (
          <div className="space-y-3">
            <p>No hay trabajos en esta etapa.</p>
            <Button asChild className="min-h-11">
              <Link to="/projects/new" state={linkState}>
                {labels.newLabel}
              </Link>
            </Button>
            {!isInitial && initialStageName && (
              <p className="text-sm text-muted-foreground">
                {`Se crea en la etapa inicial «${initialStageName}».`}
              </p>
            )}
          </div>
        ))}
      {state.status === 'success' && (
        <>
          <p>
            {state.value.length} cargados
            {hasMore ? ' · Hay más' : ''}
          </p>
          {state.refreshing && (
            <p className="text-sm text-muted-foreground">
              Actualizando resultados…
            </p>
          )}
          {state.refreshError && (
            <FormAlert variant="warning" title={state.refreshError.title} />
          )}
          <ul aria-labelledby={headingId} className="space-y-3">
            {state.value.map((project) => (
              <ProjectCard
                key={project.id}
                project={project}
                labels={labels}
                busy={busy}
                linkRef={
                  project.id === firstNewId
                    ? (firstNewRef as Ref<HTMLAnchorElement>)
                    : undefined
                }
                linkState={linkState}
                {...(onChangeStage ? { onChangeStage } : {})}
              />
            ))}
          </ul>
          {error && (
            <FormAlert
              variant="error"
              title={error.title}
              action={{ label: 'Reintentar', onClick: onRetry }}
              actionRef={retryRef}
            />
          )}
          {hasMore && !error && (
            <Button
              ref={buttonRef}
              type="button"
              aria-disabled={pending || undefined}
              aria-label={`Ver más resultados de ${stage.name}`}
              className="min-h-11"
              onClick={onMore}
            >
              {pending ? (
                <>
                  <LoaderCircle
                    aria-hidden="true"
                    className="size-4 animate-spin"
                  />{' '}
                  Cargando más…
                </>
              ) : (
                'Ver más resultados'
              )}
            </Button>
          )}
        </>
      )}
    </section>
  )
}
