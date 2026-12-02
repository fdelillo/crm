import type { CatalogItem, CatalogUnit } from '@/api/types'
import { formatMoney } from '@/lib/money'

// T-002-F401 (002/ui.md §14.5, §16.3): a Record per contract enum, so a new unit does not compile
// without its text. `option` is the radio label; `per` completes "por …" ("Otra" uses the item's unit_label).
export const catalogUnitLabels: Record<
  CatalogUnit,
  { option: string; per: string }
> = {
  unit: { option: 'Unidad', per: 'unidad' },
  square_meter: { option: 'm²', per: 'm²' },
  linear_meter: { option: 'Metro lineal', per: 'metro lineal' },
  hour: { option: 'Hora', per: 'hora' },
  other: { option: 'Otra', per: 'otra unidad' },
}

/** "USD 4.500,00 por unidad" / "Por m² · Sin precio de referencia" (INV-F5: only formatMoney writes the amount). */
export function describeCatalogPrice(
  item: Pick<CatalogItem, 'unit' | 'unit_label' | 'reference_price'>,
): string {
  const per =
    item.unit === 'other' && item.unit_label
      ? item.unit_label
      : catalogUnitLabels[item.unit].per
  if (!item.reference_price) return `Por ${per} · Sin precio de referencia`
  const { amount_cents, currency } = item.reference_price
  return `${formatMoney(amount_cents, currency)} por ${per}`
}
