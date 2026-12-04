import { describe, expect, it } from 'vitest'
import {
  quoteDefaultsFormValues,
  quoteDefaultsSchema,
  toQuoteDefaultsUpdate,
  type QuoteDefaultsFormValues,
} from './schemas'

// T-002-F502 (002/FR-007, INV-F10, ui.md §14.7): validity is a whole number of days from 1 to 365; the
// terms are optional text of up to 2000 code points, measured on the trimmed value the PUT sends.
const invalidDays = 'Tiene que ser un número de días entre 1 y 365.'
const tooLong = 'Es demasiado largo (máximo 2.000 caracteres).'

function issuesOf(values: Partial<QuoteDefaultsFormValues>) {
  const result = quoteDefaultsSchema().safeParse({
    validity_days: '15',
    terms: '',
    ...values,
  })
  return result.success
    ? []
    : result.error.issues.map((issue) => [issue.path.join('.'), issue.message])
}

describe('quoteDefaultsSchema', () => {
  it('accepts a valid form', () => {
    expect(issuesOf({})).toEqual([])
  })

  it.each(['1', '30', '365', ' 15 ', '030'])('accepts %j days', (days) => {
    expect(issuesOf({ validity_days: days })).toEqual([])
  })

  it.each([
    '0',
    '366',
    'abc',
    '1.5',
    '-3',
    '1e2',
    '15 días',
    '٣٠',
    '99999999999999999999',
  ])('rejects %j days with the range message', (days) => {
    expect(issuesOf({ validity_days: days })).toEqual([
      ['validity_days', invalidDays],
    ])
  })

  it.each(['', '   ', '\u0085'])('requires the days (%j)', (days) => {
    expect(issuesOf({ validity_days: days })).toEqual([
      ['validity_days', 'Escribí la cantidad de días.'],
    ])
  })

  it('accepts terms of 2000 code points and rejects 2001', () => {
    expect(issuesOf({ terms: 'a'.repeat(2000) })).toEqual([])
    expect(issuesOf({ terms: 'a'.repeat(2001) })).toEqual([['terms', tooLong]])
  })

  it('counts an emoji as one character', () => {
    expect(issuesOf({ terms: '😀'.repeat(2000) })).toEqual([])
    expect(issuesOf({ terms: '😀'.repeat(2001) })).toEqual([['terms', tooLong]])
  })

  it('does not count the spaces around the terms', () => {
    expect(issuesOf({ terms: ` ${'a'.repeat(2000)}\n` })).toEqual([])
  })

  it('accepts empty terms and only spaces', () => {
    expect(issuesOf({ terms: '' })).toEqual([])
    expect(issuesOf({ terms: ' \n\t ' })).toEqual([])
  })
})

describe('toQuoteDefaultsUpdate', () => {
  it('sends the days as a number and the terms trimmed', () => {
    expect(
      toQuoteDefaultsUpdate({
        validity_days: ' 030 ',
        terms: '\n Pago contado \u0085',
      }),
    ).toEqual({ validity_days: 30, terms: 'Pago contado' })
  })

  it('keeps the line breaks inside the terms', () => {
    expect(
      toQuoteDefaultsUpdate({ validity_days: '15', terms: 'Uno\n\nDos' }).terms,
    ).toBe('Uno\n\nDos')
  })

  it.each(['', '   ', '\u0085\n　'])('sends null for the terms %j', (terms) => {
    expect(
      toQuoteDefaultsUpdate({ validity_days: '15', terms }).terms,
    ).toBeNull()
  })
})

describe('quoteDefaultsFormValues', () => {
  it('writes the days as text and a missing terms as an empty field', () => {
    expect(quoteDefaultsFormValues({ validity_days: 15, terms: null })).toEqual(
      {
        validity_days: '15',
        terms: '',
      },
    )
    expect(
      quoteDefaultsFormValues({ validity_days: 7, terms: 'Hola' }),
    ).toEqual({
      validity_days: '7',
      terms: 'Hola',
    })
  })
})
