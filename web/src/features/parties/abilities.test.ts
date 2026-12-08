import { describe, expect, it } from 'vitest'
import type { Permission } from '@/api/types'
import {
  PARTY_ROLES,
  addableRoles,
  canArchiveOrRestore,
  canEditContact,
  partyAbilities,
  removableRoles,
  seesAllRoles,
  soleRoleHint,
} from './abilities'

// T-003-F101 (003/INV-F2, DD-F6): client abilities mirror plan §8.4 and use /me permissions.
describe('partyAbilities', () => {
  const administrator = partyAbilities([
    'customers.manage',
    'suppliers.view_contact',
    'suppliers.manage_contact',
    'party_finances.manage',
  ] as Permission[])
  const operator = partyAbilities([
    'customers.manage',
    'suppliers.view_contact',
    'suppliers.manage_contact',
  ] as Permission[])

  it('applies the three permission levels to every party role', () => {
    expect(PARTY_ROLES).toEqual(['customer', 'supplier', 'employee', 'partner'])
    expect(
      PARTY_ROLES.map((role) => [
        administrator.canSee(role),
        administrator.canManage(role),
        administrator.canRetire(role),
      ]),
    ).toEqual(Array.from({ length: 4 }, () => [true, true, true]))
    expect(
      PARTY_ROLES.map((role) => [
        operator.canSee(role),
        operator.canManage(role),
        operator.canRetire(role),
      ]),
    ).toEqual([
      [true, true, true],
      [true, true, false],
      [false, false, false],
      [false, false, false],
    ])
    expect(operator.visibleRoleFilters).toEqual(['customer', 'supplier'])
    expect(operator.manageableRoles).toEqual(['customer', 'supplier'])
  })

  it('derives archive, remove, add and sole-role capabilities', () => {
    expect(canArchiveOrRestore(operator, ['customer'])).toBe(true)
    expect(canArchiveOrRestore(operator, ['customer', 'supplier'])).toBe(false)
    expect(canArchiveOrRestore(administrator, ['supplier', 'employee'])).toBe(
      true,
    )
    expect(removableRoles(operator, ['customer', 'supplier'])).toEqual([
      'customer',
    ])
    expect(removableRoles(operator, ['customer'])).toEqual([])
    expect(removableRoles(administrator, ['supplier'])).toEqual([])
    expect(addableRoles(operator, ['customer'])).toEqual(['supplier'])
    expect(addableRoles(administrator, ['customer'])).toEqual([
      'supplier',
      'employee',
      'partner',
    ])
    expect(seesAllRoles(administrator)).toBe(true)
    expect(seesAllRoles(operator)).toBe(false)
    expect(soleRoleHint(administrator, ['customer'])).toBe('archive')
    expect(soleRoleHint(operator, ['customer'])).toBe('archiveOrAsk')
    expect(soleRoleHint(operator, ['supplier'])).toBe('ask')
    expect(soleRoleHint(administrator, ['customer', 'supplier'])).toBeNull()
    expect(canEditContact(operator, ['supplier'])).toBe(true)
  })
})
