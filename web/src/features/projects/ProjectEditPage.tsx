import { useEffect, useRef, useState } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { useQueryClient, type UseQueryResult } from '@tanstack/react-query'
import { useForm, useWatch } from 'react-hook-form'
import { Link, useLocation, useNavigate, useParams } from 'react-router'
import { toast } from 'sonner'
import {
  applyServerFieldErrors,
  messageForError,
  type UserMessage,
} from '@/api/errorMessages'
import { isApiError, type ApiError } from '@/api/errors'
import { useTerminology } from '@/api/labels'
import { useProject } from '@/api/projects'
import { queryKeys } from '@/api/queryKeys'
import type { Project, ProjectResult, ProjectUpdate } from '@/api/types'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { CustomerPicker } from '@/components/CustomerPicker'
import { ErrorState } from '@/components/ErrorState'
import { ForbiddenState } from '@/components/ForbiddenState'
import { FormAlert } from '@/components/FormAlert'
import { LeaveWithoutSavingDialog } from '@/components/LeaveWithoutSavingDialog'
import { PageHeader } from '@/components/PageHeader'
import { Skeleton } from '@/components/ui/skeleton'
import { useSession } from '@/features/auth/session'
import { useUnsavedChangesGuard } from '@/lib/unsavedChanges'
import { useProjectWritePending, useUpdateProject } from './api'
import { isReadOnly } from './archive'
import { ProjectEditReview } from './components/ProjectEditReview'
import { ProjectForm } from './components/ProjectForm'
import { customerPickerTexts, projectLabels } from './labels'
import {
  compareWithSaved,
  projectChanges,
  projectFormSchema,
  projectFormValuesFrom,
  type ProjectFormValues,
} from './schemas'
import { returnLocation } from './returnContext'
import { useCustomerPicker } from './useCustomerPicker'

const formFields = [
  'name',
  'customer_id',
  'currency',
  'address',
  'estimated_delivery_date',
  'description',
  'currency_change_reason',
] as const

// A lost answer or a server failure may have happened after the commit (004/INV-F6): not a rejection.
function isUncertain(error: ApiError): boolean {
  return (
    error.kind === 'network' || (error.status !== null && error.status >= 500)
  )
}

// T-004-F202 (004/S-27, FR-001, FR-016, INV-F5, INV-F16): the record is read, then edited on a base
// that the screen owns; a refetch never rewrites what the person typed.
export function ProjectEditPage() {
  const { projectId = '' } = useParams()
  const { data: session } = useSession()
  const labels = projectLabels(useTerminology())
  const query = useProject(projectId)
  // The state of the link that brought the person here is not trusted: only a safe query and a
  // bounded term come through, and they are handed back to the record and to the list.
  const way = returnLocation(useLocation().state)
  const back = (
    <Link
      className="inline-flex min-h-11 items-center text-primary underline"
      to={way.to}
      state={way.state}
    >
      {labels.backToList}
    </Link>
  )
  if (
    query.error &&
    isApiError(query.error) &&
    query.error.code === 'forbidden' &&
    session &&
    !session.permissions.includes('projects.manage')
  )
    return <ForbiddenState />
  if (query.isPending)
    return (
      <section
        aria-label={`Cargando ${labels.lowerSingular}`}
        aria-busy="true"
        className="space-y-3"
      >
        <Skeleton className="h-10 w-48" />
        <Skeleton className="h-24" />
        <span className="sr-only">Cargando {labels.lowerSingular}</span>
      </section>
    )
  if (query.isError && !query.data) {
    if (isApiError(query.error) && query.error.code === 'not_found')
      return (
        <>
          <PageHeader title={labels.notFound} />
          {back}
        </>
      )
    return (
      <>
        <PageHeader title="Editar datos" />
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
  if (isReadOnly(query.data.project))
    return (
      <>
        <PageHeader title="Editar datos" />
        <FormAlert
          variant="warning"
          announce={false}
          title={labels.archivedBadge}
          description="Solo se puede consultar."
        />
        <Link
          className="mt-4 inline-flex min-h-11 items-center text-primary underline"
          to={`/projects/${query.data.project.id}`}
          state={way.carry}
        >
          Ir a ficha
        </Link>
      </>
    )
  return (
    <EditProjectForm
      key={query.data.project.id}
      initial={query.data.project}
      query={query}
    />
  )
}

function EditProjectForm({
  initial,
  query,
}: {
  initial: Project
  query: UseQueryResult<ProjectResult, ApiError>
}) {
  const client = useQueryClient()
  const navigate = useNavigate()
  const way = returnLocation(useLocation().state)
  const labels = projectLabels(useTerminology())
  const picker = useCustomerPicker()
  // The base of this edit: the revision that every change is measured against and sent with.
  const [base, setBase] = useState(initial)
  const latest = query.data?.project ?? base
  const update = useUpdateProject(base.id)
  const writePending = useProjectWritePending(base.id)
  const form = useForm<ProjectFormValues>({
    resolver: zodResolver(
      projectFormSchema({
        customerRequired: labels.chooseCustomer,
        nameRequired: labels.nameRequired,
        savedCurrency: base.currency,
      }),
    ),
    mode: 'onSubmit',
    reValidateMode: 'onChange',
    defaultValues: projectFormValuesFrom(base),
  })
  const values = useWatch({ control: form.control }) as ProjectFormValues
  const [picked, setPicked] = useState<{ id: string; name: string } | null>({
    id: base.customer.id,
    name: base.customer.name,
  })
  const [saved, setSaved] = useState(false)
  const [conflict, setConflict] = useState<UserMessage | null>(null)
  const [uncertain, setUncertain] = useState(false)
  const [generalError, setGeneralError] = useState<UserMessage | null>(null)
  const [reviewing, setReviewing] = useState(false)
  const [comparing, setComparing] = useState(false)
  const [discardOpen, setDiscardOpen] = useState(false)
  const [confirm, setConfirm] = useState<ProjectUpdate | null>(null)
  const returnFocus = useRef<HTMLElement | null>(null)

  const dirty = !saved && Object.keys(projectChanges(base, values)).length > 0
  const remoteChanged = !saved && latest.revision > base.revision
  const blocker = useUnsavedChangesGuard(dirty)
  const currencyChanged = values.currency !== base.currency

  useEffect(() => {
    if (saved)
      void navigate(`/projects/${base.id}`, { replace: true, state: way.carry })
  }, [base.id, navigate, saved, way.carry])

  async function send(body: ProjectUpdate) {
    setGeneralError(null)
    setConflict(null)
    setUncertain(false)
    form.clearErrors()
    try {
      await update.mutateAsync(body)
      toast('Guardaste los cambios.')
      setSaved(true)
    } catch (error) {
      setConfirm(null)
      if (!isApiError(error)) {
        setGeneralError(messageForError(error, 'projectUpdate'))
        return
      }
      if (isUncertain(error)) {
        setUncertain(true)
        return
      }
      if (error.code === 'validation_failed') {
        const rest = applyServerFieldErrors(
          form.setError,
          error.fieldErrors,
          formFields,
          'project',
          labels.fieldText,
        )
        if (error.fieldErrors.some(({ field }) => field === 'customer_id')) {
          setPicked(null)
          form.setValue('customer_id', '')
        }
        if (
          error.fieldErrors.some(
            ({ field }) => field === 'currency_change_reason',
          )
        )
          returnFocus.current = document.getElementById(
            'project-currency-reason',
          )
        if (rest.length > 0 || error.fieldErrors.length === 0)
          setGeneralError(messageForError(error, 'projectUpdate'))
        return
      }
      if (error.code === 'invalid_state') {
        setConflict(messageForError(error, 'projectUpdate'))
        return
      }
      setGeneralError(messageForError(error, 'projectUpdate'))
    }
  }

  function submit(next: ProjectFormValues) {
    const changes = projectChanges(base, next)
    // Nothing differs: back to the record, with no request and no toast.
    if (Object.keys(changes).length === 0) {
      setSaved(true)
      return
    }
    const body: ProjectUpdate = { expected_revision: base.revision, ...changes }
    if (changes.currency !== undefined) {
      returnFocus.current = document.getElementById(
        `project-currency-${next.currency}`,
      )
      setConfirm(body)
      return
    }
    void send(body)
  }

  async function review() {
    setReviewing(true)
    try {
      await query.refetch()
      void client.invalidateQueries({
        queryKey: queryKeys.projects.currencyHistory(base.id),
      })
    } finally {
      setReviewing(false)
    }
    if (uncertain) {
      setUncertain(false)
      form.setFocus('name')
    }
  }

  function adoptSaved() {
    form.reset(projectFormValuesFrom(latest))
    setPicked({ id: latest.customer.id, name: latest.customer.name })
    setBase(latest)
    setComparing(false)
    setConflict(null)
    setDiscardOpen(false)
  }

  if (
    (update.error &&
      isApiError(update.error) &&
      update.error.code === 'not_found') ||
    (query.error && isApiError(query.error) && query.error.code === 'not_found')
  )
    return (
      <>
        <PageHeader title={labels.notFound} />
        <Link
          className="inline-flex min-h-11 items-center text-primary underline"
          to={way.to}
          state={way.state}
        >
          {labels.backToList}
        </Link>
      </>
    )

  const reviewAction = {
    label: reviewing ? 'Actualizando…' : 'Actualizar datos para revisar',
    onClick: () => void review(),
    ariaDisabled: reviewing,
  }
  const comparison = compareWithSaved(
    latest,
    values,
    picked?.name ?? '',
    labels,
  )
  return (
    <>
      <PageHeader
        title="Editar datos"
        description={`${base.number} · ${base.name}`}
        back={{
          to: `/projects/${base.id}`,
          label: '← Ficha',
          state: way.carry,
        }}
      />
      {remoteChanged && (
        <div className="mb-4">
          <ProjectEditReview
            dirty={dirty}
            comparing={comparing}
            comparison={comparison}
            onCompare={() => setComparing(true)}
            onKeepEditing={() => {
              setBase(latest)
              setComparing(false)
              setConflict(null)
            }}
            onDiscard={() => (dirty ? setDiscardOpen(true) : adoptSaved())}
          />
        </div>
      )}
      <ProjectForm
        mode="edit"
        formLabel="Editar datos"
        nameLabel={labels.nameLabel}
        form={form}
        onFocusCustomer={() =>
          document
            .querySelector<HTMLElement>(
              '#project-customer-box input, #project-customer-box button',
            )
            ?.focus()
        }
        customerPicker={
          <div id="project-customer-box">
            <CustomerPicker
              texts={customerPickerTexts(labels)}
              required
              search={picker.search}
              onSearchChange={picker.onSearchChange}
              onSearchBlur={picker.onSearchBlur}
              selected={picked}
              state={picker.state}
              pages={picker.pages}
              disabled={update.isPending || uncertain}
              error={form.formState.errors.customer_id?.message ?? null}
              onSelect={(id) => {
                const option =
                  picker.state.status === 'success'
                    ? picker.state.value.find((item) => item.id === id)
                    : undefined
                if (!option) return
                setPicked({ id, name: option.name })
                form.setValue('customer_id', id, {
                  shouldDirty: true,
                  shouldValidate: form.formState.isSubmitted,
                })
              }}
              onClear={() => {
                setPicked(null)
                form.setValue('customer_id', '', { shouldDirty: true })
              }}
              onRefresh={picker.onRefresh}
              addCustomerHref="/parties/new?role=customer"
            />
          </div>
        }
        moreOpen
        onMoreOpenChange={() => undefined}
        initialStageLabel={null}
        identityHelp={labels.identityHelp}
        currencyChanged={currencyChanged}
        currencyNotice={labels.currencyChangeNotice}
        {...(writePending && !update.isPending
          ? {
              blockedReason: labels.writeInProgress,
            }
          : {})}
        pending={update.isPending}
        frozen={uncertain}
        generalError={generalError}
        cancelTo={`/projects/${base.id}`}
        cancelState={way.carry}
        notice={
          <>
            {conflict && (
              <FormAlert
                variant="error"
                title={conflict.title}
                {...(conflict.description
                  ? { description: conflict.description }
                  : {})}
                action={reviewAction}
              />
            )}
            {uncertain && (
              <FormAlert
                variant="warning"
                title="No pudimos confirmar si se guardó."
                description="Revisá la ficha antes de guardar de nuevo: puede que el cambio ya esté guardado."
                action={reviewAction}
              />
            )}
          </>
        }
        onSubmit={submit}
      />
      <ConfirmDialog
        open={confirm !== null}
        onOpenChange={(open) => {
          if (!open && !update.isPending) setConfirm(null)
        }}
        title={`Cambiar la moneda a ${values.currency}`}
        description={labels.currencyChangeNotice}
        confirmLabel="Cambiar moneda y guardar"
        pendingLabel="Guardando…"
        pending={update.isPending}
        returnFocusRef={returnFocus}
        onConfirm={() => confirm && void send(confirm)}
      />
      <ConfirmDialog
        open={discardOpen}
        onOpenChange={setDiscardOpen}
        title="¿Descartar tus cambios?"
        description="Se reemplazan por lo que está guardado ahora."
        confirmLabel="Descartar y usar lo guardado"
        pendingLabel="Descartando…"
        pending={false}
        onConfirm={adoptSaved}
      />
      <LeaveWithoutSavingDialog blocker={blocker} />
    </>
  )
}
