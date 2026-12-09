import { useEffect } from 'react'
import { useForm, useWatch } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import type { Currency, ReferencePay } from '@/api/types'
import type { UserMessage } from '@/api/errorMessages'
import { FormAlert } from '@/components/FormAlert'
import { FormDialog } from '@/components/FormDialog'
import { FieldError } from '@/components/ui/field'
import { formatMoneyInput } from '@/lib/money'
import {
  referencePaySchema,
  toReferencePay,
  type ReferencePayFormValues,
} from '../schemas'
import { ReferencePayFields } from './ReferencePayFields'

export interface ReferencePayDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  mode: 'assign' | 'edit'
  initial: ReferencePay | null
  baseCurrency: Currency
  pending: boolean
  generalError: UserMessage | null
  amountError?: string | null
  onSubmit: (value: ReferencePay | null) => void
  returnFocusRef?: React.RefObject<HTMLElement | null>
}

function formValues(
  initial: ReferencePay | null,
  currency: Currency,
): ReferencePayFormValues {
  return {
    amount: {
      amount_cents: initial
        ? formatMoneyInput(initial.amount.amount_cents)
        : '',
      currency: initial?.amount.currency ?? currency,
    },
    period: initial?.period ?? '',
  }
}

// T-003-F402 (003/BR-F9, §16.3): C-11 keeps assignment separate from editing the pay value.
export function ReferencePayDialog({
  open,
  onOpenChange,
  mode,
  initial,
  baseCurrency,
  pending,
  generalError,
  amountError,
  onSubmit,
  returnFocusRef,
}: ReferencePayDialogProps) {
  const form = useForm<ReferencePayFormValues>({
    resolver: zodResolver(referencePaySchema()),
    mode: 'onSubmit',
    reValidateMode: 'onChange',
    defaultValues: formValues(initial, baseCurrency),
  })
  const {
    control,
    handleSubmit,
    register,
    setValue,
    formState: { errors },
  } = form
  const amountRegistration = register('amount.amount_cents')
  const values = useWatch({ control })

  useEffect(() => {
    if (open) form.reset(formValues(initial, baseCurrency))
  }, [baseCurrency, form, initial, open])

  useEffect(() => {
    if (amountError) form.setFocus('amount.amount_cents')
  }, [amountError, form])

  const title =
    mode === 'assign'
      ? 'Agregar como empleado'
      : initial
        ? 'Cambiar dato de referencia'
        : 'Cargar dato de referencia'
  const submitLabel =
    mode === 'assign' ? 'Agregar como empleado' : 'Guardar dato de referencia'

  return (
    <FormDialog
      open={open}
      onOpenChange={onOpenChange}
      title={title}
      description={
        mode === 'assign' ? 'El dato de referencia es opcional.' : undefined
      }
      submitLabel={submitLabel}
      pendingLabel={mode === 'assign' ? 'Agregando…' : 'Guardando…'}
      pending={pending}
      onSubmit={handleSubmit((submitted) =>
        onSubmit(toReferencePay(submitted)),
      )}
      returnFocusRef={returnFocusRef}
    >
      {generalError && (
        <FormAlert
          variant="error"
          title={generalError.title}
          description={generalError.description}
        />
      )}
      <ReferencePayFields
        idPrefix="reference-pay-dialog"
        amountRef={amountRegistration.ref}
        amount={values.amount?.amount_cents ?? ''}
        currency={values.amount?.currency ?? baseCurrency}
        period={values.period ?? ''}
        baseCurrency={baseCurrency}
        disabled={pending}
        onAmountChange={(value) =>
          setValue('amount.amount_cents', value, { shouldDirty: true })
        }
        onCurrencyChange={(value) =>
          setValue('amount.currency', value, { shouldDirty: true })
        }
        onPeriodChange={(value) =>
          setValue('period', value, { shouldDirty: true })
        }
      />
      {(errors.amount?.amount_cents || amountError) && (
        <FieldError>
          {errors.amount?.amount_cents?.message ?? amountError}
        </FieldError>
      )}
      {errors.period && <FieldError>{errors.period.message}</FieldError>}
      {mode === 'edit' && initial && (
        <button
          type="button"
          className="inline-flex min-h-11 items-center rounded-md px-3 text-destructive underline"
          aria-disabled={pending}
          onClick={() => {
            if (!pending) onSubmit(null)
          }}
        >
          Borrar dato de referencia
        </button>
      )}
    </FormDialog>
  )
}
