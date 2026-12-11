import type { Blocker } from 'react-router'
import { ConfirmDialog } from '@/components/ConfirmDialog'

// T-002-F402 (002/BR-F13), T-003-F203 (003/INV-F9): keep edits when leaving is canceled.
export function LeaveWithoutSavingDialog({
  blocker,
  title = 'Tenés cambios sin guardar. ¿Salir igual?',
  description = 'Si salís ahora, se pierden los cambios que todavía no se guardaron.',
}: {
  blocker: Blocker
  title?: string
  description?: string
}) {
  return (
    <ConfirmDialog
      open={blocker.state === 'blocked'}
      onOpenChange={(open) => {
        if (!open && blocker.state === 'blocked') blocker.reset()
      }}
      title={title}
      description={description}
      confirmLabel="Salir"
      pendingLabel="Saliendo…"
      cancelLabel="Quedarme"
      destructive
      pending={false}
      onConfirm={() => {
        if (blocker.state === 'blocked') blocker.proceed()
      }}
    />
  )
}
