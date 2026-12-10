import { expectTypeOf, test } from 'vitest'
import type { components } from './generated/001'
import type { components as C003 } from './generated/003'
import type { components as C004 } from './generated/004'
import type {
  CatalogItem,
  Labels,
  Money,
  Party,
  PartyCreate,
  PartyKind,
  PartyList,
  PartyListFilters,
  PartyRole,
  PartySummary,
  PartyUpdate,
  Permission,
  Problem,
  Project,
  ProjectCapabilities,
  ProjectCreate,
  ProjectFilters,
  ProjectList,
  ProjectResult,
  ProjectWarning,
  Phone,
  PhoneInput,
  PossibleDuplicate,
  PossibleDuplicates,
  PossibleDuplicatesQuery,
  RoleAssign,
  RoleAssignment,
  ReferencePay,
  StageType,
} from './types'

type S3 = C003['schemas']

// T-002-F101 (002/§12.2): the catalog price is the Money of the 001 contract.
test('derives the 002 types from the generated contract', () => {
  expectTypeOf<Money>().toEqualTypeOf<components['schemas']['Money']>()
  expectTypeOf<CatalogItem['reference_price']>().toEqualTypeOf<Money | null>()
  expectTypeOf<StageType>().toEqualTypeOf<'open' | 'won' | 'lost'>()
  expectTypeOf<Labels['project']['gender']>().toEqualTypeOf<
    'masculine' | 'feminine'
  >()
})

// T-003-F101 (003/§12.2): third-party types derive from the generated contract and shared Money.
test('derives 003 reference pay and permissions from the contracts', () => {
  expectTypeOf<ReferencePay['amount']>().toEqualTypeOf<Money>()
  expectTypeOf<'suppliers.manage_contact'>().toExtend<Permission>()
  expectTypeOf<Party>().toEqualTypeOf<S3['Party']>()
  expectTypeOf<PartySummary>().toEqualTypeOf<S3['PartySummary']>()
  expectTypeOf<PartyList>().toEqualTypeOf<S3['PartyList']>()
  expectTypeOf<PartyRole>().toEqualTypeOf<S3['PartyRole']>()
  expectTypeOf<PartyKind>().toEqualTypeOf<S3['PartyKind']>()
  expectTypeOf<Phone>().toEqualTypeOf<S3['Phone']>()
  expectTypeOf<PhoneInput>().toEqualTypeOf<S3['PhoneInput']>()
  expectTypeOf<RoleAssignment>().toEqualTypeOf<S3['RoleAssignment']>()
  expectTypeOf<PartyCreate>().toEqualTypeOf<S3['PartyCreate']>()
  expectTypeOf<PartyUpdate>().toEqualTypeOf<S3['PartyUpdate']>()
  expectTypeOf<RoleAssign>().toEqualTypeOf<S3['RoleAssign']>()
  expectTypeOf<PossibleDuplicatesQuery>().toEqualTypeOf<
    S3['PossibleDuplicatesQuery']
  >()
  expectTypeOf<PossibleDuplicates>().toEqualTypeOf<S3['PossibleDuplicates']>()
  expectTypeOf<PossibleDuplicate>().toEqualTypeOf<S3['PossibleDuplicate']>()
  expectTypeOf<PartyListFilters['role']>().toEqualTypeOf<PartyRole | null>()
})

// T-004-F101 (004/ui.md §12.2): project aliases come from the generated 004 contract; the shared
// Money, Currency and Problem of 004 are the shapes of 001.
test('derives the 004 project types from the generated contract', () => {
  type S4 = C004['schemas']
  expectTypeOf<Project>().toEqualTypeOf<S4['Project']>()
  expectTypeOf<ProjectResult>().toEqualTypeOf<S4['ProjectResult']>()
  expectTypeOf<ProjectList>().toEqualTypeOf<S4['ProjectList']>()
  expectTypeOf<ProjectCreate>().toEqualTypeOf<S4['ProjectCreate']>()
  expectTypeOf<ProjectCapabilities>().toEqualTypeOf<S4['Capabilities']>()
  expectTypeOf<ProjectWarning>().toEqualTypeOf<S4['WarningCode']>()
  expectTypeOf<S4['Money']>().toEqualTypeOf<Money>()
  expectTypeOf<S4['Currency']>().toEqualTypeOf<
    components['schemas']['Currency']
  >()
  expectTypeOf<S4['Problem']>().toEqualTypeOf<Problem>()
  expectTypeOf<ProjectFilters['status']>().toEqualTypeOf<
    'all' | 'open' | 'closed'
  >()
  // @ts-expect-error The list card has no amount: a project never carries money.
  type NoAmount = Project['agreed_amount']
  expectTypeOf<NoAmount>().toBeAny()
})
