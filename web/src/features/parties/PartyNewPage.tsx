import { useEffect, useMemo, useRef, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useLocation, useNavigate, useSearchParams } from 'react-router'
import type { FieldError as ApiFieldError, Party, PartyRole } from '@/api/types'
import { useTerminology } from '@/api/labels'
import { isApiError } from '@/api/errors'
import { messageForError, type UserMessage } from '@/api/errorMessages'
import { PageHeader } from '@/components/PageHeader'
import { useCan, useSession } from '@/features/auth/session'
import { ForbiddenState } from '@/components/ForbiddenState'
import { useUnsavedChangesGuard } from '@/lib/unsavedChanges'
import { useDocumentTitle } from '@/lib/useDocumentTitle'
import { useCreateParty } from './api'
import { usePartyAbilities } from './abilities'
import { LeavePartyFormDialog } from './components/LeavePartyFormDialog'
import { PartyForm } from './components/PartyForm'
import { partyRoleLabels } from './labels'
import { partyFormValues, toPartyCreate, type PartyFormValues } from './schemas'
import { queryKeys } from '@/api/queryKeys'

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
  const canUseParties = useCan('customers.manage')
  const abilities = usePartyAbilities()
  const terminology = partyRoleLabels(useTerminology())
  const [searchParams] = useSearchParams()
  const location = useLocation()
  const navigate = useNavigate()
  const create = useCreateParty()
  const queryClient = useQueryClient()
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
  const [dirty, setDirty] = useState(false)
  const [saved, setSaved] = useState(false)
  const [createdParty, setCreatedParty] = useState<Party | null>(null)
  const [generalError, setGeneralError] = useState<UserMessage | null>(null)
  const [fieldErrors, setFieldErrors] = useState<ApiFieldError[]>([])
  const [phoneRows, setPhoneRows] = useState<readonly number[]>([])
  const lastValues = useRef<PartyFormValues | null>(null)
  const titleText = `Nuevo ${terminology[role].lower}`
  useDocumentTitle(
    session ? `${titleText} · ${session.tenant.name}` : titleText,
  )
  const blocker = useUnsavedChangesGuard(dirty && !saved)

  useEffect(() => {
    if (!saved || !createdParty) return
    void navigate(`/parties/${createdParty.id}`, {
      replace: true,
      state: { party: createdParty },
    })
  }, [createdParty, navigate, saved])

  async function save(values: PartyFormValues) {
    lastValues.current = values
    setGeneralError(null)
    setFieldErrors([])
    const payload = toPartyCreate(values)
    setPhoneRows(payload.phoneRows)
    try {
      const party = await create.mutateAsync(payload.body)
      await queryClient.cancelQueries({
        queryKey: queryKeys.parties.detail(party.id),
        exact: true,
      })
      queryClient.setQueryData(queryKeys.parties.detail(party.id), party)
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
        setFieldErrors(knownFields)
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

  if (session && !canUseParties) return <ForbiddenState />

  return (
    <>
      <PageHeader
        title={titleText}
        back={{ to: '/parties', label: '← Agenda' }}
      />
      <PartyForm
        defaultValues={defaultValues}
        manageableRoles={manageableRoles}
        roleLabels={terminology}
        pending={create.isPending}
        generalError={generalError}
        fieldErrors={fieldErrors}
        phoneRows={phoneRows}
        onSubmit={(values) => void save(values)}
        onRetry={() => lastValues.current && void save(lastValues.current)}
        onDirtyChange={setDirty}
      />
      <LeavePartyFormDialog blocker={blocker} />
    </>
  )
}
