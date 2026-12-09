import { useEffect, useMemo, useRef, useState } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { useForm, useWatch } from 'react-hook-form'
import { toast } from 'sonner'
import { useLocation, useNavigate, useSearchParams } from 'react-router'
import type { Party, PartyRole } from '@/api/types'
import { useTerminology } from '@/api/labels'
import { isApiError } from '@/api/errors'
import {
  fieldErrorMessage,
  messageForError,
  type UserMessage,
} from '@/api/errorMessages'
import { PageHeader } from '@/components/PageHeader'
import { useSession } from '@/features/auth/session'
import { ForbiddenState } from '@/components/ForbiddenState'
import { useUnsavedChangesGuard } from '@/lib/unsavedChanges'
import { useDocumentTitle } from '@/lib/useDocumentTitle'
import { useCreateParty } from './api'
import { usePartyAbilities } from './abilities'
import { LeaveWithoutSavingDialog } from '@/components/LeaveWithoutSavingDialog'
import { PartyForm } from './components/PartyForm'
import { PossibleDuplicatesNotice } from './components/PossibleDuplicatesNotice'
import { partyRoleLabels } from './labels'
import {
  partyFormSchema,
  partyFormValues,
  toPartyCreate,
  type PartyFormValues,
} from './schemas'
import { usePartyDuplicates } from './usePartyDuplicates'

const roleSet: readonly PartyRole[] = [
  'customer',
  'supplier',
  'employee',
  'partner',
]

function prefillFromState(
  state: unknown,
): { name?: string; phone?: string } | undefined {
  if (typeof state !== 'object' || state === null || !('prefill' in state))
    return undefined
  const value = state.prefill
  if (typeof value !== 'object' || value === null) return undefined
  const candidate = value as { name?: unknown; phone?: unknown }
  return {
    ...(typeof candidate.name === 'string' ? { name: candidate.name } : {}),
    ...(typeof candidate.phone === 'string' ? { phone: candidate.phone } : {}),
  }
}

// T-003-F203 (003/BR-F2, BR-F3, DD-F10, DD-F14, INV-F6): quick create is one POST; the returned record is ready for its card.
export function PartyNewPage() {
  const { data: session } = useSession()
  const abilities = usePartyAbilities()
  const terminology = partyRoleLabels(useTerminology())
  const [searchParams] = useSearchParams()
  const location = useLocation()
  const navigate = useNavigate()
  const create = useCreateParty()
  const manageableRoles = abilities.manageableRoles
  const requestedRole = searchParams.get('role') as PartyRole | null
  const role =
    requestedRole &&
    roleSet.includes(requestedRole) &&
    manageableRoles.includes(requestedRole)
      ? requestedRole
      : (manageableRoles[0] ?? 'customer')
  const defaultValues = useMemo(
    () =>
      partyFormValues(null, {
        role,
        baseCurrency: session?.tenant.base_currency ?? 'ARS',
        prefill: prefillFromState(location.state),
      }),
    [location.state, role, session?.tenant.base_currency],
  )
  const form = useForm<PartyFormValues>({
    resolver: zodResolver(partyFormSchema({ mode: 'create', manageableRoles })),
    mode: 'onSubmit',
    reValidateMode: 'onChange',
    defaultValues,
  })
  const selectedRoles = useWatch({ control: form.control, name: 'roles' })
  const values = useWatch({
    control: form.control,
    defaultValue: defaultValues,
  }) as PartyFormValues
  const duplicates = usePartyDuplicates(values, null)
  const duplicatesHeadingRef = useRef<HTMLHeadingElement>(null)
  const [saved, setSaved] = useState(false)
  const [createdParty, setCreatedParty] = useState<Party | null>(null)
  const [generalError, setGeneralError] = useState<UserMessage | null>(null)
  const [moreOpen, setMoreOpen] = useState(false)
  const lastValues = useRef<PartyFormValues | null>(null)
  const titleText = `Nuevo ${terminology[role].lower}`
  useDocumentTitle(
    session ? `${titleText} · ${session.tenant.name}` : titleText,
  )
  const blocker = useUnsavedChangesGuard(form.formState.isDirty && !saved)

  useEffect(() => {
    if (!saved || !createdParty) return
    void navigate(`/parties/${createdParty.id}`, {
      replace: true,
    })
  }, [createdParty, navigate, saved])

  async function save(values: PartyFormValues) {
    lastValues.current = values
    setGeneralError(null)
    form.clearErrors()
    const payload = toPartyCreate(values)
    try {
      const party = await create.mutateAsync(payload.body)
      toast(`Guardamos a «${party.name}».`)
      setCreatedParty(party)
      setSaved(true)
    } catch (error) {
      if (isApiError(error) && error.code === 'validation_failed') {
        const knownFields = error.fieldErrors.filter(
          (entry) =>
            entry.field === 'phones' ||
            entry.field === 'roles' ||
            ['name', 'kind', 'tax_id', 'email', 'address', 'notes'].includes(
              entry.field,
            ) ||
            /^phones\.\d+\.(number|label)$/u.test(entry.field),
        )
        for (const entry of knownFields) {
          const match = /^phones\.(\d+)\.(number|label)$/u.exec(entry.field)
          const field = match
            ? `phones.${payload.phoneRows[Number(match[1])]}.${match[2]}`
            : entry.field === 'phones'
              ? 'phones.0.number'
              : entry.field
          form.setError(field as keyof PartyFormValues, {
            type: 'server',
            message: fieldErrorMessage(entry.field, entry.code, 'party'),
          })
        }
        const visibleOrder = [
          'name',
          'phones.0.number',
          'phones.0.label',
          'phones.1.number',
          'phones.1.label',
          'phones.2.number',
          'phones.2.label',
          'phones.3.number',
          'phones.3.label',
          'phones.4.number',
          'phones.4.label',
          'email',
          'roles',
          'kind',
          'tax_id',
          'address',
          'notes',
        ]
        const fields = knownFields.map((entry) => {
          if (entry.field === 'phones') return 'phones.0.number'
          const match = /^phones\.(\d+)\.(number|label)$/u.exec(entry.field)
          return match
            ? `phones.${payload.phoneRows[Number(match[1])]}.${match[2]}`
            : entry.field
        })
        const first = visibleOrder.find((field) => fields.includes(field))
        if (
          fields.some((field) =>
            ['kind', 'tax_id', 'address', 'notes'].includes(field),
          )
        )
          setMoreOpen(true)
        if (first)
          window.setTimeout(
            () => form.setFocus(first as keyof PartyFormValues),
            0,
          )
        if (
          knownFields.length < error.fieldErrors.length ||
          knownFields.length === 0
        )
          setGeneralError(messageForError(error, 'party'))
        return
      }
      setGeneralError(messageForError(error, 'party'))
    }
  }

  if (
    create.error &&
    isApiError(create.error) &&
    create.error.code === 'forbidden' &&
    session &&
    !session.permissions.includes('customers.manage')
  )
    return <ForbiddenState />

  return (
    <>
      <PageHeader
        title={titleText}
        titleId="party-form-heading"
        back={{ to: '/parties', label: '← Agenda' }}
      />
      <PartyForm
        mode="create"
        formLabel={titleText}
        initialFocus={defaultValues.name ? 'firstPhone' : 'name'}
        form={form}
        roleOptions={manageableRoles.map((value) => ({
          value,
          label: terminology[value].singular,
        }))}
        showReferencePay={
          manageableRoles.includes('employee') &&
          selectedRoles.includes('employee')
        }
        baseCurrency={session?.tenant.base_currency ?? 'ARS'}
        moreOpen={moreOpen}
        onMoreOpenChange={setMoreOpen}
        cuitWarning={false}
        canEditForWhatsAppHint
        duplicates={
          <PossibleDuplicatesNotice
            state={duplicates.state}
            roleLabels={{
              customer: terminology.customer.singular,
              supplier: terminology.supplier.singular,
              employee: terminology.employee.singular,
              partner: terminology.partner.singular,
            }}
            headingRef={duplicatesHeadingRef}
          />
        }
        onDuplicateProbeBlur={duplicates.flush}
        pending={create.isPending}
        generalError={generalError}
        submitLabel="Guardar"
        pendingLabel="Guardando…"
        submitBlocked={false}
        onSubmit={(values) => void save(values)}
        onRetry={() => lastValues.current && void save(lastValues.current)}
      />
      <LeaveWithoutSavingDialog blocker={blocker} />
    </>
  )
}
