import { describe, expect, it } from 'vitest'

import { buildCatalogItem } from '@/test/configuration'

import type { CatalogItemFormValues } from './schemas'
import {
  catalogItemChanges,
  catalogItemFormValues,
  catalogItemSchema,
  toCatalogItemCreate,
} from './schemas'

// T-002-F401 (002/§14.5, BR-F9, BR-F10, INV-F5, INV-F9, INV-F10, DD-F8, DD-F11): the form of a catalog item.
function values(
  overrides: Partial<CatalogItemFormValues> = {},
  price: Partial<CatalogItemFormValues['reference_price']> = {},
): CatalogItemFormValues {
  return {
    name: 'Portón corredizo',
    description: '',
    unit: 'unit',
    unit_label: '',
    ...overrides,
    reference_price: { amount_cents: '', currency: 'USD', ...price },
  }
}

// The first issue of the schema: its path (the contract's field) and its message.
function firstIssue(input: CatalogItemFormValues) {
  const result = catalogItemSchema().safeParse(input)
  if (result.success) return null
  const issue = result.error.issues[0]
  if (!issue) throw new Error('a failed parse always has an issue')
  return { path: issue.path.join('.'), message: issue.message }
}

describe('catalogItemSchema', () => {
  it('requires a name, counted trimmed', () => {
    expect(firstIssue(values({ name: '   ' }))).toEqual({
      path: 'name',
      message: 'Escribí un nombre.',
    })
  })

  it('accepts a name of 120 code points and rejects 121 (INV-F10)', () => {
    expect(firstIssue(values({ name: '😀'.repeat(120) }))).toBeNull()
    expect(firstIssue(values({ name: '😀'.repeat(121) }))).toEqual({
      path: 'name',
      message: 'Es demasiado largo (máximo 120 caracteres).',
    })
  })

  it('accepts a description of 1.000 code points and rejects 1.001', () => {
    expect(firstIssue(values({ description: '😀'.repeat(1000) }))).toBeNull()
    expect(firstIssue(values({ description: '😀'.repeat(1001) }))).toEqual({
      path: 'description',
      message: 'Es demasiado largo (máximo 1.000 caracteres).',
    })
  })

  it('requires the unit name with "Otra" (BR-F10)', () => {
    expect(firstIssue(values({ unit: 'other', unit_label: '  ' }))).toEqual({
      path: 'unit_label',
      message: 'Escribí el nombre de la unidad, por ejemplo «jornada».',
    })
  })

  it('accepts a unit name of 20 code points and rejects 21 (INV-F10)', () => {
    expect(
      firstIssue(values({ unit: 'other', unit_label: '😀'.repeat(20) })),
    ).toBeNull()
    expect(
      firstIssue(values({ unit: 'other', unit_label: '😀'.repeat(21) })),
    ).toEqual({
      path: 'unit_label',
      message: 'Es demasiado largo (máximo 20 caracteres).',
    })
  })

  it('ignores the unit name with any other unit (BR-F10)', () => {
    expect(
      firstIssue(values({ unit: 'hour', unit_label: '😀'.repeat(21) })),
    ).toBeNull()
    expect(
      firstIssue(values({ unit: 'hour', unit_label: 'jornada' })),
    ).toBeNull()
  })

  it('treats an empty or blank amount as no price (BR-F9)', () => {
    expect(firstIssue(values({}, { amount_cents: '' }))).toBeNull()
    expect(firstIssue(values({}, { amount_cents: '   ' }))).toBeNull()
  })

  it('accepts an es-AR amount, "0,00" included, and the dot-decimal of a numeric keypad (DD-F8)', () => {
    expect(firstIssue(values({}, { amount_cents: '4.500,50' }))).toBeNull()
    expect(firstIssue(values({}, { amount_cents: '0,00' }))).toBeNull()
    expect(firstIssue(values({}, { amount_cents: '4500.50' }))).toBeNull()
  })

  it('explains an amount with a wrong format, on the amount field', () => {
    expect(firstIssue(values({}, { amount_cents: 'abc' }))).toEqual({
      path: 'reference_price.amount_cents',
      message:
        'Escribí el importe con coma para los centavos, por ejemplo 4.500,50.',
    })
  })

  it('rejects an amount above 2^53 - 1 cents (ADR-029)', () => {
    expect(
      firstIssue(values({}, { amount_cents: '90.071.992.547.409,91' })),
    ).toBeNull()
    expect(
      firstIssue(values({}, { amount_cents: '90.071.992.547.409,92' })),
    ).toEqual({
      path: 'reference_price.amount_cents',
      message: 'El importe es demasiado grande.',
    })
  })

  it('ignores the currency when there is no amount', () => {
    expect(
      firstIssue(values({}, { amount_cents: '', currency: 'ARS' })),
    ).toBeNull()
  })
})

describe('toCatalogItemCreate', () => {
  it('sends reference_price null with no amount, and no currency (BR-F9)', () => {
    expect(toCatalogItemCreate(values()).reference_price).toBeNull()
  })

  it('sends the amount in cents with its currency', () => {
    expect(
      toCatalogItemCreate(
        values({}, { amount_cents: '4.500,50', currency: 'USD' }),
      ).reference_price,
    ).toEqual({ amount_cents: 450050, currency: 'USD' })
  })

  it('keeps a price of zero', () => {
    expect(
      toCatalogItemCreate(values({}, { amount_cents: '0,00', currency: 'ARS' }))
        .reference_price,
    ).toEqual({ amount_cents: 0, currency: 'ARS' })
  })

  it('sends a blank description as null and a written one trimmed', () => {
    expect(
      toCatalogItemCreate(values({ description: '  ' })).description,
    ).toBeNull()
    expect(
      toCatalogItemCreate(values({ description: '  Con motor  ' })).description,
    ).toBe('Con motor')
  })

  it('sends the trimmed name', () => {
    expect(toCatalogItemCreate(values({ name: '  Portón  ' })).name).toBe(
      'Portón',
    )
  })

  it('does not send unit_label with a unit other than "Otra" (BR-F10)', () => {
    const body = toCatalogItemCreate(
      values({ unit: 'hour', unit_label: 'jornada' }),
    )
    expect(body).not.toHaveProperty('unit_label')
    expect(body.unit).toBe('hour')
  })

  it('sends the trimmed unit_label with "Otra"', () => {
    expect(
      toCatalogItemCreate(values({ unit: 'other', unit_label: ' jornada ' })),
    ).toMatchObject({ unit: 'other', unit_label: 'jornada' })
  })
})

describe('catalogItemChanges', () => {
  const priced = buildCatalogItem({
    name: 'Portón corredizo',
    description: 'Con motor',
    reference_price: { amount_cents: 450000, currency: 'USD' },
  })
  const same = () => catalogItemFormValues(priced, 'ARS')

  it('is {} with no changes (INV-F9)', () => {
    expect(catalogItemChanges(priced, same())).toEqual({})
  })

  it('is {} for an item with no price, no description and a blank form', () => {
    const bare = buildCatalogItem()
    expect(
      catalogItemChanges(bare, catalogItemFormValues(bare, 'ARS')),
    ).toEqual({})
  })

  it('sends only the price when only it changed', () => {
    const edited = same()
    edited.reference_price.amount_cents = '5.000,00'
    expect(catalogItemChanges(priced, edited)).toEqual({
      reference_price: { amount_cents: 500000, currency: 'USD' },
    })
  })

  it('sends the price when only the currency changed', () => {
    const edited = same()
    edited.reference_price.currency = 'ARS'
    expect(catalogItemChanges(priced, edited)).toEqual({
      reference_price: { amount_cents: 450000, currency: 'ARS' },
    })
  })

  it('sends reference_price null when the amount was cleared', () => {
    const edited = same()
    edited.reference_price.amount_cents = ''
    expect(catalogItemChanges(priced, edited)).toEqual({
      reference_price: null,
    })
  })

  it('adds a price to an item that had none', () => {
    const bare = buildCatalogItem()
    const edited = catalogItemFormValues(bare, 'ARS')
    edited.reference_price.amount_cents = '10'
    expect(catalogItemChanges(bare, edited)).toEqual({
      reference_price: { amount_cents: 1000, currency: 'ARS' },
    })
  })

  it('sends only unit when going from "Otra" to another unit (the server drops unit_label)', () => {
    const other = buildCatalogItem({ unit: 'other', unit_label: 'jornada' })
    const edited = {
      ...catalogItemFormValues(other, 'ARS'),
      unit: 'unit' as const,
    }
    expect(catalogItemChanges(other, edited)).toEqual({ unit: 'unit' })
  })

  it('sends unit and unit_label when going from "Hora" to "Otra"', () => {
    const hour = buildCatalogItem({ unit: 'hour' })
    const edited = {
      ...catalogItemFormValues(hour, 'ARS'),
      unit: 'other' as const,
      unit_label: ' jornada ',
    }
    expect(catalogItemChanges(hour, edited)).toEqual({
      unit: 'other',
      unit_label: 'jornada',
    })
  })

  it('sends only unit_label when it changed and the unit stays "Otra"', () => {
    const other = buildCatalogItem({ unit: 'other', unit_label: 'jornada' })
    const edited = {
      ...catalogItemFormValues(other, 'ARS'),
      unit_label: 'semana',
    }
    expect(catalogItemChanges(other, edited)).toEqual({ unit_label: 'semana' })
  })

  it('ignores text left in unit_label under a unit other than "Otra"', () => {
    const edited = { ...same(), unit_label: 'jornada' }
    expect(catalogItemChanges(priced, edited)).toEqual({})
  })

  it('sends description null when it was cleared, never name or unit null (INV-F9)', () => {
    const edited = { ...same(), description: '  ' }
    const changes = catalogItemChanges(priced, edited)
    expect(changes).toEqual({ description: null })
    expect(changes).not.toHaveProperty('name')
    expect(changes).not.toHaveProperty('unit')
  })

  it('sends the trimmed name only when it really changed', () => {
    expect(
      catalogItemChanges(priced, { ...same(), name: '  Portón corredizo  ' }),
    ).toEqual({})
    expect(
      catalogItemChanges(priced, { ...same(), name: ' Portón doble ' }),
    ).toEqual({ name: 'Portón doble' })
  })
})

describe('catalogItemFormValues', () => {
  it('proposes unit "Unidad", the base currency and no amount for a new item (BR-F9)', () => {
    expect(catalogItemFormValues(null, 'USD')).toEqual({
      name: '',
      description: '',
      unit: 'unit',
      unit_label: '',
      reference_price: { amount_cents: '', currency: 'USD' },
    })
  })

  it('loads an item with a price, the amount written with formatMoneyInput', () => {
    const item = buildCatalogItem({
      name: 'Soldadura',
      description: 'Por jornada',
      unit: 'other',
      unit_label: 'jornada',
      reference_price: { amount_cents: 450000, currency: 'USD' },
    })
    expect(catalogItemFormValues(item, 'ARS')).toEqual({
      name: 'Soldadura',
      description: 'Por jornada',
      unit: 'other',
      unit_label: 'jornada',
      reference_price: { amount_cents: '4.500,00', currency: 'USD' },
    })
  })

  it('uses the base currency for an item with no price', () => {
    expect(
      catalogItemFormValues(buildCatalogItem(), 'ARS').reference_price,
    ).toEqual({ amount_cents: '', currency: 'ARS' })
  })
})
