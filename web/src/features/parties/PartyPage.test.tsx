import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Party, SessionInfo } from '@/api/types'
import { base } from '@/test/company'
import { queryKeys } from '@/api/queryKeys'
import { server } from '@/test/msw/server'
import { renderApp } from '@/test/renderApp'
import {
  adminPartySession,
  buildParty,
  operatorPartySession,
  buildPartySummary,
  servePartyDetails,
} from '@/test/parties'

const partyId = '0199bada-0000-7000-8000-000000000001'
const partyPath = `${base}/parties/${partyId}`

function serveParty(party: Party, session = adminPartySession()) {
  server.use(
    http.get(`${base}/me`, () => HttpResponse.json(session)),
    http.get(`${base}/tenant`, () =>
      HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
    ),
  )
  return servePartyDetails({ session, parties: [party] }).requests
}

// T-003-F203 (003/FR-001, FR-007, BR-F10, BR-F23, DD-F18): the read-only party card exposes only contract data and supported contact actions.
describe('ficha del tercero en lectura', () => {
  beforeEach(() => {
    vi.useRealTimers()
  })

  // T-003-F203 (003/DD-F22, INV-F14): cached permissions do not suppress the server read.
  it('shows the returned party even when the cached session lacks customers.manage', async () => {
    const requests = serveParty(buildParty())
    server.use(
      http.get(`${base}/me`, () =>
        HttpResponse.json({ ...operatorPartySession(), permissions: [] }),
      ),
    )
    renderApp([`/parties/${partyId}`])
    expect(
      await screen.findByRole('heading', { name: 'Juan Pérez' }),
    ).toBeInTheDocument()
    expect(requests).toHaveLength(1)
    expect(
      screen.queryByRole('heading', { name: 'No tenés acceso a esta sección' }),
    ).toBeNull()
  })

  // T-003-F203 (003/INV-F14): a forbidden read becomes a screen only after /me is refreshed.
  it('shows ForbiddenState after the detail request is forbidden and the refreshed session lacks permission', async () => {
    let sessionReads = 0
    let detailReads = 0
    server.use(
      http.get(`${base}/me`, () => {
        sessionReads += 1
        return HttpResponse.json({
          ...adminPartySession(),
          permissions: sessionReads === 1 ? ['customers.manage'] : [],
        })
      }),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
      http.get(partyPath, () => {
        detailReads += 1
        return HttpResponse.json(
          {
            type: '/problems/forbidden',
            status: 403,
            title: 'Forbidden',
            code: 'forbidden',
          },
          {
            status: 403,
            headers: { 'Content-Type': 'application/problem+json' },
          },
        )
      }),
    )
    renderApp([`/parties/${partyId}`])
    expect(
      await screen.findByRole('heading', {
        name: 'No tenés acceso a esta sección',
      }),
    ).toBeInTheDocument()
    expect(detailReads).toBe(1)
    expect(sessionReads).toBeGreaterThanOrEqual(2)
  })

  it('shows the active party data, role labels, phone actions, and no future sections or role controls', async () => {
    const party = buildParty({
      phones: [
        {
          number: '11 4567-8901',
          label: 'Celular',
          whatsapp_number: '5491145678901',
        },
        { number: '4321-5678', label: 'Taller', whatsapp_number: null },
      ],
      address: 'Calle Falsa 123',
      notes: 'Prefiere que lo llamen de tarde.\nNo dejar mensajes.',
      roles: [
        { role: 'customer', reference_pay: null },
        { role: 'supplier', reference_pay: null },
      ],
    })
    const requests = serveParty(party)
    renderApp([`/parties/${partyId}`])

    const heading = await screen.findByRole('heading', {
      level: 1,
      name: 'Juan Pérez',
    })
    // Direct navigation on initial document load leaves focus where the browser had it.
    expect(heading).not.toHaveFocus()
    expect(document.title).toBe('Juan Pérez · Empresa de prueba')
    expect(
      screen.getByText('Persona · Cliente · Proveedor'),
    ).toBeInTheDocument()
    const phones = screen.getByRole('region', { name: 'Teléfonos' })
    expect(within(phones).getByText('Celular · Principal')).toBeInTheDocument()
    expect(
      within(phones).getByRole('link', { name: 'Llamar al 11 4567-8901' }),
    ).toHaveAttribute('href', 'tel:1145678901')
    const whatsapp = within(phones).getByRole('link', {
      name: 'WhatsApp al 11 4567-8901 (se abre en otra pestaña)',
    })
    expect(whatsapp).toHaveAttribute('href', 'https://wa.me/5491145678901')
    expect(whatsapp).toHaveAttribute('target', '_blank')
    expect(whatsapp).toHaveAttribute('rel', 'noopener noreferrer')
    expect(
      within(phones).getByText(
        'WhatsApp no disponible para este número. Para WhatsApp, escribilo con el código de área y sin el 15, por ejemplo 11 4567-8901.',
      ),
    ).toBeInTheDocument()
    const data = screen.getByRole('region', { name: 'Datos' })
    expect(within(data).getByText('CUIT o CUIL')).toBeInTheDocument()
    expect(within(data).getByText('20-12345678-3')).toBeInTheDocument()
    expect(within(data).getByText('juan@example.test')).toBeInTheDocument()
    expect(within(data).getByText('Calle Falsa 123')).toBeInTheDocument()
    expect(
      within(data).getByText(/Prefiere que lo llamen de tarde/),
    ).toHaveTextContent('No dejar mensajes.')
    expect(
      screen.queryByRole('heading', {
        name: /Proyectos|Saldos|Cuenta corriente/,
      }),
    ).not.toBeInTheDocument()
    const roles = screen.getByRole('region', { name: 'Roles' })
    expect(
      within(roles).getByRole('button', { name: 'Quitar rol de Cliente' }),
    ).toBeInTheDocument()
    expect(
      within(roles).getByRole('button', { name: 'Quitar rol de Proveedor' }),
    ).toBeInTheDocument()
    expect(
      within(roles).getByRole('button', { name: 'Agregar rol' }),
    ).toBeInTheDocument()
    expect(requests).toHaveLength(1)
  })

  // T-003-F203 (003/DD-F21, INV-F13): arrival focus is supplied by RootLayout after the skeleton.
  it('focuses the party heading when arriving from the agenda', async () => {
    const party = buildParty()
    server.use(
      http.get(`${base}/me`, () => HttpResponse.json(adminPartySession())),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
      http.get(`${base}/parties`, () =>
        HttpResponse.json({
          items: [buildPartySummary({ id: partyId, name: party.name })],
          has_more: false,
        }),
      ),
      http.get(partyPath, () => HttpResponse.json(party)),
    )
    const user = userEvent.setup()
    renderApp(['/parties'])
    await user.click(await screen.findByRole('link', { name: 'Juan Pérez' }))
    const heading = await screen.findByRole('heading', {
      level: 1,
      name: 'Juan Pérez',
    })
    await waitFor(() => expect(heading).toHaveFocus())
  })

  // T-003-F203 (003/INV-F13): background refreshes do not steal focus from a phone action.
  it('keeps focus on the phone action when a refetch updates the party', async () => {
    let reads = 0
    const initial = buildParty()
    server.use(
      http.get(`${base}/me`, () => HttpResponse.json(adminPartySession())),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
      http.get(partyPath, () => {
        reads += 1
        return HttpResponse.json(
          reads === 1 ? initial : { ...initial, email: 'nuevo@example.test' },
        )
      }),
    )
    const { queryClient } = renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    const call = screen.getByRole('link', { name: 'Llamar al 11 4567-8901' })
    call.focus()
    await queryClient.invalidateQueries({
      queryKey: queryKeys.parties.detail(partyId),
    })
    expect(await screen.findByText('nuevo@example.test')).toBeInTheDocument()
    expect(call).toHaveFocus()
    expect(reads).toBe(2)
  })

  it('ignores party data in navigation state and uses the detail response', async () => {
    const serverParty = buildParty({ name: 'Dato del servidor' })
    const requests = serveParty(serverParty)
    renderApp([
      {
        pathname: `/parties/${partyId}`,
        state: {
          party: buildParty({ name: 'Dato del historial', id: partyId }),
        },
      },
    ])
    expect(
      await screen.findByRole('heading', { name: 'Dato del servidor' }),
    ).toBeInTheDocument()
    expect(requests).toEqual([partyId])
  })

  it('shows an archived notice while retaining the read-only data', async () => {
    const archived = buildParty({ archived: true })
    serveParty(archived)
    renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    expect(
      screen.getByText(
        /No aparece en la agenda ni se ofrece para operaciones nuevas/,
      ),
    ).toBeInTheDocument()
    expect(
      screen.getByText(/No aparece en la agenda/u).closest('[role="status"]'),
    ).toBeNull()
    expect(
      screen.getByRole('link', { name: 'Llamar al 11 4567-8901' }),
    ).toBeInTheDocument()
  })

  it('wraps unbroken party content in the detail, archived notice, and confirmation dialog', async () => {
    const longName = 'N'.repeat(120)
    const longEmail = `${'e'.repeat(241)}@example.test`
    const party = buildParty({
      name: longName,
      email: longEmail,
      address: 'A'.repeat(300),
      notes: 'n'.repeat(2000),
      archived: true,
      roles: [
        { role: 'customer', reference_pay: null },
        { role: 'supplier', reference_pay: null },
      ],
    })
    serveParty(party)
    const user = userEvent.setup()
    renderApp([`/parties/${partyId}`])

    const heading = await screen.findByRole('heading', {
      level: 1,
      name: longName,
    })
    expect(heading).toHaveClass('min-w-0', '[overflow-wrap:anywhere]')
    expect(screen.getByText('Persona · Cliente · Proveedor')).toHaveClass(
      'min-w-0',
      '[overflow-wrap:anywhere]',
    )
    expect(screen.getByText(longEmail)).toHaveClass(
      'min-w-0',
      '[overflow-wrap:anywhere]',
    )
    expect(screen.getByText('A'.repeat(300))).toHaveClass(
      'min-w-0',
      '[overflow-wrap:anywhere]',
    )
    expect(screen.getByText('n'.repeat(2000))).toHaveClass(
      'min-w-0',
      '[overflow-wrap:anywhere]',
    )
    expect(
      screen
        .getByText(
          /No aparece en la agenda ni se ofrece para operaciones nuevas/,
        )
        .closest('div'),
    ).toHaveClass('min-w-0', '[overflow-wrap:anywhere]')

    await user.click(
      screen.getByRole('button', { name: 'Quitar rol de Cliente' }),
    )
    const confirmation = screen.getByRole('alertdialog')
    expect(confirmation).toHaveClass('min-w-0', 'grid-cols-[minmax(0,1fr)]')
    expect(
      screen.getByRole('heading', {
        name: `¿Quitarle el rol de cliente a «${longName}»?`,
      }),
    ).toHaveClass('[overflow-wrap:anywhere]')
  })

  it('shows only supplier contact information and no hidden employee data to an operator', async () => {
    const supplier = buildParty({
      roles: [
        { role: 'supplier', reference_pay: null },
        { role: 'employee', reference_pay: null },
      ],
    })
    const requests = serveParty(supplier, operatorPartySession())
    renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    expect(screen.getByText('Persona · Proveedor')).toBeInTheDocument()
    expect(
      screen.queryByText(/Empleado|Dato de referencia|25.000/),
    ).not.toBeInTheDocument()
    expect(
      screen.getByRole('link', { name: 'Llamar al 11 4567-8901' }),
    ).toBeInTheDocument()
    expect(requests).toEqual([partyId])
  })

  it('hides the WhatsApp setup hint from an operator who can only view supplier contact', async () => {
    const operator: SessionInfo = {
      ...operatorPartySession(),
      permissions: ['customers.manage', 'suppliers.view_contact'],
    }
    serveParty(
      buildParty({
        phones: [{ number: '4321-5678', label: null, whatsapp_number: null }],
        roles: [{ role: 'supplier', reference_pay: null }],
      }),
      operator,
    )
    renderApp([`/parties/${partyId}`])
    expect(
      await screen.findByRole('heading', { name: 'Juan Pérez' }),
    ).toBeInTheDocument()
    expect(
      screen.getByText('WhatsApp no disponible para este número.'),
    ).toBeInTheDocument()
    expect(
      screen.queryByText(/Para WhatsApp, escribilo con/u),
    ).not.toBeInTheDocument()
  })

  it('omits the data list when every optional field is empty', async () => {
    serveParty(
      buildParty({ tax_id: null, email: null, address: null, notes: null }),
    )
    renderApp([`/parties/${partyId}`])
    const region = await screen.findByRole('region', { name: 'Datos' })
    expect(within(region).queryByRole('definition')).not.toBeInTheDocument()
  })

  it('shows the not-found state for an unknown party', async () => {
    server.use(
      http.get(`${base}/me`, () => HttpResponse.json(adminPartySession())),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
      http.get(partyPath, () =>
        HttpResponse.json(
          {
            type: '/problems/not-found',
            status: 404,
            title: 'Not found',
            code: 'not_found',
          },
          {
            status: 404,
            headers: { 'Content-Type': 'application/problem+json' },
          },
        ),
      ),
    )
    renderApp([`/parties/${partyId}`])
    expect(
      await screen.findByRole('heading', {
        name: 'No encontramos a esta persona o empresa',
      }),
    ).toBeInTheDocument()
    expect(
      screen.getByRole('link', { name: 'Volver a la agenda' }),
    ).toHaveAttribute('href', '/parties')
  })

  it('offers retry when loading the party fails', async () => {
    const user = userEvent.setup()
    let attempts = 0
    server.use(
      http.get(`${base}/me`, () => HttpResponse.json(adminPartySession())),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
      http.get(partyPath, () => {
        attempts += 1
        if (attempts === 1)
          return HttpResponse.json(
            {
              type: '/problems/internal',
              status: 503,
              title: 'Error',
              code: 'internal',
            },
            {
              status: 503,
              headers: { 'Content-Type': 'application/problem+json' },
            },
          )
        return HttpResponse.json(buildParty())
      }),
    )
    renderApp([`/parties/${partyId}`])
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'No pudimos cargar los datos.',
    )
    await user.click(screen.getByRole('button', { name: 'Reintentar' }))
    expect(
      await screen.findByRole('heading', { name: 'Juan Pérez' }),
    ).toBeInTheDocument()
  })
})
