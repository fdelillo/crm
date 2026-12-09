import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Party } from '@/api/types'
import { base } from '@/test/company'
import { server } from '@/test/msw/server'
import { renderApp } from '@/test/renderApp'
import {
  adminPartySession,
  buildParty,
  operatorPartySession,
} from '@/test/parties'

const partyId = '0199bada-0000-7000-8000-000000000001'
const partyPath = `${base}/parties/${partyId}`

function serveParty(party: Party, session = adminPartySession()) {
  const requests: string[] = []
  server.use(
    http.get(`${base}/me`, () => HttpResponse.json(session)),
    http.get(`${base}/tenant`, () =>
      HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
    ),
    http.get(partyPath, () => {
      requests.push(partyPath)
      return HttpResponse.json(party)
    }),
  )
  return requests
}

// T-003-F203 (003/FR-001, FR-007, BR-F10, BR-F23, DD-F18): the read-only party card exposes only contract data and supported contact actions.
describe('ficha del tercero en lectura', () => {
  beforeEach(() => {
    vi.useRealTimers()
  })

  // T-003-F203 (003/DD-F11): useCan gates the detail query as well as its presentation.
  it('blocks users without customers.manage without requesting the party', async () => {
    const requests = serveParty(buildParty())
    server.use(
      http.get(`${base}/me`, () =>
        HttpResponse.json({ ...operatorPartySession(), permissions: [] }),
      ),
    )
    renderApp([`/parties/${partyId}`])
    expect(
      await screen.findByRole('heading', {
        name: 'No tenés acceso a esta sección',
      }),
    ).toBeInTheDocument()
    expect(requests).toHaveLength(0)
    expect(screen.queryByRole('heading', { name: 'Juan Pérez' })).toBeNull()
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
    expect(heading).toHaveFocus()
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
      within(phones).getByText(/WhatsApp no disponible para este número\./u),
    ).toBeInTheDocument()
    const data = screen.getByRole('region', { name: 'Datos' })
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
    expect(
      screen.queryByRole('button', { name: /Quitar|Agregar rol/ }),
    ).not.toBeInTheDocument()
    expect(requests).toHaveLength(1)
  })

  it('shows an archived notice while retaining the read-only data', async () => {
    const archived = buildParty({ archived: true })
    serveParty(archived)
    renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    expect(
      screen.getByText(
        /Está archivado: no aparece en la agenda ni se ofrece para operaciones nuevas/,
      ),
    ).toBeInTheDocument()
    expect(
      screen.getByRole('link', { name: 'Llamar al 11 4567-8901' }),
    ).toBeInTheDocument()
  })

  it('shows only supplier contact information and no hidden employee data to an operator', async () => {
    const supplier = buildParty({
      roles: [
        { role: 'supplier', reference_pay: null },
        { role: 'employee', reference_pay: null },
      ],
    })
    const visibleSupplier = {
      ...supplier,
      roles: [{ role: 'supplier' as const, reference_pay: null }],
    }
    serveParty(visibleSupplier, operatorPartySession())
    renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    expect(screen.getByText('Persona · Proveedor')).toBeInTheDocument()
    expect(
      screen.queryByText(/Empleado|Dato de referencia|25.000/),
    ).not.toBeInTheDocument()
    expect(
      screen.getByRole('link', { name: 'Llamar al 11 4567-8901' }),
    ).toBeInTheDocument()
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
