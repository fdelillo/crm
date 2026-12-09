import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Party, PartyCreate } from '@/api/types'
import { base } from '@/test/company'
import { server } from '@/test/msw/server'
import { renderApp } from '@/test/renderApp'
import {
  adminPartySession,
  buildParty,
  operatorPartySession,
} from '@/test/parties'

const partyUrl = `${base}/parties`

function createHandler(
  onCreate: (body: PartyCreate) => Party = (body) =>
    buildParty({
      name: body.name,
      phones: (body.phones ?? []).map((phone) => ({
        number: phone.number,
        label: phone.label ?? null,
        whatsapp_number: '5491145678901',
      })),
      roles: body.roles.map((role) => ({ role, reference_pay: null })),
    }),
) {
  const requests: PartyCreate[] = []
  const detailRequests: string[] = []
  let createdParty = buildParty()
  server.use(
    http.get(`${base}/me`, () => HttpResponse.json(operatorPartySession())),
    http.get(`${base}/tenant`, () =>
      HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
    ),
    http.post(partyUrl, async ({ request }) => {
      const body = (await request.json()) as PartyCreate
      requests.push(body)
      createdParty = onCreate(body)
      return HttpResponse.json(createdParty, { status: 201 })
    }),
    http.get(`${base}/parties/:partyId`, ({ params }) => {
      detailRequests.push(String(params.partyId))
      return HttpResponse.json(createdParty)
    }),
  )
  return { requests, detailRequests }
}

// T-003-F203 (003/BR-F2, BR-F3, DD-F10, DD-F14, SC-001): observable rapid creation uses one contract request and returns to the new record.
describe('alta rápida', () => {
  beforeEach(() => {
    vi.useRealTimers()
  })

  it('shows a preselected customer form to an operator without requesting party data', async () => {
    const user = userEvent.setup()
    const { requests } = createHandler()
    renderApp(['/parties/new?role=customer'])

    const heading = await screen.findByRole('heading', {
      level: 1,
      name: 'Nuevo cliente',
    })
    expect(heading).toBeInTheDocument()
    expect(
      screen.getByRole('textbox', { name: 'Nombre o razón social' }),
    ).toHaveFocus()
    expect(screen.getByRole('checkbox', { name: 'Cliente' })).toBeChecked()
    expect(
      screen.getByRole('checkbox', { name: 'Proveedor' }),
    ).toBeInTheDocument()
    expect(
      screen.queryByRole('checkbox', { name: 'Empleado' }),
    ).not.toBeInTheDocument()
    expect(
      screen.queryByRole('checkbox', { name: 'Socio' }),
    ).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Más datos' })).toHaveAttribute(
      'aria-expanded',
      'false',
    )
    expect(
      screen.getByRole('textbox', { name: 'Teléfono 1 · Principal' }),
    ).toHaveAttribute('type', 'tel')
    expect(requests).toHaveLength(0)
    await user.tab()
  })

  // T-003-F203 (003/BR-F2, BR-F3, INV-F2): the Administrator's abilities expose all four creatable roles.
  it('preselects employee and exposes all four roles to an administrator', async () => {
    server.use(
      http.get(`${base}/me`, () => HttpResponse.json(adminPartySession())),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
    )
    renderApp(['/parties/new?role=employee'])
    expect(
      await screen.findByRole('heading', { level: 1, name: 'Nuevo empleado' }),
    ).toBeInTheDocument()
    expect(screen.getByRole('checkbox', { name: 'Empleado' })).toBeChecked()
    for (const roleName of ['Cliente', 'Proveedor', 'Empleado', 'Socio'])
      expect(
        screen.getByRole('checkbox', { name: roleName }),
      ).toBeInTheDocument()
  })

  // T-003-F203 (003/BR-F2, DD-F11): useCan denies the screen before the user can submit.
  it('blocks users without customers.manage', async () => {
    const { requests, detailRequests } = createHandler()
    server.use(
      http.get(`${base}/me`, () =>
        HttpResponse.json({ ...operatorPartySession(), permissions: [] }),
      ),
    )
    renderApp(['/parties/new?role=customer'])
    expect(
      await screen.findByRole('heading', {
        name: 'No tenés acceso a esta sección',
      }),
    ).toBeInTheDocument()
    expect(screen.queryByRole('form', { name: 'Alta de tercero' })).toBeNull()
    expect(requests).toHaveLength(0)
    expect(detailRequests).toHaveLength(0)
  })

  it('creates from name and phone with one POST, then shows the returned party without another GET', async () => {
    const user = userEvent.setup()
    const { requests, detailRequests } = createHandler()
    const { router } = renderApp(['/parties/new?role=customer'])

    await user.type(
      await screen.findByRole('textbox', { name: 'Nombre o razón social' }),
      'Juan Pérez',
    )
    const phone = screen.getByRole('textbox', {
      name: 'Teléfono 1 · Principal',
    })
    await user.type(phone, '11 4567-8901')
    await user.keyboard('{Enter}')

    expect(
      await screen.findByRole('heading', { name: 'Juan Pérez' }),
    ).toBeInTheDocument()
    expect(
      screen.getByRole('link', { name: 'Llamar al 11 4567-8901' }),
    ).toHaveAttribute('href', 'tel:1145678901')
    expect(
      screen.getByRole('link', {
        name: 'WhatsApp al 11 4567-8901 (se abre en otra pestaña)',
      }),
    ).toHaveAttribute('href', 'https://wa.me/5491145678901')
    expect(requests).toEqual([
      {
        name: 'Juan Pérez',
        kind: 'person',
        tax_id: null,
        phones: [{ number: '11 4567-8901', label: null }],
        email: null,
        address: null,
        notes: null,
        roles: ['customer'],
      },
    ])
    expect(detailRequests).toHaveLength(0)
    expect(router.state.location.pathname).toBe(
      '/parties/0199bada-0000-7000-8000-000000000001',
    )
    expect(router.state.historyAction).toBe('REPLACE')
    expect(screen.getByText('Guardamos a «Juan Pérez».')).toBeInTheDocument()
  })

  it('does not send a request when contact details are missing and focuses the phone error', async () => {
    const user = userEvent.setup()
    const { requests } = createHandler()
    renderApp(['/parties/new?role=customer'])
    await user.type(
      await screen.findByRole('textbox', { name: 'Nombre o razón social' }),
      'Ana Ruiz',
    )
    await user.click(screen.getByRole('button', { name: 'Guardar' }))
    const alert = await screen.findByText(
      'Cargá al menos un teléfono o un email.',
    )
    expect(alert).toBeInTheDocument()
    expect(
      screen.getByRole('textbox', { name: 'Teléfono 1 · Principal' }),
    ).toHaveFocus()
    expect(requests).toHaveLength(0)
  })

  it('opens Más datos and focuses the invalid tax id', async () => {
    const user = userEvent.setup()
    createHandler()
    renderApp(['/parties/new?role=customer'])
    await user.type(
      await screen.findByRole('textbox', { name: 'Nombre o razón social' }),
      'Ana Ruiz',
    )
    await user.type(
      screen.getByRole('textbox', { name: 'Teléfono 1 · Principal' }),
      '11 4567-8901',
    )
    await user.click(screen.getByRole('button', { name: 'Más datos' }))
    await user.type(screen.getByRole('textbox', { name: 'CUIT o DNI' }), '123')
    await user.click(screen.getByRole('button', { name: 'Más datos' }))
    await user.click(screen.getByRole('button', { name: 'Guardar' }))
    expect(
      await screen.findByText(
        'Escribí 7 u 8 números (DNI) u 11 (CUIT o CUIL).',
      ),
    ).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Más datos' })).toHaveAttribute(
      'aria-expanded',
      'true',
    )
    expect(screen.getByRole('textbox', { name: 'CUIT o DNI' })).toHaveFocus()
  })

  it('warns about an invalid CUIT check digit but still creates the party', async () => {
    const user = userEvent.setup()
    const { requests } = createHandler()
    renderApp(['/parties/new?role=customer'])
    await user.type(
      await screen.findByRole('textbox', { name: 'Nombre o razón social' }),
      'Ana Ruiz',
    )
    await user.type(
      screen.getByRole('textbox', { name: 'Teléfono 1 · Principal' }),
      '11 4567-8901',
    )
    await user.click(screen.getByRole('button', { name: 'Más datos' }))
    const taxId = screen.getByRole('textbox', { name: 'CUIT o DNI' })
    await user.type(taxId, '20-12345678-4')
    await user.tab()
    expect(
      screen.getByText(
        'Revisá el CUIT: el último número no coincide. Podés guardarlo igual.',
      ),
    ).toBeInTheDocument()
    expect(taxId).toHaveAttribute('aria-invalid', 'false')
    await user.click(screen.getByRole('button', { name: 'Guardar' }))
    await screen.findByRole('heading', { name: 'Ana Ruiz' })
    expect(requests[0]?.tax_id).toBe('20123456784')
  })

  it('adds and removes phone rows and moves a selected phone into the primary position with focus', async () => {
    const user = userEvent.setup()
    createHandler()
    renderApp(['/parties/new?role=customer'])
    await screen.findByRole('heading', { name: 'Nuevo cliente' })
    await user.click(
      screen.getByRole('button', { name: 'Agregar otro teléfono' }),
    )
    await user.click(
      screen.getByRole('button', { name: 'Agregar otro teléfono' }),
    )
    const secondPhone = screen.getByRole('textbox', { name: 'Teléfono 2' })
    await user.type(secondPhone, '11 4567-8901')
    const thirdPhone = screen.getByRole('textbox', { name: 'Teléfono 3' })
    await user.type(thirdPhone, '11 5555-5555')
    await user.click(screen.getByRole('button', { name: 'Quitar teléfono 2' }))
    expect(screen.getByRole('textbox', { name: 'Teléfono 2' })).toHaveValue(
      '11 5555-5555',
    )
    const add = screen.getByRole('button', { name: 'Agregar otro teléfono' })
    await user.click(add)
    await user.click(
      screen.getByRole('button', { name: 'Agregar otro teléfono' }),
    )
    await user.click(
      screen.getByRole('button', { name: 'Agregar otro teléfono' }),
    )
    expect(
      screen.queryByRole('button', { name: 'Agregar otro teléfono' }),
    ).not.toBeInTheDocument()
    await user.click(
      screen.getByRole('button', { name: 'Usar el teléfono 2 como principal' }),
    )
    expect(
      screen.getByRole('textbox', { name: 'Teléfono 1 · Principal' }),
    ).toHaveFocus()
  })

  it('maps a 422 phone index to the original row after an empty row is filtered out', async () => {
    const user = userEvent.setup()
    server.use(
      http.get(`${base}/me`, () => HttpResponse.json(operatorPartySession())),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
      http.post(partyUrl, () =>
        HttpResponse.json(
          {
            type: '/problems/validation-failed',
            status: 422,
            title: 'Error',
            code: 'validation_failed',
            errors: [{ field: 'phones.1.number', code: 'invalid_value' }],
          },
          {
            status: 422,
            headers: { 'Content-Type': 'application/problem+json' },
          },
        ),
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
    await user.click(
      screen.getByRole('button', { name: 'Agregar otro teléfono' }),
    )
    await user.click(
      screen.getByRole('button', { name: 'Agregar otro teléfono' }),
    )
    const thirdPhone = screen.getByRole('textbox', { name: 'Teléfono 3' })
    await user.type(thirdPhone, '11 5555-5555')
    await user.click(screen.getByRole('button', { name: 'Guardar' }))
    expect(
      await screen.findAllByText('Ese número ya está en la lista.'),
    ).toHaveLength(1)
    expect(thirdPhone).toHaveFocus()
    expect(screen.getByRole('textbox', { name: 'Teléfono 2' })).toHaveValue('')
  })

  it('shows the contact requirement from the server at the first phone row', async () => {
    const user = userEvent.setup()
    server.use(
      http.get(`${base}/me`, () => HttpResponse.json(operatorPartySession())),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
      http.post(partyUrl, () =>
        HttpResponse.json(
          {
            type: '/problems/validation-failed',
            status: 422,
            title: 'Error',
            code: 'validation_failed',
            errors: [{ field: 'phones', code: 'required' }],
          },
          {
            status: 422,
            headers: { 'Content-Type': 'application/problem+json' },
          },
        ),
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
    await user.click(screen.getByRole('button', { name: 'Guardar' }))
    const phone = screen.getByRole('textbox', {
      name: 'Teléfono 1 · Principal',
    })
    await waitFor(() => expect(phone).toHaveAttribute('aria-invalid', 'true'))
    expect(
      screen.getByRole('form', { name: 'Alta de tercero' }),
    ).toHaveTextContent('Cargá al menos un teléfono o un email.')
  })

  it.each(['server', 'network'] as const)(
    'keeps form values after a %s failure and offers retry',
    async (failure) => {
      const user = userEvent.setup()
      let attempts = 0
      server.use(
        http.get(`${base}/me`, () => HttpResponse.json(operatorPartySession())),
        http.get(`${base}/tenant`, () =>
          HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
        ),
        http.post(partyUrl, async ({ request }) => {
          attempts += 1
          if (attempts === 1 && failure === 'server')
            return HttpResponse.json(
              {
                type: '/problems/service-unavailable',
                status: 503,
                title: 'Error',
                code: 'service_unavailable',
              },
              {
                status: 503,
                headers: { 'Content-Type': 'application/problem+json' },
              },
            )
          if (attempts === 1) return HttpResponse.error()
          const body = (await request.json()) as PartyCreate
          return HttpResponse.json(buildParty({ name: body.name }), {
            status: 201,
          })
        }),
      )
      renderApp(['/parties/new?role=customer'])
      const name = await screen.findByRole('textbox', {
        name: 'Nombre o razón social',
      })
      await user.type(name, 'Ana Ruiz')
      await user.type(
        screen.getByRole('textbox', { name: 'Teléfono 1 · Principal' }),
        '11 4567-8901',
      )
      await user.click(screen.getByRole('button', { name: 'Guardar' }))
      if (failure === 'server')
        expect(await screen.findByRole('alert')).toHaveTextContent(
          'El servicio no está disponible en este momento.',
        )
      else
        expect(await screen.findByRole('alert')).toHaveTextContent(
          'No hay conexión.',
        )
      expect(name).toHaveValue('Ana Ruiz')
      await user.click(screen.getByRole('button', { name: 'Reintentar' }))
      expect(
        await screen.findByRole('heading', { name: 'Ana Ruiz' }),
      ).toBeInTheDocument()
      expect(attempts).toBe(2)
    },
  )

  it('uses a location-state prefill and focuses the next field', async () => {
    const user = userEvent.setup()
    createHandler()
    const { router } = renderApp([
      {
        pathname: '/parties/new',
        search: '?role=customer',
        state: { prefill: { name: 'Ana Ruiz' } },
      },
    ])
    const name = await screen.findByRole('textbox', {
      name: 'Nombre o razón social',
    })
    expect(name).toHaveValue('Ana Ruiz')
    expect(
      screen.getByRole('textbox', { name: 'Teléfono 1 · Principal' }),
    ).toHaveFocus()
    expect(router.state.location.search).toBe('?role=customer')
    await user.tab()
  })

  it('shows the unsaved changes confirmation when leaving a changed form', async () => {
    const user = userEvent.setup()
    createHandler()
    renderApp(['/parties/new?role=customer'])
    await user.type(
      await screen.findByRole('textbox', { name: 'Nombre o razón social' }),
      'Ana Ruiz',
    )
    await user.click(screen.getByRole('link', { name: '← Agenda' }))
    expect(
      await screen.findByRole('alertdialog', {
        name: 'Tenés cambios sin guardar. ¿Salir igual?',
      }),
    ).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Quedarme' }))
    expect(
      screen.getByRole('textbox', { name: 'Nombre o razón social' }),
    ).toHaveValue('Ana Ruiz')
  })
})
