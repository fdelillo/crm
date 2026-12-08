import { describe, expect, it } from 'vitest'
import {
  phoneExactForm,
  phoneNumberProblem,
  telHref,
  whatsAppHref,
} from './phones'

// T-003-F101 (003/INV-F12, DD-7): validate and construct phone links only from admitted forms.
describe('phoneExactForm', () => {
  it.each([
    ['11 4567-8901', '1145678901'],
    ['+54 9 11 4567-8901', '+5491145678901'],
    [' +1 (212) 555-0199 ', '+12125550199'],
    ['011 15 4567-8901', '0111545678901'],
    ['123456', '123456'],
    ['+123456789012345', '+123456789012345'],
  ])('normalizes %s to %s', (raw, normalized) => {
    expect(phoneExactForm(raw)).toBe(normalized)
  })

  // T-003-F101 (003/DD-7): a slash is outside the accepted phone syntax.
  it.each([
    '12345',
    '1234567890123456',
    '11-4567-89x1',
    '1 2+3456',
    '+',
    '',
    '11/4567-8901',
  ])('rejects %s', (raw) => {
    expect(phoneExactForm(raw)).toBeNull()
  })

  it('trims a tab at the ends before normalizing', () => {
    expect(phoneExactForm('\t11 4567-8901\t')).toBe('1145678901')
  })

  it('rejects a BOM prefix that trimSpace preserves', () => {
    expect(phoneExactForm('\uFEFF11 4567-8901')).toBeNull()
  })

  it('trims a final U+0085 like the server before normalizing', () => {
    expect(phoneExactForm('11 4567-8901\u0085')).toBe('1145678901')
  })

  it('rejects a tab between phone digits', () => {
    expect(phoneExactForm('11\t4567-8901')).toBeNull()
  })
})

describe('phoneNumberProblem', () => {
  // T-003-F201 (003/DD-7): server-compatible trimming distinguishes whitespace from BOM.
  // T-003-F101 (003/NFR-F7): phone length is counted in Unicode code points.
  // T-003-F101 (003/DD-7): a slash must be reported as an invalid format.
  it.each([
    ['', 'required'],
    ['\u0085', 'required'],
    ['\uFEFF', 'invalid_format'],
    ['1234567890123456789012345678901', 'too_long'],
    ['  123456789012345678901234567  ', 'too_long'],
    ['12345', 'invalid_format'],
    ['11 4567-8901', null],
    ['11\t4567-8901', 'invalid_format'],
    ['11/4567-8901', 'invalid_format'],
    ['1'.repeat(29) + '😀', 'invalid_format'],
  ] as const)('validates %j as %s', (raw, problem) => {
    expect(phoneNumberProblem(raw)).toBe(problem)
  })
})

describe('phone links', () => {
  it('builds telephone links from normalized numbers', () => {
    expect(telHref('011 15 4567-8901')).toBe('tel:0111545678901')
    expect(telHref('+54 9 11 4567-8901')).toBe('tel:+5491145678901')
    expect(telHref('11/4567-8901')).toBe('tel:1145678901')
  })

  it('requires a valid international WhatsApp number', () => {
    expect(whatsAppHref('5491145678901')).toBe('https://wa.me/5491145678901')
    expect(() => whatsAppHref('1234567')).toThrow()
    expect(() => whatsAppHref('549abc1234')).toThrow()
  })
})
