import { useEffect, useMemo, useRef, useState } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { Controller, useForm, useWatch } from 'react-hook-form'
import type { FieldError as ApiFieldError, PartyRole } from '@/api/types'
import { fieldErrorMessage, type UserMessage } from '@/api/errorMessages'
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
import { partyKindLabels } from '../labels'
import { partyFormSchema, type PartyFormValues } from '../schemas'
import { PhoneFieldList } from './PhoneFieldList'

const roles: readonly PartyRole[] = [
  'customer',
  'supplier',
  'employee',
  'partner',
]
const knownFields = [
  'name',
  'kind',
  'tax_id',
  'email',
  'address',
  'notes',
  'roles',
  ...Array.from({ length: 5 }, (_, index) => [
    `phones.${index}.number`,
    `phones.${index}.label`,
  ]).flat(),
] as const

export function PartyForm({
  defaultValues,
  manageableRoles,
  roleLabels,
  pending,
  generalError,
  onSubmit,
  onRetry,
  fieldErrors = [],
  phoneRows = [],
  onDirtyChange,
}: {
  defaultValues: PartyFormValues
  manageableRoles: readonly PartyRole[]
  roleLabels: Record<
    PartyRole,
    { singular: string; plural: string; lower: string }
  >
  pending: boolean
  generalError: UserMessage | null
  onSubmit: (values: PartyFormValues) => void
  onRetry?: () => void
  fieldErrors?: readonly ApiFieldError[]
  phoneRows?: readonly number[]
  onDirtyChange?: (dirty: boolean) => void
}) {
  const [moreOpen, setMoreOpen] = useState(false)
  const [taxWarning, setTaxWarning] = useState(false)
  const nameRef = useRef<HTMLInputElement>(null)
  const form = useForm<PartyFormValues>({
    resolver: zodResolver(partyFormSchema({ mode: 'create', manageableRoles })),
    mode: 'onSubmit',
    reValidateMode: 'onChange',
    defaultValues,
  })
  const {
    register,
    control,
    handleSubmit,
    setError,
    setFocus,
    clearErrors,
    setValue,
    formState: { errors, isDirty },
  } = form
  const selectedRoles = useWatch({ control, name: 'roles' })
  const taxId = useWatch({ control, name: 'tax_id' })
  const notes = useWatch({ control, name: 'notes' })
  const nameRegistration = register('name', {
    onChange: () => clearErrors('name'),
  })

  useEffect(() => onDirtyChange?.(isDirty), [isDirty, onDirtyChange])

  useEffect(() => {
    if (!defaultValues.name) nameRef.current?.focus()
  }, [defaultValues.name])

  useEffect(() => {
    if (fieldErrors.length === 0) return
    const mapped = fieldErrors.flatMap((error) => {
      if (error.field === 'phones') return [{ field: 'phones.0.number', error }]
      const match = /^phones\.(\d+)\.(number|label)$/u.exec(error.field)
      if (match) {
        const requestIndex = Number(match[1])
        const formIndex = phoneRows[requestIndex]
        return formIndex === undefined
          ? []
          : [{ field: `phones.${formIndex}.${match[2]}`, error }]
      }
      return (knownFields as readonly string[]).includes(error.field)
        ? [{ field: error.field, error }]
        : []
    })
    for (const { field, error } of mapped) {
      setError(field as keyof PartyFormValues, {
        type: 'server',
        message: fieldErrorMessage(error.field, error.code, 'party'),
      })
    }
    const first = mapped[0]?.field
    if (!first) return
    if (
      first === 'tax_id' ||
      first === 'address' ||
      first === 'notes' ||
      first === 'kind'
    ) {
      requestAnimationFrame(() => {
        setMoreOpen(true)
        setFocus(first as keyof PartyFormValues)
      })
    } else {
      setFocus(first as keyof PartyFormValues)
    }
  }, [fieldErrors, phoneRows, setError, setFocus])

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
    if (hiddenField) {
      setMoreOpen(true)
      const first = ['kind', 'tax_id', 'address', 'notes'].find((field) =>
        Boolean(invalid[field as keyof typeof invalid]),
      )
      if (first)
        requestAnimationFrame(() => setFocus(first as keyof PartyFormValues))
    }
  }

  const cuitInvalid = useMemo(
    () => hasCuitFormat(taxId.trim()) && !isValidCuit(taxId.trim()),
    [taxId],
  )

  return (
    <form
      aria-label="Alta de tercero"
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
          ref={(element) => {
            nameRegistration.ref(element)
            nameRef.current = element
          }}
        />
        {errors.name && (
          <FieldError id={nameError}>{errors.name.message}</FieldError>
        )}
      </Field>

      <PhoneFieldList
        form={form}
        pending={pending}
        autoFocusFirst={Boolean(defaultValues.name)}
      />

      <Field data-invalid={Boolean(errors.email)}>
        <FieldLabel htmlFor="party-email">Email</FieldLabel>
        <Input
          id="party-email"
          type="email"
          autoComplete="off"
          className="h-11"
          readOnly={pending}
          aria-invalid={Boolean(errors.email)}
          aria-describedby={emailError}
          {...register('email', { onChange: () => clearErrors('email') })}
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

      <FieldSet>
        <FieldLegend>Roles</FieldLegend>
        <div className="grid gap-2 sm:grid-cols-2">
          {roles
            .filter((role) => manageableRoles.includes(role))
            .map((role) => {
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
                        : selectedRoles.filter((selected) => selected !== role)
                      setValue('roles', next, {
                        shouldDirty: true,
                        shouldValidate: true,
                      })
                      clearErrors('roles')
                    }}
                  />
                  {roleLabels[role].singular}
                </label>
              )
            })}
        </div>
        {errors.roles && <FieldError>{errors.roles.message}</FieldError>}
      </FieldSet>

      <div>
        <button
          type="button"
          className="min-h-11 rounded-md text-primary underline"
          aria-expanded={moreOpen}
          aria-controls="party-more-fields"
          aria-label="Más datos"
          onClick={() => setMoreOpen((open) => !open)}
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
                  taxWarning && cuitInvalid ? 'party-tax-warning' : undefined,
                )}
                {...register('tax_id', {
                  onChange: () => {
                    clearErrors('tax_id')
                    setTaxWarning(false)
                  },
                  onBlur: () => setTaxWarning(true),
                })}
              />
              {errors.tax_id && (
                <FieldError id={taxIdError}>{errors.tax_id.message}</FieldError>
              )}
              {taxWarning && cuitInvalid && (
                <FieldDescription id="party-tax-warning">
                  Revisá el CUIT: el último número no coincide. Podés guardarlo
                  igual.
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
                <FieldError id={notesError}>{errors.notes.message}</FieldError>
              )}
            </Field>
          </div>
        )}
      </div>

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
        pendingLabel="Guardando…"
        className="min-h-11 w-full"
      >
        Guardar
      </SubmitButton>
    </form>
  )
}
