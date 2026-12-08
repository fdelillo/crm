import { describe, expect, it } from 'vitest'

import type { Party } from '@/api/types'
import { amountFormatMessage } from '@/lib/amountFormatMessage'

import type { PartyFormValues } from './schemas'
import {
  duplicateProbe,
  partyChanges,
  partyFormSchema,
  partyFormValues,
  toPartyCreate,
} from './schemas'

// T-003-F201 (003/BR-F3, BR-F18–F20, INV-F5, INV-F6, NFR-F7, DD-F15): pure party form rules and payloads.
const baseValues = (
  overrides: Partial<PartyFormValues> = {},
): PartyFormValues => ({
  name: 'Juan Pérez',
  kind: 'person',
  tax_id: '',
  email: '',
  address: '',
  notes: '',
  phones: [{ number: '11 4567-8901', label: '' }],
  roles: ['customer'],
  employee_reference_pay: {
    amount: { amount_cents: '', currency: 'ARS' },
    period: '',
  },
  ...overrides,
})

function issue(
  values: PartyFormValues,
  mode: 'create' | 'edit' = 'create',
  manageableRoles: PartyFormValues['roles'] = ['customer', 'supplier'],
) {
  const result = partyFormSchema({ mode, manageableRoles }).safeParse(values)
  if (result.success) return null
  const first = result.error.issues[0]
  if (!first) throw new Error('a failed parse always has an issue')
  return { path: first.path.join('.'), message: first.message }
}

const party = (overrides: Partial<Party> = {}): Party => ({
  id: 'party-uuid',
  name: 'Juan Pérez',
  kind: 'person',
  tax_id: null,
  phones: [{ number: '11 4567-8901', label: 'Celular', whatsapp_number: null }],
  email: 'juan@example.test',
  address: null,
  notes: null,
  roles: [{ role: 'customer' }],
  archived: false,
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
  ...overrides,
})

describe('partyFormSchema', () => {
  it('accepts a customer create form with a name and phone', () => {
    expect(issue(baseValues(), 'create', ['customer', 'supplier'])).toBeNull()
  })

  it.each(['', '   ', '\u0085'])(
    'requires a name after trimSpace (%j)',
    (name) => {
      expect(issue(baseValues({ name }))).toMatchObject({
        path: 'name',
        message: 'Escribí el nombre.',
      })
    },
  )

  it('accepts 120 ñ after removing a leading space', () => {
    expect(issue(baseValues({ name: ` ${'ñ'.repeat(120)}` }))).toBeNull()
    expect(issue(baseValues({ name: 'ñ'.repeat(121) }))).toMatchObject({
      path: 'name',
      message: 'Es demasiado largo (máximo 120 caracteres).',
    })
  })

  it('counts trimmed notes and phone labels in code points', () => {
    expect(issue(baseValues({ notes: `${'n'.repeat(2000)}\n` }))).toBeNull()
    expect(issue(baseValues({ address: `${'c'.repeat(300)}\n` }))).toBeNull()
    expect(
      issue(
        baseValues({
          phones: [{ number: '11 4567-8901', label: `${'x'.repeat(30)} ` }],
        }),
      ),
    ).toBeNull()
  })

  it('requires at least one phone or email and accepts email alone', () => {
    expect(issue(baseValues({ phones: [{ number: '', label: '' }] }))).toEqual({
      path: 'phones.0.number',
      message: 'Cargá al menos un teléfono o un email.',
    })
    expect(
      issue(
        baseValues({
          phones: [{ number: '', label: '' }],
          email: 'ana@example.test',
        }),
      ),
    ).toBeNull()
  })

  it('ignores a fully blank phone row and catches a label without a number', () => {
    expect(
      issue(
        baseValues({
          phones: [
            { number: '11 4567-8901', label: '' },
            { number: '', label: '' },
            { number: '011 4567-8901', label: '' },
          ],
        }),
      ),
    ).toBeNull()
    expect(
      issue(baseValues({ phones: [{ number: '', label: 'Taller' }] })),
    ).toEqual({
      path: 'phones.0.number',
      message: 'Escribí el número o quitá esta fila.',
    })
  })

  it('rejects duplicate exact phone forms but allows distinct forms with the same suffix', () => {
    expect(
      issue(
        baseValues({
          phones: [
            { number: '11 4567-8901', label: '' },
            { number: '11-4567-8901', label: '' },
          ],
        }),
      ),
    ).toEqual({
      path: 'phones.1.number',
      message: 'Ese número ya está en la lista.',
    })
    expect(
      issue(
        baseValues({
          phones: [
            { number: '11 4567-8901', label: '' },
            { number: '+54 11 4567-8901', label: '' },
          ],
        }),
      ),
    ).toBeNull()
  })

  it('validates phone count, labels, email, and document formats', () => {
    expect(
      issue(
        baseValues({
          phones: Array.from({ length: 6 }, () => ({
            number: '11 4567-8901',
            label: '',
          })),
        }),
      ),
    ).toMatchObject({
      path: 'phones',
      message: 'Podés cargar hasta 5 teléfonos.',
    })
    expect(
      issue(
        baseValues({
          phones: [{ number: '11 4567-8901', label: 'x'.repeat(31) }],
        }),
      ),
    ).toMatchObject({
      path: 'phones.0.label',
      message: 'Es demasiado largo (máximo 30 caracteres).',
    })
    expect(issue(baseValues({ email: 'ana@' }))).toEqual({
      path: 'email',
      message: 'Ingresá un email válido, por ejemplo nombre@empresa.com',
    })
    expect(
      issue(baseValues({ email: `${'a'.repeat(242)}@example.test` })),
    ).toEqual({
      path: 'email',
      message: 'Es demasiado largo (máximo 254 caracteres).',
    })
    expect(
      issue(baseValues({ email: `${'a'.repeat(241)}@example.test` })),
    ).toBeNull()
    // T-003-F201 (003/NFR-F7): email length counts the received value after trimSpace.
    expect(
      issue(baseValues({ email: ` ${'a'.repeat(241)}@example.test` })),
    ).toBeNull()
    expect(issue(baseValues({ tax_id: '123456789' }))).toEqual({
      path: 'tax_id',
      message: 'Escribí 7 u 8 números (DNI) u 11 (CUIT o CUIL).',
    })
    expect(issue(baseValues({ tax_id: '20-12345678-4' }))).toBeNull()
  })

  it.each(['   ', ' \u0085 '])(
    'accepts blank tax ID %j and serializes it as null on create and edit',
    (taxId) => {
      const values = baseValues({ tax_id: taxId })
      expect(issue(values, 'create')).toBeNull()
      expect(toPartyCreate(values).body.tax_id).toBeNull()
      const base = party({ tax_id: '20123456784' })
      const editValues = partyFormValues(base, {
        role: null,
        baseCurrency: 'ARS',
      })
      editValues.tax_id = values.tax_id
      expect(issue(editValues, 'edit')).toBeNull()
      expect(partyChanges(base, editValues).body).toEqual({ tax_id: null })
    },
  )

  it('requires at least one manageable role on create, without requiring roles on edit', () => {
    expect(issue(baseValues({ roles: [] }))).toEqual({
      path: 'roles',
      message: 'Elegí al menos un rol.',
    })
    expect(issue(baseValues({ roles: ['employee'] }), 'create')).toMatchObject({
      path: 'roles.0',
    })
    expect(issue(baseValues({ roles: [] }), 'edit')).toBeNull()
  })

  it('requires a period only when employee reference pay has an amount', () => {
    expect(
      issue(
        baseValues({
          roles: ['employee'],
          employee_reference_pay: {
            amount: { amount_cents: '25.000', currency: 'ARS' },
            period: '',
          },
        }),
        'create',
        ['customer', 'supplier', 'employee', 'partner'],
      ),
    ).toMatchObject({
      path: 'employee_reference_pay.period',
      message: 'Elegí el período.',
    })
    expect(
      issue(baseValues({ roles: ['employee'] }), 'create', [
        'customer',
        'supplier',
        'employee',
        'partner',
      ]),
    ).toBeNull()
    expect(
      issue(
        baseValues({
          roles: ['employee'],
          employee_reference_pay: {
            amount: { amount_cents: '90.071.992.547.409,92', currency: 'ARS' },
            period: 'day',
          },
        }),
        'create',
        ['customer', 'supplier', 'employee', 'partner'],
      ),
    ).toMatchObject({
      path: 'employee_reference_pay.amount.amount_cents',
      message: 'El importe es demasiado grande.',
    })
    // T-003-F201 (003/BR-F3, S-21): malformed reference money uses the shared format message.
    expect(
      issue(
        baseValues({
          roles: ['employee'],
          employee_reference_pay: {
            amount: { amount_cents: '4,5,0', currency: 'ARS' },
            period: 'day',
          },
        }),
        'create',
        ['customer', 'supplier', 'employee', 'partner'],
      ),
    ).toEqual({
      path: 'employee_reference_pay.amount.amount_cents',
      message: amountFormatMessage,
    })
  })
})

describe('toPartyCreate', () => {
  it('drops blank phone rows and returns request-to-form row indexes', () => {
    const payload = toPartyCreate(
      baseValues({
        name: ' Juan Pérez ',
        phones: [
          { number: '11 4567-8901', label: ' Celular ' },
          { number: '', label: '' },
          { number: '011 4567-8901', label: '  ' },
        ],
        tax_id: ' 20-12345678-4 ',
        email: ' ANA@EXAMPLE.TEST ',
        address: '  Taller  ',
        notes: '  Nota  ',
      }),
    )
    expect(payload).toEqual({
      body: {
        name: 'Juan Pérez',
        kind: 'person',
        tax_id: '20123456784',
        phones: [
          { number: '11 4567-8901', label: 'Celular' },
          { number: '011 4567-8901', label: null },
        ],
        email: 'ANA@EXAMPLE.TEST',
        address: 'Taller',
        notes: 'Nota',
        roles: ['customer'],
      },
      phoneRows: [0, 2],
    })
  })

  it('omits employee reference pay when employee is not selected', () => {
    const values = baseValues({
      employee_reference_pay: {
        amount: { amount_cents: '25.000', currency: 'ARS' },
        period: 'day',
      },
    })
    expect(toPartyCreate(values).body).not.toHaveProperty(
      'employee_reference_pay',
    )
  })

  it('sends employee reference pay as null when employee is selected without an amount', () => {
    const values = baseValues({ roles: ['employee'] })
    expect(toPartyCreate(values).body.employee_reference_pay).toBeNull()
  })
})

describe('partyChanges', () => {
  it('returns an empty body and phone map when nothing changed', () => {
    const base = party()
    expect(
      partyChanges(
        base,
        partyFormValues(base, { role: null, baseCurrency: 'ARS' }),
      ),
    ).toEqual({
      body: {},
      phoneRows: [],
    })
  })

  it('sends only changed fields and maps filtered phone rows', () => {
    const base = party()
    const values = partyFormValues(base, { role: null, baseCurrency: 'ARS' })
    values.phones = [
      { number: '11 4567-8901', label: 'Celular' },
      { number: '', label: '' },
      { number: '4321-5678', label: '' },
    ]
    expect(partyChanges(base, values)).toEqual({
      body: {
        phones: [
          { number: '11 4567-8901', label: 'Celular' },
          { number: '4321-5678', label: null },
        ],
      },
      phoneRows: [0, 2],
    })
  })

  it('sends only a changed name or a cleared email as null', () => {
    const base = party()
    const initial = partyFormValues(base, { role: null, baseCurrency: 'ARS' })
    expect(partyChanges(base, { ...initial, name: 'Ana' }).body).toEqual({
      name: 'Ana',
    })
    expect(partyChanges(base, { ...initial, email: '' }).body).toEqual({
      email: null,
    })
  })

  it('sends the complete phone list when only the second label changes', () => {
    const base = party({
      phones: [
        { number: '11 4567-8901', label: 'Celular', whatsapp_number: null },
        { number: '4321-5678', label: 'Casa', whatsapp_number: null },
      ],
    })
    const values = partyFormValues(base, { role: null, baseCurrency: 'ARS' })
    values.phones[1]!.label = 'Taller'

    expect(partyChanges(base, values)).toEqual({
      body: {
        phones: [
          { number: '11 4567-8901', label: 'Celular' },
          { number: '4321-5678', label: 'Taller' },
        ],
      },
      phoneRows: [0, 1],
    })
  })

  it('sends the full phone list when its order changes', () => {
    const base = party({
      phones: [
        { number: '11 4567-8901', label: null, whatsapp_number: null },
        { number: '4321-5678', label: null, whatsapp_number: null },
      ],
    })
    const values = partyFormValues(base, { role: null, baseCurrency: 'ARS' })
    values.phones = [values.phones[1]!, values.phones[0]!]
    expect(partyChanges(base, values)).toEqual({
      body: {
        phones: [
          { number: '4321-5678', label: null },
          { number: '11 4567-8901', label: null },
        ],
      },
      phoneRows: [0, 1],
    })
  })
})

describe('duplicateProbe', () => {
  // T-003-F201 (003/FR-005, P-5): only valid, untrimmed tax ID input is probed.
  it('does not probe a tax ID that the form schema rejects for trailing NBSP', () => {
    expect(
      duplicateProbe(
        baseValues({
          phones: [{ number: '', label: '' }],
          tax_id: '20123456784\u00a0',
        }),
        null,
      ),
    ).toBeNull()
  })

  it('normalizes comparable create fields and omits short or malformed values', () => {
    expect(
      duplicateProbe(
        baseValues({ phones: [{ number: '11 4567', label: '' }] }),
        null,
      ),
    ).toEqual({ phones: ['114567'] })
    expect(
      duplicateProbe(
        baseValues({ phones: [{ number: '11 45', label: '' }], email: '' }),
        null,
      ),
    ).toBeNull()
    expect(
      duplicateProbe(
        baseValues({
          phones: [{ number: '', label: '' }],
          email: 'ana@example',
        }),
        null,
      ),
    ).toBeNull()
    expect(
      duplicateProbe(
        baseValues({
          phones: [{ number: '', label: '' }],
          tax_id: '12.345.67',
        }),
        null,
      ),
    ).toEqual({ tax_id: '1234567' })
  })

  it('includes only changed criteria and excludes the edited party', () => {
    const base = party()
    expect(
      duplicateProbe(
        baseValues({
          phones: [
            { number: '11 4567-8901', label: '' },
            { number: '4321-5678', label: '' },
          ],
        }),
        base,
      ),
    ).toEqual({ phones: ['43215678'], exclude_party_id: base.id })
    expect(
      duplicateProbe(
        partyFormValues(base, { role: null, baseCurrency: 'ARS' }),
        base,
      ),
    ).toBeNull()
  })
})

describe('partyFormValues', () => {
  it('sets the requested role and prefills the first phone', () => {
    expect(
      partyFormValues(null, {
        role: 'supplier',
        baseCurrency: 'ARS',
        prefill: { phone: '8901 2345' },
      }),
    ).toMatchObject({ roles: ['supplier'], phones: [{ number: '8901 2345' }] })
  })
})
