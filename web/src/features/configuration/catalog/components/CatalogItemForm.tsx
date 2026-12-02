import { useEffect, useRef } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { Controller, useForm, useWatch } from 'react-hook-form'
import { applyServerFieldErrors, type UserMessage } from '@/api/errorMessages'
import type {
  CatalogUnit,
  Currency,
  FieldError as ApiFieldError,
} from '@/api/types'
import { FormAlert } from '@/components/FormAlert'
import { SubmitButton } from '@/components/SubmitButton'
import {
  Field,
  FieldDescription,
  FieldError,
  FieldLabel,
  FieldLegend,
  FieldSet,
} from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Textarea } from '@/components/ui/textarea'
import { catalogUnitLabels } from '../labels'
import {
  catalogItemFields,
  catalogItemSchema,
  catalogUnits,
  type CatalogItemFormValues,
} from '../schemas'

export type { CatalogItemFormValues }

export interface CatalogItemFormProps {
  // Starts the form. A new object (the page memoizes it) resets the form to it: S-17 after saving.
  defaultValues: CatalogItemFormValues
  submitLabel: string
  pending: boolean
  // Another write of the item is in flight (S-17 archiving or restoring): the submit button and "Reintentar"
  // are disabled, with their own text ("Guardando…" is only for this form's save). BR-F12.
  blocked?: boolean
  generalError: UserMessage | null
  onSubmit: (values: CatalogItemFormValues) => void
  // "Reintentar" of the general error: the page sends the last values again.
  onRetry?: () => void
  // The 422 of the last attempt: those that name a field of the form are shown there, the first gets the focus.
  fieldErrors?: readonly ApiFieldError[]
  // BR-F13: the page owns the guard for leaving, it only needs to know if there is something unsaved.
  onDirtyChange?: (dirty: boolean) => void
}

const optionCard =
  'flex min-h-11 cursor-pointer items-center gap-3 rounded-md border px-3 py-2'
const currencies: ReadonlyArray<{ code: Currency; label: string }> = [
  { code: 'ARS', label: 'Pesos (ARS)' },
  { code: 'USD', label: 'Dólares (USD)' },
]

// T-002-F402 (002/§14.5, §16.3, §17, BR-F9, BR-F10, BR-F12): the form of S-16 and S-17, one for both.
export function CatalogItemForm({
  defaultValues,
  submitLabel,
  pending,
  blocked = false,
  generalError,
  onSubmit,
  onRetry,
  fieldErrors,
  onDirtyChange,
}: CatalogItemFormProps) {
  const form = useForm<CatalogItemFormValues>({
    resolver: zodResolver(catalogItemSchema()),
    mode: 'onSubmit',
    reValidateMode: 'onChange',
    defaultValues,
  })
  const {
    register,
    control,
    handleSubmit,
    reset,
    setError,
    setFocus,
    clearErrors,
    formState: { errors, isDirty },
  } = form

  const started = useRef(defaultValues)
  useEffect(() => {
    if (started.current === defaultValues) return
    started.current = defaultValues
    reset(defaultValues)
  }, [defaultValues, reset])

  useEffect(() => {
    onDirtyChange?.(isDirty)
  }, [isDirty, onDirtyChange])

  useEffect(() => {
    if (!fieldErrors || fieldErrors.length === 0) return
    applyServerFieldErrors(
      setError,
      [...fieldErrors],
      catalogItemFields,
      'catalogItem',
    )
    const first = catalogItemFields.find((name) =>
      fieldErrors.some((error) => error.field === name),
    )
    if (first) setFocus(first)
  }, [fieldErrors, setError, setFocus])

  const unit = useWatch({ control, name: 'unit' })
  const nameError = errors.name ? 'catalog-item-name-error' : undefined
  const descriptionError = errors.description
    ? 'catalog-item-description-error'
    : undefined
  const labelError = errors.unit_label
    ? 'catalog-item-unit-label-error'
    : undefined
  const labelHelp = 'catalog-item-unit-label-help'
  const amountError = errors.reference_price?.amount_cents
    ? 'catalog-item-amount-error'
    : undefined
  const amountHelp = 'catalog-item-amount-help'
  const currencyError = errors.reference_price?.currency
    ? 'catalog-item-currency-error'
    : undefined
  const join = (...ids: Array<string | undefined>) =>
    ids.filter(Boolean).join(' ') || undefined

  return (
    <form
      aria-label="Ítem del catálogo"
      className="space-y-5"
      noValidate
      onSubmit={(event) => void handleSubmit(onSubmit)(event)}
    >
      <Field data-invalid={Boolean(errors.name)}>
        <FieldLabel htmlFor="catalog-item-name">
          Nombre<span aria-hidden="true"> *</span>
        </FieldLabel>
        <Input
          id="catalog-item-name"
          autoComplete="off"
          className="h-11"
          readOnly={pending}
          aria-required="true"
          aria-invalid={Boolean(errors.name)}
          aria-describedby={nameError}
          {...register('name', { onChange: () => clearErrors('name') })}
        />
        {errors.name && (
          <FieldError id={nameError}>{errors.name.message}</FieldError>
        )}
      </Field>
      <Field data-invalid={Boolean(errors.description)}>
        <FieldLabel htmlFor="catalog-item-description">Descripción</FieldLabel>
        <Textarea
          id="catalog-item-description"
          rows={3}
          readOnly={pending}
          aria-invalid={Boolean(errors.description)}
          aria-describedby={descriptionError}
          {...register('description', {
            onChange: () => clearErrors('description'),
          })}
        />
        {errors.description && (
          <FieldError id={descriptionError}>
            {errors.description.message}
          </FieldError>
        )}
      </Field>
      <Field data-invalid={Boolean(errors.unit)}>
        <FieldLabel id="catalog-item-unit-label">Unidad</FieldLabel>
        <Controller
          control={control}
          name="unit"
          render={({ field }) => (
            <RadioGroup
              aria-labelledby="catalog-item-unit-label"
              className="grid-cols-2"
              disabled={pending}
              value={field.value}
              onValueChange={(value) => field.onChange(value as CatalogUnit)}
            >
              {catalogUnits.map((option) => (
                <label
                  key={option}
                  htmlFor={`catalog-item-unit-${option}`}
                  className={optionCard}
                >
                  <RadioGroupItem
                    id={`catalog-item-unit-${option}`}
                    value={option}
                  />
                  <span>{catalogUnitLabels[option].option}</span>
                </label>
              ))}
            </RadioGroup>
          )}
        />
      </Field>
      {unit === 'other' && (
        <Field data-invalid={Boolean(errors.unit_label)}>
          <FieldLabel htmlFor="catalog-item-unit-label-input">
            Nombre de la unidad
          </FieldLabel>
          <Input
            id="catalog-item-unit-label-input"
            autoComplete="off"
            className="h-11"
            readOnly={pending}
            aria-invalid={Boolean(errors.unit_label)}
            aria-describedby={join(labelHelp, labelError)}
            {...register('unit_label', {
              onChange: () => clearErrors('unit_label'),
            })}
          />
          <FieldDescription id={labelHelp}>
            Por ejemplo «jornada». Hasta 20 caracteres.
          </FieldDescription>
          {errors.unit_label && (
            <FieldError id={labelError}>{errors.unit_label.message}</FieldError>
          )}
        </Field>
      )}
      <FieldSet>
        <FieldLegend>
          Precio de referencia{' '}
          <span className="font-normal text-muted-foreground">(opcional)</span>
        </FieldLegend>
        <Field data-invalid={Boolean(errors.reference_price?.amount_cents)}>
          <FieldLabel htmlFor="catalog-item-amount">Importe</FieldLabel>
          <Input
            id="catalog-item-amount"
            inputMode="decimal"
            autoComplete="off"
            className="h-11"
            readOnly={pending}
            aria-invalid={Boolean(errors.reference_price?.amount_cents)}
            aria-describedby={join(amountHelp, amountError)}
            {...register('reference_price.amount_cents', {
              onChange: () => clearErrors('reference_price.amount_cents'),
            })}
          />
          {errors.reference_price?.amount_cents && (
            <FieldError id={amountError}>
              {errors.reference_price.amount_cents.message}
            </FieldError>
          )}
        </Field>
        <Field data-invalid={Boolean(errors.reference_price?.currency)}>
          <FieldLabel id="catalog-item-currency-label">Moneda</FieldLabel>
          <Controller
            control={control}
            name="reference_price.currency"
            render={({ field }) => (
              <RadioGroup
                aria-labelledby="catalog-item-currency-label"
                aria-describedby={join(amountHelp, currencyError)}
                className="grid-cols-2"
                disabled={pending}
                value={field.value}
                onValueChange={(value) => {
                  field.onChange(value as Currency)
                  clearErrors('reference_price.currency')
                }}
              >
                {currencies.map(({ code, label }) => (
                  <label
                    key={code}
                    htmlFor={`catalog-item-currency-${code}`}
                    className={optionCard}
                  >
                    <RadioGroupItem
                      id={`catalog-item-currency-${code}`}
                      value={code}
                    />
                    <span>{label}</span>
                  </label>
                ))}
              </RadioGroup>
            )}
          />
          <FieldDescription id={amountHelp}>
            Dejalo vacío si lo cotizás cada vez. Usá coma para los centavos:
            4.500,50
          </FieldDescription>
          {errors.reference_price?.currency && (
            <FieldError id={currencyError}>
              {errors.reference_price.currency.message}
            </FieldError>
          )}
        </Field>
      </FieldSet>
      {generalError && (
        <FormAlert
          variant="error"
          title={generalError.title}
          description={generalError.description}
          requestId={generalError.requestId}
          action={
            generalError.retryable && onRetry
              ? {
                  label: 'Reintentar',
                  onClick: onRetry,
                  disabled: pending || blocked,
                }
              : undefined
          }
        />
      )}
      <SubmitButton
        pending={pending}
        pendingLabel="Guardando…"
        disabled={blocked}
        className="h-11"
      >
        {submitLabel}
      </SubmitButton>
    </form>
  )
}
