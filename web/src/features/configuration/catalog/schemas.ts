import type { Path } from 'react-hook-form'
import { z } from 'zod'
import { fieldErrorMessage } from '@/api/errorMessages'
import type {
  CatalogItem,
  CatalogItemCreate,
  CatalogItemUpdate,
  CatalogUnit,
  Currency,
  Money,
} from '@/api/types'
import { formatMoneyInput, parseMoneyInput } from '@/lib/money'
import { amountFormatMessage } from '@/lib/amountFormatMessage'
import { countCodePoints } from '@/lib/textLength'
import { trimSpace } from '@/lib/trimSpace'

export { amountFormatMessage } from '@/lib/amountFormatMessage'

// T-002-F401 (002/§14.5, §16.3, BR-F9, BR-F10, INV-F5, INV-F9, INV-F10, DD-F11): the form of a
// catalog item. `reference_price.amount_cents` holds the user's TEXT, not cents (DD-F11): the field
// name is the contract's path so a 422 applies directly; the cents come from parseMoneyInput.
export interface CatalogItemFormValues {
  name: string
  description: string
  unit: CatalogUnit
  unit_label: string
  reference_price: { amount_cents: string; currency: Currency }
}

export const catalogUnits: readonly CatalogUnit[] = [
  'unit',
  'square_meter',
  'linear_meter',
  'hour',
  'other',
]
/** The fields a 422 can name: the paths of the contract (002/§13.3). */
export const catalogItemFields = [
  'name',
  'description',
  'unit',
  'unit_label',
  'reference_price.amount_cents',
  'reference_price.currency',
] as const satisfies ReadonlyArray<Path<CatalogItemFormValues>>

const currencies: readonly Currency[] = ['ARS', 'USD']

// The text of the amount as a price: null = no price (empty text, BR-F9). An invalid text gives
// null too; the schema is what blocks it before anything is sent.
function priceOf(
  reference_price: CatalogItemFormValues['reference_price'],
): Money | null {
  const parsed = parseMoneyInput(reference_price.amount_cents)
  return parsed.ok
    ? { amount_cents: parsed.amountCents, currency: reference_price.currency }
    : null
}

// Texts are compared, counted and sent trimmed with trimSpace, the trim of the server (never .trim()).
// The input type is the values too: react-hook-form's resolver needs it (T-002-F402).
export function catalogItemSchema(): z.ZodType<
  CatalogItemFormValues,
  CatalogItemFormValues
> {
  return z
    .object({
      name: z.string(),
      description: z.string(),
      unit: z.enum(catalogUnits),
      unit_label: z.string(),
      reference_price: z.object({
        amount_cents: z.string(),
        currency: z.enum(currencies),
      }),
    })
    .superRefine((values, context) => {
      const add = (path: (string | number)[], message: string) =>
        context.addIssue({ code: 'custom', path, message })

      const name = trimSpace(values.name)
      if (name === '')
        add(['name'], fieldErrorMessage('name', 'required', 'catalogItem'))
      else if (countCodePoints(name) > 120)
        add(['name'], fieldErrorMessage('name', 'too_long', 'catalogItem'))

      if (countCodePoints(trimSpace(values.description)) > 1000)
        add(
          ['description'],
          fieldErrorMessage('description', 'too_long', 'catalogItem'),
        )

      if (values.unit === 'other') {
        const label = trimSpace(values.unit_label)
        if (label === '')
          add(
            ['unit_label'],
            fieldErrorMessage('unit_label', 'required', 'catalogItem'),
          )
        else if (countCodePoints(label) > 20)
          add(
            ['unit_label'],
            fieldErrorMessage('unit_label', 'too_long', 'catalogItem'),
          )
      }

      const amount = parseMoneyInput(values.reference_price.amount_cents)
      if (!amount.ok && amount.reason !== 'empty')
        add(
          ['reference_price', 'amount_cents'],
          amount.reason === 'too_large'
            ? fieldErrorMessage(
                'reference_price.amount_cents',
                'invalid_value',
                'catalogItem',
              )
            : amountFormatMessage,
        )
    }) as unknown as z.ZodType<CatalogItemFormValues, CatalogItemFormValues>
}

/** The body of POST /catalog-items: no price means null (and no currency); unit_label only with "Otra" (BR-F9, BR-F10). */
export function toCatalogItemCreate(
  values: CatalogItemFormValues,
): CatalogItemCreate {
  return {
    name: trimSpace(values.name),
    description: trimSpace(values.description) || null,
    unit: values.unit,
    ...(values.unit === 'other'
      ? { unit_label: trimSpace(values.unit_label) }
      : {}),
    reference_price: priceOf(values.reference_price),
  }
}

const samePrice = (a: Money | null, b: Money | null) =>
  a === b ||
  (a !== null &&
    b !== null &&
    a.amount_cents === b.amount_cents &&
    a.currency === b.currency)

/** Only the keys that changed; {} if nothing did (002/INV-F9). Never a null in name or unit. */
export function catalogItemChanges(
  initial: CatalogItem,
  values: CatalogItemFormValues,
): CatalogItemUpdate | Record<string, never> {
  const changes: CatalogItemUpdate = {}
  const name = trimSpace(values.name)
  if (name !== initial.name) changes.name = name

  const description = trimSpace(values.description) || null
  if (description !== initial.description) changes.description = description

  const unitChanged = values.unit !== initial.unit
  if (unitChanged) changes.unit = values.unit
  // Only "Otra" carries a unit name; leaving it, the server drops unit_label by itself (BR-F10).
  if (values.unit === 'other') {
    const label = trimSpace(values.unit_label)
    if (unitChanged || label !== initial.unit_label) changes.unit_label = label
  }

  const price = priceOf(values.reference_price)
  if (!samePrice(price, initial.reference_price))
    changes.reference_price = price
  return changes
}

/** The initial values: a new item proposes "Unidad" and the company's base currency (BR-F9). */
export function catalogItemFormValues(
  item: CatalogItem | null,
  baseCurrency: Currency,
): CatalogItemFormValues {
  return {
    name: item?.name ?? '',
    description: item?.description ?? '',
    unit: item?.unit ?? 'unit',
    unit_label: item?.unit_label ?? '',
    reference_price: {
      amount_cents: item?.reference_price
        ? formatMoneyInput(item.reference_price.amount_cents)
        : '',
      currency: item?.reference_price?.currency ?? baseCurrency,
    },
  }
}
