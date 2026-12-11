import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { Link, useParams } from 'react-router'
import type { Party, PartyRole, ReferencePay } from '@/api/types'
import { isApiError } from '@/api/errors'
import { fieldErrorMessage, messageForError } from '@/api/errorMessages'
import { toast } from 'sonner'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { ErrorState } from '@/components/ErrorState'
import { PageHeader } from '@/components/PageHeader'
import { Skeleton } from '@/components/ui/skeleton'
import { useCan, useSession } from '@/features/auth/session'
import { ForbiddenState } from '@/components/ForbiddenState'
import { useDocumentTitle } from '@/lib/useDocumentTitle'
import { formatTaxId } from './taxId'
import { useTerminology } from '@/api/labels'
import {
  useArchiveParty,
  useAssignPartyRole,
  useParty,
  usePartyWritePending,
  useRemovePartyRole,
  useRestoreParty,
} from './api'
import {
  canArchiveOrRestore,
  soleRoleHint,
  usePartyAbilities,
} from './abilities'
import { partyKindLabels, partyRoleLabels, payPeriodLabels } from './labels'
import { formatMoney } from '@/lib/money'
import { addableRoles, canEditContact, removableRoles } from './abilities'
import { PhoneActions } from './components/PhoneActions'
import { FormAlert } from '@/components/FormAlert'
import { Button } from '@/components/ui/button'
import { PartyProjects } from './components/PartyProjects'
import { PartyRoleList } from './components/PartyRoleList'
import { focusTargetAfterRemoval } from '@/lib/removalFocus'
import { ReferencePayDialog } from './components/ReferencePayDialog'

// T-003-F203 (003/FR-001, FR-007, BR-F10, BR-F23): the card presents saved contact data and safe call actions.
export function PartyPage() {
  const { partyId = '' } = useParams()
  const { data: session } = useSession()
  const terminology = useTerminology()
  const query = useParty(partyId)
  const headingRef = useRef<HTMLHeadingElement>(null)
  const abilities = usePartyAbilities()
  const canSeeProjects = useCan('projects.manage')
  const roleLabels = partyRoleLabels(terminology)
  const party = query.data
  const assignMutation = useAssignPartyRole(partyId)
  const removeMutation = useRemovePartyRole(partyId)
  const archiveMutation = useArchiveParty(partyId)
  const restoreMutation = useRestoreParty(partyId)
  const writePending = usePartyWritePending(partyId)
  const roleHeadingRef = useRef<HTMLHeadingElement>(null)
  const addRoleRef = useRef<HTMLButtonElement>(null)
  const removeRoleRefs = useRef(new Map<PartyRole, HTMLButtonElement>())
  const roleDialogReturnFocus = useRef<HTMLElement | null>(null)
  const referenceDialogReturnFocus = useRef<HTMLElement | null>(null)
  const [referenceDialog, setReferenceDialog] = useState<{
    mode: 'assign' | 'edit'
    initial: ReferencePay | null
    trigger: HTMLButtonElement
  } | null>(null)
  const [referencePayAmountError, setReferencePayAmountError] = useState<
    string | null
  >(null)
  const archiveButtonRef = useRef<HTMLButtonElement>(null)
  const restoreButtonRef = useRef<HTMLButtonElement>(null)
  const deniedActionRef = useRef<HTMLDivElement>(null)
  const [deniedArchiveAction, setDeniedArchiveAction] = useState<
    'archive' | 'restore' | null
  >(null)
  const [roleDialog, setRoleDialog] = useState<
    | { action: 'remove'; role: PartyRole; trigger: HTMLButtonElement }
    | { action: 'addSupplier'; role: PartyRole; trigger: HTMLButtonElement }
    | null
  >(null)
  const focusAfterRoleChange = useRef<{
    action: 'add' | 'remove'
    role: PartyRole
    oldRoles: PartyRole[]
  } | null>(null)
  const focusAfterRoleError = useRef<{
    role: PartyRole
    oldRoles: PartyRole[]
    trigger: HTMLButtonElement
  } | null>(null)
  const [focusAfterRoleErrorVersion, setFocusAfterRoleErrorVersion] =
    useState(0)
  // T-003-F402 (003/BR-F9): discard reference pay form state as soon as a refreshed session loses employee access.
  useEffect(() => {
    if (!referenceDialog || abilities.canManage('employee')) return
    referenceDialogReturnFocus.current = roleHeadingRef.current
    const clearReferenceDialog = window.setTimeout(() => {
      setReferenceDialog(null)
      setReferencePayAmountError(null)
    }, 0)
    return () => window.clearTimeout(clearReferenceDialog)
  }, [abilities, referenceDialog])
  useDocumentTitle(
    party && session ? `${party.name} · ${session.tenant.name}` : 'Ficha',
  )
  // T-003-F501 (003/INV-F9): focus moves to the replacement notice after the server rejects an action.
  useLayoutEffect(() => {
    if (deniedArchiveAction && party && !query.isFetching)
      deniedActionRef.current?.focus()
  }, [deniedArchiveAction, party, query.isFetching])
  // T-003-F501 (003/INV-F9): successful archive actions focus the control that replaces the one just used.
  useLayoutEffect(() => {
    if (archiveMutation.isSuccess && party?.archived)
      restoreButtonRef.current?.focus()
    else if (restoreMutation.isSuccess && party && !party.archived)
      archiveButtonRef.current?.focus()
  }, [archiveMutation.isSuccess, party, restoreMutation.isSuccess])
  // T-003-F401 (003/INV-F9): after the dialog and any error refetch settle, focus the first connected role control.
  useLayoutEffect(() => {
    const focusChange = focusAfterRoleChange.current
    if (!focusChange || !party) return
    if (focusChange.action === 'remove') {
      const remainingRemovable = removableRoles(
        abilities,
        party.roles
          .filter(({ role }) => abilities.canSee(role))
          .map(({ role }) => role),
      )
      const next = focusTargetAfterRemoval(
        focusChange.oldRoles,
        focusChange.role,
        remainingRemovable,
      )
      const nextButton = next
        ? removeRoleRefs.current.get(next as PartyRole)
        : null
      if (nextButton?.isConnected) nextButton.focus()
      else if (addRoleRef.current?.isConnected) addRoleRef.current.focus()
      else if (roleHeadingRef.current?.isConnected)
        roleHeadingRef.current.focus()
    } else if (addRoleRef.current?.isConnected) {
      addRoleRef.current.focus()
    } else if (
      removableRoles(
        abilities,
        party.roles.map(({ role }) => role),
      ).includes(focusChange.role)
    ) {
      removeRoleRefs.current.get(focusChange.role)?.focus()
    } else {
      roleHeadingRef.current?.focus()
    }
    focusAfterRoleChange.current = null
  }, [abilities, assignMutation.isSuccess, party, removeMutation.isSuccess])
  useLayoutEffect(() => {
    const focusChange = focusAfterRoleError.current
    if (
      !focusChange ||
      roleDialog !== null ||
      referenceDialog !== null ||
      assignMutation.isPending ||
      removeMutation.isPending ||
      query.isFetching
    )
      return
    const visibleRoles =
      party?.roles
        .filter(({ role }) => abilities.canSee(role))
        .map(({ role }) => role) ?? []
    const removable = removableRoles(abilities, visibleRoles)
    const next = focusChange.oldRoles.includes(focusChange.role)
      ? focusTargetAfterRemoval(
          focusChange.oldRoles,
          focusChange.role,
          removable,
        )
      : removable[0]
    const nextButton = next
      ? removeRoleRefs.current.get(next as PartyRole)
      : null
    const targets = [
      focusChange.trigger,
      nextButton,
      addRoleRef.current,
      roleHeadingRef.current,
    ]
    const target = targets.find((element) => element?.isConnected)
    target?.focus()
    focusAfterRoleError.current = null
  }, [
    abilities,
    assignMutation.isPending,
    focusAfterRoleErrorVersion,
    party,
    query.isFetching,
    referenceDialog,
    removeMutation.isPending,
    roleDialog,
  ])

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
      <>
        <Link
          className="inline-flex min-h-11 items-center text-primary underline"
          to="/parties"
        >
          ← Agenda
        </Link>
        <section
          aria-label="Cargando los datos"
          aria-busy="true"
          className="mt-4 space-y-3"
        >
          <Skeleton className="h-10 w-48" />
          <Skeleton className="h-24" />
          <span className="sr-only">Cargando los datos</span>
        </section>
      </>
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
    const loadMessage = messageForError(query.error, 'party')
    return (
      <>
        <Link
          className="inline-flex min-h-11 items-center text-primary underline"
          to="/parties"
        >
          ← Agenda
        </Link>
        <ErrorState
          message={{ ...loadMessage, title: 'No pudimos cargar los datos.' }}
          onRetry={() => void query.refetch()}
          retrying={query.isFetching}
        />
      </>
    )
  }

  if (!party) return null
  const assignRole = (role: PartyRole, trigger: HTMLButtonElement) => {
    assignMutation.mutate(
      { role, body: {} },
      {
        onSuccess: (updated) => {
          toast(`«${updated.name}» ahora también es ${roleLabels[role].lower}.`)
          focusAfterRoleChange.current = {
            action: 'add',
            role,
            oldRoles: party.roles.map(({ role: existing }) => existing),
          }
        },
        onError: (error) => {
          if (error.code !== 'not_found') {
            const message = messageForError(error, 'partyRole')
            toast(
              message.title,
              message.description
                ? { description: message.description }
                : undefined,
            )
          }
          if (error.code !== 'not_found') {
            focusAfterRoleError.current = {
              role,
              trigger,
              oldRoles: party.roles.map(({ role: existing }) => existing),
            }
            setFocusAfterRoleErrorVersion((version) => version + 1)
          }
        },
      },
    )
  }
  const removeRole = (role: PartyRole, trigger: HTMLButtonElement) => {
    removeMutation.mutate(
      { role },
      {
        onSuccess: () => {
          toast(
            `Le quitaste el rol de ${roleLabels[role].lower} a «${party.name}».`,
          )
          focusAfterRoleChange.current = {
            action: 'remove',
            role,
            oldRoles: party.roles.map(({ role: existing }) => existing),
          }
        },
        onError: (error) => {
          if (error.code !== 'not_found') {
            // T-004-F501 (004/ui.md §13.1, "409 quitar rol de {cliente}", P-3): for the customer role a
            // 409 can also mean unarchived projects, so it is worded here with the configured terms.
            const message =
              role === 'customer' && error.code === 'invalid_state'
                ? {
                    title: `No pudimos quitar el rol de ${roleLabels.customer.lower}.`,
                    description: `Puede que sea su único rol o que tenga ${terminology.project.lower.plural} sin archivar.`,
                  }
                : messageForError(error, 'partyRole')
            toast(
              message.title,
              message.description
                ? { description: message.description }
                : undefined,
            )
          }
          if (error.code !== 'not_found') {
            focusAfterRoleError.current = {
              role,
              trigger,
              oldRoles: party.roles.map(({ role: existing }) => existing),
            }
            setFocusAfterRoleErrorVersion((version) => version + 1)
          }
        },
      },
    )
  }
  const onAdd = (role: PartyRole, trigger: HTMLButtonElement) => {
    if (role === 'employee') {
      setReferencePayAmountError(null)
      referenceDialogReturnFocus.current = trigger
      setReferenceDialog({ mode: 'assign', initial: null, trigger })
      return
    }
    if (role === 'supplier' && !abilities.canRetire('supplier')) {
      roleDialogReturnFocus.current = trigger
      setRoleDialog({ action: 'addSupplier', role, trigger })
      return
    }
    // T-003-F401: C-11 (dato de referencia) llega con T-003-F402
    assignRole(role, trigger)
  }
  const onEditReferencePay = (trigger: HTMLButtonElement) => {
    const initial =
      party.roles.find(({ role }) => role === 'employee')?.reference_pay ?? null
    referenceDialogReturnFocus.current = trigger
    setReferenceDialog({ mode: 'edit', initial, trigger })
  }
  const requestRoleRemoval = (role: PartyRole, trigger: HTMLButtonElement) => {
    roleDialogReturnFocus.current = trigger
    setRoleDialog({ action: 'remove', role, trigger })
  }
  const runArchiveAction = (action: 'archive' | 'restore') => {
    const mutation = action === 'archive' ? archiveMutation : restoreMutation
    mutation.mutate(undefined, {
      onSuccess: (updated) => {
        setDeniedArchiveAction(null)
        if (action === 'archive') {
          toast(
            `Archivaste a «${updated.name}». Aparece en la agenda con «Incluir archivados».`,
          )
        } else {
          toast(`Restauraste a «${updated.name}».`)
        }
      },
      onError: (error) => {
        if (error.code === 'forbidden') {
          setDeniedArchiveAction(action)
        } else if (error.code !== 'not_found') {
          const message = messageForError(
            error,
            action === 'archive' ? 'partyArchive' : 'partyRestore',
          )
          toast(
            message.title,
            message.description
              ? { description: message.description }
              : undefined,
          )
        }
      },
    })
  }
  const visibleRoles = party.roles
    .filter(({ role }) => abilities.canSee(role))
    .map(({ role }) => role)
  const archiveAllowed = canArchiveOrRestore(abilities, visibleRoles)
  const supplierBlocked = visibleRoles.includes('supplier') && !archiveAllowed
  const roleHint = soleRoleHint(abilities, visibleRoles)
  const soleRoleGuidance =
    roleHint === 'archive'
      ? 'Para darlo de baja, archivalo.'
      : roleHint === 'archiveOrAsk'
        ? 'Para darlo de baja, archivalo; si no te deja, pedíselo a un administrador.'
        : roleHint === 'ask'
          ? 'Para darlo de baja, pedíselo a un administrador.'
          : null
  return (
    <>
      <PartyDetails
        party={party}
        headingRef={headingRef}
        roleLabels={
          Object.fromEntries(
            Object.entries(roleLabels).map(([role, values]) => [
              role,
              values.singular,
            ]),
          ) as Record<PartyRole, string>
        }
        canEditContact={canEditContact(
          abilities,
          party.roles.map(({ role }) => role),
        )}
        canSee={abilities.canSee}
        canManageEmployee={abilities.canManage('employee')}
        removable={removableRoles(
          abilities,
          party.roles
            .filter(({ role }) => abilities.canSee(role))
            .map(({ role }) => role),
        )}
        soleRoleGuidance={soleRoleGuidance}
        addable={addableRoles(
          abilities,
          party.roles
            .filter(({ role }) => abilities.canSee(role))
            .map(({ role }) => role),
        )}
        blocked={writePending}
        roleHeadingRef={roleHeadingRef}
        addRoleRef={addRoleRef}
        removeRoleRefs={removeRoleRefs}
        pendingRoleAction={
          assignMutation.isPending && assignMutation.variables
            ? { action: 'add', role: assignMutation.variables.role }
            : removeMutation.isPending && removeMutation.variables
              ? { action: 'remove', role: removeMutation.variables.role }
              : null
        }
        onRemoveRole={requestRoleRemoval}
        onAddRole={onAdd}
        archiveAllowed={archiveAllowed}
        supplierBlocked={supplierBlocked}
        deniedArchiveAction={deniedArchiveAction}
        archivePending={archiveMutation.isPending}
        restorePending={restoreMutation.isPending}
        archiveButtonRef={archiveButtonRef}
        restoreButtonRef={restoreButtonRef}
        deniedActionRef={deniedActionRef}
        onArchive={() => runArchiveAction('archive')}
        onRestore={() => runArchiveAction('restore')}
        onEditReferencePay={onEditReferencePay}
      />
      {canSeeProjects && visibleRoles.includes('customer') && (
        <PartyProjects partyId={party.id} canCreate={!party.archived} />
      )}
      <ReferencePayDialog
        open={referenceDialog !== null && abilities.canManage('employee')}
        mode={referenceDialog?.mode ?? 'edit'}
        initial={referenceDialog?.initial ?? null}
        baseCurrency={session?.tenant.base_currency ?? 'ARS'}
        pending={assignMutation.isPending}
        generalError={null}
        amountError={referencePayAmountError}
        returnFocusRef={referenceDialogReturnFocus}
        onOpenChange={(open) => {
          if (!open && !assignMutation.isPending) {
            setReferenceDialog(null)
            setReferencePayAmountError(null)
          }
        }}
        onSubmit={(value) => {
          if (!referenceDialog) return
          setReferencePayAmountError(null)
          assignMutation.mutate(
            {
              role: 'employee',
              body:
                referenceDialog.mode === 'assign'
                  ? value
                    ? { reference_pay: value }
                    : {}
                  : { reference_pay: value },
            },
            {
              onSuccess: (updated) => {
                if (referenceDialog.mode === 'assign') {
                  toast(`«${updated.name}» ahora también es empleado.`)
                  focusAfterRoleChange.current = {
                    action: 'add',
                    role: 'employee',
                    oldRoles: party.roles.map(({ role }) => role),
                  }
                } else {
                  toast(
                    value
                      ? `Actualizaste el dato de referencia de «${updated.name}».`
                      : `Borraste el dato de referencia de «${updated.name}».`,
                  )
                }
                setReferenceDialog(null)
              },
              onError: (error) => {
                if (error.code === 'validation_failed') {
                  const amountError = error.fieldErrors.find(
                    ({ field }) =>
                      field === 'reference_pay.amount.amount_cents',
                  )
                  if (amountError) {
                    setReferencePayAmountError(
                      fieldErrorMessage(
                        amountError.field,
                        amountError.code,
                        'referencePay',
                      ),
                    )
                    return
                  }
                }
                if (error.code !== 'not_found') {
                  const message = messageForError(error, 'partyRole')
                  toast(
                    message.title,
                    message.description
                      ? { description: message.description }
                      : undefined,
                  )
                }
                if (error.code !== 'not_found') {
                  focusAfterRoleError.current = {
                    role: 'employee',
                    trigger: referenceDialog.trigger,
                    oldRoles: party.roles.map(({ role }) => role),
                  }
                  setFocusAfterRoleErrorVersion((version) => version + 1)
                }
              },
            },
          )
        }}
      />
      <ConfirmDialog
        open={roleDialog !== null}
        onOpenChange={(open) => {
          if (!open) setRoleDialog(null)
        }}
        title={
          roleDialog?.action === 'addSupplier'
            ? `¿Sumar a «${party.name}» como proveedor?`
            : roleDialog
              ? `¿Quitarle el rol de ${roleLabels[roleDialog.role].lower} a «${party.name}»?`
              : ''
        }
        description={
          roleDialog?.action === 'addSupplier'
            ? 'Después, solo un administrador puede quitarle ese rol.'
            : 'Conserva su historia: si se lo volvés a asignar, la recupera.'
        }
        confirmLabel={
          roleDialog?.action === 'addSupplier'
            ? 'Sumar proveedor'
            : 'Quitar rol'
        }
        pendingLabel={
          roleDialog?.action === 'addSupplier' ? 'Agregando…' : 'Quitando…'
        }
        pending={false}
        returnFocusRef={roleDialogReturnFocus}
        onConfirm={() => {
          const selected = roleDialog
          if (!selected) return
          setRoleDialog(null)
          if (selected.action === 'remove')
            removeRole(selected.role, selected.trigger)
          else assignRole(selected.role, selected.trigger)
        }}
      />
    </>
  )
}

function PartyDetails({
  party,
  headingRef,
  roleLabels,
  canEditContact,
  canSee,
  canManageEmployee,
  removable,
  soleRoleGuidance,
  addable,
  blocked,
  roleHeadingRef,
  addRoleRef,
  removeRoleRefs,
  pendingRoleAction,
  onRemoveRole,
  onAddRole,
  onEditReferencePay,
  archiveAllowed,
  supplierBlocked,
  deniedArchiveAction,
  archivePending,
  restorePending,
  archiveButtonRef,
  restoreButtonRef,
  deniedActionRef,
  onArchive,
  onRestore,
}: {
  party: Party
  headingRef: React.RefObject<HTMLHeadingElement | null>
  roleLabels: Partial<Record<PartyRole, string>>
  canEditContact: boolean
  canSee: (role: PartyRole) => boolean
  canManageEmployee: boolean
  removable: PartyRole[]
  soleRoleGuidance: string | null
  addable: PartyRole[]
  blocked: boolean
  roleHeadingRef: React.RefObject<HTMLHeadingElement | null>
  addRoleRef: React.RefObject<HTMLButtonElement | null>
  removeRoleRefs: React.RefObject<Map<PartyRole, HTMLButtonElement>>
  pendingRoleAction: {
    action: 'add' | 'remove' | 'referencePay'
    role: PartyRole
  } | null
  onRemoveRole: (role: PartyRole, trigger: HTMLButtonElement) => void
  onAddRole: (role: PartyRole, trigger: HTMLButtonElement) => void
  onEditReferencePay: (trigger: HTMLButtonElement) => void
  archiveAllowed: boolean
  supplierBlocked: boolean
  deniedArchiveAction: 'archive' | 'restore' | null
  archivePending: boolean
  restorePending: boolean
  archiveButtonRef: React.RefObject<HTMLButtonElement | null>
  restoreButtonRef: React.RefObject<HTMLButtonElement | null>
  deniedActionRef: React.RefObject<HTMLDivElement | null>
  onArchive: () => void
  onRestore: () => void
}) {
  const visibleRoles = party.roles
    .filter((assignment) => canSee(assignment.role))
    .map((assignment) => roleLabels[assignment.role])
    .filter(Boolean)
  const employeeReference = canManageEmployee
    ? party.roles.find(({ role }) => role === 'employee')?.reference_pay
    : null
  const employeeReferencePay = employeeReference
    ? `${formatMoney(
        employeeReference.amount.amount_cents,
        employeeReference.amount.currency,
      )} ${payPeriodLabels[employeeReference.period].per}`
    : null
  return (
    <>
      <PageHeader
        title={party.name}
        titleRef={headingRef}
        back={{ to: '/parties', label: '← Agenda' }}
        actions={
          canEditContact ? (
            <Link
              className="inline-flex min-h-11 items-center rounded-md border px-4 text-primary underline"
              to={`/parties/${party.id}/edit`}
              aria-disabled={blocked || undefined}
              tabIndex={blocked ? -1 : undefined}
              onClick={(event) => {
                if (blocked) event.preventDefault()
              }}
            >
              Editar
            </Link>
          ) : undefined
        }
      />
      <p className="mb-6 min-w-0 text-muted-foreground [overflow-wrap:anywhere]">
        {partyKindLabels[party.kind]}
        {visibleRoles.length ? ` · ${visibleRoles.join(' · ')}` : ''}
      </p>
      {party.archived && (
        <FormAlert
          variant="warning"
          announce={false}
          title="Está archivado"
          description="No aparece en la agenda ni se ofrece para operaciones nuevas. Podés editarlo y cambiar sus roles."
          {...(deniedArchiveAction === 'restore'
            ? {}
            : archiveAllowed
              ? {
                  action: {
                    label: restorePending ? 'Restaurando…' : 'Restaurar',
                    onClick: onRestore,
                    ariaDisabled: blocked,
                  },
                  actionRef: restoreButtonRef,
                }
              : {})}
        />
      )}
      {party.archived && supplierBlocked && !deniedArchiveAction && (
        <p className="mb-4 text-sm text-muted-foreground">
          Solo un administrador puede restaurar a un proveedor.
        </p>
      )}
      {party.phones.length > 0 && (
        <section
          aria-labelledby="party-phones-heading"
          className="mb-6 space-y-3"
        >
          <h2 id="party-phones-heading" className="text-lg font-semibold">
            Teléfonos
          </h2>
          <ul className="space-y-4">
            {party.phones.map((phone, index) => (
              <li
                key={`${phone.number}-${index}`}
                className="min-w-0 space-y-2 [overflow-wrap:anywhere] rounded-md border p-4"
              >
                <p className="text-sm text-muted-foreground">
                  {[phone.label, index === 0 ? 'Principal' : null]
                    .filter(Boolean)
                    .join(' · ')}
                </p>
                <PhoneActions
                  subject={party.name}
                  accessibleName={phone.number}
                  phone={{ ...phone, label: null }}
                  showWhatsAppHint={canEditContact}
                  showUnavailable
                />
              </li>
            ))}
          </ul>
        </section>
      )}
      <section aria-labelledby="party-data-heading" className="mb-6 space-y-3">
        <h2 id="party-data-heading" className="text-lg font-semibold">
          Datos
        </h2>
        {(party.tax_id || party.email || party.address || party.notes) && (
          <dl className="grid min-w-0 gap-3 sm:grid-cols-[max-content_1fr]">
            {party.tax_id &&
              (() => {
                const tax = formatTaxId(party.tax_id)
                return <PartyDatum label={tax.label} value={tax.text} />
              })()}
            {party.email && <PartyDatum label="Email" value={party.email} />}
            {party.address && (
              <PartyDatum label="Dirección" value={party.address} />
            )}
            {party.notes && (
              <PartyDatum label="Notas" value={party.notes} multiline />
            )}
          </dl>
        )}
      </section>
      <PartyRoleList
        roles={party.roles.filter((assignment) => canSee(assignment.role))}
        labels={roleLabels as Record<PartyRole, string>}
        employeeReferencePay={employeeReferencePay}
        canEditReferencePay={canManageEmployee}
        removable={removable}
        soleRoleGuidance={soleRoleGuidance}
        addable={addable}
        pending={pendingRoleAction}
        blocked={blocked}
        headingRef={roleHeadingRef}
        addRef={addRoleRef}
        removeRefs={(role) => (element) => {
          if (element) removeRoleRefs.current.set(role, element)
          else removeRoleRefs.current.delete(role)
        }}
        onRemove={onRemoveRole}
        onAdd={onAddRole}
        onEditReferencePay={onEditReferencePay}
      />
      {!party.archived && (
        <div className="mt-6">
          {deniedArchiveAction === 'archive' ? (
            <div ref={deniedActionRef} tabIndex={-1} className="outline-none">
              <FormAlert
                variant="warning"
                title="No podés archivar a esta persona o empresa."
                description="Para darlo de baja, pedíselo a un administrador."
              />
            </div>
          ) : archiveAllowed ? (
            <Button
              ref={archiveButtonRef}
              type="button"
              variant="outline"
              className="min-h-11"
              aria-disabled={blocked || undefined}
              onClick={() => {
                if (!blocked) onArchive()
              }}
            >
              {archivePending ? 'Archivando…' : 'Archivar'}
            </Button>
          ) : supplierBlocked ? (
            <p className="text-sm text-muted-foreground">
              Solo un administrador puede archivar a un proveedor.
            </p>
          ) : null}
        </div>
      )}
      {deniedArchiveAction === 'restore' && (
        <div ref={deniedActionRef} tabIndex={-1} className="mt-6 outline-none">
          <FormAlert
            variant="warning"
            title="No podés restaurar a esta persona o empresa."
            description="Pedíselo a un administrador."
          />
        </div>
      )}
    </>
  )
}

function PartyDatum({
  label,
  value,
  multiline = false,
}: {
  label: string
  value: string
  multiline?: boolean
}) {
  return (
    <div className="grid min-w-0 gap-1 sm:grid-cols-subgrid">
      <dt className="font-medium">{label}</dt>
      <dd
        className={`min-w-0 break-words [overflow-wrap:anywhere] ${multiline ? 'whitespace-pre-wrap' : ''}`}
      >
        {value}
      </dd>
    </div>
  )
}
