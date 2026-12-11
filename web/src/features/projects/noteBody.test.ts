import { describe, expect, it } from 'vitest'
import { noteBodyProblem, toNoteCreate } from './noteBody'

// T-004-F301 (004/§17, FR-006): the client checks what the server will check, in the same units.
describe('note body rules', () => {
  it('accepts from one to 2.000 code points, counted as the server counts them', () => {
    expect(noteBodyProblem('a')).toBeNull()
    expect(noteBodyProblem('a'.repeat(2000))).toBeNull()
    expect(noteBodyProblem('a'.repeat(2001))).toBe('too_long')
    // Emoji are one code point, two UTF-16 units: 2.000 of them fit.
    expect(noteBodyProblem('😀'.repeat(2000))).toBeNull()
    expect(noteBodyProblem('😀'.repeat(2001))).toBe('too_long')
  })

  it('counts the length before trimming, like the server', () => {
    expect(noteBodyProblem(`${' '.repeat(1999)}a`)).toBeNull()
    expect(noteBodyProblem(`${' '.repeat(2000)}a`)).toBe('too_long')
  })

  it('asks for text when there is none or only blanks', () => {
    expect(noteBodyProblem('')).toBe('required')
    expect(noteBodyProblem(' \n\t 　 ')).toBe('required')
  })

  it('refuses text the server would reject as malformed', () => {
    expect(noteBodyProblem('hola\u0000mundo')).toBe('invalid_value')
    // A lone surrogate is escaped by JSON.stringify and the server answers 400 to it.
    expect(noteBodyProblem('hola \ud83d')).toBe('invalid_value')
    expect(noteBodyProblem('\ude00 hola')).toBe('invalid_value')
    expect(noteBodyProblem('ok 😀')).toBeNull()
  })

  it('sends the trimmed text and keeps its inner spaces and breaks', () => {
    expect(toNoteCreate('  uno\n  dos  \n', 'id-1')).toEqual({
      request_id: 'id-1',
      body: 'uno\n  dos',
    })
  })
})
