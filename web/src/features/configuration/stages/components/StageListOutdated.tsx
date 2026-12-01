import { FormAlert } from '@/components/FormAlert'

// 002/§16.2, BR-F15: null when the list is confirmed. It blocks only the submit of "Nueva etapa" and
// of "Mover"; "Guardar etapa" is never blocked by it.
export interface StageListOutdated {
  // true: the last read failed or is paused (alert with "Reintentar" + the line "Primero tiene que…").
  // false: a read that has not failed yet is running (only the line "Esperá a que se actualice…").
  failed: boolean
  // "Reintentando…" and disabled (query.isFetching).
  retrying: boolean
  onRetry: () => void
}

export function listOutdatedReason(outdated: StageListOutdated) {
  return outdated.failed
    ? 'Primero tiene que actualizarse la lista de etapas.'
    : 'Esperá a que se actualice la lista de etapas.'
}

// The notice inside a dialog (N and the live region of the screen are outside the modal). The dialog
// keeps the `ref` to know whether the focus was on "Reintentar" when this went away.
export function StageListOutdatedAlert({
  outdated,
  description,
  ref,
}: {
  outdated: StageListOutdated
  description: string
  ref: React.Ref<HTMLDivElement>
}) {
  return (
    <div ref={ref}>
      <FormAlert
        variant="error"
        title="No pudimos actualizar las etapas."
        description={description}
        action={{
          label: outdated.retrying ? 'Reintentando…' : 'Reintentar',
          onClick: outdated.onRetry,
          disabled: outdated.retrying,
        }}
      />
    </div>
  )
}
