import type { NoteCreate } from '@/api/types'
import { countCodePoints } from '@/lib/textLength'
import { trimSpace } from '@/lib/trimSpace'

const MAX_NOTE = 2000
// A surrogate that is not half of a pair, or a NUL: JSON would carry them and the server answers 400.
// With the u flag a valid pair reads as one code point, so only a lone half is a surrogate here.
const loneSurrogate = /[\ud800-\udfff]/u

export type NoteBodyProblem = 'required' | 'too_long' | 'invalid_value'

// T-004-F301 (004/§17, FR-006): the same order of checks as the server — blanks, then well-formed
// text, then length counted before trimming — so a field error means the same on both sides.
export function noteBodyProblem(text: string): NoteBodyProblem | null {
  if (trimSpace(text) === '') return 'required'
  if (text.includes('\u0000') || loneSurrogate.test(text))
    return 'invalid_value'
  if (countCodePoints(text) > MAX_NOTE) return 'too_long'
  return null
}

export function toNoteCreate(text: string, requestId: string): NoteCreate {
  return { request_id: requestId, body: trimSpace(text) }
}
