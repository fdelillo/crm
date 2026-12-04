import { Controller, useFormContext } from 'react-hook-form'
import type { GrammaticalGender, Labels } from '@/api/types'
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
import type { TermEntity } from '@/lib/terminology'

export interface EntityLabelFieldsetProps {
  // The names of its fields are `${entity}.singular`, `${entity}.plural` and `${entity}.gender`.
  entity: TermEntity
  legend: string
  help: string
  preview: string
}

const genders: ReadonlyArray<{ value: GrammaticalGender; label: string }> = [
  { value: 'feminine', label: 'Femenino (la, nueva)' },
  { value: 'masculine', label: 'Masculino (el, nuevo)' },
]
const optionCard =
  'flex min-h-11 cursor-pointer items-center gap-3 rounded-md border px-3 py-2'

// T-002-F502 (002/FR-002, ui.md §14.6, §16.3): the three fields of one concept. It lives inside the
// form of LabelsPage and reads it from the context, so the fields are the paths of the contract.
export function EntityLabelFieldset({
  entity,
  legend,
  help,
  preview,
}: EntityLabelFieldsetProps) {
  const {
    register,
    control,
    clearErrors,
    formState: { errors, isSubmitting },
  } = useFormContext<Labels>()
  const entityErrors = errors[entity]
  const id = (part: string) => `labels-${entity}-${part}`
  return (
    <FieldSet
      className="gap-4"
      aria-describedby={`${id('help')} ${id('preview')}`}
    >
      <FieldLegend className="mb-0 text-lg">{legend}</FieldLegend>
      <FieldDescription id={id('help')}>{help}</FieldDescription>
      {(['singular', 'plural'] as const).map((name) => {
        const error = entityErrors?.[name]
        const errorId = error ? id(`${name}-error`) : undefined
        return (
          <Field key={name} data-invalid={Boolean(error)}>
            <FieldLabel htmlFor={id(name)}>
              {name === 'singular' ? 'Singular' : 'Plural'}
              <span aria-hidden="true"> *</span>
            </FieldLabel>
            <Input
              id={id(name)}
              autoComplete="off"
              className="h-11"
              readOnly={isSubmitting}
              aria-required="true"
              aria-invalid={Boolean(error)}
              aria-describedby={errorId}
              {...register(`${entity}.${name}`, {
                onChange: () => clearErrors(`${entity}.${name}`),
              })}
            />
            {error && <FieldError id={errorId}>{error.message}</FieldError>}
          </Field>
        )
      })}
      <Field data-invalid={Boolean(entityErrors?.gender)}>
        <FieldLabel id={id('gender-label')}>Género</FieldLabel>
        <Controller
          control={control}
          name={`${entity}.gender`}
          render={({ field }) => (
            <RadioGroup
              aria-labelledby={id('gender-label')}
              className="grid-cols-1 sm:grid-cols-2"
              disabled={isSubmitting}
              value={field.value}
              onValueChange={(value) => {
                field.onChange(value as GrammaticalGender)
                clearErrors(`${entity}.gender`)
              }}
            >
              {genders.map(({ value, label }) => (
                <label
                  key={value}
                  htmlFor={id(`gender-${value}`)}
                  className={optionCard}
                >
                  <RadioGroupItem id={id(`gender-${value}`)} value={value} />
                  <span>{label}</span>
                </label>
              ))}
            </RadioGroup>
          )}
        />
        {entityErrors?.gender && (
          <FieldError id={id('gender-error')}>
            {entityErrors.gender.message}
          </FieldError>
        )}
      </Field>
      <p id={id('preview')} className="text-muted-foreground">
        {preview}
      </p>
    </FieldSet>
  )
}
