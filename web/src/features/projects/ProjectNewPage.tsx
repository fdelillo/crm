import { useEffect, useMemo, useRef, useState } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { useForm } from 'react-hook-form'
import { toast } from 'sonner'
import { useLocation, useNavigate, useSearchParams } from 'react-router'
import { isApiError, type ApiError } from '@/api/errors'
import {
  applyServerFieldErrors,
  messageForError,
  type UserMessage,
} from '@/api/errorMessages'
import { useTerminology } from '@/api/labels'
import { useParty } from '@/api/parties'
import { useStages } from '@/api/stages'
import type { ProjectCreate } from '@/api/types'
import { CustomerPicker } from '@/components/CustomerPicker'
import { FormAlert } from '@/components/FormAlert'
import { ForbiddenState } from '@/components/ForbiddenState'
import { LeaveWithoutSavingDialog } from '@/components/LeaveWithoutSavingDialog'
import { PageHeader } from '@/components/PageHeader'
import { useSession } from '@/features/auth/session'
import { useUnsavedChangesGuard } from '@/lib/unsavedChanges'
import { returnLocation } from './returnContext'
import { useCreateProject } from './api'
import { ProjectForm } from './components/ProjectForm'
import { customerPickerTexts, projectLabels } from './labels'
import {
  projectFormSchema,
  projectFormValues,
  toProjectCreate,
  type ProjectFormValues,
} from './schemas'
import { useCustomerPicker } from './useCustomerPicker'

const uuid = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/iu
const formFields = [
  'name',
  'customer_id',
  'currency',
  'address',
  'estimated_delivery_date',
  'description',
] as const

// A lost answer or a server failure may have happened after the commit (004/INV-F6): not a rejection.
function isUncertain(error: ApiError): boolean {
  return (
    error.kind === 'network' || (error.status !== null && error.status >= 500)
  )
}

// T-004-F103 (004/S-25, BR-F3, INV-F5, INV-F6, FR-013): the create form sends one frozen request;
// an uncertain answer is only resolved by sending that same request again.
export function ProjectNewPage() {
  const { data: session } = useSession()
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const terminology = useTerminology()
  const labels = useMemo(() => projectLabels(terminology), [terminology])
  const location = useLocation()
  const back = useMemo(() => returnLocation(location.state), [location.state])
  const create = useCreateProject()
  const stages = useStages()
  const picker = useCustomerPicker()
  const baseCurrency = session?.tenant.base_currency ?? 'ARS'
  const form = useForm<ProjectFormValues>({
    resolver: zodResolver(
      projectFormSchema({
        customerRequired: labels.chooseCustomer,
        nameRequired: labels.nameRequired,
      }),
    ),
    mode: 'onSubmit',
    reValidateMode: 'onChange',
    defaultValues: projectFormValues(baseCurrency),
  })
  // undefined: the person has not chosen yet, so a customer from the link (if still valid) stands in.
  const [picked, setPicked] = useState<
    { id: string; name: string } | null | undefined
  >(undefined)
  const [moreOpen, setMoreOpen] = useState(false)
  const [generalError, setGeneralError] = useState<UserMessage | null>(null)
  const [uncertain, setUncertain] = useState(false)
  const [createdId, setCreatedId] = useState<string | null>(null)
  // The request that left (or is leaving): its id and body are reused as they are, never rebuilt.
  const frozenRequest = useRef<ProjectCreate | null>(null)
  const customerBox = useRef<HTMLDivElement>(null)
  const blocker = useUnsavedChangesGuard(
    form.formState.isDirty && createdId === null,
  )

  // A customer arriving in the link is read again by id and only kept when it is still a valid choice.
  const requestedCustomer = searchParams.get('customer_id')
  const preselected =
    requestedCustomer !== null && uuid.test(requestedCustomer)
      ? requestedCustomer
      : null
  const preselectedParty = useParty(preselected ?? '', {
    enabled: preselected !== null,
  })
  const party = preselectedParty.data
  const fromLink =
    party &&
    !party.archived &&
    party.roles.some(({ role }) => role === 'customer')
      ? { id: party.id, name: party.name }
      : null
  const selected = picked === undefined ? fromLink : picked
  const linkedId = picked === undefined ? (fromLink?.id ?? '') : null
  useEffect(() => {
    // The link only stands in until the person chooses; the form field follows it without becoming a change.
    if (linkedId) form.setValue('customer_id', linkedId)
  }, [form, linkedId])

  useEffect(() => {
    if (createdId)
      void navigate(`/projects/${createdId}`, {
        replace: true,
        state: back.carry,
      })
  }, [back.carry, createdId, navigate])

  const first = [...(stages.data ?? [])].sort(
    (a, b) => a.position - b.position,
  )[0]
  const initialStageLabel = first
    ? `Comienza en «${first.name}». El número se asigna al guardar.`
    : stages.isError
      ? 'La etapa inicial se asigna al guardar.'
      : null

  async function send(body: ProjectCreate) {
    setGeneralError(null)
    setUncertain(false)
    form.clearErrors()
    try {
      const result = await create.mutateAsync(body)
      frozenRequest.current = null
      toast(labels.created)
      setCreatedId(result.project.id)
    } catch (error) {
      if (!isApiError(error)) {
        setGeneralError(messageForError(error, 'projectCreate'))
        frozenRequest.current = null
        return
      }
      if (isUncertain(error)) {
        setUncertain(true)
        return
      }
      // A rejection is final: the next attempt is a new command with its own id.
      frozenRequest.current = null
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
            ({ field }) => field === 'address' || field === 'description',
          )
        )
          setMoreOpen(true)
        if (rest.length > 0 || error.fieldErrors.length === 0)
          setGeneralError(messageForError(error, 'projectCreate'))
        return
      }
      setGeneralError(messageForError(error, 'projectCreate'))
    }
  }

  function save(values: ProjectFormValues) {
    const body = toProjectCreate(values, crypto.randomUUID())
    frozenRequest.current = body
    void send(body)
  }

  if (
    create.error &&
    isApiError(create.error) &&
    create.error.code === 'forbidden' &&
    session &&
    !session.permissions.includes('projects.manage')
  )
    return <ForbiddenState />

  const customerError = form.formState.errors.customer_id?.message ?? null
  return (
    <>
      <PageHeader
        title={labels.newLabel}
        back={{
          to: back.to,
          label: `← ${labels.plural}`,
          state: back.state,
        }}
      />
      <ProjectForm
        formLabel={labels.newLabel}
        nameLabel={labels.nameLabel}
        form={form}
        onFocusCustomer={() =>
          customerBox.current
            ?.querySelector<HTMLElement>('input, button')
            ?.focus()
        }
        customerPicker={
          <div ref={customerBox}>
            <CustomerPicker
              texts={customerPickerTexts(labels)}
              required
              search={picker.search}
              onSearchChange={picker.onSearchChange}
              onSearchBlur={picker.onSearchBlur}
              selected={selected}
              state={picker.state}
              pages={picker.pages}
              disabled={create.isPending || uncertain}
              error={customerError}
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
        moreOpen={moreOpen}
        onMoreOpenChange={setMoreOpen}
        initialStageLabel={initialStageLabel}
        pending={create.isPending}
        frozen={uncertain}
        generalError={generalError}
        cancelTo={back.to}
        cancelState={back.state}
        notice={
          uncertain && (
            <FormAlert
              variant="warning"
              title="No pudimos confirmar si se guardó."
              description="Revisá tu conexión. Si lo editás y guardás de nuevo, puede quedar duplicado."
              action={{
                label: 'Reintentar el mismo envío',
                onClick: () =>
                  frozenRequest.current && void send(frozenRequest.current),
              }}
              secondaryAction={{
                label: 'Editar este envío',
                onClick: () => {
                  frozenRequest.current = null
                  setUncertain(false)
                },
              }}
            />
          )
        }
        onSubmit={save}
      />
      <LeaveWithoutSavingDialog blocker={blocker} />
    </>
  )
}
