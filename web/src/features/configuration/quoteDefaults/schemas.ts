import { z } from 'zod'
import { fieldErrorMessage, fieldMaximum } from '@/api/errorMessages'
import type { QuoteDefaults } from '@/api/types'
import { countCodePoints } from '@/lib/textLength'
import { trimSpace } from '@/lib/trimSpace'

// T-002-F502 (002/FR-007, INV-F10, ui.md §14.7): the form of the quote defaults. Both fields hold the
// user's TEXT; `toQuoteDefaultsUpdate` is what turns it into the body of the PUT.
export interface QuoteDefaultsFormValues {
  validity_days: string
  terms: string
}

/** The fields a 422 can name: the paths of the contract (002/§13.3). */
export const quoteDefaultsFields = ['validity_days', 'terms'] as const

const minDays = 1
const maxDays = 365

// Whole days written with ASCII digits (\d without the `u` flag), 1 to 365; leading zeros are fine.
function validDays(text: string): boolean {
  if (!/^\d+$/.test(text)) return false
  const days = Number(text)
  return days >= minDays && days <= maxDays
}

// The terms are judged like the server does (normalizeOptionalText): empty after trimSpace is "no terms",
// and the length counts code points of the value the PUT sends, trimmed.
export function quoteDefaultsSchema(): z.ZodType<
  QuoteDefaultsFormValues,
  QuoteDefaultsFormValues
> {
  return z
    .object({ validity_days: z.string(), terms: z.string() })
    .superRefine((values, context) => {
      const days = trimSpace(values.validity_days)
      const daysMessage =
        days === ''
          ? fieldErrorMessage('validity_days', 'required', 'quoteDefaults')
          : validDays(days)
            ? null
            : fieldErrorMessage(
                'validity_days',
                'invalid_value',
                'quoteDefaults',
              )
      if (daysMessage)
        context.addIssue({
          code: 'custom',
          path: ['validity_days'],
          message: daysMessage,
        })
      if (
        countCodePoints(trimSpace(values.terms)) >
        (fieldMaximum('quoteDefaults', 'terms') ?? Infinity)
      )
        context.addIssue({
          code: 'custom',
          path: ['terms'],
          message: fieldErrorMessage('terms', 'too_long', 'quoteDefaults'),
        })
    }) as unknown as z.ZodType<QuoteDefaultsFormValues, QuoteDefaultsFormValues>
}

/** The body of the PUT: the days as a number, the terms trimmed, and null when nothing is left. */
export function toQuoteDefaultsUpdate(
  values: QuoteDefaultsFormValues,
): QuoteDefaults {
  return {
    validity_days: Number(trimSpace(values.validity_days)),
    terms: trimSpace(values.terms) || null,
  }
}

export function quoteDefaultsFormValues(
  defaults: QuoteDefaults,
): QuoteDefaultsFormValues {
  return {
    validity_days: String(defaults.validity_days),
    terms: defaults.terms ?? '',
  }
}
