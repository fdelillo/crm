import { act, fireEvent, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type {
  Party,
  PartyCreate,
  PossibleDuplicate,
  PossibleDuplicates,
  PossibleDuplicatesQuery,
} from '@/api/types'
import { base } from '@/test/company'
import { gate } from '@/test/gate'
import { server } from '@/test/msw/server'
import { renderApp } from '@/test/renderApp'
import {
  adminPartySession,
  buildParty,
  operatorPartySession,
} from '@/test/parties'

const partyUrl = `${base}/parties`
const duplicatesUrl = `${partyUrl}/possible-duplicates`

function prepareDuplicates(
  options: {
    response?:
      | PossibleDuplicates
      | ((probe: PossibleDuplicatesQuery) => PossibleDuplicates)
    onCreate?: (body: PartyCreate) => Party
    duplicateGate?: ReturnType<typeof gate>
    operator?: boolean
  } = {},
) {
  const probes: PossibleDuplicatesQuery[] = []
  const creates: PartyCreate[] = []
  let created = buildParty()
  server.use(
    http.get(`${base}/me`, () =>
      HttpResponse.json(
        options.operator ? operatorPartySession() : adminPartySession(),
      ),
    ),
    http.get(`${base}/tenant`, () =>
      HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
    ),
    http.post(duplicatesUrl, async ({ request }) => {
      const probe = (await request.json()) as PossibleDuplicatesQuery
      probes.push(probe)
      if (options.duplicateGate) await options.duplicateGate.opened
      const response =
        typeof options.response === 'function'
          ? options.response(probe)
          : options.response
      return HttpResponse.json(
        response ?? { matches: [], hidden_match_count: 0 },
      )
    }),
    http.post(partyUrl, async ({ request }) => {
      const body = (await request.json()) as PartyCreate
      creates.push(body)
      created = options.onCreate?.(body) ?? buildParty({ name: body.name })
      return HttpResponse.json(created, { status: 201 })
    }),
    http.get(`${base}/parties/:partyId`, () => HttpResponse.json(created)),
  )
  return { probes, creates }
}

// T-003-F301 (003/BR-F11, BR-F12, INV-F7, INV-F10, DD-F9): exercise C-06 through HTTP and accessible UI.
describe('aviso de posibles duplicados', () => {
  beforeEach(() => vi.useRealTimers())

  it('debounces comparable values, normalizes them, flushes on blur, and renders a visible match', async () => {
    const { probes } = prepareDuplicates({
      response: {
        matches: [
          {
            party: {
              id: '0199bada-0000-7000-8000-000000000001',
              name: 'Juan Pérez',
              kind: 'person',
              roles: ['customer'],
              primary_phone: {
                number: '11 4567-8901',
                label: 'Celular',
                whatsapp_number: '5491145678901',
              },
              email: 'juan@example.test',
              archived: false,
            },
            matched_on: ['phone'],
          },
        ],
        hidden_match_count: 0,
      },
    })
    renderApp(['/parties/new?role=customer'])
    const phone = await screen.findByRole('textbox', {
      name: 'Teléfono 1 · Principal',
    })
    vi.useFakeTimers()
    fireEvent.change(phone, { target: { value: '11 4567-8901' } })
    await act(async () => vi.advanceTimersByTime(599))
    expect(probes).toHaveLength(0)
    await act(async () => vi.advanceTimersByTime(1))
    vi.useRealTimers()
    expect(
      await screen.findByRole('heading', { name: 'Posibles duplicados' }),
    ).toBeInTheDocument()
    expect(probes).toEqual([{ phones: ['1145678901'] }])
    expect(screen.getByText('Juan Pérez')).toBeInTheDocument()
    expect(screen.getByText('Cliente · Mismo teléfono')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Ver ficha' })).toHaveAttribute(
      'href',
      '/parties/0199bada-0000-7000-8000-000000000001',
    )
    expect(
      screen.getByText(
        'Encontramos 1 posible duplicado antes del botón Guardar.',
      ),
    ).toBeInTheDocument()
  })

  it('flushes on blur, avoids requests for the same normalized key, and reports hidden matches without revealing details', async () => {
    const { probes } = prepareDuplicates({
      operator: true,
      response: { matches: [], hidden_match_count: 1 },
    })
    renderApp(['/parties/new?role=customer'])
    const phone = await screen.findByRole('textbox', {
      name: 'Teléfono 1 · Principal',
    })
    fireEvent.change(phone, { target: { value: '11 4567-8901' } })
    fireEvent.blur(phone)
    await waitFor(() => expect(probes).toHaveLength(1))
    expect(probes).toEqual([{ phones: ['1145678901'] }])
    expect(
      await screen.findAllByText(
        /Además, hay 1 coincidencia con alguien que no ves en tu agenda/u,
      ),
    ).toHaveLength(2)
    expect(screen.queryByText(/Empleado|Socio|Juan|Rosa/u)).toBeNull()
  })

  it('lets save proceed while duplicate lookup is pending and when it fails', async () => {
    const responseGate = gate()
    const user = userEvent.setup()
    const { creates } = prepareDuplicates({ duplicateGate: responseGate })
    renderApp(['/parties/new?role=customer'])
    await user.type(
      await screen.findByRole('textbox', { name: 'Nombre o razón social' }),
      'Ana Ruiz',
    )
    const phone = screen.getByRole('textbox', {
      name: 'Teléfono 1 · Principal',
    })
    await user.type(phone, '11 4567-8901')
    await user.tab()
    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'Guardar' })).toBeEnabled(),
    )
    await user.click(screen.getByRole('button', { name: 'Guardar' }))
    await waitFor(() => expect(creates).toHaveLength(1))
    expect(
      await screen.findByRole('heading', { name: 'Ana Ruiz' }),
    ).toBeInTheDocument()
    responseGate.open()
  })

  it('shows a retryable neutral error and still allows save', async () => {
    const user = userEvent.setup()
    const creates: PartyCreate[] = []
    server.use(
      http.get(`${base}/me`, () => HttpResponse.json(adminPartySession())),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
      http.post(duplicatesUrl, () => HttpResponse.json({}, { status: 503 })),
      http.post(partyUrl, async ({ request }) => {
        creates.push((await request.json()) as PartyCreate)
        return HttpResponse.json(buildParty(), { status: 201 })
      }),
      http.get(`${base}/parties/:partyId`, () =>
        HttpResponse.json(buildParty()),
      ),
    )
    renderApp(['/parties/new?role=customer'])
    await user.type(
      await screen.findByRole('textbox', { name: 'Nombre o razón social' }),
      'Ana Ruiz',
    )
    await user.type(
      screen.getByRole('textbox', { name: 'Teléfono 1 · Principal' }),
      '11 4567-8901',
    )
    await waitFor(() =>
      expect(
        screen.getByText('No pudimos comprobar si ya está en la agenda.'),
      ).toBeInTheDocument(),
    )
    await user.click(screen.getByRole('button', { name: 'Guardar' }))
    await waitFor(() => expect(creates).toHaveLength(1))
  })

  it('does not query short phones or malformed email, then queries a valid email', async () => {
    const user = userEvent.setup()
    const { probes } = prepareDuplicates()
    renderApp(['/parties/new?role=customer'])
    const phone = await screen.findByRole('textbox', {
      name: 'Teléfono 1 · Principal',
    })
    await user.type(phone, '11 45')
    await user.click(screen.getByRole('button', { name: 'Más datos' }))
    const email = screen.getByRole('textbox', { name: 'Email' })
    await user.type(email, 'ana@')
    await new Promise((resolve) => setTimeout(resolve, 700))
    expect(probes).toHaveLength(0)
    await user.clear(email)
    await user.type(email, 'ana@example.test')
    await waitFor(() => expect(probes).toHaveLength(1))
    expect(probes).toEqual([{ email: 'ana@example.test' }])
  })

  it('describes combined criteria, marks archived matches, and offers only Ver ficha in this phase', async () => {
    const user = userEvent.setup()
    prepareDuplicates({
      response: {
        matches: [
          {
            party: {
              ...buildParty(),
              roles: ['customer'],
              primary_phone: null,
              archived: true,
            },
            matched_on: ['phone', 'email'],
          },
        ],
        hidden_match_count: 0,
      },
    })
    renderApp(['/parties/new?role=customer'])
    await user.type(
      await screen.findByRole('textbox', { name: 'Teléfono 1 · Principal' }),
      '11 4567-8901',
    )
    expect(
      await screen.findByRole('heading', { name: 'Posibles duplicados' }),
    ).toBeInTheDocument()
    expect(screen.getByText('Archivado')).toBeInTheDocument()
    expect(
      screen.getByText(/Cliente · Mismo teléfono y mismo email/u),
    ).toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: /Restaurar y abrir/u }),
    ).toBeNull()
  })

  it('keeps each visible match linked to its own party row', async () => {
    const user = userEvent.setup()
    prepareDuplicates({
      response: {
        matches: ['Primera', 'Segunda'].map((name, index) => ({
          party: {
            id: `0199bada-0000-7000-8000-${String(index + 1).padStart(12, '0')}`,
            name,
            kind: 'person',
            roles: ['customer'],
            primary_phone: null,
            email: null,
            archived: false,
          },
          matched_on: ['phone'],
        })),
        hidden_match_count: 0,
      },
    })
    renderApp(['/parties/new?role=customer'])
    await user.type(
      await screen.findByRole('textbox', { name: 'Teléfono 1 · Principal' }),
      '11 4567-8901',
    )
    await screen.findByText('Segunda')
    const rows = screen.getAllByRole('listitem')
    expect(rows).toHaveLength(2)
    expect(within(rows[0]!).getByText('Primera')).toBeInTheDocument()
    expect(
      within(rows[0]!).getByRole('link', { name: 'Ver ficha' }),
    ).toHaveAttribute('href', '/parties/0199bada-0000-7000-8000-000000000001')
    expect(within(rows[1]!).getByText('Segunda')).toBeInTheDocument()
    expect(
      within(rows[1]!).getByRole('link', { name: 'Ver ficha' }),
    ).toHaveAttribute('href', '/parties/0199bada-0000-7000-8000-000000000002')
  })

  it('keeps results in the normalized query cache and reuses them for punctuation-only edits', async () => {
    const user = userEvent.setup()
    const { probes } = prepareDuplicates({
      response: (probe) => ({
        matches: [
          {
            party: {
              id: '0199bada-0000-7000-8000-000000000001',
              name:
                probe.phones?.[0] === '1145678901'
                  ? 'Primera coincidencia'
                  : 'Segunda coincidencia',
              kind: 'person',
              roles: ['customer'],
              primary_phone: null,
              email: null,
              archived: false,
            },
            matched_on: ['phone'],
          },
        ],
        hidden_match_count: 0,
      }),
    })
    renderApp(['/parties/new?role=customer'], {
      configureQueryClient: (client) =>
        client.setDefaultOptions({
          queries: { gcTime: 300_000, retry: false },
        }),
    })
    const phone = await screen.findByRole('textbox', {
      name: 'Teléfono 1 · Principal',
    })
    await user.type(phone, '11 4567-8901')
    await waitFor(() => expect(probes).toHaveLength(1))
    expect(await screen.findByText('Primera coincidencia')).toBeInTheDocument()
    await user.clear(phone)
    await user.type(phone, '11 5555-0199')
    await waitFor(() => expect(probes).toHaveLength(2))
    expect(await screen.findByText('Segunda coincidencia')).toBeInTheDocument()
    await user.clear(phone)
    await user.type(phone, '11-5555-0199')
    await waitFor(() =>
      expect(screen.getByText('Segunda coincidencia')).toBeInTheDocument(),
    )
    expect(probes).toHaveLength(2)
  })

  it('asks before following Ver ficha when the form has unsaved changes', async () => {
    const user = userEvent.setup()
    const match: PossibleDuplicate = {
      party: {
        id: '0199bada-0000-7000-8000-000000000001',
        name: 'Juan Pérez',
        kind: 'person',
        roles: ['customer'],
        primary_phone: null,
        email: 'juan@example.test',
        archived: false,
      },
      matched_on: ['email'],
    }
    prepareDuplicates({ response: { matches: [match], hidden_match_count: 0 } })
    renderApp(['/parties/new?role=customer'])
    await user.type(
      await screen.findByRole('textbox', { name: 'Nombre o razón social' }),
      'Ana Ruiz',
    )
    await user.click(screen.getByRole('button', { name: 'Más datos' }))
    await user.type(
      screen.getByRole('textbox', { name: 'Email' }),
      'juan@example.test',
    )
    const link = await screen.findByRole('link', { name: 'Ver ficha' })
    expect(link).toHaveAttribute(
      'href',
      '/parties/0199bada-0000-7000-8000-000000000001',
    )
    await user.click(link)
    expect(
      await screen.findByRole('alertdialog', {
        name: 'Tenés cambios sin guardar. ¿Salir igual?',
      }),
    ).toBeInTheDocument()
    const stay = screen.getByRole('button', { name: 'Quedarme' })
    expect(stay).toHaveFocus()
    await user.click(stay)
    expect(link).toHaveFocus()
    await user.click(link)
    await user.click(screen.getByRole('button', { name: 'Salir' }))
    expect(
      await screen.findByRole('heading', { level: 1, name: 'Juan Pérez' }),
    ).toBeInTheDocument()
  })

  it('probes only changed edit fields and excludes the party being edited', async () => {
    const probes: PossibleDuplicatesQuery[] = []
    const party = buildParty()
    server.use(
      http.get(`${base}/me`, () => HttpResponse.json(adminPartySession())),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
      http.get(`${partyUrl}/${party.id}`, () => HttpResponse.json(party)),
      http.post(duplicatesUrl, async ({ request }) => {
        probes.push((await request.json()) as PossibleDuplicatesQuery)
        return HttpResponse.json({ matches: [], hidden_match_count: 0 })
      }),
    )
    const user = userEvent.setup()
    renderApp([`/parties/${party.id}/edit`])
    expect(probes).toHaveLength(0)
    await user.click(
      await screen.findByRole('button', { name: 'Agregar otro teléfono' }),
    )
    await user.type(
      screen.getByRole('textbox', { name: 'Teléfono 2' }),
      '4321-5678',
    )
    await waitFor(() => expect(probes).toHaveLength(1))
    expect(probes).toEqual([
      { phones: ['43215678'], exclude_party_id: party.id },
    ])
  })
})
