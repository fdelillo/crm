import { describe, expect, it } from 'vitest'
import { toApiError } from './errors'
import {
  fieldErrorMessage,
  fieldMaximum,
  messageForError,
} from './errorMessages'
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
  it.each([
    ['name', 120, 121],
    ['tax_id', 20, 21],
  ] as const)('uses the contract maximum for %s', (field, maximum, tooLong) => {
    expect(fieldMaximum('party', field)).toBe(maximum)
    expect('x'.repeat(tooLong).length).toBeGreaterThan(
      fieldMaximum('party', field) ?? Infinity,
    )
  })

  it('uses neutral not-found and forbidden text for party contexts', () => {
    const notFound = {
      title: 'No encontramos a esta persona o empresa.',
      description:
        'Puede que ya no esté en tu agenda o que el enlace esté mal.',
      retryable: false,
    }
    for (const context of [
      'party',
      'partyRole',
      'partyArchive',
      'partyRestore',
    ] as const) {
      const message = messageForError(error('not_found'), context)
      expect(message).toEqual(notFound)
      expect(`${message.title} ${message.description}`).not.toMatch(
        /empleado|socio|otro rol/i,
      )
    }
    expect(messageForError(error('forbidden', 403), 'party')).toEqual({
      title: 'No tenés permiso para hacer esto.',
      description: 'Si lo necesitás, pedíselo a un administrador.',
      retryable: false,
    })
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
    expect(fieldErrorMessage('name', 'too_long', 'party')).toBe(
      'Es demasiado largo (máximo 120 caracteres).',
    )
    expect(fieldErrorMessage('tax_id', 'too_long', 'party')).toBe(
      'Es demasiado largo (máximo 20 caracteres).',
    )
    expect(fieldErrorMessage('phones', 'too_long', 'party')).toBe(
      'Podés cargar hasta 5 teléfonos.',
    )
    expect(fieldErrorMessage('phones.4.label', 'too_long', 'party')).toBe(
      'Es demasiado largo (máximo 30 caracteres).',
    )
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
      fieldErrorMessage('reference_pay.amount', 'required', 'referencePay'),
    ).toBe('Escribí el importe.')
    expect(
      fieldErrorMessage(
        'employee_reference_pay.amount.amount_cents',
        'required',
        'referencePay',
      ),
    ).toBe('Escribí el importe.')
    expect(fieldErrorMessage('amount', 'required', 'referencePay')).toBe(
      'Escribí el importe.',
    )
    expect(
      fieldErrorMessage('reference_pay.period', 'required', 'referencePay'),
    ).toBe('Elegí el período.')
    expect(fieldErrorMessage('tax_id', 'invalid_format')).toBe(
      'El CUIT tiene 11 números (podés escribirlo con o sin guiones).',
    )
  })

  it.each([
    ['name', 'required', 'Escribí el nombre.'],
    ['name', 'too_long', 'Es demasiado largo (máximo 120 caracteres).'],
    ['name', 'invalid_value', 'Revisá este dato.'],
    ['kind', 'invalid_value', 'Elegí persona o empresa.'],
    ['tax_id', 'too_long', 'Es demasiado largo (máximo 20 caracteres).'],
    [
      'tax_id',
      'invalid_format',
      'Escribí 7 u 8 números (DNI) u 11 (CUIT o CUIL).',
    ],
    ['email', 'too_long', 'Es demasiado largo (máximo 254 caracteres).'],
    [
      'email',
      'invalid_format',
      'Ingresá un email válido, por ejemplo nombre@empresa.com',
    ],
    ['address', 'too_long', 'Es demasiado largo (máximo 300 caracteres).'],
    ['address', 'invalid_value', 'Revisá este dato.'],
    ['notes', 'too_long', 'Es demasiado largo (máximo 2.000 caracteres).'],
    ['notes', 'invalid_value', 'Revisá este dato.'],
    ['phones', 'required', 'Cargá al menos un teléfono o un email.'],
    ['phones', 'too_long', 'Podés cargar hasta 5 teléfonos.'],
    ['phones.4.number', 'required', 'Escribí el número o quitá esta fila.'],
    [
      'phones.4.number',
      'too_long',
      'Es demasiado largo (máximo 30 caracteres).',
    ],
    [
      'phones.4.number',
      'invalid_format',
      'Escribí entre 6 y 15 números. Podés usar espacios, guiones, puntos, paréntesis y un + al principio.',
    ],
    ['phones.4.number', 'invalid_value', 'Ese número ya está en la lista.'],
    [
      'phones.4.label',
      'too_long',
      'Es demasiado largo (máximo 30 caracteres).',
    ],
    ['phones.4.label', 'invalid_value', 'Revisá este dato.'],
    ['roles', 'required', 'Elegí al menos un rol.'],
    ['reference_pay.amount', 'required', 'Escribí el importe.'],
    [
      'employee_reference_pay.amount.amount_cents',
      'required',
      'Escribí el importe.',
    ],
    ['amount', 'required', 'Escribí el importe.'],
    ['amount.amount_cents', 'invalid_value', 'El importe es demasiado grande.'],
    ['amount.currency', 'required', 'Elegí la moneda.'],
    ['amount.currency', 'invalid_value', 'Elegí la moneda.'],
    ['period', 'required', 'Elegí el período.'],
    ['period', 'invalid_value', 'Elegí el período.'],
  ] as const)('maps §13.2 field %s / %s', (field, code, expected) => {
    const scope =
      field === 'amount' ||
      field.startsWith('amount.') ||
      field === 'period' ||
      field.startsWith('reference_pay.') ||
      field.startsWith('employee_reference_pay.')
        ? 'referencePay'
        : 'party'
    expect(fieldErrorMessage(field, code, scope)).toBe(expected)
  })
})
