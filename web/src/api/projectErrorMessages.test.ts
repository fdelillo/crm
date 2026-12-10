import { describe, expect, it } from 'vitest'
import { toApiError } from './errors'
import {
  fieldErrorMessage,
  fieldMaximum,
  messageForError,
} from './errorMessages'
import { problem } from '@/test/fixtures'
import type { ErrorCode } from './types'

const error = (code: string, status = 400) =>
  toApiError({
    response: new Response(null, {
      status,
      headers: { 'Content-Type': 'application/problem+json' },
    }),
    body: problem(code as ErrorCode, status),
  })

// T-004-F101 (004/ui.md §13.2): contexts and field maximums of the project forms.
describe('project error messages', () => {
  it.each([
    ['name', 120],
    ['address', 300],
    ['description', 2000],
  ] as const)('uses the contract maximum for %s', (field, maximum) => {
    expect(fieldMaximum('project', field)).toBe(maximum)
    expect(fieldErrorMessage(field, 'too_long', 'project')).toContain(
      maximum === 2000 ? '2.000' : String(maximum),
    )
  })

  it('names the required and invalid fields of the form', () => {
    expect(fieldErrorMessage('name', 'required', 'project')).toBe(
      'Escribí el nombre del trabajo.',
    )
    expect(
      fieldErrorMessage('estimated_delivery_date', 'invalid_format', 'project'),
    ).toBe('Escribí una fecha válida.')
    expect(fieldErrorMessage('currency', 'invalid_value', 'project')).toBe(
      'Elegí la moneda.',
    )
  })

  it('does not blame a user when a project reference conflicts', () => {
    for (const context of ['project', 'projectCreate'] as const) {
      const message = messageForError(error('invalid_state', 409), context)
      expect(message.title).toBe('No pudimos guardar los datos.')
      expect(message.title).not.toMatch(/usuario/i)
      expect(message.retryable).toBe(false)
    }
  })

  it('does not say what was missing when a create names a reference the server refuses', () => {
    expect(messageForError(error('not_found', 404), 'projectCreate')).toEqual({
      title: 'No pudimos guardar los datos.',
      description: 'Revisá la información y probá de nuevo.',
      retryable: false,
    })
  })
})
