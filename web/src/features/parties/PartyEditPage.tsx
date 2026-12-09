import { useEffect, useMemo, useRef, useState } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { useForm, useWatch } from 'react-hook-form'
import { toast } from 'sonner'
import { Link, useNavigate, useParams } from 'react-router'
import type { Party, PossibleDuplicate } from '@/api/types'
import { isApiError } from '@/api/errors'
import {
  fieldErrorMessage,
  messageForError,
  type UserMessage,
} from '@/api/errorMessages'
import { ErrorState } from '@/components/ErrorState'
import { ForbiddenState } from '@/components/ForbiddenState'
import { FormAlert } from '@/components/FormAlert'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { LeaveWithoutSavingDialog } from '@/components/LeaveWithoutSavingDialog'
import { PageHeader } from '@/components/PageHeader'
import { useSession } from '@/features/auth/session'
import { useTerminology } from '@/api/labels'
import { useUnsavedChangesGuard } from '@/lib/unsavedChanges'
import { useDocumentTitle } from '@/lib/useDocumentTitle'
import { Skeleton } from '@/components/ui/skeleton'
import {
  useParty,
  usePartyWritePending,
  useRestoreParty,
  useUpdateParty,
} from './api'
import { canArchiveOrRestore, usePartyAbilities } from './abilities'
import { PartyForm } from './components/PartyForm'
import { PossibleDuplicatesNotice } from './components/PossibleDuplicatesNotice'
import { partyRoleLabels } from './labels'
import {
  partyChanges,
  partyFormSchema,
  partyFormValues,
  type PartyFormValues,
} from './schemas'
import { usePartyDuplicates } from './usePartyDuplicates'

// T-003-F204 (003/DD-F19, BR-F4, BR-F17, INV-F4, INV-F5): edit a saved party and submit a minimal PATCH.
export function PartyEditPage() {
  const { partyId = '' } = useParams()
  const { data: session } = useSession()
  const query = useParty(partyId)
  useDocumentTitle(
    query.data && session
      ? `Editar ${query.data.name} · ${session.tenant.name}`
      : 'Editar datos',
  )

  if (
    query.error &&
    isApiError(query.error) &&
    query.error.code === 'forbidden' &&
    session &&
    !session.permissions.includes('customers.manage')
  )
    return <ForbiddenState />

  if (query.isPending) {
    return (
      <section
        aria-label="Cargando los datos"
        aria-busy="true"
        className="space-y-3"
      >
        <Skeleton className="h-10 w-48" />
        <Skeleton className="h-24" />
        <span className="sr-only">Cargando los datos</span>
      </section>
    )
  }

  if (
    query.isError &&
    isApiError(query.error) &&
    query.error.code === 'not_found'
  ) {
    return (
      <>
        <PageHeader title="No encontramos a esta persona o empresa" />
        <p>Puede que ya no esté en tu agenda o que el enlace esté mal.</p>
        <Link
          className="mt-4 inline-flex min-h-11 items-center text-primary underline"
          to="/parties"
        >
          Volver a la agenda
        </Link>
      </>
    )
  }

  if (query.isError) {
    const error = messageForError(query.error, 'party')
    return (
      <>
        <PageHeader
          title="Editar datos"
          back={{ to: `/parties/${partyId}`, label: '← Ficha' }}
        />
        <ErrorState
          message={{ ...error, title: 'No pudimos cargar los datos.' }}
          onRetry={() => void query.refetch()}
          retrying={query.isFetching}
        />
      </>
    )
  }

  return <EditPartyForm party={query.data} />
}

function EditPartyForm({ party }: { party: Party }) {
  const { data: session } = useSession()
  const [baseParty] = useState(party)
  const navigate = useNavigate()
  const update = useUpdateParty(baseParty.id)
  const abilities = usePartyAbilities()
  const writePending = usePartyWritePending(baseParty.id)
  const initialValues = useMemo(
    () => partyFormValues(baseParty, { role: null, baseCurrency: 'ARS' }),
    [baseParty],
  )
  const form = useForm<PartyFormValues>({
    resolver: zodResolver(
      partyFormSchema({ mode: 'edit', manageableRoles: [] }),
    ),
    mode: 'onSubmit',
    reValidateMode: 'onChange',
    defaultValues: initialValues,
  })
  const values = useWatch({
    control: form.control,
    defaultValue: initialValues,
  }) as PartyFormValues
  const duplicates = usePartyDuplicates(values, baseParty)
  const duplicatesHeadingRef = useRef<HTMLHeadingElement>(null)
  const roleLabels = partyRoleLabels(useTerminology())
  const [generalError, setGeneralError] = useState<UserMessage | null>(null)
  const [saved, setSaved] = useState(false)
  const [restoreTarget, setRestoreTarget] = useState<PossibleDuplicate | null>(
    null,
  )
  const [restoreDeniedIds, setRestoreDeniedIds] = useState<ReadonlySet<string>>(
    () => new Set(),
  )
  const [restoreDeniedFocusId, setRestoreDeniedFocusId] = useState<
    string | null
  >(null)
  const [partyToOpen, setPartyToOpen] = useState<string | null>(null)
  const restoreDialogReturnFocus = useRef<HTMLElement | null>(null)
  const restoreMutation = useRestoreParty(restoreTarget?.party.id ?? '')
  const blocker = useUnsavedChangesGuard(form.formState.isDirty && !saved)
  const lastValues = useRef<PartyFormValues | null>(null)

  useEffect(() => {
    if (!saved) return
    void navigate(`/parties/${partyToOpen ?? baseParty.id}`, { replace: true })
  }, [baseParty.id, navigate, partyToOpen, saved])

  async function save(nextValues: PartyFormValues) {
    const changes = partyChanges(baseParty, nextValues)
    if (!Object.keys(changes.body).length) {
      toast('No hay cambios para guardar.')
      return
    }
    lastValues.current = nextValues
    setGeneralError(null)
    form.clearErrors()
    try {
      const updated = await update.mutateAsync(changes.body)
      toast(`Guardamos los cambios de «${updated.name}».`)
      setSaved(true)
    } catch (error) {
      if (isApiError(error) && error.code === 'validation_failed') {
        let hasKnownField = false
        for (const item of error.fieldErrors) {
          const match = /^phones\.(\d+)\.(number|label)$/u.exec(item.field)
          if (match) {
            const row = changes.phoneRows[Number(match[1])]
            if (row === undefined) continue
            const field = `phones.${row}.${match[2]}` as keyof PartyFormValues
            form.setError(field, {
              type: 'server',
              message: fieldErrorMessage(item.field, item.code, 'party'),
            })
            hasKnownField = true
          } else if (
            [
              'name',
              'kind',
              'tax_id',
              'email',
              'address',
              'notes',
              'phones',
            ].includes(item.field)
          ) {
            const field =
              item.field === 'phones' ? 'phones.0.number' : item.field
            form.setError(field as keyof PartyFormValues, {
              type: 'server',
              message: fieldErrorMessage(item.field, item.code, 'party'),
            })
            hasKnownField = true
          }
        }
        if (!hasKnownField) setGeneralError(messageForError(error, 'party'))
        return
      }
      if (isApiError(error) && error.code === 'not_found') {
        setGeneralError(null)
        setSaved(false)
        return
      }
      setGeneralError(messageForError(error, 'party'))
    }
  }

  async function restoreAndOpen() {
    const target = restoreTarget
    if (!target) return
    try {
      const restored = await restoreMutation.mutateAsync(undefined)
      setRestoreTarget(null)
      toast(`Restauraste a «${restored.name}». Revisá sus datos.`)
      setPartyToOpen(restored.id)
      setSaved(true)
    } catch (error) {
      if (isApiError(error) && error.code === 'forbidden') {
        setRestoreTarget(null)
        setRestoreDeniedIds((ids) => new Set(ids).add(target.party.id))
        setRestoreDeniedFocusId(target.party.id)
        return
      }
      if (isApiError(error) && error.code === 'not_found') {
        restoreDialogReturnFocus.current = duplicatesHeadingRef.current
        setRestoreTarget(null)
        toast('No encontramos a esta persona o empresa.')
        setRestoreDeniedFocusId(null)
        await duplicates.refresh()
        duplicatesHeadingRef.current?.focus()
        return
      }
      setRestoreTarget(null)
      const message = messageForError(error, 'partyRestore')
      toast(
        message.title,
        message.description ? { description: message.description } : undefined,
      )
    }
  }

  if (
    update.error &&
    isApiError(update.error) &&
    update.error.code === 'not_found'
  ) {
    return (
      <>
        <PageHeader title="No encontramos a esta persona o empresa" />
        <p>Puede que ya no esté en tu agenda o que el enlace esté mal.</p>
        <Link
          className="mt-4 inline-flex min-h-11 items-center text-primary underline"
          to="/parties"
        >
          Volver a la agenda
        </Link>
      </>
    )
  }

  return (
    <>
      <PageHeader
        title="Editar datos"
        description={party.name}
        back={{ to: `/parties/${party.id}`, label: '← Ficha' }}
      />
      {party.archived && (
        <FormAlert
          variant="warning"
          announce={false}
          title="Está archivado"
          description="No aparece en la agenda ni se ofrece para operaciones nuevas. Podés editarlo y cambiar sus roles."
        />
      )}
      <PartyForm
        mode="edit"
        formLabel="Editar datos"
        form={form}
        roleOptions={[]}
        showReferencePay={false}
        baseCurrency={session?.tenant.base_currency ?? 'ARS'}
        moreOpen
        onMoreOpenChange={() => undefined}
        cuitWarning={false}
        canEditForWhatsAppHint
        duplicates={
          <PossibleDuplicatesNotice
            state={duplicates.state}
            roleLabels={{
              customer: roleLabels.customer.singular,
              supplier: roleLabels.supplier.singular,
              employee: roleLabels.employee.singular,
              partner: roleLabels.partner.singular,
            }}
            headingRef={duplicatesHeadingRef}
            canRestore={(match) =>
              canArchiveOrRestore(abilities, match.party.roles)
            }
            restoreDeniedIds={restoreDeniedIds}
            restoreDeniedFocusId={restoreDeniedFocusId}
            onRestore={(match, trigger) => {
              restoreDialogReturnFocus.current = trigger
              setRestoreTarget(match)
            }}
          />
        }
        onDuplicateProbeBlur={duplicates.flush}
        pending={update.isPending}
        generalError={generalError}
        submitLabel="Guardar cambios"
        pendingLabel="Guardando cambios…"
        submitBlocked={writePending}
        onSubmit={(submitted) => void save(submitted)}
        onRetry={() => lastValues.current && void save(lastValues.current)}
      />
      <ConfirmDialog
        open={restoreTarget !== null}
        onOpenChange={(open) => {
          if (!open) setRestoreTarget(null)
        }}
        title={
          restoreTarget
            ? `¿Restaurar a «${restoreTarget.party.name}» y descartar lo que cargaste?`
            : ''
        }
        description="Se abrirá su ficha para que revises los datos."
        confirmLabel="Restaurar y abrir"
        pendingLabel="Restaurando…"
        pending={restoreMutation.isPending}
        returnFocusRef={restoreDialogReturnFocus}
        onConfirm={() => void restoreAndOpen()}
      />
      <LeaveWithoutSavingDialog blocker={blocker} />
    </>
  )
}
