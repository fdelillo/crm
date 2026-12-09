import { useMemo, useState } from 'react'
import { Controller, useWatch, type UseFormReturn } from 'react-hook-form'
import { FormProvider } from 'react-hook-form'
import type { PartyRole } from '@/api/types'
import type { UserMessage } from '@/api/errorMessages'
import { FormAlert } from '@/components/FormAlert'
import { SubmitButton } from '@/components/SubmitButton'
import {
  Field,
  FieldDescription,
  FieldError,
  FieldLabel,
  FieldSet,
  FieldLegend,
} from '@/components/ui/field'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Textarea } from '@/components/ui/textarea'
import { hasCuitFormat, isValidCuit } from '@/lib/cuit'
import { countCodePoints } from '@/lib/textLength'
import { partyKindLabels, payPeriodLabels } from '../labels'
import type { PartyFormValues } from '../schemas'
import { PhoneFieldList } from './PhoneFieldList'
import { useInitialFocus } from '@/lib/initialFocus'

export interface PartyFormProps {
  mode: 'create' | 'edit'
  formLabel: string
  initialFocus?: 'name' | 'firstPhone'
  form: UseFormReturn<PartyFormValues>
  roleOptions: ReadonlyArray<{ value: PartyRole; label: string }>
  showReferencePay: boolean
  moreOpen: boolean
  onMoreOpenChange: (open: boolean) => void
  cuitWarning: boolean
  canEditForWhatsAppHint: boolean
  duplicates: React.ReactNode
  onDuplicateProbeBlur: () => void
  pending: boolean
  generalError: UserMessage | null
  submitLabel: string
  pendingLabel: string
  submitBlocked: boolean
  onSubmit: (values: PartyFormValues) => void
  onRetry?: () => void
}

// T-003-F203 (003/BR-F20, BR-F22, C-15): a reusable, network-free party form.
export function PartyForm({
  mode,
  formLabel,
  initialFocus,
  form,
  roleOptions,
  moreOpen,
  onMoreOpenChange,
  canEditForWhatsAppHint,
  showReferencePay,
  cuitWarning,
  duplicates,
  onDuplicateProbeBlur,
  pending,
  generalError,
  submitLabel,
  pendingLabel,
  submitBlocked,
  onSubmit,
  onRetry,
}: PartyFormProps) {
  const [taxWarningVisible, setTaxWarningVisible] = useState(cuitWarning)
  const {
    register,
    control,
    handleSubmit,
    clearErrors,
    setValue,
    formState: { errors },
  } = form
  const selectedRoles = useWatch({ control, name: 'roles' })
  const taxId = useWatch({ control, name: 'tax_id' })
  const notes = useWatch({ control, name: 'notes' })
  const nameRegistration = register('name')
  useInitialFocus(
    initialFocus === 'name'
      ? () => document.getElementById('party-name')
      : initialFocus === 'firstPhone'
        ? () => document.getElementById('party-phone-0')
        : null,
  )
  const errorId = (name: string, error: unknown) =>
    error ? `party-${name.replaceAll('.', '-')}-error` : undefined
  const join = (...ids: Array<string | undefined>) =>
    ids.filter(Boolean).join(' ') || undefined
  const nameError = errorId('name', errors.name)
  const emailError = errorId('email', errors.email)
  const taxIdError = errorId('tax_id', errors.tax_id)
  const addressError = errorId('address', errors.address)
  const notesError = errorId('notes', errors.notes)

  function onInvalid(invalid: typeof errors) {
    const hiddenField = Boolean(
      invalid.kind || invalid.tax_id || invalid.address || invalid.notes,
    )
    if (hiddenField) onMoreOpenChange(true)
    const order = [
      'name',
      'phones.0.number',
      'phones.0.label',
      'phones.1.number',
      'phones.1.label',
      'phones.2.number',
      'phones.2.label',
      'phones.3.number',
      'phones.3.label',
      'phones.4.number',
      'phones.4.label',
      'email',
      'roles',
      'kind',
      'tax_id',
      'address',
      'notes',
    ]
    const first = order.find((field) => {
      const parts = field.split('.')
      let current: unknown = invalid
      for (const part of parts)
        current = (current as Record<string, unknown> | undefined)?.[part]
      return Boolean(current)
    })
    if (first)
      window.setTimeout(() => form.setFocus(first as keyof PartyFormValues), 0)
  }

  const cuitInvalid = useMemo(
    () => hasCuitFormat(taxId.trim()) && !isValidCuit(taxId.trim()),
    [taxId],
  )

  return (
    <FormProvider {...form}>
      <form
        aria-label={formLabel}
        className="space-y-6"
        noValidate
        onSubmit={(event) => void handleSubmit(onSubmit, onInvalid)(event)}
      >
        <Field data-invalid={Boolean(errors.name)}>
          <FieldLabel htmlFor="party-name">
            Nombre o razón social <span aria-hidden="true">*</span>
          </FieldLabel>
          <Input
            id="party-name"
            autoComplete="off"
            enterKeyHint="next"
            className="h-11"
            readOnly={pending}
            aria-required="true"
            aria-invalid={Boolean(errors.name)}
            aria-describedby={nameError}
            {...nameRegistration}
            ref={nameRegistration.ref}
          />
          {errors.name && (
            <FieldError id={nameError}>{errors.name.message}</FieldError>
          )}
        </Field>

        <PhoneFieldList
          control={form.control}
          max={5}
          onDuplicateProbeBlur={onDuplicateProbeBlur}
        />
        <FieldDescription
          id="party-phone-whatsapp-help"
          hidden={!canEditForWhatsAppHint}
        >
          Para WhatsApp, escribilo con el código de área y sin el 15: 11
          4567-8901.
        </FieldDescription>

        <Field data-invalid={Boolean(errors.email)}>
          <FieldLabel htmlFor="party-email">Email</FieldLabel>
          <Input
            id="party-email"
            type="email"
            autoComplete="off"
            className="h-11"
            readOnly={pending}
            aria-invalid={Boolean(errors.email)}
            aria-describedby={join(
              emailError,
              !errors.phones ? 'party-contact-help' : undefined,
            )}
            {...register('email', { onBlur: onDuplicateProbeBlur })}
          />
          {errors.email && (
            <FieldError id={emailError}>{errors.email.message}</FieldError>
          )}
          {!errors.phones && (
            <FieldDescription id="party-contact-help">
              Cargá al menos un teléfono o un email.
            </FieldDescription>
          )}
        </Field>

        {mode === 'create' && (
          <FieldSet>
            <FieldLegend>Roles</FieldLegend>
            <div className="grid gap-2 sm:grid-cols-2">
              {roleOptions.map(({ value: role, label }) => {
                const checked = selectedRoles.includes(role)
                return (
                  <label
                    key={role}
                    htmlFor={`party-role-${role}`}
                    className="flex min-h-11 cursor-pointer items-center gap-3 rounded-md border px-3 py-2"
                  >
                    <Checkbox
                      id={`party-role-${role}`}
                      checked={checked}
                      disabled={pending}
                      onCheckedChange={(value) => {
                        const next = value
                          ? [...selectedRoles, role]
                          : selectedRoles.filter(
                              (selected) => selected !== role,
                            )
                        setValue('roles', next, {
                          shouldDirty: true,
                          shouldValidate: true,
                        })
                        clearErrors('roles')
                      }}
                    />
                    {label}
                  </label>
                )
              })}
            </div>
            {errors.roles && <FieldError>{errors.roles.message}</FieldError>}
          </FieldSet>
        )}

        {showReferencePay && (
          <FieldSet>
            <FieldLegend>Dato de referencia (opcional)</FieldLegend>
            <Field>
              <FieldLabel htmlFor="party-reference-amount">Importe</FieldLabel>
              <Input
                id="party-reference-amount"
                inputMode="decimal"
                autoComplete="off"
                className="h-11"
                readOnly={pending}
                {...register('employee_reference_pay.amount.amount_cents')}
              />
            </Field>
            <Controller
              control={control}
              name="employee_reference_pay.amount.currency"
              render={({ field }) => (
                <RadioGroup
                  aria-label="Moneda del dato de referencia"
                  className="grid-cols-2"
                  disabled={pending}
                  value={field.value}
                  onValueChange={field.onChange}
                >
                  {(['ARS', 'USD'] as const).map((currency) => (
                    <label
                      key={currency}
                      className="flex min-h-11 items-center gap-2 rounded-md border px-3"
                    >
                      <RadioGroupItem value={currency} />
                      {currency}
                    </label>
                  ))}
                </RadioGroup>
              )}
            />
            <Controller
              control={control}
              name="employee_reference_pay.period"
              render={({ field }) => (
                <RadioGroup
                  aria-label="Período del dato de referencia"
                  className="grid gap-2 sm:grid-cols-2"
                  disabled={pending}
                  value={field.value}
                  onValueChange={field.onChange}
                >
                  {Object.entries(payPeriodLabels).map(([period, labels]) => (
                    <label
                      key={period}
                      className="flex min-h-11 items-center gap-2 rounded-md border px-3"
                    >
                      <RadioGroupItem value={period} />
                      {labels.option}
                    </label>
                  ))}
                </RadioGroup>
              )}
            />
          </FieldSet>
        )}

        <div>
          <button
            type="button"
            className="min-h-11 rounded-md text-primary underline"
            aria-expanded={moreOpen}
            aria-controls="party-more-fields"
            aria-label="Más datos"
            onClick={() => onMoreOpenChange(!moreOpen)}
          >
            Más datos {moreOpen ? '▴' : '▾'}
          </button>
          {moreOpen && (
            <div id="party-more-fields" className="mt-4 space-y-5">
              <FieldSet>
                <FieldLegend>Tipo</FieldLegend>
                <Controller
                  control={control}
                  name="kind"
                  render={({ field }) => (
                    <RadioGroup
                      aria-label="Tipo"
                      className="grid-cols-2"
                      disabled={pending}
                      value={field.value}
                      onValueChange={(value) =>
                        field.onChange(value as PartyFormValues['kind'])
                      }
                    >
                      {(['person', 'company'] as const).map((kind) => (
                        <label
                          key={kind}
                          htmlFor={`party-kind-${kind}`}
                          className="flex min-h-11 cursor-pointer items-center gap-3 rounded-md border px-3 py-2"
                        >
                          <RadioGroupItem
                            id={`party-kind-${kind}`}
                            value={kind}
                          />
                          {partyKindLabels[kind]}
                        </label>
                      ))}
                    </RadioGroup>
                  )}
                />
              </FieldSet>
              <Field data-invalid={Boolean(errors.tax_id)}>
                <FieldLabel htmlFor="party-tax-id">CUIT o DNI</FieldLabel>
                <Input
                  id="party-tax-id"
                  inputMode="numeric"
                  autoComplete="off"
                  className="h-11"
                  readOnly={pending}
                  aria-invalid={Boolean(errors.tax_id)}
                  aria-describedby={join(
                    taxIdError,
                    taxWarningVisible && cuitInvalid
                      ? 'party-tax-warning'
                      : undefined,
                  )}
                  {...register('tax_id', {
                    onChange: () => {
                      clearErrors('tax_id')
                      setTaxWarningVisible(false)
                    },
                    onBlur: () => {
                      setTaxWarningVisible(true)
                      onDuplicateProbeBlur()
                    },
                  })}
                />
                {errors.tax_id && (
                  <FieldError id={taxIdError}>
                    {errors.tax_id.message}
                  </FieldError>
                )}
                {taxWarningVisible && cuitInvalid && (
                  <FieldDescription id="party-tax-warning">
                    Revisá el CUIT: el último número no coincide. Podés
                    guardarlo igual.
                  </FieldDescription>
                )}
              </Field>
              <Field data-invalid={Boolean(errors.address)}>
                <FieldLabel htmlFor="party-address">Dirección</FieldLabel>
                <Input
                  id="party-address"
                  autoComplete="off"
                  className="h-11"
                  readOnly={pending}
                  aria-invalid={Boolean(errors.address)}
                  aria-describedby={addressError}
                  {...register('address')}
                />
                {errors.address && (
                  <FieldError id={addressError}>
                    {errors.address.message}
                  </FieldError>
                )}
              </Field>
              <Field data-invalid={Boolean(errors.notes)}>
                <FieldLabel htmlFor="party-notes">Notas</FieldLabel>
                <Textarea
                  id="party-notes"
                  rows={3}
                  readOnly={pending}
                  aria-invalid={Boolean(errors.notes)}
                  aria-describedby={join('party-notes-help', notesError)}
                  {...register('notes')}
                />
                <FieldDescription id="party-notes-help">
                  {countCodePoints(notes)} de 2.000.
                </FieldDescription>
                {errors.notes && (
                  <FieldError id={notesError}>
                    {errors.notes.message}
                  </FieldError>
                )}
              </Field>
            </div>
          )}
        </div>

        {duplicates}

        {generalError && (
          <FormAlert
            variant="error"
            title={generalError.title}
            description={generalError.description}
            requestId={generalError.requestId}
            action={
              generalError.retryable && onRetry
                ? { label: 'Reintentar', onClick: onRetry, disabled: pending }
                : undefined
            }
          />
        )}
        <SubmitButton
          pending={pending}
          pendingLabel={pendingLabel}
          disabled={submitBlocked}
          className="min-h-11 w-full"
        >
          {submitLabel}
        </SubmitButton>
      </form>
    </FormProvider>
  )
}
