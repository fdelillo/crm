import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Party, PartyCreate } from '@/api/types'
import { base } from '@/test/company'
import { server } from '@/test/msw/server'
import { renderApp } from '@/test/renderApp'
import { gate } from '@/test/gate'
import {
  adminPartySession,
  buildParty,
  buildPartySummary,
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
  const listRequests: URL[] = []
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
    http.get(partyUrl, ({ request }) => {
      listRequests.push(new URL(request.url))
      return HttpResponse.json({
        items: [
          buildPartySummary({ id: createdParty.id, name: createdParty.name }),
        ],
        has_more: false,
      })
    }),
    http.get(`${base}/parties/:partyId`, ({ params }) => {
      detailRequests.push(String(params.partyId))
      return HttpResponse.json(createdParty)
    }),
  )
  return { requests, detailRequests, listRequests }
}

// T-003-F203 (003/BR-F2, BR-F3, DD-F10, DD-F14, SC-001): observable rapid creation uses one contract request and returns to the new record.
describe('alta rápida', () => {
  beforeEach(() => {
    vi.useRealTimers()
  })

  it('shows a preselected customer form to an operator without requesting party data', async () => {
    const user = userEvent.setup()
    const { requests } = createHandler()
    renderApp(['/parties/new?role=customer'], {
      configureQueryClient: (client) =>
        client.setDefaultOptions({ queries: { gcTime: 300_000 } }),
    })

    const heading = await screen.findByRole('heading', {
      level: 1,
      name: 'Nuevo cliente',
    })
    expect(heading).toBeInTheDocument()
    expect(
      screen.getByRole('form', { name: 'Nuevo cliente' }),
    ).toBeInTheDocument()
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

  it('keeps a 120-character unbroken name inside the narrow create form', async () => {
    const longName = 'N'.repeat(120)
    createHandler()
    renderApp(['/parties/new?role=customer'])

    const form = await screen.findByRole('form', { name: 'Nuevo cliente' })
    const name = screen.getByRole('textbox', {
      name: 'Nombre o razón social',
    })
    await userEvent.setup().type(name, longName)

    expect(name).toHaveValue(longName)
    expect(form).toHaveClass('min-w-0')
  })

  // T-003-F203 (003/INV-F14): the server's 403 plus refreshed session decides whether access is denied.
  it('shows the form until a forbidden create is followed by a session refresh without permission', async () => {
    const user = userEvent.setup()
    let sessionReads = 0
    const requests: PartyCreate[] = []
    server.use(
      http.get(`${base}/me`, () => {
        sessionReads += 1
        return HttpResponse.json({
          ...operatorPartySession(),
          permissions: sessionReads === 1 ? ['customers.manage'] : [],
        })
      }),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
      http.post(partyUrl, async ({ request }) => {
        requests.push((await request.json()) as PartyCreate)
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
    renderApp(['/parties/new?role=customer'])
    const name = await screen.findByRole('textbox', {
      name: 'Nombre o razón social',
    })
    expect(name).toBeInTheDocument()
    await user.type(name, 'Ana Ruiz')
    await user.type(
      screen.getByRole('textbox', { name: 'Teléfono 1 · Principal' }),
      '11 4567-8901',
    )
    await user.click(screen.getByRole('button', { name: 'Guardar' }))
    expect(
      await screen.findByRole('heading', {
        name: 'No tenés acceso a esta sección',
      }),
    ).toBeInTheDocument()
    expect(requests).toHaveLength(1)
    expect(sessionReads).toBeGreaterThanOrEqual(2)
  })

  // T-003-F203 (003/DD-F22, INV-F14): a forbidden response with retained permission is an inline form error.
  it('keeps entered values when a forbidden create is followed by a session that still has permission', async () => {
    const user = userEvent.setup()
    let sessionReads = 0
    let posts = 0
    server.use(
      http.get(`${base}/me`, () => {
        sessionReads += 1
        return HttpResponse.json({
          ...operatorPartySession(),
          permissions: ['customers.manage'],
        })
      }),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
      http.post(partyUrl, () => {
        posts += 1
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
    renderApp(['/parties/new?role=customer'])
    const name = await screen.findByRole('textbox', {
      name: 'Nombre o razón social',
    })
    await user.type(name, 'Ana Ruiz')
    const phone = screen.getByRole('textbox', {
      name: 'Teléfono 1 · Principal',
    })
    await user.type(phone, '11 4567-8901')
    await user.click(screen.getByRole('button', { name: 'Guardar' }))
    expect(
      await screen.findByText('No tenés permiso para hacer esto.'),
    ).toBeInTheDocument()
    expect(name).toHaveValue('Ana Ruiz')
    expect(phone).toHaveValue('11 4567-8901')
    expect(screen.getByRole('checkbox', { name: 'Cliente' })).toBeChecked()
    expect(
      screen.queryByRole('checkbox', { name: 'Proveedor' }),
    ).not.toBeInTheDocument()
    expect(posts).toBe(1)
    expect(sessionReads).toBeGreaterThanOrEqual(2)
  })

  // T-003-F402 (003/BR-F9): create reference pay defaults to the company currency and no period.
  it('preselects employee with empty reference fields and exposes the roles to an administrator', async () => {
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
    expect(screen.getByRole('textbox', { name: 'Importe' })).toHaveValue('')
    expect(
      screen.getByRole('radiogroup', { name: 'Moneda (base: ARS)' }),
    ).toBeInTheDocument()
    expect(screen.getByRole('radio', { name: 'ARS (base)' })).toBeChecked()
    expect(
      screen
        .getByRole('radiogroup', { name: 'Período del dato de referencia' })
        .querySelector('[aria-checked="true"]'),
    ).toBeNull()
    expect(
      screen.getByText('Dato de referencia (opcional)', { exact: true }),
    ).toBeInTheDocument()
    for (const roleName of ['Cliente', 'Proveedor', 'Empleado', 'Socio'])
      expect(
        screen.getByRole('checkbox', { name: roleName }),
      ).toBeInTheDocument()
  })

  // T-003-F402 (003/BR-F9, INV-F5): reference pay is parsed into cents and sent on create.
  it('sends employee reference pay in cents when the selected role has an amount and period', async () => {
    const user = userEvent.setup()
    const { requests } = createHandler()
    server.use(
      http.get(`${base}/me`, () => HttpResponse.json(adminPartySession())),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
    )
    renderApp(['/parties/new?role=employee'])
    await user.type(
      await screen.findByRole('textbox', { name: 'Nombre o razón social' }),
      'Carlos Gómez',
    )
    await user.type(
      screen.getByRole('textbox', { name: 'Teléfono 1 · Principal' }),
      '11 4567-8901',
    )
    await user.type(screen.getByRole('textbox', { name: 'Importe' }), '25.000')
    await user.click(screen.getByRole('radio', { name: 'Por día' }))
    await user.click(screen.getByRole('button', { name: 'Guardar' }))
    await screen.findByRole('heading', { name: 'Carlos Gómez' })
    expect(JSON.stringify(requests[0])).toBe(
      JSON.stringify({
        name: 'Carlos Gómez',
        kind: 'person',
        tax_id: null,
        phones: [{ number: '11 4567-8901', label: null }],
        email: null,
        address: null,
        notes: null,
        roles: ['employee'],
        employee_reference_pay: {
          amount: { amount_cents: 2500000, currency: 'ARS' },
          period: 'day',
        },
      }),
    )
  })

  // T-003-F402 (003/BR-F9): empty employee reference is null; unchecking employee omits it.
  it.each([
    {
      label: 'keeps the employee with an empty reference',
      expected: null,
      uncheck: false,
    },
    {
      label: 'omits the reference after employee is unchecked',
      expected: undefined,
      uncheck: true,
    },
  ])('$label', async ({ expected, uncheck }) => {
    const user = userEvent.setup()
    const { requests } = createHandler()
    server.use(
      http.get(`${base}/me`, () => HttpResponse.json(adminPartySession())),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
    )
    renderApp(['/parties/new?role=employee'])
    await user.type(
      await screen.findByRole('textbox', { name: 'Nombre o razón social' }),
      'Carlos Gómez',
    )
    await user.type(
      screen.getByRole('textbox', { name: 'Teléfono 1 · Principal' }),
      '11 4567-8901',
    )
    if (uncheck) {
      await user.type(
        screen.getByRole('textbox', { name: 'Importe' }),
        '25.000',
      )
      await user.click(screen.getByRole('checkbox', { name: 'Empleado' }))
      await user.click(screen.getByRole('checkbox', { name: 'Cliente' }))
    }
    await user.click(screen.getByRole('button', { name: 'Guardar' }))
    await screen.findByRole('heading', { name: 'Carlos Gómez' })
    const request = requests[0]
    expect(request).toBeDefined()
    if (!request) throw new Error('Create request was not captured')
    expect(request.roles).toEqual(uncheck ? ['customer'] : ['employee'])
    expect(request.employee_reference_pay).toBe(expected)
  })

  // T-003-F203 (003/DD-F22, INV-F14): cached permissions do not suppress the server read.
  it('renders the form without permission and waits for the server response', async () => {
    const { requests, detailRequests } = createHandler()
    server.use(
      http.get(`${base}/me`, () =>
        HttpResponse.json({ ...operatorPartySession(), permissions: [] }),
      ),
    )
    renderApp(['/parties/new?role=customer'])
    expect(
      await screen.findByRole('textbox', { name: 'Nombre o razón social' }),
    ).toBeInTheDocument()
    expect(
      screen.queryByRole('heading', { name: 'No tenés acceso a esta sección' }),
    ).toBeNull()
    expect(requests).toHaveLength(0)
    expect(detailRequests).toHaveLength(0)
  })

  it('creates from name and phone with one POST, then shows the returned party without another GET', async () => {
    const user = userEvent.setup()
    const { requests, detailRequests } = createHandler()
    const { router } = renderApp(['/parties/new?role=customer'], {
      configureQueryClient: (client) =>
        client.setDefaultOptions({ queries: { gcTime: 300_000 } }),
    })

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

  // T-003-F203 (003/SC-001): the pending state remains observable while the HTTP boundary holds the POST.
  it('shows Guardando while the POST is held and settles the request after release', async () => {
    const user = userEvent.setup()
    const held = gate()
    let inFlight = false
    let signal: AbortSignal | undefined
    const created = buildParty({ name: 'Juan Pérez' })
    server.use(
      http.get(`${base}/me`, () => HttpResponse.json(operatorPartySession())),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
      http.post(partyUrl, async ({ request }) => {
        signal = request.signal
        inFlight = true
        await Promise.race([
          held.opened,
          new Promise<void>((resolve) =>
            request.signal.addEventListener('abort', () => resolve(), {
              once: true,
            }),
          ),
        ])
        inFlight = false
        return HttpResponse.json(created, { status: 201 })
      }),
    )
    renderApp(['/parties/new?role=customer'], {
      configureQueryClient: (client) =>
        client.setDefaultOptions({ queries: { gcTime: 300_000 } }),
    })
    await user.type(
      await screen.findByRole('textbox', { name: 'Nombre o razón social' }),
      'Juan Pérez',
    )
    await user.type(
      screen.getByRole('textbox', { name: 'Teléfono 1 · Principal' }),
      '11 4567-8901',
    )
    await user.click(screen.getByRole('button', { name: 'Guardar' }))
    expect(
      await screen.findByRole('button', { name: 'Guardando…' }),
    ).toBeDisabled()
    expect(inFlight).toBe(true)
    held.open()
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    expect(signal?.aborted).toBe(false)
    expect(inFlight).toBe(false)
  })

  // T-003-F203 (003/INV-F11): the agenda refetches after creating while query data is retained like production.
  it('shows the newly created party after returning to the agenda', async () => {
    const user = userEvent.setup()
    const { listRequests } = createHandler()
    const { router } = renderApp(['/parties'], {
      configureQueryClient: (client) =>
        client.setDefaultOptions({ queries: { gcTime: 300_000 } }),
    })
    await screen.findByRole('heading', { name: 'Agenda' })
    await screen.findByRole('link', { name: 'Juan Pérez' })
    await router.navigate('/parties/new?role=customer')
    await user.type(
      await screen.findByRole('textbox', { name: 'Nombre o razón social' }),
      'Nuevo cliente',
    )
    await user.type(
      screen.getByRole('textbox', { name: 'Teléfono 1 · Principal' }),
      '11 4567-8901',
    )
    await user.click(screen.getByRole('button', { name: 'Guardar' }))
    await waitFor(() =>
      expect(router.state.location.pathname).toBe(
        '/parties/0199bada-0000-7000-8000-000000000001',
      ),
    )
    await router.navigate('/parties')
    expect(
      await screen.findByRole('link', { name: /Nuevo cliente/u }),
    ).toBeInTheDocument()
    expect(listRequests).toHaveLength(2)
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

  // T-003-F203 (003/BR-F22): visible-field validation leaves Más datos closed and focuses in form order.
  it('keeps Más datos closed for visible errors and focuses Nombre first', async () => {
    const user = userEvent.setup()
    createHandler()
    renderApp(['/parties/new?role=customer'])
    await screen.findByRole('heading', { name: 'Nuevo cliente' })
    await user.click(screen.getByRole('button', { name: 'Guardar' }))
    expect(screen.getByRole('button', { name: 'Más datos' })).toHaveAttribute(
      'aria-expanded',
      'false',
    )
    await waitFor(() =>
      expect(
        screen.getByRole('textbox', { name: 'Nombre o razón social' }),
      ).toHaveFocus(),
    )
  })

  it('focuses Nombre before a client error in CUIT o DNI', async () => {
    const user = userEvent.setup()
    createHandler()
    renderApp(['/parties/new?role=customer'])
    await screen.findByRole('heading', { name: 'Nuevo cliente' })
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
    await waitFor(() =>
      expect(
        screen.getByRole('textbox', { name: 'Nombre o razón social' }),
      ).toHaveFocus(),
    )
  })

  // T-003-F203 (003/BR-F22): server hidden-field errors expand the section, while focus follows form order.
  it('opens Más datos for server errors and focuses Nombre before CUIT', async () => {
    const user = userEvent.setup()
    createHandler()
    server.use(
      http.post(partyUrl, () =>
        HttpResponse.json(
          {
            type: '/problems/validation-failed',
            status: 422,
            title: 'Error',
            code: 'validation_failed',
            errors: [
              { field: 'name', code: 'too_long' },
              { field: 'tax_id', code: 'invalid_format' },
            ],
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
      'Ana',
    )
    await user.type(
      screen.getByRole('textbox', { name: 'Teléfono 1 · Principal' }),
      '11 4567-8901',
    )
    await user.click(screen.getByRole('button', { name: 'Más datos' }))
    await user.type(
      screen.getByRole('textbox', { name: 'CUIT o DNI' }),
      '20123456783',
    )
    await user.click(screen.getByRole('button', { name: 'Más datos' }))
    await user.click(screen.getByRole('button', { name: 'Guardar' }))
    expect(
      await screen.findByRole('textbox', { name: 'CUIT o DNI' }),
    ).toHaveAttribute('aria-invalid', 'true')
    expect(screen.getByRole('button', { name: 'Más datos' })).toHaveAttribute(
      'aria-expanded',
      'true',
    )
    await waitFor(() =>
      expect(
        screen.getByRole('textbox', { name: 'Nombre o razón social' }),
      ).toHaveFocus(),
    )
  })

  it('describes the first phone and email with their associated help text', async () => {
    createHandler()
    renderApp(['/parties/new?role=customer'])
    await screen.findByRole('heading', { name: 'Nuevo cliente' })
    expect(
      screen.getByRole('textbox', { name: 'Teléfono 1 · Principal' }),
    ).toHaveAccessibleDescription(/Para WhatsApp, escribilo/u)
    expect(
      screen.getByRole('textbox', { name: 'Email' }),
    ).toHaveAccessibleDescription('Cargá al menos un teléfono o un email.')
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
    expect(
      screen.queryByText(
        'Revisá el CUIT: el último número no coincide. Podés guardarlo igual.',
      ),
    ).not.toBeInTheDocument()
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
    expect(
      screen.getByRole('button', { name: 'Quitar teléfono 1' }),
    ).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Quitar teléfono 2' }))
    expect(screen.getByRole('textbox', { name: 'Teléfono 2' })).toHaveValue(
      '11 5555-5555',
    )
    expect(screen.getByRole('textbox', { name: 'Teléfono 2' })).toHaveFocus()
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
    expect(
      screen.getByRole('textbox', { name: 'Teléfono 1 · Principal' }),
    ).toHaveValue('11 5555-5555')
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
    await waitFor(() => expect(thirdPhone).toHaveFocus())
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
      screen.getByRole('form', { name: 'Nuevo cliente' }),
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
      renderApp(['/parties/new?role=customer'], {
        configureQueryClient: (client) =>
          client.setDefaultOptions({ queries: { gcTime: 300_000 } }),
      })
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
