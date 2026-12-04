import { z } from 'zod'
import type { QuoteDefaults } from '@/api/types'

export interface QuoteDefaultsFormValues {
  validity_days: string
  terms: string
}
export const quoteDefaultsSchema = () =>
  z.object({ validity_days: z.string(), terms: z.string() })
export const toQuoteDefaultsUpdate = (
  _v: QuoteDefaultsFormValues,
): QuoteDefaults => ({ validity_days: 0, terms: null })
export const quoteDefaultsFormValues = (
  _q: QuoteDefaults,
): QuoteDefaultsFormValues => ({ validity_days: '', terms: '' })
