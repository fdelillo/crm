import { describe, expect, it } from 'vitest'

import type { CatalogUnit } from '@/api/types'
import { buildCatalogItem } from '@/test/configuration'

import { catalogUnitLabels, describeCatalogPrice } from './labels'

// T-002-F401 (002/§14.5, §16.3, INV-F5, DD-F8): the texts of the catalog units and of a price.
// formatMoney separates the currency code from the amount with a no-break space (U+00A0), as Intl does.
describe('catalogUnitLabels', () => {
  it('has the option text and the "por …" text of every unit', () => {
    const labels: Record<CatalogUnit, { option: string; per: string }> = {
      unit: { option: 'Unidad', per: 'unidad' },
      square_meter: { option: 'm²', per: 'm²' },
      linear_meter: { option: 'Metro lineal', per: 'metro lineal' },
      hour: { option: 'Hora', per: 'hora' },
      other: { option: 'Otra', per: 'otra unidad' },
    }
    expect(catalogUnitLabels).toEqual(labels)
  })
})

describe('describeCatalogPrice', () => {
  it('says there is no reference price, with the unit', () => {
    expect(
      describeCatalogPrice(buildCatalogItem({ unit: 'square_meter' })),
    ).toBe('Por m² · Sin precio de referencia')
  })

  it('writes the price in dollars per unit', () => {
    expect(
      describeCatalogPrice(
        buildCatalogItem({
          unit: 'unit',
          reference_price: { amount_cents: 450000, currency: 'USD' },
        }),
      ),
    ).toBe('USD\u00a04.500,00 por unidad')
  })

  it('writes the price in pesos per the unit name of "Otra"', () => {
    expect(
      describeCatalogPrice(
        buildCatalogItem({
          unit: 'other',
          unit_label: 'jornada',
          reference_price: { amount_cents: 2500000, currency: 'ARS' },
        }),
      ),
    ).toBe('ARS\u00a025.000,00 por jornada')
  })

  it('shows a price of zero as such', () => {
    expect(
      describeCatalogPrice(
        buildCatalogItem({
          unit: 'hour',
          reference_price: { amount_cents: 0, currency: 'ARS' },
        }),
      ),
    ).toBe('ARS\u00a00,00 por hora')
  })

  it('names "Otra" without a unit name with a neutral text', () => {
    expect(
      describeCatalogPrice(
        buildCatalogItem({ unit: 'other', unit_label: null }),
      ),
    ).toBe('Por otra unidad · Sin precio de referencia')
  })
})
