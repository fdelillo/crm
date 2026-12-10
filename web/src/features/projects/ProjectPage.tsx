import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import { Link, useLocation, useParams, useSearchParams } from 'react-router'
import { isApiError } from '@/api/errors'
import { messageForError } from '@/api/errorMessages'
import { useTerminology } from '@/api/labels'
import { useProject } from '@/api/projects'
import type { ProjectWarning } from '@/api/types'
import { ErrorState } from '@/components/ErrorState'
import { FormAlert } from '@/components/FormAlert'
import { ForbiddenState } from '@/components/ForbiddenState'
import { PageHeader } from '@/components/PageHeader'
import { Skeleton } from '@/components/ui/skeleton'
import { useCan, useSession } from '@/features/auth/session'
import { Button } from '@/components/ui/button'
import { ProjectData } from './components/ProjectData'
import { ProjectSummary } from './components/ProjectSummary'
import { returnLocation } from './returnContext'
import { ProjectCurrencyHistory, ProjectStageHistory } from './ProjectHistory'
import { ProjectStageChanger } from './ProjectStageChanger'
import {
  closingWarningTexts,
  projectLabels,
  type ProjectLabels,
} from './labels'

type SectionId =
  'data' | 'stages' | 'currency' | 'commercial' | 'schedule' | 'costs'
const sectionTitles: Record<SectionId, string> = {
  data: 'Datos',
  stages: 'Etapas',
  currency: 'Moneda',
  commercial: 'Comercial',
  schedule: 'Cuotas',
  costs: 'Costos',
}
const unavailable =
  'Todavía no disponible. Podés seguir usando los datos, las etapas, las notas y los archivos.'

// Only warnings whose text the design defines are shown; the others arrive with the screens that produce them.
function warningText(
  code: ProjectWarning,
  labels: ProjectLabels,
): string | null {
  if (code === 'draft_quotes_currency_changed')
    return 'Se actualizó la moneda de los borradores. Revisá sus precios.'
  if (code === 'sent_quotes_invalidated') return labels.sentQuotesInvalidated
  if (code === 'pending_balance' || code === 'financial_unavailable')
    return closingWarningTexts[code]
  return null
}

// T-004-F103 (004/S-26, INV-F7, INV-F11): the record shows what the server confirmed; a capability
// that is false is "not available yet", never an amount of zero, and is never probed with a request.
export function ProjectPage() {
  const { projectId = '' } = useParams()
  const location = useLocation()
  const back = returnLocation(location.state)
  const [searchParams] = useSearchParams()
  const { data: session } = useSession()
  const terminology = useTerminology()
  const labels = useMemo(() => projectLabels(terminology), [terminology])
  const canViewBalances = useCan('balances.view')
  const canViewCosts = useCan('project_costs.view')
  const query = useProject(projectId)
  const sectionHeading = useRef<HTMLHeadingElement>(null)
  const focusSection = useRef(false)
  const [stageOpen, setStageOpen] = useState(false)
  const stageTrigger = useRef<HTMLButtonElement>(null)
  const requested: SectionId | null =
    searchParams.get('section') === 'stages' ||
    searchParams.get('section') === 'currency' ||
    searchParams.get('section') === 'commercial' ||
    searchParams.get('section') === 'schedule' ||
    searchParams.get('section') === 'costs'
      ? (searchParams.get('section') as SectionId)
      : null

  // Choosing a section is an explicit act: the heading of that section receives the focus. Loading or
  // refreshing its content never does.
  useLayoutEffect(() => {
    if (focusSection.current) {
      focusSection.current = false
      sectionHeading.current?.focus()
    }
  }, [requested])
  useEffect(() => {
    focusSection.current = false
  }, [projectId])

  if (
    query.error &&
    isApiError(query.error) &&
    query.error.code === 'forbidden' &&
    session &&
    !session.permissions.includes('projects.manage')
  )
    return <ForbiddenState />

  const backLink = (
    <Link
      className="inline-flex min-h-11 items-center text-primary underline"
      to={back.to}
      state={back.state}
    >
      ← {labels.plural}
    </Link>
  )
  if (query.isPending)
    return (
      <>
        {backLink}
        <section
          aria-label={`Cargando ${labels.lowerSingular}`}
          aria-busy="true"
          className="mt-4 space-y-3"
        >
          <Skeleton className="h-10 w-48" />
          <Skeleton className="h-24" />
          <span className="sr-only">Cargando {labels.lowerSingular}</span>
        </section>
      </>
    )
  if (query.isError && !query.data) {
    if (isApiError(query.error) && query.error.code === 'not_found')
      return (
        <>
          <PageHeader title={labels.notFound} />
          <Link
            className="inline-flex min-h-11 items-center text-primary underline"
            to="/projects"
          >
            {labels.backToList}
          </Link>
        </>
      )
    return (
      <>
        {backLink}
        <ErrorState
          message={{
            ...messageForError(query.error, 'project'),
            title: 'No pudimos cargar esta información.',
          }}
          onRetry={() => void query.refetch()}
          retrying={query.isFetching}
        />
      </>
    )
  }
  if (!query.data) return null

  const { project, warnings } = query.data
  const timeZone = session?.tenant.timezone ?? 'America/Argentina/Buenos_Aires'
  const { capabilities } = project
  // A section is offered only while it has something to say: "not available yet" for a capability
  // that is false. When it is true, the section arrives with its own screen.
  const sections: SectionId[] = [
    'data',
    'stages',
    'currency',
    ...(canViewBalances && !capabilities.financial_summary
      ? (['commercial'] as const)
      : []),
    ...(canViewBalances && !capabilities.payment_schedule
      ? (['schedule'] as const)
      : []),
    ...(canViewCosts && !capabilities.costs ? (['costs'] as const) : []),
  ]
  const shown = warnings.flatMap((code) => {
    const text = warningText(code, labels)
    return text ? [{ code, text }] : []
  })
  const allowed: Record<SectionId, boolean> = {
    data: true,
    stages: true,
    currency: true,
    commercial: canViewBalances,
    schedule: canViewBalances,
    costs: canViewCosts,
  }
  // Reached by the URL without permission the region says so; with the capability on but no screen
  // yet, the record falls back to its data.
  const section: SectionId =
    requested && (!allowed[requested] || sections.includes(requested))
      ? requested
      : 'data'
  return (
    <>
      <PageHeader
        title={`${project.number} · ${project.name}`}
        back={{
          to: back.to,
          label: `← ${labels.plural}`,
          state: back.state,
        }}
        actions={
          project.archived ? undefined : (
            <>
              <Button
                ref={stageTrigger}
                type="button"
                variant="outline"
                className="min-h-11"
                onClick={() => setStageOpen(true)}
              >
                Cambiar etapa
              </Button>
              <Link
                className="inline-flex min-h-11 items-center rounded-md border px-4 text-primary underline"
                to={`/projects/${project.id}/edit`}
                state={back.carry}
              >
                Editar
              </Link>
            </>
          )
        }
      />
      {query.isRefetchError && (
        <div className="mb-4">
          <FormAlert
            variant="warning"
            title="No pudimos actualizar esta información."
            action={{
              label: 'Reintentar',
              onClick: () => void query.refetch(),
            }}
          />
        </div>
      )}
      {project.archived && (
        <div className="mb-4">
          <FormAlert
            variant="warning"
            announce={false}
            title={labels.archivedBadge}
            description="Solo se puede consultar."
          />
        </div>
      )}
      {shown.map(({ code, text }) => (
        <div key={code} className="mb-4">
          <FormAlert variant="warning" title={text} />
        </div>
      ))}
      <ProjectSummary project={project} labels={labels} />
      {sections.length > 1 && (
        <nav aria-label="Secciones" className="mb-6">
          <ul className="flex flex-wrap gap-2">
            {sections.map((id) => (
              <li key={id}>
                <Link
                  to={id === 'data' ? '?' : `?section=${id}`}
                  preventScrollReset
                  aria-current={section === id ? 'page' : undefined}
                  className="inline-flex min-h-11 items-center rounded-md border px-4 text-primary underline aria-[current=page]:bg-accent aria-[current=page]:text-accent-foreground"
                  onClick={() => {
                    focusSection.current = true
                  }}
                >
                  {sectionTitles[id]}
                </Link>
              </li>
            ))}
          </ul>
        </nav>
      )}
      {section === 'data' ? (
        <ProjectData
          project={project}
          timeZone={timeZone}
          headingRef={sectionHeading}
        />
      ) : section === 'stages' ? (
        <ProjectStageHistory
          projectId={project.id}
          timeZone={timeZone}
          headingRef={sectionHeading}
        />
      ) : section === 'currency' ? (
        <ProjectCurrencyHistory
          projectId={project.id}
          timeZone={timeZone}
          headingRef={sectionHeading}
        />
      ) : (
        <section
          aria-labelledby="project-section-heading"
          className="space-y-3"
        >
          <h2
            id="project-section-heading"
            ref={sectionHeading}
            tabIndex={-1}
            className="text-lg font-semibold"
          >
            {sectionTitles[section]}
          </h2>
          <p>{allowed[section] ? unavailable : 'Sin permiso.'}</p>
        </section>
      )}
      {!project.archived && (
        <ProjectStageChanger
          project={project}
          open={stageOpen}
          onOpenChange={setStageOpen}
          returnFocusRef={stageTrigger}
        />
      )}
    </>
  )
}
