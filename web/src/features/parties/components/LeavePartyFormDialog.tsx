import type { Blocker } from 'react-router'
import { ConfirmDialog } from '@/components/ConfirmDialog'

// T-003-F203 (003/INV-F9): preserve the create form when the user cancels leaving it.
export function LeavePartyFormDialog({ blocker }: { blocker: Blocker }) {
  return (
    <ConfirmDialog
      open={blocker.state === 'blocked'}
      onOpenChange={(open) => {
        if (!open && blocker.state === 'blocked') blocker.reset()
      }}
      title="Tenés cambios sin guardar. ¿Salir igual?"
      description="Si salís ahora, se pierden los cambios que todavía no se guardaron."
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
