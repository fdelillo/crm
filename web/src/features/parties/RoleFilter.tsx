import type { PartyRole } from '@/api/types'
import type { Terminology } from '@/lib/terminology'
import { partyRoleLabels } from './labels'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'

const roles: PartyRole[] = ['customer', 'supplier', 'employee', 'partner']

export function RoleFilter({
  value,
  onChange,
  terminology,
  administrator,
}: {
  value: PartyRole | null
  onChange: (role: PartyRole | null) => void
  terminology: Terminology
  administrator: boolean
}) {
  const labels = partyRoleLabels(terminology)
  const visibleRoles = administrator ? roles : roles.slice(0, 2)
  return (
    <fieldset className="space-y-3">
      <legend className="font-medium">Mostrar</legend>
      <RadioGroup
        aria-label="Mostrar"
        value={value ?? 'all'}
        onValueChange={(next) =>
          onChange(next === 'all' ? null : (next as PartyRole))
        }
        className="flex flex-wrap gap-2"
      >
        <span className="flex min-h-11 items-center gap-2 rounded-md border px-3">
          <RadioGroupItem value="all" aria-label="Todos" /> Todos
        </span>
        {visibleRoles.map((role) => (
          <span
            key={role}
            className="flex min-h-11 items-center gap-2 rounded-md border px-3"
          >
            <RadioGroupItem value={role} aria-label={labels[role].plural} />
            {labels[role].plural}
          </span>
        ))}
      </RadioGroup>
    </fieldset>
  )
}
