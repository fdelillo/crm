import { useLayoutEffect, useRef } from 'react'
import { useFieldArray, useFormContext, type Control } from 'react-hook-form'
import { Button } from '@/components/ui/button'
import {
  Field,
  FieldError,
  FieldLabel,
  FieldLegend,
  FieldSet,
} from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import type { PartyFormValues } from '../schemas'
import { MAX_PHONES } from '../phones'

export interface PhoneFieldListProps {
  control: Control<PartyFormValues>
  max: typeof MAX_PHONES
  onDuplicateProbeBlur: () => void
}

// T-003-F203 (003/C-07, INV-F9): telephone rows support ordering, removal, and focused recovery.
export function PhoneFieldList({
  control,
  max,
  onDuplicateProbeBlur,
}: PhoneFieldListProps) {
  const form = useFormContext<PartyFormValues>()
  const { fields, append, remove, move } = useFieldArray({
    control,
    name: 'phones',
  })
  const phoneRefs = useRef<Array<HTMLInputElement | null>>([])
  const focusIndex = useRef<number | null>(null)

  useLayoutEffect(() => {
    if (focusIndex.current === null) return
    phoneRefs.current[focusIndex.current]?.focus()
    focusIndex.current = null
  }, [fields])

  return (
    <FieldSet>
      <FieldLegend>Teléfonos</FieldLegend>
      {fields.map((field, index) => {
        const numberName = `phones.${index}.number` as const
        const labelName = `phones.${index}.label` as const
        const numberError = form.formState.errors.phones?.[index]?.number
        const labelError = form.formState.errors.phones?.[index]?.label
        const numberErrorId = `party-phone-${index}-error`
        const phoneLabel =
          index === 0
            ? `Teléfono ${index + 1} · Principal`
            : `Teléfono ${index + 1}`
        const numberRegistration = form.register(numberName, {
          onChange: () => form.clearErrors(numberName),
          onBlur: onDuplicateProbeBlur,
        })
        return (
          <fieldset
            key={field.id}
            className="min-w-0 space-y-3 rounded-lg border p-4"
          >
            <legend className="px-1 font-medium">
              {index === 0 ? 'Principal' : `Teléfono ${index + 1}`}
            </legend>
            <Field data-invalid={Boolean(numberError)}>
              <FieldLabel htmlFor={`party-phone-${index}`}>
                {phoneLabel}
                {index === 0 && (
                  <span aria-hidden="true" className="ml-2 text-sm font-normal">
                    Por ejemplo «Celular».
                  </span>
                )}
              </FieldLabel>
              <Input
                id={`party-phone-${index}`}
                type="tel"
                inputMode="tel"
                autoComplete="off"
                enterKeyHint={index === fields.length - 1 ? 'done' : 'next'}
                className="h-11"
                aria-invalid={Boolean(numberError)}
                aria-describedby={
                  [
                    index === 0 ? 'party-phone-whatsapp-help' : null,
                    numberError ? numberErrorId : null,
                  ]
                    .filter(Boolean)
                    .join(' ') || undefined
                }
                {...numberRegistration}
                ref={(element) => {
                  numberRegistration.ref(element)
                  phoneRefs.current[index] = element
                }}
              />
              {numberError && (
                <FieldError id={numberErrorId}>
                  {numberError.message}
                </FieldError>
              )}
            </Field>
            <Field data-invalid={Boolean(labelError)}>
              <FieldLabel htmlFor={`party-phone-label-${index}`}>
                Etiqueta (opcional)
              </FieldLabel>
              <Input
                id={`party-phone-label-${index}`}
                autoComplete="off"
                className="h-11"
                aria-invalid={Boolean(labelError)}
                aria-describedby={
                  labelError ? `party-phone-label-${index}-error` : undefined
                }
                {...form.register(labelName)}
              />
              {labelError && (
                <FieldError id={`party-phone-label-${index}-error`}>
                  {labelError.message}
                </FieldError>
              )}
            </Field>
            {(index > 0 || fields.length > 1) && (
              <div className="flex flex-wrap gap-2">
                {index > 0 && (
                  <Button
                    type="button"
                    variant="outline"
                    className="min-h-11"
                    onClick={() => {
                      focusIndex.current = 0
                      move(index, 0)
                    }}
                  >
                    Usar el teléfono {index + 1} como principal
                  </Button>
                )}
                <Button
                  type="button"
                  variant="outline"
                  className="min-h-11"
                  onClick={() => {
                    focusIndex.current = Math.min(index, fields.length - 2)
                    remove(index)
                  }}
                >
                  Quitar teléfono {index + 1}
                </Button>
              </div>
            )}
          </fieldset>
        )
      })}
      {form.formState.errors.phones?.message && (
        <FieldError>{form.formState.errors.phones.message}</FieldError>
      )}
      {fields.length < max && (
        <Button
          type="button"
          variant="outline"
          className="min-h-11"
          onClick={() => append({ number: '', label: '' })}
        >
          Agregar otro teléfono
        </Button>
      )}
    </FieldSet>
  )
}
