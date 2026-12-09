import type {
  Party,
  PartyList,
  PartyRole,
  PartySummary,
  PossibleDuplicates,
  SessionInfo,
} from '@/api/types'
import { http, HttpResponse } from 'msw'
import { base } from '@/test/company'
import {
  buildCurrentUser,
  buildSessionInfo,
  buildTenant,
} from '@/test/fixtures'
import { server } from '@/test/msw/server'

const timestamp = '2026-10-15T12:00:00Z'
const uuid = (n: number) =>
  `0199bada-0000-7000-8000-${String(n).padStart(12, '0')}`

export function buildParty(overrides: Partial<Party> = {}): Party {
  return {
    id: uuid(1),
    name: 'Juan Pérez',
    kind: 'person',
    tax_id: '20123456783',
    phones: [
      {
        number: '11 4567-8901',
        label: 'Celular',
        whatsapp_number: '5491145678901',
      },
    ],
    email: 'juan@example.test',
    address: null,
    notes: null,
    roles: [{ role: 'customer', reference_pay: null }],
    archived: false,
    created_at: timestamp,
    updated_at: timestamp,
    ...overrides,
  }
}

export function buildPartySummary(
  overrides: Partial<PartySummary> = {},
): PartySummary {
  const party = buildParty()
  return {
    id: party.id,
    name: party.name,
    kind: party.kind,
    roles: party.roles.map((role) => role.role),
    primary_phone: party.phones[0] ?? null,
    email: party.email,
    archived: party.archived,
    ...overrides,
  }
}

export const juan = () => buildParty()
export const vidrieria = () =>
  buildParty({
    id: uuid(2),
    name: 'Vidriería Norte',
    kind: 'company',
    tax_id: null,
    phones: [
      { number: '011 15 4321-0000', label: null, whatsapp_number: null },
    ],
    email: null,
    roles: [{ role: 'supplier', reference_pay: null }],
  })
export const laura = () =>
  buildParty({
    id: uuid(3),
    name: 'Laura Díaz',
    tax_id: null,
    phones: [],
    email: 'laura@example.test',
    roles: [
      { role: 'customer', reference_pay: null },
      { role: 'supplier', reference_pay: null },
    ],
  })
export const carlos = () =>
  buildParty({
    id: uuid(4),
    name: 'Carlos Gómez',
    phones: [],
    email: 'carlos@example.test',
    roles: [
      {
        role: 'employee',
        reference_pay: {
          amount: { amount_cents: 2500000, currency: 'ARS' },
          period: 'day',
        },
      },
    ],
  })
export const ana = () =>
  buildParty({
    id: uuid(5),
    name: 'Ana Ruiz',
    phones: [],
    email: 'ana@example.test',
    roles: [
      { role: 'employee', reference_pay: null },
      { role: 'partner', reference_pay: null },
    ],
  })
export const archivedPerez = () =>
  buildParty({
    id: uuid(6),
    name: 'J. Perez',
    phones: [
      { number: '011 15 4567-8901', label: null, whatsapp_number: null },
    ],
    roles: [{ role: 'customer', reference_pay: null }],
    archived: true,
  })
export const rosa = () =>
  buildParty({
    id: uuid(7),
    name: 'Rosa Medina',
    phones: [
      { number: '11 5550-0199', label: null, whatsapp_number: '5491155500199' },
    ],
    email: 'rosa@example.test',
    roles: [
      { role: 'customer', reference_pay: null },
      { role: 'employee', reference_pay: null },
    ],
  })

export function generatedParties(count: number): Party[] {
  return Array.from({ length: count }, (_, index) =>
    buildParty({
      id: uuid(index + 100),
      name: `Tercero ${String(index + 1).padStart(3, '0')}`,
      phones: [],
      email: `tercero${index + 1}@example.test`,
    }),
  )
}

export function adminPartySession(): SessionInfo {
  return buildSessionInfo({
    user: buildCurrentUser({ role: 'admin', email_verified: true }),
    permissions: [
      'customers.manage',
      'suppliers.view_contact',
      'suppliers.manage_contact',
      'party_finances.manage',
      'settings.manage',
    ],
  })
}
export function operatorPartySession(): SessionInfo {
  return buildSessionInfo({
    user: buildCurrentUser({ role: 'operator', email_verified: true }),
    permissions: [
      'customers.manage',
      'suppliers.view_contact',
      'suppliers.manage_contact',
    ],
  })
}

export interface PartyServerOptions {
  session?: SessionInfo
  parties?: Party[]
  pageSize?: number
  onList?: (url: URL) => void
  holdList?: () => Promise<void>
  failSearch?: boolean
}

export function servePartyDetails(options: {
  session?: SessionInfo
  parties: Party[]
}) {
  const session = options.session ?? adminPartySession()
  const operator = session.user.role === 'operator'
  const requests: string[] = []
  server.use(
    http.get(`${base}/parties/:partyId`, ({ params }) => {
      const id = String(params.partyId)
      requests.push(id)
      const party = options.parties.find((item) => item.id === id)
      if (!party) return new HttpResponse(null, { status: 404 })
      const visibleRoles = operator
        ? party.roles.filter(
            ({ role }) => role === 'customer' || role === 'supplier',
          )
        : party.roles
      if (visibleRoles.length === 0)
        return new HttpResponse(null, { status: 404 })
      return HttpResponse.json({
        ...party,
        roles: visibleRoles.map((assignment) => ({
          ...assignment,
          reference_pay: operator ? null : assignment.reference_pay,
        })),
      })
    }),
  )
  return { requests }
}

/** Test duplicate endpoint at the HTTP boundary using the server's role visibility rules. */
export function servePossibleDuplicates(options: {
  session?: SessionInfo
  response: PossibleDuplicates
}) {
  const operator =
    (options.session ?? adminPartySession()).user.role === 'operator'
  const response = operator
    ? {
        matches: options.response.matches.flatMap((match) => {
          const roles = match.party.roles.filter(
            (role) => role === 'customer' || role === 'supplier',
          )
          return roles.length > 0
            ? [{ ...match, party: { ...match.party, roles } }]
            : []
        }),
        hidden_match_count:
          options.response.hidden_match_count +
          options.response.matches.filter(
            (match) =>
              !match.party.roles.some(
                (role) => role === 'customer' || role === 'supplier',
              ),
          ).length,
      }
    : options.response
  server.use(
    http.post(`${base}/parties/possible-duplicates`, () =>
      HttpResponse.json(response),
    ),
  )
  return { response }
}

/** Test server at the HTTP boundary with the same role visibility as GET /parties. */
export function serveParties(options: PartyServerOptions = {}) {
  const session = options.session ?? adminPartySession()
  const isOperator = session.user.role === 'operator'
  const parties = options.parties ?? [
    juan(),
    vidrieria(),
    laura(),
    carlos(),
    ana(),
    archivedPerez(),
    rosa(),
  ]
  const requests: URL[] = []
  server.use(
    http.get(`${base}/me`, () => HttpResponse.json(session)),
    http.get(`${base}/tenant`, () => HttpResponse.json(buildTenant())),
    http.get(`${base}/parties`, async ({ request }) => {
      const url = new URL(request.url)
      requests.push(url)
      options.onList?.(url)
      if (options.holdList) await options.holdList()
      if (options.failSearch && url.searchParams.has('q'))
        return HttpResponse.json(
          {
            type: '/problems/internal',
            title: 'Error',
            status: 503,
            code: 'internal',
          },
          {
            status: 503,
            headers: { 'Content-Type': 'application/problem+json' },
          },
        )
      const q = (url.searchParams.get('q') ?? '').toLocaleLowerCase()
      const role = url.searchParams.get('role') as PartyRole | null
      const includeArchived =
        url.searchParams.get('include_archived') === 'true'
      const limit = Number(url.searchParams.get('limit') ?? 20)
      const offset = Number(url.searchParams.get('offset') ?? 0)
      const visible = parties
        .filter(
          (party) =>
            !isOperator ||
            party.roles.some(
              ({ role: item }) => item === 'customer' || item === 'supplier',
            ),
        )
        .map((party) =>
          isOperator
            ? {
                ...party,
                roles: party.roles.filter(
                  ({ role: item }) =>
                    item === 'customer' || item === 'supplier',
                ),
              }
            : party,
        )
        .filter((party) => includeArchived || !party.archived)
        .filter(
          (party) =>
            !role || party.roles.some(({ role: item }) => item === role),
        )
        .filter(
          (party) =>
            !q ||
            `${party.name} ${party.email ?? ''} ${party.phones.map(({ number }) => number).join(' ')}`
              .toLocaleLowerCase()
              .includes(q),
        )
      const items = visible.slice(offset, offset + limit).map((party) =>
        buildPartySummary({
          id: party.id,
          name: party.name,
          kind: party.kind,
          roles: party.roles.map(({ role: item }) => item),
          primary_phone: party.phones[0] ?? null,
          email: party.email,
          archived: party.archived,
        }),
      )
      const result: PartyList = {
        items,
        has_more: visible.length > offset + limit,
      }
      return HttpResponse.json(result)
    }),
  )
  return { parties, requests }
}
