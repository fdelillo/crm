import type { CategoryType } from '@/api/types'

// T-002-F301 (002/ui.md §14.3): a Record per contract enum, so a new type does not compile
// without its text. `one` names one category ("Nueva categoría de ingreso"), `section` heads its section (ui.md §16.3).
export const categoryTypeLabels: Record<
  CategoryType,
  { one: string; section: string }
> = {
  income: { one: 'Ingreso', section: 'Ingresos' },
  expense: { one: 'Egreso', section: 'Egresos' },
}
