import type { PartyRole } from '@/api/types'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Checkbox } from '@/components/ui/checkbox'

export function RoleFilter({
  value,
  onChange,
  includeArchived,
  onIncludeArchivedChange,
  options,
}: {
  value: PartyRole | null
  onChange: (role: PartyRole | null) => void
  includeArchived: boolean
  onIncludeArchivedChange: (include: boolean) => void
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
      <label
        htmlFor="party-include-archived"
        className="flex min-h-11 cursor-pointer items-center gap-3"
      >
        <Checkbox
          id="party-include-archived"
          checked={includeArchived}
          onCheckedChange={(checked) =>
            onIncludeArchivedChange(checked === true)
          }
        />
        <span>Incluir archivados</span>
      </label>
    </fieldset>
  )
}
