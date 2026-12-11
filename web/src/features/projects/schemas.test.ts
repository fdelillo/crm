import { describe, expect, it } from 'vitest'
import { buildProject } from '@/test/projects'
import {
  compareWithSaved,
  projectChanges,
  projectFormSchema,
  projectFormValuesFrom,
  projectFormValues,
  toProjectCreate,
} from './schemas'

const customer = '0199bada-0000-7000-8000-00000000c001'
const valid = {
  ...projectFormValues('ARS'),
  name: 'Cocina',
  customer_id: customer,
}
const issues = (values: Partial<typeof valid>) => {
  const result = projectFormSchema().safeParse({ ...valid, ...values })
  return result.success
    ? []
    : result.error.issues.map(
        (issue) => `${issue.path.join('.')}: ${issue.message}`,
      )
}

// T-004-F103 (004/§17, INV-F5): the form checks what it can; the server decides the rest.
describe('project form schema', () => {
  it('starts empty with the base currency', () => {
    expect(projectFormValues('USD')).toEqual({
      name: '',
      customer_id: '',
      currency: 'USD',
      address: '',
      estimated_delivery_date: '',
      description: '',
      currency_change_reason: '',
    })
  })

  it('accepts the minimal valid form', () => {
    expect(issues({})).toEqual([])
  })

  it.each([
    ['', 1],
    ['   ', 1],
    [' 　', 1],
    ['a', 0],
    ['x'.repeat(120), 0],
    ['x'.repeat(121), 1],
    ['🏠'.repeat(120), 0],
    ['🏠'.repeat(121), 1],
  ])('checks the name %j', (name, count) => {
    expect(
      issues({ name }).filter((line) => line.startsWith('name')),
    ).toHaveLength(count)
  })

  it("requires a customer chosen from the list, and lets the message be the company's word", () => {
    // Without the company's word the text names nothing: no fixed "cliente" (004/ui.md §3.1).
    expect(issues({ customer_id: '' })).toEqual([
      'customer_id: Completá este campo.',
    ])
    expect(
      projectFormSchema({ customerRequired: 'Elegí un comitente.' }).safeParse({
        ...valid,
        customer_id: '',
      }).error?.issues[0]?.message,
    ).toBe('Elegí un comitente.')
  })

  it("lets the required message of the name be the company's word", () => {
    expect(issues({ name: '' })).toEqual(['name: Escribí un nombre.'])
    expect(
      projectFormSchema({
        nameRequired: 'Escribí el nombre de la obra.',
      }).safeParse({ ...valid, name: ' ' }).error?.issues[0]?.message,
    ).toBe('Escribí el nombre de la obra.')
  })

  it.each([
    ['address', 300, 301],
    ['description', 2000, 2001],
  ] as const)('limits %s to %i code points', (field, ok, tooLong) => {
    expect(issues({ [field]: '🏠'.repeat(ok) })).toEqual([])
    expect(issues({ [field]: '🏠'.repeat(tooLong) })).toHaveLength(1)
  })

  it.each([
    ['2026-02-28', true],
    ['2024-02-29', true],
    ['2001-03-04', true],
    ['', true],
    ['2026-02-30', false],
    ['2026-13-01', false],
    ['24/12/2026', false],
  ])('checks the delivery date %j as a calendar day', (date, ok) => {
    expect(issues({ estimated_delivery_date: date })).toHaveLength(ok ? 0 : 1)
  })

  it('rejects a NUL anywhere, like the server', () => {
    expect(issues({ name: 'a\0b' })).toHaveLength(1)
  })
})

describe('project create payload', () => {
  it('trims, turns blanks into null and never carries an amount or a stage', () => {
    expect(
      toProjectCreate(
        {
          ...valid,
          name: '  Cocina  ',
          address: '   ',
          description: ' Con isla ',
          estimated_delivery_date: '2026-12-24',
          currency: 'USD',
        },
        'request-1',
      ),
    ).toEqual({
      request_id: 'request-1',
      name: 'Cocina',
      customer_id: customer,
      currency: 'USD',
      address: null,
      estimated_delivery_date: '2026-12-24',
      description: 'Con isla',
    })
  })
})

// T-004-F202 (004/§17, BR-F12): the PATCH carries only what differs, and the reason only with a real change.
describe('project changes', () => {
  const saved = buildProject({
    address: 'Calle Falsa 123',
    description: 'Con isla',
    estimated_delivery_date: '2026-12-24',
  })
  const same = projectFormValuesFrom(saved)

  it('is empty when nothing differs, even with extra whitespace', () => {
    expect(projectChanges(saved, same)).toEqual({})
    expect(
      projectChanges(saved, {
        ...same,
        name: ` ${saved.name} `,
        address: ' Calle Falsa 123',
      }),
    ).toEqual({})
  })

  it('clears an optional field with null and leaves the others out', () => {
    expect(
      projectChanges(saved, {
        ...same,
        address: '  ',
        description: '',
        estimated_delivery_date: '',
      }),
    ).toEqual({
      address: null,
      description: null,
      estimated_delivery_date: null,
    })
  })

  it('sends the reason only with an effective currency change', () => {
    expect(
      projectChanges(saved, {
        ...same,
        currency_change_reason: 'No debería viajar',
      }),
    ).toEqual({})
    expect(
      projectChanges(saved, {
        ...same,
        currency: 'USD',
        currency_change_reason: ' Cobra en dólares ',
      }),
    ).toEqual({ currency: 'USD', currency_change_reason: 'Cobra en dólares' })
  })

  it('asks for a reason, up to 2.000 code points, when the currency differs from the saved one', () => {
    const schema = projectFormSchema({ savedCurrency: 'ARS' })
    const check = (reason: string, currency: 'ARS' | 'USD' = 'USD') =>
      schema.safeParse({ ...same, currency, currency_change_reason: reason })
    expect(check('').success).toBe(false)
    expect(check('   ').success).toBe(false)
    expect(check('motivo').success).toBe(true)
    expect(check('😀'.repeat(2000)).success).toBe(true)
    expect(check('😀'.repeat(2001)).success).toBe(false)
    expect(check('', 'ARS').success).toBe(true)
  })

  it('lists, in words, the fields where a draft differs from what is saved', () => {
    expect(
      compareWithSaved(
        saved,
        { ...same, name: 'Mi nombre', address: '' },
        'Juan Pérez',
        { customer: 'Cliente', nameLabel: 'Nombre de la obra' },
      ),
    ).toEqual([
      {
        field: 'name',
        label: 'Nombre de la obra',
        saved: saved.name,
        mine: 'Mi nombre',
      },
      {
        field: 'address',
        label: 'Dirección',
        saved: 'Calle Falsa 123',
        mine: 'Sin dirección',
      },
    ])
  })
})
