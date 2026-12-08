import type { Permission, PartyRole } from '@/api/types'
import { useSession } from '@/features/auth/session'

// T-003-F101 (003/INV-F2, DD-F6): mirrors plan §8.4 over /me permissions.
export const PARTY_ROLES: readonly PartyRole[] = [
  'customer',
  'supplier',
  'employee',
  'partner',
]

const levels: Record<
  PartyRole,
  { see: Permission; manage: Permission; retire: Permission }
> = {
  customer: {
    see: 'customers.manage',
    manage: 'customers.manage',
    retire: 'customers.manage',
  },
  supplier: {
    see: 'suppliers.view_contact',
    manage: 'suppliers.manage_contact',
    retire: 'party_finances.manage',
  },
  employee: {
    see: 'party_finances.manage',
    manage: 'party_finances.manage',
    retire: 'party_finances.manage',
  },
  partner: {
    see: 'party_finances.manage',
    manage: 'party_finances.manage',
    retire: 'party_finances.manage',
  },
}

export interface PartyAbilities {
  canSee(role: PartyRole): boolean
  canManage(role: PartyRole): boolean
  canRetire(role: PartyRole): boolean
  visibleRoleFilters: readonly PartyRole[]
  manageableRoles: readonly PartyRole[]
}

export function partyAbilities(
  permissions: readonly Permission[],
): PartyAbilities {
  const allowed = new Set(permissions)
  const permits = (role: PartyRole, level: 'see' | 'manage' | 'retire') =>
    allowed.has(levels[role][level])
  const visibleRoleFilters = PARTY_ROLES.filter((role) => permits(role, 'see'))
  const manageableRoles = PARTY_ROLES.filter((role) => permits(role, 'manage'))
  return {
    canSee: (role) => permits(role, 'see'),
    canManage: (role) => permits(role, 'manage'),
    canRetire: (role) => permits(role, 'retire'),
    visibleRoleFilters,
    manageableRoles,
  }
}

export function usePartyAbilities(): PartyAbilities {
  const { data } = useSession()
  return partyAbilities(data?.permissions ?? [])
}

export const canEditContact = (
  a: PartyAbilities,
  roles: readonly PartyRole[],
) => roles.some((role) => a.canManage(role))
export const canArchiveOrRestore = (
  a: PartyAbilities,
  roles: readonly PartyRole[],
) => roles.length > 0 && roles.every((role) => a.canRetire(role))
export const removableRoles = (
  a: PartyAbilities,
  roles: readonly PartyRole[],
) => (roles.length > 1 ? roles.filter((role) => a.canRetire(role)) : [])
export const addableRoles = (a: PartyAbilities, roles: readonly PartyRole[]) =>
  PARTY_ROLES.filter((role) => !roles.includes(role) && a.canManage(role))
export const seesAllRoles = (a: PartyAbilities) =>
  PARTY_ROLES.every((role) => a.canSee(role))
export type SoleRoleHint = 'archive' | 'archiveOrAsk' | 'ask'
export function soleRoleHint(
  a: PartyAbilities,
  roles: readonly PartyRole[],
): SoleRoleHint | null {
  if (roles.length !== 1) return null
  const [role] = roles
  if (!role || !a.canRetire(role)) return 'ask'
  return seesAllRoles(a) ? 'archive' : 'archiveOrAsk'
}
