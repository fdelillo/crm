import { useEffect, useRef } from 'react'
import { Link, useLocation, useParams } from 'react-router'
import type { Party, PartyRole } from '@/api/types'
import { isApiError } from '@/api/errors'
import { messageForError } from '@/api/errorMessages'
import { ErrorState } from '@/components/ErrorState'
import { PageHeader } from '@/components/PageHeader'
import { Skeleton } from '@/components/ui/skeleton'
import { useCan, useSession } from '@/features/auth/session'
import { ForbiddenState } from '@/components/ForbiddenState'
import { useDocumentTitle } from '@/lib/useDocumentTitle'
import { formatTaxId } from './taxId'
import { useTerminology } from '@/api/labels'
import { useParty } from './api'
import { usePartyAbilities } from './abilities'
import { partyKindLabels, partyRoleLabels, payPeriodLabels } from './labels'
import { formatMoney } from '@/lib/money'

// T-003-F203 (003/FR-001, FR-007, BR-F10, BR-F23): the card presents saved contact data and safe call actions.
export function PartyPage() {
  const { partyId = '' } = useParams()
  const location = useLocation()
  const { data: session } = useSession()
  const canUseParties = useCan('customers.manage')
  const terminology = useTerminology()
  const partyFromCreate =
    typeof location.state === 'object' &&
    location.state !== null &&
    'party' in location.state &&
    typeof location.state.party === 'object' &&
    location.state.party !== null &&
    'id' in location.state.party &&
    location.state.party.id === partyId
      ? (location.state.party as Party)
      : undefined
  const query = useParty(partyId, partyFromCreate, canUseParties)
  const headingRef = useRef<HTMLHeadingElement>(null)
  const abilities = usePartyAbilities()
  const roleLabels = partyRoleLabels(terminology)
  const party = query.data
  useDocumentTitle(
    party && session ? `${party.name} · ${session.tenant.name}` : 'Ficha',
  )

  useEffect(() => {
    if (party) headingRef.current?.focus()
  }, [party])

  if (!session) {
    return (
      <section
        aria-label="Cargando los datos"
        aria-busy="true"
        className="mt-4"
      >
        <span className="sr-only">Cargando los datos</span>
      </section>
    )
  }

  if (session && !canUseParties) return <ForbiddenState />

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
  return (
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
      canEditContact={abilities.manageableRoles.some((role) =>
        party.roles.some((item) => item.role === role),
      )}
    />
  )
}

function PartyDetails({
  party,
  headingRef,
  roleLabels,
  canEditContact,
}: {
  party: Party
  headingRef: React.RefObject<HTMLHeadingElement | null>
  roleLabels: Partial<Record<PartyRole, string>>
  canEditContact: boolean
}) {
  const visibleRoles = party.roles
    .map((assignment) => roleLabels[assignment.role])
    .filter(Boolean)
  return (
    <>
      <PageHeader
        title={party.name}
        titleRef={headingRef}
        back={{ to: '/parties', label: '← Agenda' }}
      />
      <p className="mb-6 text-muted-foreground">
        {partyKindLabels[party.kind]}
        {visibleRoles.length ? ` · ${visibleRoles.join(' · ')}` : ''}
      </p>
      {party.archived && (
        <div
          role="status"
          className="mb-6 rounded-md border border-warning bg-warning-muted p-4"
        >
          Está archivado: no aparece en la agenda ni se ofrece para operaciones
          nuevas. Podés editarlo y cambiar sus roles.
        </div>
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
                className="min-w-0 space-y-2 overflow-wrap-anywhere rounded-md border p-4"
              >
                <p className="break-words">{phone.number}</p>
                <p className="text-sm text-muted-foreground">
                  {[phone.label, index === 0 ? 'Principal' : null]
                    .filter(Boolean)
                    .join(' · ')}
                </p>
                <div className="flex flex-wrap gap-2">
                  <a
                    className="inline-flex min-h-11 items-center rounded-md border px-3 text-primary underline"
                    href={`tel:${phone.number.replace(/[^+\d]/gu, '')}`}
                  >
                    Llamar al {phone.number}
                  </a>
                  {phone.whatsapp_number ? (
                    <a
                      className="inline-flex min-h-11 items-center rounded-md border px-3 text-primary underline"
                      href={`https://wa.me/${phone.whatsapp_number}`}
                      target="_blank"
                      rel="noopener noreferrer"
                    >
                      WhatsApp al {phone.number} (se abre en otra pestaña)
                    </a>
                  ) : (
                    <p className="text-sm">
                      WhatsApp no disponible para este número.
                      {canEditContact &&
                        ' Para WhatsApp, escribilo con el código de área y sin el 15, por ejemplo 11 4567-8901.'}
                    </p>
                  )}
                </div>
              </li>
            ))}
          </ul>
        </section>
      )}
      <section aria-labelledby="party-data-heading" className="mb-6 space-y-3">
        <h2 id="party-data-heading" className="text-lg font-semibold">
          Datos
        </h2>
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
      </section>
      <section aria-labelledby="party-roles-heading" className="space-y-3">
        <h2 id="party-roles-heading" className="text-lg font-semibold">
          Roles
        </h2>
        <ul className="space-y-2">
          {party.roles.map((assignment) => (
            <li key={assignment.role} className="rounded-md border p-3">
              <span>{roleLabels[assignment.role]}</span>
              {assignment.role === 'employee' && assignment.reference_pay && (
                <p className="mt-2 text-sm">
                  Dato de referencia:{' '}
                  {formatMoney(
                    assignment.reference_pay.amount.amount_cents,
                    assignment.reference_pay.amount.currency,
                  )}{' '}
                  {payPeriodLabels[assignment.reference_pay.period].per}
                </p>
              )}
            </li>
          ))}
        </ul>
      </section>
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
