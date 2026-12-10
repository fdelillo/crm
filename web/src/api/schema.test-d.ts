import { expectTypeOf, test } from 'vitest'
import type { paths as Paths001 } from './generated/001'
import type { paths as Paths002 } from './generated/002'
import type { paths as Paths003 } from './generated/003'
import type { paths as Paths004 } from './generated/004'
import type { paths as ExternalPaths } from '../../test-fixtures/openapi/generated'
import type { AssertDisjoint, paths as Paths } from './schema'
import type {
  ErrorCode,
  FieldErrorCode,
  SessionInfo,
  TenantUpdate,
  User,
} from './types'

// T-F004 (INV-F05, S-F1): generated types preserve the canonical contract and external references.
test('preserves response, request and shared error types', () => {
  expectTypeOf<
    Paths001['/me']['get']['responses'][200]['content']['application/json']
  >().toEqualTypeOf<SessionInfo>()
  expectTypeOf<User['name']>().toEqualTypeOf<string | null>()
  expectTypeOf<TenantUpdate['name']>().toEqualTypeOf<string | undefined>()
  expectTypeOf<TenantUpdate['timezone']>().toEqualTypeOf<string | undefined>()
  expectTypeOf<Extract<keyof TenantUpdate, 'base_currency'>>().toBeNever()
  expectTypeOf<
    | 'email_already_registered'
    | 'email_taken'
    | 'last_admin'
    | 'token_invalid'
    | 'payload_too_large'
    | 'unsupported_media_type'
    | 'method_not_allowed'
    | 'email_not_verified'
  >().toExtend<ErrorCode>()
  expectTypeOf<'required' | 'invalid_value'>().toExtend<FieldErrorCode>()
  expectTypeOf<
    Paths001['/users/invitations']['post']['responses']
  >().toHaveProperty(429)
  expectTypeOf<
    Paths001['/users/{userId}/reactivate']['post']['responses']
  >().toHaveProperty(429)
  expectTypeOf<Paths001['/auth/signup']['post']['responses']>().toHaveProperty(
    413,
  )
  expectTypeOf<
    NonNullable<Paths001['/tenant/logo']['get']['parameters']['query']>['v']
  >().toEqualTypeOf<string | undefined>()
  expectTypeOf<
    Paths001['/tenant/logo']['put']['requestBody']['content']['multipart/form-data']['file']
  >().toEqualTypeOf<string>()
  expectTypeOf<
    ExternalPaths['/external-problem']['get']['responses'][400]['content']['application/problem+json']['code']
  >().toEqualTypeOf<ErrorCode>()
})

// T-F004 (DD-17): combining specifications must never silently merge repeated routes.
test('rejects overlapping route keys', () => {
  const disjoint: AssertDisjoint<keyof Paths001, keyof ExternalPaths> = true
  expectTypeOf(disjoint).toEqualTypeOf<true>()
  // @ts-expect-error Duplicate paths cannot satisfy the disjoint assertion.
  const overlapping: AssertDisjoint<keyof Paths001, '/me'> = true
  expectTypeOf(overlapping).toBeNever()
})

// T-002-F101 (002/§12.3): the 001 and 002 contracts combine without sharing a route.
test('keeps the 001 and 002 routes disjoint and combined', () => {
  const disjoint: AssertDisjoint<keyof Paths001, keyof Paths002> = true
  expectTypeOf(disjoint).toEqualTypeOf<true>()
  expectTypeOf<'/stages' | '/me'>().toExtend<keyof Paths>()
  expectTypeOf<keyof Paths002>().toExtend<keyof Paths>()
})

// T-003-F101 (003/§12.3): all spec contracts combine without overlapping paths.
test('keeps the 001, 002 and 003 routes disjoint and combined', () => {
  const paths001And002: AssertDisjoint<keyof Paths001, keyof Paths002> = true
  const paths001And003: AssertDisjoint<keyof Paths001, keyof Paths003> = true
  const paths002And003: AssertDisjoint<keyof Paths002, keyof Paths003> = true
  expectTypeOf(paths001And002).toEqualTypeOf<true>()
  expectTypeOf(paths001And003).toEqualTypeOf<true>()
  expectTypeOf(paths002And003).toEqualTypeOf<true>()
  expectTypeOf<
    '/parties' | '/parties/possible-duplicates' | '/stages' | '/me'
  >().toExtend<keyof Paths>()
  expectTypeOf<keyof Paths003>().toExtend<keyof Paths>()
})

// T-004-F101 (004/ui.md §12.2): the four contracts have disjoint routes, so merging never hides a duplicate.
test('keeps the 001 to 004 routes disjoint', () => {
  const rest: AssertDisjoint<
    keyof Paths004,
    keyof Paths001 | keyof Paths002 | keyof Paths003
  > = true
  expectTypeOf(rest).toEqualTypeOf<true>()
  expectTypeOf<Paths['/projects']['get']>().toEqualTypeOf<
    Paths004['/projects']['get']
  >()
  // @ts-expect-error A route that no contract declares cannot be called.
  type Missing = Paths['/projects/{projectId}/invoices']
  expectTypeOf<Missing>().toBeAny()
})
