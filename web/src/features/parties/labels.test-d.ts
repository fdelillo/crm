import { expectTypeOf, test } from 'vitest'
import type { MatchField, PartyKind, PartyRole, PayPeriod } from '@/api/types'
import { matchFieldLabels, partyKindLabels, payPeriodLabels } from './labels'

// T-003-F101 (003/§12.2): each label map must cover every generated contract enum value.
test('maps all contract label enums exhaustively', () => {
  expectTypeOf(partyKindLabels).toEqualTypeOf<Record<PartyKind, string>>()
  expectTypeOf(matchFieldLabels).toEqualTypeOf<Record<MatchField, string>>()
  expectTypeOf(payPeriodLabels).toEqualTypeOf<
    Record<PayPeriod, { option: string; per: string }>
  >()
  expectTypeOf<PartyRole>().toEqualTypeOf<
    'customer' | 'supplier' | 'employee' | 'partner'
  >()
})
