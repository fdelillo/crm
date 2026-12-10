import { describe, expect, it } from 'vitest'
import {
  projectFormSchema,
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
    expect(issues({ customer_id: '' })).toEqual([
      'customer_id: Elegí un cliente.',
    ])
    expect(
      projectFormSchema({ customerRequired: 'Elegí un comitente.' }).safeParse({
        ...valid,
        customer_id: '',
      }).error?.issues[0]?.message,
    ).toBe('Elegí un comitente.')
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
