import { LoaderCircle } from 'lucide-react'
import { Button } from '@/components/ui/button'

export interface SubmitButtonProps {
  pending: boolean
  children: React.ReactNode
  pendingLabel: string
  disabled?: boolean
  describedBy?: string
  variant?: 'default' | 'destructive'
  className?: string
  buttonRef?: React.Ref<HTMLButtonElement>
  ref?: React.Ref<HTMLButtonElement>
  id?: string
}

export function SubmitButton({
  pending,
  children,
  pendingLabel,
  disabled = false,
  describedBy,
  variant = 'default',
  className,
  buttonRef,
  ref,
  id,
}: SubmitButtonProps) {
  return (
    <Button
      ref={buttonRef ?? ref}
      id={id}
      type="submit"
      variant={variant}
      disabled={pending || disabled}
      aria-describedby={describedBy}
      className={className}
    >
      {pending && (
        <LoaderCircle
          aria-hidden="true"
          className="size-4 animate-spin motion-reduce:animate-none"
        />
      )}
      {pending ? pendingLabel : children}
    </Button>
  )
}
