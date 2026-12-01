import type { CategoryType } from '@/api/types'

// T-002-F301 (002/ui.md §14.3): a Record per contract enum, so a new type does not compile
// without its text. `singular` names one category ("Nuevo ... de ingreso"), `plural` heads its section.
export const categoryTypeLabels: Record<
  CategoryType,
  { singular: string; plural: string }
> = {
  income: { singular: 'Ingreso', plural: 'Ingresos' },
  expense: { singular: 'Egreso', plural: 'Egresos' },
}
