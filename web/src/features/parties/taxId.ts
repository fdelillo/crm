import { isValidCuit } from '@/lib/cuit'
import { fieldMaximum } from '@/api/errorMessages'
import { countCodePoints } from '@/lib/textLength'

// T-003-F101 (003/NFR-F7, DD-8): normalize and format DNI/CUIT values for party forms.
export const taxIdDigits = (raw: string) => raw.replace(/[^0-9]/g, '')
export function taxIdProblem(
  raw: string,
): 'too_long' | 'invalid_format' | null {
  if (countCodePoints(raw) > (fieldMaximum('party', 'tax_id') ?? Infinity))
    return 'too_long'
  if (!/^[0-9.\- ]*$/.test(raw)) return 'invalid_format'
  return [7, 8, 11].includes(taxIdDigits(raw).length) ? null : 'invalid_format'
}
export function cuitCheckDigitWarning(raw: string): boolean {
  const digits = taxIdDigits(raw)
  return digits.length === 11 && !isValidCuit(digits)
}
export function formatTaxId(digits: string): {
  label: 'DNI' | 'CUIT o CUIL'
  text: string
} {
  if (digits.length === 11)
    return {
      label: 'CUIT o CUIL',
      text: `${digits.slice(0, 2)}-${digits.slice(2, 10)}-${digits.slice(10)}`,
    }
  return { label: 'DNI', text: digits.replace(/\B(?=(\d{3})+(?!\d))/g, '.') }
}
