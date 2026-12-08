import { fieldMaximum } from '@/api/errorMessages'
import { countCodePoints } from '@/lib/textLength'
import { trimSpace } from '@/lib/trimSpace'

// T-003-F101 (003/INV-F12, DD-7): admit only validated phone characters before making links.
export const MAX_PHONES = 5
const PHONE_CHARACTERS = /^[0-9+().\- ]*$/u
const digitsOnly = (value: string) => value.replace(/[^0-9]/g, '')
export function phoneExactForm(raw: string): string | null {
  const value = trimSpace(raw)
  if (!value || !PHONE_CHARACTERS.test(value) || value.slice(1).includes('+'))
    return null
  const digits = digitsOnly(value)
  if (digits.length < 6 || digits.length > 15) return null
  return `${value.startsWith('+') ? '+' : ''}${digits}`
}
export function phoneNumberProblem(
  raw: string,
): 'required' | 'too_long' | 'invalid_format' | null {
  if (!trimSpace(raw)) return 'required'
  if (
    countCodePoints(raw) > (fieldMaximum('party', 'phones.number') ?? Infinity)
  )
    return 'too_long'
  return phoneExactForm(raw) ? null : 'invalid_format'
}
export function telHref(number: string): string {
  const prefix = number.startsWith('+') ? '+' : ''
  return `tel:${prefix}${number.replace(/[^0-9]/g, '')}`
}
export function whatsAppHref(whatsappNumber: string): string {
  if (!/^[0-9]{8,15}$/.test(whatsappNumber))
    throw new Error('Invalid WhatsApp number')
  return `https://wa.me/${whatsappNumber}`
}
