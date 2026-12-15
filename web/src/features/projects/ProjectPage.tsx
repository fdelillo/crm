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
import { RefreshErrorAlert } from '@/components/RefreshErrorAlert'
import { Skeleton } from '@/components/ui/skeleton'
import { useCan, useSession } from '@/features/auth/session'
import { Button } from '@/components/ui/button'
import {
  ProjectArchivedNotice,
  ProjectArchiveDialog,
  ProjectArchiveFailure,
  ProjectArchiveTrigger,
} from './components/ProjectArchiveActions'
import { ProjectData } from './components/ProjectData'
import { ProjectSummary } from './components/ProjectSummary'
import { returnLocation } from './returnContext'
import { ProjectCurrencyHistory, ProjectStageHistory } from './ProjectHistory'
import { ProjectAttachments } from './ProjectAttachments'
import { ProjectNotes } from './ProjectNotes'
import { ProjectStageChanger } from './ProjectStageChanger'
import { useProjectWritePending } from './api'
import { isReadOnly, restoreBlockedBy } from './archive'
import { useProjectArchive } from './useProjectArchive'
import {
  closingWarningTexts,
  projectLabels,
  type ProjectLabels,
} from './labels'

type SectionId =
  | 'data'
  | 'stages'
  | 'currency'
  | 'notes'
  | 'files'
  | 'commercial'
  | 'schedule'
  | 'costs'
const sectionTitles: Record<SectionId, string> = {
  data: 'Datos',
  stages: 'Etapas',
  currency: 'Moneda',
  notes: 'Notas',
  files: 'Archivos',
  commercial: 'Comercial',
  schedule: 'Cuotas',
  costs: 'Costos',
}
const syncNotice = 'El cambio se guardó, pero no pudimos actualizar la ficha.'
const blockedId = 'project-writes-blocked'
const syncNoticeId = 'project-sync-notice'
const titleId = 'project-title'
const unavailable =
  'Todavía no disponible. Podés seguir usando los datos, las etapas, las notas y los archivos.'

const requestable: readonly SectionId[] = [
  'stages',
  'currency',
  'notes',
  'files',
  'commercial',
  'schedule',
  'costs',
]
function requestedSection(value: string | null): SectionId | null {
  return requestable.find((id) => id === value) ?? null
}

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
  const requested = requestedSection(searchParams.get('section'))
  // T-004-F301 (004/§11.3, §15.6): a confirmed answer that carries only a revision (a note) leaves the
  // record waiting for a read that reaches that revision. Until then the writes that send a revision wait.
  const [sync, setSync] = useState<{
    id: string
    revision: number
    failed: boolean
    reading: boolean
  } | null>(null)
  const writePending = useProjectWritePending(projectId)
  const syncRetry = useRef<HTMLButtonElement>(null)
  // T-004-F501 (004/C-25): archive and restore, owned by one hook so no button decides on its own.
  const archiving = useProjectArchive({
    projectId,
    project: query.data?.project,
    labels,
    reread: () => query.refetch(),
  })
  // T-004-F501 (004/ui.md §13.1, 403 archivar/restaurar): a refused action is not offered again while
  // this record stays open.
  const refused = (operation: 'archive' | 'restore') =>
    archiving.failure?.denied === true &&
    archiving.failure.operation === operation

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

  // The read that the write already started is joined, not repeated; a read that still shows an older
  // revision does not count as the confirmed one (INV-F5). A retry keeps the notice, and its button keeps
  // the focus, until the answer arrives.
  async function readRevision(revision: number, retrying: boolean) {
    setSync({ id: projectId, revision, failed: retrying, reading: true })
    const result = await query.refetch({ cancelRefetch: retrying })
    const reached =
      result.data !== undefined && result.data.project.revision >= revision
    setSync((current) =>
      current?.id === projectId && current.revision === revision
        ? reached
          ? null
          : { ...current, failed: true, reading: false }
        : current,
    )
    // The notice leaves with its button: the focus goes to the section, never to the page body.
    if (reached && document.activeElement === syncRetry.current)
      sectionHeading.current?.focus()
  }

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
  // A project that stopped being there (a read or a write answered 404) is not shown from the cache.
  const gone = isApiError(query.error) && query.error.code === 'not_found'
  if (query.isError && (!query.data || gone)) {
    if (gone)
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
  const readOnly = isReadOnly(project)
  const timeZone = session?.tenant.timezone ?? 'America/Argentina/Buenos_Aires'
  const { capabilities } = project
  // A section is offered only while it has something to say: "not available yet" for a capability
  // that is false. When it is true, the section arrives with its own screen.
  const sections: SectionId[] = [
    'data',
    'stages',
    'currency',
    'notes',
    'files',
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
    notes: true,
    files: true,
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
  const awaiting =
    sync !== null && sync.id === project.id && project.revision < sync.revision
  const syncFailed = awaiting && sync.failed
  // While another write is on its way, or the record has not reached the revision a note left, the
  // commands that send a revision wait: they would leave with an old one (INV-F4, §11.3).
  const writesBlocked = writePending || awaiting
  // What the waiting commands point to: the notice itself when the read failed, a hidden reason otherwise.
  const blockedBy = syncFailed ? syncNoticeId : blockedId
  return (
    <>
      <PageHeader
        titleId={titleId}
        title={`${project.number} · ${project.name}`}
        back={{
          to: back.to,
          label: `← ${labels.plural}`,
          state: back.state,
        }}
        actions={
          readOnly ? undefined : (
            <>
              <Button
                ref={stageTrigger}
                type="button"
                variant="outline"
                className="min-h-11"
                aria-disabled={writesBlocked || undefined}
                aria-describedby={writesBlocked ? blockedBy : undefined}
                onClick={() => {
                  if (!writesBlocked) setStageOpen(true)
                }}
              >
                Cambiar etapa
              </Button>
              {/* The look of a waiting button is the shared one: a plain link would look usable. */}
              <Button asChild variant="outline" className="min-h-11">
                <Link
                  to={`/projects/${project.id}/edit`}
                  state={back.carry}
                  // The same element while it waits, so a focus that rests on it is not lost (INV-F9).
                  aria-disabled={writesBlocked || undefined}
                  aria-describedby={writesBlocked ? blockedBy : undefined}
                  onClick={(event) => {
                    if (writesBlocked) event.preventDefault()
                  }}
                >
                  Editar
                </Link>
              </Button>
            </>
          )
        }
      />
      {writesBlocked && !syncFailed && (
        <span id={blockedId} className="sr-only">
          {labels.writeInProgress}
        </span>
      )}
      {syncFailed && (
        <div className="mb-4">
          <FormAlert
            id={syncNoticeId}
            variant="warning"
            title={syncNotice}
            action={{
              label: 'Reintentar actualización',
              ariaDisabled: sync.reading,
              onClick: () => {
                if (!sync.reading) void readRevision(sync.revision, true)
              },
            }}
            actionRef={syncRetry}
          />
        </div>
      )}
      {query.isRefetchError && !syncFailed && (
        <div className="mb-4">
          <RefreshErrorAlert
            title="No pudimos actualizar esta información."
            reading={query.isFetching}
            onRetry={() => void query.refetch()}
            headingId={titleId}
          />
        </div>
      )}
      {archiving.failure && (
        <ProjectArchiveFailure
          noticeRef={archiving.refs.failureNotice}
          failure={archiving.failure}
          rereading={archiving.rereading}
          onRefresh={() => void archiving.refresh()}
        />
      )}
      {readOnly && (
        <ProjectArchivedNotice
          noticeRef={archiving.refs.notice}
          buttonRef={archiving.refs.restoreButton}
          labels={labels}
          restoring={archiving.pending === 'restore'}
          customerId={project.customer.id}
          customerInactive={restoreBlockedBy(project)}
          restoreOffered={!refused('restore')}
          waiting={writesBlocked}
          waitingReason={blockedBy}
          onRestore={archiving.restore}
        />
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
          originOngoing={labels.originOngoing}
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
      ) : section === 'notes' ? (
        <ProjectNotes
          key={project.id}
          project={project}
          timeZone={timeZone}
          headingRef={sectionHeading}
          onRevisionConfirmed={(revision) => void readRevision(revision, false)}
        />
      ) : section === 'files' ? (
        <ProjectAttachments
          key={project.id}
          project={project}
          timeZone={timeZone}
          headingRef={sectionHeading}
          onRevisionConfirmed={(revision) => void readRevision(revision, false)}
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
      {!readOnly && !refused('archive') && (
        <ProjectArchiveTrigger
          buttonRef={archiving.refs.archiveButton}
          waiting={writesBlocked}
          waitingReason={blockedBy}
          onAsk={archiving.ask}
        />
      )}
      <ProjectArchiveDialog
        open={archiving.confirming}
        pending={archiving.pending === 'archive'}
        labels={labels}
        returnFocusRef={archiving.refs.returnFocus}
        onOpenChange={archiving.setConfirming}
        onConfirm={archiving.confirmArchive}
      />
      {!readOnly && (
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
