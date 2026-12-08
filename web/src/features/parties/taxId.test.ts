import { describe, expect, it } from 'vitest'
import {
  cuitCheckDigitWarning,
  formatTaxId,
  taxIdDigits,
  taxIdProblem,
} from './taxId'

// T-003-F101 (003/NFR-F7, DD-8): validate, warn about and format party documents.
describe('taxIdDigits', () => {
  it('keeps only digits from a document', () => {
    expect(taxIdDigits('20-12345678-3')).toBe('20123456783')
  })
})

describe('taxIdProblem', () => {
  // T-003-F101 (003/NFR-F7): document length is counted in Unicode code points.
  it.each([
    ['20-12345678-3', null],
    ['12.345.678', null],
    ['1234567', null],
    ['20 12345678 3', null],
    ['123456789', 'invalid_format'],
    ['20/12345678/3', 'invalid_format'],
    ['20\t12345678\t3', 'invalid_format'],
    ['20\u00a012345678\u00a03', 'invalid_format'],
    ['123456789012345678901', 'too_long'],
    ['1'.repeat(19) + '😀', 'invalid_format'],
  ] as const)('validates %j as %s', (raw, problem) => {
    expect(taxIdProblem(raw)).toBe(problem)
  })
})

describe('CUIT check digit warning', () => {
  it('warns only for an invalid CUIT, not a valid CUIT or DNI', () => {
    expect(cuitCheckDigitWarning('30-12345678-1')).toBe(false)
    expect(cuitCheckDigitWarning('30-12345678-2')).toBe(true)
    expect(cuitCheckDigitWarning('12.345.678')).toBe(false)
  })
})

describe('formatTaxId', () => {
  it.each([
    ['20123456783', { label: 'CUIT o CUIL', text: '20-12345678-3' }],
    ['12345678', { label: 'DNI', text: '12.345.678' }],
    ['1234567', { label: 'DNI', text: '1.234.567' }],
  ] as const)('formats %s', (digits, formatted) => {
    expect(formatTaxId(digits)).toEqual(formatted)
  })
})
