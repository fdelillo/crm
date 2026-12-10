import { Link } from 'react-router'
import type { UserMessage } from '@/api/errorMessages'
import { FormAlert } from '@/components/FormAlert'
import { FormDialog } from '@/components/FormDialog'
import { Button } from '@/components/ui/button'
import { FieldLegend, FieldSet } from '@/components/ui/field'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Skeleton } from '@/components/ui/skeleton'

export interface StageOption {
  id: string
  label: string
  current: boolean
}

// T-004-F203 (004/C-21, §14.3): a network-free dialog to choose the stage of a project. The notice about
// closing sits inside it, before the only button that saves (P-F4 A); the container decides what to say.
export function ProjectStageDialog({
  open,
  title,
  options,
  selectedId,
  loading,
  loadError,
  blockedReason,
  retryLabel,
  onRetry,
  reopenNotice,
  reopenLink,
  closingNotice,
  generalError,
  pending,
  onSelect,
  onSubmit,
  onClose,
  returnFocusRef,
  radioGroupRef,
}: {
  open: boolean
  title: string
  options: readonly StageOption[]
  selectedId: string
  loading: boolean
  loadError: boolean
  // Why saving is not possible right now (list loading, failed or not confirmed, customer inactive).
  blockedReason: string | undefined
  // A retry for a list that failed or could not be confirmed.
  retryLabel: string | null
  onRetry: () => void
  reopenNotice: string | null
  reopenLink: { to: string; label: string } | null
  closingNotice: { title: string; description?: string } | null
  generalError: UserMessage | null
  pending: boolean
  onSelect: (id: string) => void
  onSubmit: () => void
  onClose: () => void
  returnFocusRef?: React.RefObject<HTMLElement | null>
  radioGroupRef?: React.Ref<HTMLDivElement>
}) {
  return (
    <FormDialog
      open={open}
      onOpenChange={(next) => {
        if (!next) onClose()
      }}
      title={title}
      submitLabel="Guardar"
      pendingLabel="Guardando…"
      pending={pending}
      {...(blockedReason ? { submitBlockedReason: blockedReason } : {})}
      {...(returnFocusRef ? { returnFocusRef } : {})}
      onSubmit={(event) => {
        event.preventDefault()
        onSubmit()
      }}
    >
      {loading && (
        <div className="space-y-2" aria-busy="true">
          <Skeleton className="h-11" />
          <Skeleton className="h-11" />
          <span className="sr-only">Cargando etapas</span>
        </div>
      )}
      {loadError && (
        <FormAlert
          variant="error"
          title="No pudimos cargar las etapas."
          action={{ label: 'Reintentar', onClick: onRetry }}
        />
      )}
      {!loading && !loadError && options.length > 0 && (
        <FieldSet>
          <FieldLegend>Etapa</FieldLegend>
          <RadioGroup
            ref={radioGroupRef}
            aria-label="Etapa"
            value={selectedId}
            disabled={pending}
            onValueChange={onSelect}
          >
            {options.map((option) => (
              <label
                key={option.id}
                htmlFor={`stage-option-${option.id}`}
                className="flex min-h-11 cursor-pointer items-center gap-3 rounded-md border px-3 py-2 [overflow-wrap:anywhere]"
              >
                <RadioGroupItem
                  id={`stage-option-${option.id}`}
                  value={option.id}
                />
                {option.label}
              </label>
            ))}
          </RadioGroup>
        </FieldSet>
      )}
      {!loading && !loadError && retryLabel && (
        <Button
          type="button"
          variant="outline"
          className="min-h-11"
          onClick={onRetry}
        >
          {retryLabel}
        </Button>
      )}
      {reopenNotice && <p>{reopenNotice}</p>}
      {reopenLink && (
        <Link
          to={reopenLink.to}
          className="inline-flex min-h-11 items-center text-primary underline"
        >
          {reopenLink.label}
        </Link>
      )}
      {closingNotice && (
        <FormAlert
          variant="info"
          title={closingNotice.title}
          {...(closingNotice.description
            ? { description: closingNotice.description }
            : {})}
        />
      )}
      {generalError && (
        <FormAlert
          variant="error"
          title={generalError.title}
          {...(generalError.description
            ? { description: generalError.description }
            : {})}
          {...(generalError.requestId
            ? { requestId: generalError.requestId }
            : {})}
        />
      )}
    </FormDialog>
  )
}
