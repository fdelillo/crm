import { useEffect, useRef } from 'react'
import { Link } from 'react-router'
import type { PartyRole, PossibleDuplicate } from '@/api/types'
import { FormAlert } from '@/components/FormAlert'
import { LiveRegion } from '@/components/LiveRegion'
import { Button } from '@/components/ui/button'
import type { UserMessage } from '@/api/errorMessages'
import { describeMatch } from '../labels'

export type PossibleDuplicatesNoticeState =
  | { status: 'hidden' }
  | {
      status: 'error'
      message: UserMessage
      retrying: boolean
      onRetry: () => void
    }
  | {
      status: 'matches'
      matches: readonly PossibleDuplicate[]
      hiddenCount: number
      refreshing: boolean
      announcement: string
    }

export interface PossibleDuplicatesNoticeProps {
  state: PossibleDuplicatesNoticeState
  roleLabels: Record<PartyRole, string>
  headingRef: React.Ref<HTMLHeadingElement>
  canRestore?: (match: PossibleDuplicate) => boolean
  restoreDeniedIds?: ReadonlySet<string>
  restoreDeniedFocusId?: string | null
  onRestore?: (match: PossibleDuplicate, trigger: HTMLButtonElement) => void
}

// T-003-F301 (003/C-06, BR-F11, BR-F12, INV-F7, INV-F10): render only what the contract makes visible.
export function PossibleDuplicatesNotice({
  state,
  roleLabels,
  headingRef,
  canRestore,
  restoreDeniedIds,
  restoreDeniedFocusId,
  onRestore,
}: PossibleDuplicatesNoticeProps) {
  const deniedNoticeRef = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (restoreDeniedFocusId) deniedNoticeRef.current?.focus()
  }, [restoreDeniedFocusId])
  if (state.status === 'hidden') return null
  if (state.status === 'error')
    return (
      <FormAlert
        variant="error"
        title="No pudimos comprobar si ya está en la agenda."
        description={state.message.description}
        requestId={state.message.requestId}
        action={{
          label: 'Reintentar',
          onClick: state.onRetry,
          disabled: state.retrying,
        }}
      />
    )

  const visibleCount = state.matches.length
  return (
    <>
      <LiveRegion>{state.announcement || null}</LiveRegion>
      {visibleCount === 0 && state.hiddenCount === 0 ? null : (
        <section
          aria-labelledby="possible-duplicates-heading"
          aria-busy={state.refreshing || undefined}
          className="space-y-3 rounded-lg border p-4"
        >
          <h2
            id="possible-duplicates-heading"
            ref={headingRef}
            tabIndex={-1}
            className="font-semibold"
          >
            Posibles duplicados
          </h2>
          <p>
            Ya hay datos iguales en tu agenda. Revisalos antes de guardar; podés
            guardar igual.
          </p>
          <ul className="space-y-3">
            {state.matches.map(({ party, matched_on }) => (
              <li key={party.id} className="rounded-md border p-3">
                <p className="font-medium">
                  {party.name}
                  {party.archived && <span className="ml-2">Archivado</span>}
                </p>
                <p className="text-sm text-muted-foreground">
                  {party.roles.map((role) => roleLabels[role]).join(' · ')} ·{' '}
                  {describeMatch(matched_on)}
                </p>
                {party.primary_phone ? (
                  <p className="text-sm">{party.primary_phone.number}</p>
                ) : party.email ? (
                  <p className="break-all text-sm">{party.email}</p>
                ) : null}
                {party.archived && restoreDeniedIds?.has(party.id) ? (
                  <div
                    ref={
                      party.id === restoreDeniedFocusId
                        ? deniedNoticeRef
                        : undefined
                    }
                    tabIndex={-1}
                    className="mt-2 outline-none"
                  >
                    <FormAlert
                      variant="warning"
                      title="No podés restaurar a esta persona o empresa."
                      description="Pedíselo a un administrador."
                    />
                  </div>
                ) : party.archived && canRestore?.({ party, matched_on }) ? (
                  <Button
                    type="button"
                    className="mt-2 min-h-11"
                    onClick={(event) =>
                      onRestore?.({ party, matched_on }, event.currentTarget)
                    }
                  >
                    Restaurar y abrir
                  </Button>
                ) : null}
                <Link
                  className="mt-2 inline-flex min-h-11 items-center text-primary underline"
                  to={`/parties/${party.id}`}
                >
                  Ver ficha
                </Link>
              </li>
            ))}
          </ul>
          {state.hiddenCount > 0 && (
            <p>
              Además, hay {state.hiddenCount}{' '}
              {state.hiddenCount === 1 ? 'coincidencia' : 'coincidencias'} con
              alguien que no ves en tu agenda. Si creés que es la misma persona
              o empresa, consultá con un administrador.
            </p>
          )}
        </section>
      )}
    </>
  )
}
