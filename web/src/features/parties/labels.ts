import type { MatchField, PartyKind, PartyRole, PayPeriod } from '@/api/types'
import type { Terminology } from '@/lib/terminology'

// T-003-F101 (003/ui.md §12.2): exhaustive visible labels for contract enums.
export function partyRoleLabels(
  t: Terminology,
): Record<PartyRole, { singular: string; plural: string; lower: string }> {
  return {
    customer: {
      singular: t.customer.singular,
      plural: t.customer.plural,
      lower: t.customer.lower.singular,
    },
    supplier: {
      singular: 'Proveedor',
      plural: 'Proveedores',
      lower: 'proveedor',
    },
    employee: { singular: 'Empleado', plural: 'Empleados', lower: 'empleado' },
    partner: { singular: 'Socio', plural: 'Socios', lower: 'socio' },
  }
}
export const partyKindLabels: Record<PartyKind, string> = {
  person: 'Persona',
  company: 'Empresa',
}
export const payPeriodLabels: Record<
  PayPeriod,
  { option: string; per: string }
> = {
  hour: { option: 'Por hora', per: 'por hora' },
  day: { option: 'Por día', per: 'por día' },
  week: { option: 'Por semana', per: 'por semana' },
  fortnight: { option: 'Por quincena', per: 'por quincena' },
  month: { option: 'Por mes', per: 'por mes' },
}
export const matchFieldLabels: Record<MatchField, string> = {
  phone: 'teléfono',
  email: 'email',
  tax_id: 'documento',
}
export function describeMatch(on: readonly MatchField[]): string {
  const labels = on.map((field) => `mismo ${matchFieldLabels[field]}`)
  const [first, ...rest] = labels
  if (first === undefined) return ''
  const capitalizedFirst = `M${first.slice(1)}`
  if (rest.length === 0) return capitalizedFirst
  if (rest.length === 1) return `${capitalizedFirst} y ${rest[0]}`
  return `${[capitalizedFirst, ...rest.slice(0, -1)].join(', ')} y ${rest.at(-1)}`
}
