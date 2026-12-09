import { useEffect, useLayoutEffect, useRef } from 'react'
import { useFieldArray, type UseFormReturn } from 'react-hook-form'
import { Button } from '@/components/ui/button'
import {
  Field,
  FieldDescription,
  FieldError,
  FieldLabel,
  FieldLegend,
  FieldSet,
} from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import type { PartyFormValues } from '../schemas'

export function PhoneFieldList({
  form,
  pending,
  autoFocusFirst = false,
}: {
  form: UseFormReturn<PartyFormValues>
  pending: boolean
  autoFocusFirst?: boolean
}) {
  const { fields, append, remove, move } = useFieldArray({
    control: form.control,
    name: 'phones',
  })
  const phoneRefs = useRef<Array<HTMLInputElement | null>>([])
  const focusIndex = useRef<number | null>(null)

  useEffect(() => {
    if (autoFocusFirst) phoneRefs.current[0]?.focus()
  }, [autoFocusFirst])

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
        })
        return (
          <fieldset
            key={field.id}
            className="min-w-0 space-y-3 rounded-lg border p-4"
          >
            <legend className="px-1 font-medium">{phoneLabel}</legend>
            <Field data-invalid={Boolean(numberError)}>
              <FieldLabel htmlFor={`party-phone-${index}`}>
                {phoneLabel}
              </FieldLabel>
              <Input
                id={`party-phone-${index}`}
                type="tel"
                inputMode="tel"
                autoComplete="off"
                enterKeyHint={index === fields.length - 1 ? 'done' : 'next'}
                className="h-11"
                readOnly={pending}
                aria-invalid={Boolean(numberError)}
                aria-describedby={numberError ? numberErrorId : undefined}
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
              {index === 0 && (
                <FieldDescription>
                  Por ejemplo «Celular». Para WhatsApp, escribilo con el código
                  de área y sin el 15: 11 4567-8901.
                </FieldDescription>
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
                readOnly={pending}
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
            {index > 0 && (
              <div className="flex flex-wrap gap-2">
                <Button
                  type="button"
                  variant="outline"
                  className="min-h-11"
                  disabled={pending}
                  onClick={() => {
                    focusIndex.current = 0
                    move(index, 0)
                  }}
                >
                  Usar el teléfono {index + 1} como principal
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  className="min-h-11"
                  disabled={pending}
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
      {fields.length < 5 && (
        <Button
          type="button"
          variant="outline"
          className="min-h-11"
          disabled={pending}
          onClick={() => append({ number: '', label: '' })}
        >
          Agregar otro teléfono
        </Button>
      )}
    </FieldSet>
  )
}
