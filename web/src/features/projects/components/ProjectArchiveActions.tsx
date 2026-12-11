import { useId } from 'react'
import { Link } from 'react-router'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { FormAlert } from '@/components/FormAlert'
import { Button } from '@/components/ui/button'
import type { ArchiveFailure } from '../useProjectArchive'
import type { ProjectLabels } from '../labels'

// T-004-F501 (004/C-25, US-7): the presentation of archiving and restoring. No network and no state of
// its own: the screen hands in what the confirmed Project says and what is happening.

// Another write of the project is on its way (INV-F4): the control stays where it is, waiting, so the
// focus that rests on it is not lost (INV-F9).
interface Waiting {
  waiting: boolean
  waitingReason?: string | undefined
}

export function ProjectArchiveTrigger({
  buttonRef,
  waiting,
  waitingReason,
  onAsk,
}: Waiting & {
  buttonRef: React.Ref<HTMLButtonElement>
  onAsk: () => void
}) {
  return (
    <div className="mt-8">
      <Button
        ref={buttonRef}
        type="button"
        variant="outline"
        className="min-h-11"
        aria-disabled={waiting || undefined}
        aria-describedby={waiting ? waitingReason : undefined}
        onClick={() => {
          if (!waiting) onAsk()
        }}
      >
        Archivar
      </Button>
    </div>
  )
}

export function ProjectArchiveDialog({
  open,
  pending,
  labels,
  returnFocusRef,
  onOpenChange,
  onConfirm,
}: {
  open: boolean
  pending: boolean
  labels: ProjectLabels
  returnFocusRef: React.RefObject<HTMLElement | null>
  onOpenChange: (open: boolean) => void
  onConfirm: () => void
}) {
  return (
    <ConfirmDialog
      open={open}
      onOpenChange={onOpenChange}
      title={labels.archiveTitle}
      description={labels.archiveDescription}
      confirmLabel="Archivar"
      pendingLabel="Archivando…"
      pending={pending}
      returnFocusRef={returnFocusRef}
      onConfirm={onConfirm}
    />
  )
}

// "Archivado: solo consulta…" with the way back. A customer that is known to be inactive is explained
// next to the button, never worked around: the server decides the restore.
export function ProjectArchivedNotice({
  noticeRef,
  buttonRef,
  labels,
  restoring,
  customerId,
  customerInactive,
  restoreOffered,
  waiting,
  waitingReason,
  onRestore,
}: Waiting & {
  noticeRef: React.Ref<HTMLDivElement>
  buttonRef: React.Ref<HTMLButtonElement>
  labels: ProjectLabels
  restoring: boolean
  customerId: string
  // Why the customer is known to be inactive, if so; "Restaurar" is offered all the same (004/ui.md §14.7).
  customerInactive: 'archived' | 'role' | null
  // False after the server refused a restore (403): the action is not offered again.
  restoreOffered: boolean
  onRestore: () => void
}) {
  const explanationId = useId()
  const explanation =
    customerInactive === 'archived'
      ? labels.restoreNeedsCustomer
      : labels.restoreNeedsCustomerRole
  const describedBy =
    [
      customerInactive ? explanationId : null,
      waiting && waitingReason ? waitingReason : null,
    ]
      .filter(Boolean)
      .join(' ') || undefined
  return (
    <div ref={noticeRef} tabIndex={-1} className="mb-4 space-y-3 outline-none">
      <FormAlert
        variant="warning"
        announce={false}
        title={labels.archivedNotice}
        {...(restoreOffered
          ? {
              action: {
                label: restoring ? 'Restaurando…' : 'Restaurar',
                ariaDisabled: restoring || waiting,
                ...(describedBy ? { describedBy } : {}),
                onClick: () => {
                  if (!restoring && !waiting) onRestore()
                },
              },
              actionRef: buttonRef,
            }
          : {})}
      />
      {customerInactive && (
        <p className="flex flex-wrap items-center gap-x-3">
          <span id={explanationId}>{explanation}</span>
          <Link
            className="inline-flex min-h-11 items-center text-primary underline"
            to={`/parties/${customerId}`}
          >
            Ver en Agenda
          </Link>
        </p>
      )}
    </div>
  )
}

// What a refused or lost command says. A refusal that is not a permission one takes no focus: the focus
// stays where the command started (INV-F9).
export function ProjectArchiveFailure({
  noticeRef,
  failure,
  rereading,
  onRefresh,
}: {
  noticeRef: React.Ref<HTMLDivElement>
  failure: ArchiveFailure
  rereading: boolean
  onRefresh: () => void
}) {
  return (
    <div ref={noticeRef} tabIndex={-1} className="mb-4 outline-none">
      <FormAlert
        variant="error"
        title={failure.message.title}
        {...(failure.message.description
          ? { description: failure.message.description }
          : {})}
        {...(failure.message.requestId
          ? { requestId: failure.message.requestId }
          : {})}
        {...(failure.denied
          ? {}
          : {
              action: {
                label: 'Actualizar datos',
                ariaDisabled: rereading,
                onClick: onRefresh,
              },
            })}
      />
    </div>
  )
}
