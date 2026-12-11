import { describe, expect, it } from 'vitest'
import { toApiError } from '@/api/errors'
import { buildProject } from '@/test/projects'
import {
  archiveAlreadyReached,
  customerInactiveReason,
  isReadOnly,
  isUncertainWrite,
  restoreBlockedBy,
} from './archive'

const customer = (archived: boolean, role_active: boolean) => ({
  id: buildProject().customer.id,
  name: 'Juan Pérez',
  archived,
  role_active,
})

// T-004-F501 (004/C-25, FR-011): what an archived project allows is derived in one place.
describe('archive predicates', () => {
  it('reads only an archived project', () => {
    expect(isReadOnly(buildProject())).toBe(false)
    expect(isReadOnly(buildProject({ archived: true }))).toBe(true)
  })

  it.each([
    [false, true, null],
    [true, true, 'archived'],
    [false, false, 'role'],
    [true, false, 'archived'],
  ] as const)(
    'names why a customer (archived %s, role active %s) is inactive: %s',
    (archived, roleActive, expected) => {
      expect(
        customerInactiveReason(
          buildProject({ customer: customer(archived, roleActive) }),
        ),
      ).toBe(expected)
    },
  )

  it('blocks a restore only for an archived project with an inactive customer', () => {
    const inactive = customer(true, true)
    expect(
      restoreBlockedBy(buildProject({ archived: true, customer: inactive })),
    ).toBe('archived')
    expect(
      restoreBlockedBy(buildProject({ archived: false, customer: inactive })),
    ).toBeNull()
    expect(restoreBlockedBy(buildProject({ archived: true }))).toBeNull()
  })

  it('knows when the state asked for is the one already known', () => {
    const open = buildProject()
    const closed = buildProject({ archived: true })
    expect(archiveAlreadyReached(open, 'archive')).toBe(false)
    expect(archiveAlreadyReached(open, 'restore')).toBe(true)
    expect(archiveAlreadyReached(closed, 'archive')).toBe(true)
    expect(archiveAlreadyReached(closed, 'restore')).toBe(false)
  })

  it('takes a lost answer or a server failure as an uncertain write, and a refusal as a known one', () => {
    const problem = (status: number) =>
      toApiError({
        response: new Response(null, {
          status,
          headers: { 'Content-Type': 'application/problem+json' },
        }),
        body: { type: 'about:blank', title: 't', status, code: 'internal' },
      })
    expect(isUncertainWrite(toApiError({}))).toBe(true)
    expect(isUncertainWrite(problem(503))).toBe(true)
    expect(isUncertainWrite(problem(409))).toBe(false)
    expect(isUncertainWrite(new Error('x'))).toBe(false)
  })
})
