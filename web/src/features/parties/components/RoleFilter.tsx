import type { PartyRole } from '@/api/types'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'

export function RoleFilter({
  value,
  onChange,
  options,
}: {
  value: PartyRole | null
  onChange: (role: PartyRole | null) => void
  options: ReadonlyArray<{ value: PartyRole | null; label: string }>
}) {
  return (
    <fieldset className="space-y-3">
      <legend className="font-medium">Mostrar</legend>
      <RadioGroup
        value={value ?? 'all'}
        onValueChange={(next) =>
          onChange(next === 'all' ? null : (next as PartyRole))
        }
        className="flex flex-wrap gap-2"
      >
        {options.map(({ value: optionValue, label }) => {
          const id = `party-role-filter-${optionValue ?? 'all'}`
          return (
            <label
              key={id}
              htmlFor={id}
              className="flex min-h-11 cursor-pointer items-center gap-2 rounded-md border px-3"
            >
              <RadioGroupItem id={id} value={optionValue ?? 'all'} />
              {label}
            </label>
          )
        })}
      </RadioGroup>
    </fieldset>
  )
}
