import type { Blocker } from 'react-router'
import { ConfirmDialog } from '@/components/ConfirmDialog'

// T-002-F402 (002/BR-F13): the prompt of S-16 and S-17 when leaving with changes (the texts of S-11 of 001).
export function LeaveWithoutSavingDialog({ blocker }: { blocker: Blocker }) {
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
