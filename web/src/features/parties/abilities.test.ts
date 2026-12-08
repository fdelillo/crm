import { QueryClientProvider } from '@tanstack/react-query'
import { renderHook } from '@testing-library/react'
import { createElement } from 'react'
import { describe, expect, it } from 'vitest'
import { queryKeys } from '@/api/queryKeys'
import type { SessionInfo } from '@/api/types'
import { createTestQueryClient } from '@/test/queryClient'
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
  usePartyAbilities,
} from './abilities'

// T-003-F101 (003/INV-F2, DD-F6): client abilities mirror plan §8.4 and use /me permissions.
describe('partyAbilities', () => {
  const administratorPermissions = [
    'customers.manage',
    'suppliers.view_contact',
    'suppliers.manage_contact',
    'party_finances.manage',
  ] satisfies Permission[]
  const operatorPermissions = [
    'customers.manage',
    'suppliers.view_contact',
    'suppliers.manage_contact',
  ] satisfies Permission[]
  const administrator = partyAbilities(administratorPermissions)
  const operator = partyAbilities(operatorPermissions)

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
    expect(canEditContact(operator, ['employee'])).toBe(false)
    expect(canEditContact(operator, ['supplier', 'employee'])).toBe(true)
  })

  it('uses each isolated permission for only its corresponding role levels', () => {
    const customerOnly = partyAbilities(['customers.manage'])
    expect(customerOnly.canSee('customer')).toBe(true)
    expect(customerOnly.canManage('customer')).toBe(true)
    expect(customerOnly.canRetire('customer')).toBe(true)

    const supplierViewOnly = partyAbilities(['suppliers.view_contact'])
    expect(supplierViewOnly.canSee('supplier')).toBe(true)
    expect(supplierViewOnly.canManage('supplier')).toBe(false)
    expect(supplierViewOnly.canRetire('supplier')).toBe(false)

    const supplierManageOnly = partyAbilities(['suppliers.manage_contact'])
    expect(supplierManageOnly.canSee('supplier')).toBe(false)
    expect(supplierManageOnly.canManage('supplier')).toBe(true)
    expect(supplierManageOnly.canRetire('supplier')).toBe(false)

    const partyFinancesOnly = partyAbilities(['party_finances.manage'])
    for (const role of ['employee', 'partner'] as const) {
      expect(partyFinancesOnly.canSee(role)).toBe(true)
      expect(partyFinancesOnly.canManage(role)).toBe(true)
      expect(partyFinancesOnly.canRetire(role)).toBe(true)
    }
  })

  it('derives its permissions from the cached session', () => {
    const client = createTestQueryClient()
    const session = {
      user: {
        id: 'user-id',
        name: 'Test User',
        email: 'user@example.com',
        role: 'operator',
        status: 'active',
        email_verified: true,
      },
      tenant: {
        id: 'tenant-id',
        name: 'Test Tenant',
        base_currency: 'ARS',
        timezone: 'America/Argentina/Buenos_Aires',
        has_logo: false,
      },
      permissions: ['suppliers.view_contact'],
    } satisfies SessionInfo
    client.setQueryData(queryKeys.session, session)
    const { result } = renderHook(() => usePartyAbilities(), {
      wrapper: ({ children }) =>
        createElement(QueryClientProvider, { client }, children),
    })
    expect(result.current.canSee('supplier')).toBe(true)
    expect(result.current.canManage('supplier')).toBe(false)
    client.clear()
  })
})
