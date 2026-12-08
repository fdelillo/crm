import { describe, expect, it } from 'vitest'
import { toApiError } from './errors'
import { fieldErrorMessage, messageForError } from './errorMessages'
import { problem } from '@/test/fixtures'
import type { ErrorCode } from './types'

const response = (status: number) =>
  new Response(null, {
    status,
    headers: { 'Content-Type': 'application/problem+json' },
  })

const error = (code: string, status = 400) =>
  toApiError({
    response: response(status),
    body: problem(code as ErrorCode, status),
  })

// T-003-F101 (003/INV-F10, ui.md §13): party errors stay neutral about hidden roles.
describe('party error messages', () => {
  it('uses neutral not-found and forbidden text for party contexts', () => {
    expect(messageForError(error('not_found'), 'party').title).toBe(
      'No encontramos a esta persona o empresa.',
    )
    for (const context of [
      'partyRole',
      'partyArchive',
      'partyRestore',
    ] as const) {
      const message = messageForError(error('forbidden', 403), context)
      expect(`${message.title} ${message.description}`).not.toMatch(
        /empleado|socio|otro rol/i,
      )
    }
    expect(messageForError(error('forbidden', 403), 'partyRole')).toEqual({
      title: 'No tenés permiso para cambiar ese rol.',
      description: 'Si hace falta, pedíselo a un administrador.',
      retryable: false,
    })
    expect(messageForError(error('forbidden', 403), 'partyArchive')).toEqual({
      title: 'No podés archivar a esta persona o empresa.',
      description: 'Para darlo de baja, pedíselo a un administrador.',
      retryable: false,
    })
    expect(messageForError(error('forbidden', 403), 'partyRestore')).toEqual({
      title: 'No podés restaurar a esta persona o empresa.',
      description: 'Pedíselo a un administrador.',
      retryable: false,
    })
  })

  it('specializes invalid-state only for party roles', () => {
    expect(
      messageForError(error('invalid_state', 409), 'partyRole').title,
    ).toBe('No se puede quitar el único rol.')
    expect(messageForError(error('invalid_state', 409), 'stage').title).toBe(
      'No pudimos hacer ese cambio en las etapas.',
    )
  })

  it('maps party and reference-pay field errors with shared maximums', () => {
    expect(fieldErrorMessage('phones.3.number', 'invalid_value', 'party')).toBe(
      'Ese número ya está en la lista.',
    )
    expect(
      fieldErrorMessage('phones.0.number', 'invalid_format', 'party'),
    ).toBe(
      'Escribí entre 6 y 15 números. Podés usar espacios, guiones, puntos, paréntesis y un + al principio.',
    )
    expect(fieldErrorMessage('tax_id', 'invalid_format', 'party')).toBe(
      'Escribí 7 u 8 números (DNI) u 11 (CUIT o CUIL).',
    )
    expect(fieldErrorMessage('notes', 'too_long', 'party')).toBe(
      'Es demasiado largo (máximo 2.000 caracteres).',
    )
    expect(
      fieldErrorMessage(
        'employee_reference_pay.amount.amount_cents',
        'invalid_value',
        'referencePay',
      ),
    ).toBe('El importe es demasiado grande.')
    expect(
      fieldErrorMessage('reference_pay.period', 'required', 'referencePay'),
    ).toBe('Elegí el período.')
    expect(fieldErrorMessage('tax_id', 'invalid_format')).toBe(
      'El CUIT tiene 11 números (podés escribirlo con o sin guiones).',
    )
  })
})
