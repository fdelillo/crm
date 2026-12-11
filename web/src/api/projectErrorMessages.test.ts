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
    // The text that names the project comes from the configured terminology (004/ui.md §3.1): this
    // one is the neutral fallback of a field the screen has no text for.
    expect(fieldErrorMessage('name', 'required', 'project')).toBe(
      'Escribí un nombre.',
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

  // T-004-F202/F203 (004/ui.md §13.1, H-F1): a 409 on an edit or a stage move names no cause.
  it('answers a conflict on an edit and on a stage move without naming a cause', () => {
    expect(
      messageForError(error('invalid_state', 409), 'projectUpdate'),
    ).toEqual({
      title: 'No pudimos guardar el cambio.',
      description:
        'El estado puede haber cambiado o esta corrección puede no estar permitida.',
      retryable: false,
    })
    expect(
      messageForError(error('invalid_state', 409), 'projectStage'),
    ).toEqual({
      title: 'No pudimos cambiar la etapa.',
      description:
        'Revisá la etapa y el estado actual antes de volver a intentar.',
      retryable: false,
    })
  })

  it('asks for the reason of a currency change and limits it to 2.000 characters', () => {
    expect(fieldMaximum('project', 'currency_change_reason')).toBe(2000)
    expect(
      fieldErrorMessage('currency_change_reason', 'required', 'project'),
    ).toBe('Escribí el motivo del cambio de moneda.')
    expect(
      fieldErrorMessage('currency_change_reason', 'too_long', 'project'),
    ).toContain('2.000')
  })
  // T-004-F301 (004/ui.md §13.2, §14.5): the note field, its maximum and a refused note.
  it('limits a note to 2.000 characters and words its field errors', () => {
    expect(fieldMaximum('projectNote', 'body')).toBe(2000)
    expect(fieldErrorMessage('body', 'too_long', 'projectNote')).toContain(
      '2.000',
    )
    expect(fieldErrorMessage('body', 'required', 'projectNote')).toBe(
      'Escribí la nota.',
    )
    expect(fieldErrorMessage('body', 'invalid_value', 'projectNote')).toBe(
      'Revisá este dato.',
    )
  })

  it('answers a refused note without naming a cause', () => {
    // The second sentence names the project: the screen takes it from the configured terminology.
    expect(messageForError(error('invalid_state', 409), 'projectNote')).toEqual(
      {
        title: 'No pudimos agregar la nota.',
        retryable: false,
      },
    )
  })
})
