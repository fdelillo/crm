import type { ReactNode } from 'react'
import {
  Controller,
  FormProvider,
  useWatch,
  type UseFormReturn,
} from 'react-hook-form'
import { Link, type To } from 'react-router'
import type { UserMessage } from '@/api/errorMessages'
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
import { useInitialFocus } from '@/lib/initialFocus'
import { countCodePoints } from '@/lib/textLength'
import type { ProjectFormValues } from '../schemas'

export interface ProjectFormProps {
  // Editing shows every field, takes no arrival focus (the heading does) and may ask for a reason.
  mode?: 'create' | 'edit'
  formLabel: string
  // "Nombre {del proyecto}", with the company's own word.
  nameLabel: string
  form: UseFormReturn<ProjectFormValues>
  customerPicker: ReactNode
  onFocusCustomer: () => void
  moreOpen: boolean
  onMoreOpenChange: (open: boolean) => void
  initialStageLabel: string | null
  // The permanent rule about correcting customer and currency (S-27).
  identityHelp?: string
  // An effective currency change: its reason is asked for, with what the change does and does not do.
  currencyChanged?: boolean
  currencyNotice?: string
  // Guardar waits while another write of the same project is in flight.
  blockedReason?: string
  pending: boolean
  // After an uncertain answer the fields stay as they were sent and Guardar gives way to the notice.
  frozen: boolean
  notice: ReactNode
  generalError: UserMessage | null
  cancelTo: To
  cancelState?: unknown
  onSubmit: (values: ProjectFormValues) => void
}

const fieldOrder = [
  'name',
  'customer_id',
  'currency',
  'currency_change_reason',
  'estimated_delivery_date',
  'address',
  'description',
] as const

// T-004-F103 (004/C-18, BR-F3, INV-F6): a network-free create form; the page owns the data.
export function ProjectForm({
  mode = 'create',
  formLabel,
  nameLabel,
  form,
  customerPicker,
  onFocusCustomer,
  moreOpen,
  onMoreOpenChange,
  initialStageLabel,
  identityHelp,
  currencyChanged = false,
  currencyNotice,
  blockedReason,
  pending,
  frozen,
  notice,
  generalError,
  cancelTo,
  cancelState,
  onSubmit,
}: ProjectFormProps) {
  const {
    register,
    control,
    handleSubmit,
    formState: { errors },
  } = form
  const locked = pending || frozen
  const description = useWatch({ control, name: 'description' })
  useInitialFocus(
    mode === 'create' ? () => document.getElementById('project-name') : null,
  )
  const reason = useWatch({ control, name: 'currency_change_reason' })
  const editing = mode === 'edit'

  function onInvalid(invalid: typeof errors) {
    const first = fieldOrder.find((field) => invalid[field])
    if (!first) return
    if (first === 'address' || first === 'description') onMoreOpenChange(true)
    window.setTimeout(() => {
      if (first === 'customer_id') onFocusCustomer()
      else form.setFocus(first)
    }, 0)
  }
  const describedBy = (...ids: Array<string | undefined>) =>
    ids.filter(Boolean).join(' ') || undefined

  return (
    <FormProvider {...form}>
      <form
        aria-label={formLabel}
        className="min-w-0 space-y-6"
        noValidate
        onSubmit={(event) => void handleSubmit(onSubmit, onInvalid)(event)}
      >
        <Field data-invalid={Boolean(errors.name)}>
          <FieldLabel htmlFor="project-name">
            {nameLabel} <span aria-hidden="true">*</span>
          </FieldLabel>
          <Input
            id="project-name"
            autoComplete="off"
            enterKeyHint="next"
            className="h-11"
            readOnly={locked}
            aria-required="true"
            aria-invalid={Boolean(errors.name)}
            aria-describedby={errors.name ? 'project-name-error' : undefined}
            {...register('name')}
          />
          {errors.name && (
            <FieldError id="project-name-error">
              {errors.name.message}
            </FieldError>
          )}
        </Field>

        {customerPicker}
        {identityHelp && (
          <p
            id="project-identity-help"
            className="text-sm text-muted-foreground"
          >
            {identityHelp}
          </p>
        )}

        <FieldSet>
          <FieldLegend>Moneda</FieldLegend>
          <Controller
            control={control}
            name="currency"
            render={({ field }) => (
              <RadioGroup
                aria-label="Moneda"
                aria-describedby={
                  identityHelp ? 'project-identity-help' : undefined
                }
                className="grid-cols-2"
                disabled={locked}
                value={field.value}
                onValueChange={(value) =>
                  field.onChange(value as ProjectFormValues['currency'])
                }
              >
                {(['ARS', 'USD'] as const).map((currency) => (
                  <label
                    key={currency}
                    htmlFor={`project-currency-${currency}`}
                    className="flex min-h-11 cursor-pointer items-center gap-3 rounded-md border px-3 py-2"
                  >
                    <RadioGroupItem
                      id={`project-currency-${currency}`}
                      value={currency}
                    />
                    {currency}
                  </label>
                ))}
              </RadioGroup>
            )}
          />
          {errors.currency && (
            <FieldError>{errors.currency.message}</FieldError>
          )}
        </FieldSet>

        {currencyChanged && (
          <Field data-invalid={Boolean(errors.currency_change_reason)}>
            <FieldLabel htmlFor="project-currency-reason">
              Motivo del cambio de moneda <span aria-hidden="true">*</span>
            </FieldLabel>
            <Textarea
              id="project-currency-reason"
              rows={3}
              readOnly={locked}
              aria-required="true"
              aria-invalid={Boolean(errors.currency_change_reason)}
              aria-describedby={describedBy(
                currencyNotice ? 'project-currency-notice' : undefined,
                errors.currency_change_reason
                  ? 'project-currency-reason-error'
                  : undefined,
              )}
              {...register('currency_change_reason')}
            />
            {currencyNotice && (
              <FieldDescription id="project-currency-notice">
                {currencyNotice}
              </FieldDescription>
            )}
            <FieldDescription>
              {countCodePoints(reason)} de 2.000.
            </FieldDescription>
            {errors.currency_change_reason && (
              <FieldError id="project-currency-reason-error">
                {errors.currency_change_reason.message}
              </FieldError>
            )}
          </Field>
        )}

        <Field data-invalid={Boolean(errors.estimated_delivery_date)}>
          <FieldLabel htmlFor="project-delivery">
            Entrega estimada{' '}
            <span className="text-muted-foreground">(opcional)</span>
          </FieldLabel>
          <Input
            id="project-delivery"
            type="date"
            className="h-11"
            readOnly={locked}
            aria-invalid={Boolean(errors.estimated_delivery_date)}
            aria-describedby={
              errors.estimated_delivery_date
                ? 'project-delivery-error'
                : undefined
            }
            {...register('estimated_delivery_date')}
          />
          {errors.estimated_delivery_date && (
            <FieldError id="project-delivery-error">
              {errors.estimated_delivery_date.message}
            </FieldError>
          )}
        </Field>

        <div>
          {!editing && (
            <button
              type="button"
              className="min-h-11 rounded-md text-primary underline"
              aria-expanded={moreOpen}
              aria-controls="project-more-fields"
              aria-label="Más datos"
              onClick={() => onMoreOpenChange(!moreOpen)}
            >
              Más datos {moreOpen ? '▴' : '▾'}
            </button>
          )}
          {(moreOpen || editing) && (
            <div id="project-more-fields" className="mt-4 space-y-5">
              <Field data-invalid={Boolean(errors.address)}>
                <FieldLabel htmlFor="project-address">
                  Dirección{' '}
                  <span className="text-muted-foreground">(opcional)</span>
                </FieldLabel>
                <Input
                  id="project-address"
                  autoComplete="off"
                  className="h-11"
                  readOnly={locked}
                  aria-invalid={Boolean(errors.address)}
                  aria-describedby={
                    errors.address ? 'project-address-error' : undefined
                  }
                  {...register('address')}
                />
                {errors.address && (
                  <FieldError id="project-address-error">
                    {errors.address.message}
                  </FieldError>
                )}
              </Field>
              <Field data-invalid={Boolean(errors.description)}>
                <FieldLabel htmlFor="project-description">
                  Descripción{' '}
                  <span className="text-muted-foreground">(opcional)</span>
                </FieldLabel>
                <Textarea
                  id="project-description"
                  rows={4}
                  readOnly={locked}
                  aria-invalid={Boolean(errors.description)}
                  aria-describedby={describedBy(
                    'project-description-help',
                    errors.description
                      ? 'project-description-error'
                      : undefined,
                  )}
                  {...register('description')}
                />
                <FieldDescription id="project-description-help">
                  {countCodePoints(description)} de 2.000.
                </FieldDescription>
                {errors.description && (
                  <FieldError id="project-description-error">
                    {errors.description.message}
                  </FieldError>
                )}
              </Field>
            </div>
          )}
        </div>

        {!editing && initialStageLabel && (
          <p className="text-sm text-muted-foreground">{initialStageLabel}</p>
        )}

        {generalError && (
          <FormAlert
            variant="error"
            title={generalError.title}
            description={generalError.description}
            requestId={generalError.requestId}
          />
        )}
        {notice}
        {!frozen && (
          <>
            <SubmitButton
              pending={pending}
              pendingLabel="Guardando…"
              disabled={Boolean(blockedReason)}
              describedBy={blockedReason ? 'project-blocked-reason' : undefined}
              className="min-h-11 w-full"
            >
              Guardar
            </SubmitButton>
            {blockedReason && (
              <p
                id="project-blocked-reason"
                className="text-sm text-muted-foreground"
              >
                {blockedReason}
              </p>
            )}
          </>
        )}
        <Link
          to={cancelTo}
          state={cancelState}
          className="inline-flex min-h-11 w-full items-center justify-center rounded-md border px-4 text-primary underline"
        >
          Cancelar
        </Link>
      </form>
    </FormProvider>
  )
}
