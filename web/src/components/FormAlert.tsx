import { Button } from './ui/button'
export interface FormAlertProps {
  id?: string
  variant: 'error' | 'warning' | 'info' | 'success'
  title: string
  description?: string
  requestId?: string | null
  announce?: boolean
  action?: {
    label: string
    onClick: () => void
    disabled?: boolean
    // For a button that waits while it keeps the focus: `disabled` would take it away (002/DD-F17).
    ariaDisabled?: boolean
    // The id of the text that says why it waits.
    describedBy?: string
  }
  // The button of `action`, to move the focus to it.
  actionRef?: React.Ref<HTMLButtonElement>
  secondaryAction?: { label: string; onClick: () => void; disabled?: boolean }
  // Further outline buttons after `secondaryAction`, in order.
  moreActions?: ReadonlyArray<{ label: string; onClick: () => void }>
}
const tones = {
  error: 'border-destructive text-destructive',
  warning: 'border-warning bg-warning-muted text-warning',
  info: 'border-primary bg-accent text-accent-foreground',
  success: 'border-success bg-success-muted text-success',
}
export function FormAlert({
  id,
  variant,
  title,
  description,
  requestId,
  announce = true,
  action,
  actionRef,
  secondaryAction,
  moreActions,
}: FormAlertProps) {
  return (
    <div
      id={id}
      role={announce ? (variant === 'error' ? 'alert' : 'status') : undefined}
      className={`min-w-0 space-y-2 rounded-lg border p-4 [overflow-wrap:anywhere] ${tones[variant]}`}
    >
      <p className="font-semibold">{title}</p>
      {description && <p>{description}</p>}
      {requestId && <p className="break-all text-sm">Código: {requestId}</p>}
      {(action || secondaryAction || moreActions?.length) && (
        <div className="flex flex-wrap gap-2">
          {action && (
            <Button
              ref={actionRef}
              type="button"
              className="h-11"
              onClick={action.onClick}
              disabled={action.disabled}
              aria-disabled={action.ariaDisabled || undefined}
              aria-describedby={action.describedBy}
            >
              {action.label}
            </Button>
          )}
          {secondaryAction && (
            <Button
              type="button"
              variant="outline"
              className="h-11"
              onClick={secondaryAction.onClick}
              disabled={secondaryAction.disabled}
            >
              {secondaryAction.label}
            </Button>
          )}
          {moreActions?.map((more) => (
            <Button
              key={more.label}
              type="button"
              variant="outline"
              className="h-11"
              onClick={more.onClick}
            >
              {more.label}
            </Button>
          ))}
        </div>
      )}
    </div>
  )
}
