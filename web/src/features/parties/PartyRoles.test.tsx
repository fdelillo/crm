import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { base } from '@/test/company'
import { server } from '@/test/msw/server'
import { renderApp } from '@/test/renderApp'
import { gate } from '@/test/gate'
import { buildRenamedLabels } from '@/test/fixtures'
import {
  adminPartySession,
  buildParty,
  operatorPartySession,
  servePartyDetails,
} from '@/test/parties'

const partyId = '0199bada-0000-7000-8000-000000000001'
const partyPath = `${base}/parties/${partyId}`
const rolePath = `${partyPath}/roles/:role`

async function waitForGateOrAbort(
  request: Request,
  responseGate: ReturnType<typeof gate>,
) {
  let handleAbort!: () => void
  const aborted = new Promise<'aborted'>((resolve) => {
    handleAbort = () => resolve('aborted')
    request.signal.addEventListener('abort', handleAbort, { once: true })
  })
  try {
    return await Promise.race([
      responseGate.opened.then(() => 'released' as const),
      aborted,
    ])
  } finally {
    request.signal.removeEventListener('abort', handleAbort)
  }
}

function serveRoleParty(
  roles: Array<'customer' | 'supplier' | 'employee' | 'partner'>,
  operator = false,
) {
  const party = buildParty({
    id: partyId,
    roles: roles.map((role) => ({ role, reference_pay: null })),
  })
  const session = operator ? operatorPartySession() : adminPartySession()
  server.use(
    http.get(`${base}/me`, () => HttpResponse.json(session)),
    http.get(`${base}/tenant`, () =>
      HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
    ),
  )
  servePartyDetails({ session, parties: [party] })
  return party
}

const roleName = {
  customer: 'Cliente',
  supplier: 'Proveedor',
  employee: 'Empleado',
  partner: 'Socio',
} as const

// T-003-F401 (003/INV-F10): role controls expose only the roles allowed by the server and permission matrix.
describe('roles en la ficha', () => {
  beforeEach(() => vi.useRealTimers())

  it('shows removable and addable roles to an administrator with a customer and supplier', async () => {
    serveRoleParty(['customer', 'supplier'])
    renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    const roles = screen.getByRole('region', { name: 'Roles' })
    expect(
      within(roles).getByRole('button', { name: 'Quitar rol de Cliente' }),
    ).toBeInTheDocument()
    expect(
      within(roles).getByRole('button', { name: 'Quitar rol de Proveedor' }),
    ).toBeInTheDocument()
    await userEvent
      .setup()
      .click(within(roles).getByRole('button', { name: 'Agregar rol' }))
    expect(
      await screen.findByRole('menuitem', { name: 'Empleado' }),
    ).toBeInTheDocument()
    expect(screen.getByRole('menuitem', { name: 'Socio' })).toBeInTheDocument()
  })

  it('lets an operator remove only Cliente and offers no roles already present', async () => {
    serveRoleParty(['customer', 'supplier'], true)
    renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    const roles = screen.getByRole('region', { name: 'Roles' })
    expect(
      within(roles).getByRole('button', { name: 'Quitar rol de Cliente' }),
    ).toBeInTheDocument()
    expect(
      within(roles).queryByRole('button', { name: 'Quitar rol de Proveedor' }),
    ).not.toBeInTheDocument()
    expect(
      within(roles).queryByRole('button', { name: 'Agregar rol' }),
    ).not.toBeInTheDocument()
    expect(screen.queryByText(/Empleado|Socio/)).not.toBeInTheDocument()
  })

  it('does not offer to remove the only visible role and offers Proveedor to an operator', async () => {
    serveRoleParty(['customer'], true)
    renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    const roles = screen.getByRole('region', { name: 'Roles' })
    expect(
      within(roles).queryByRole('button', { name: 'Quitar rol de Cliente' }),
    ).not.toBeInTheDocument()
    await userEvent
      .setup()
      .click(within(roles).getByRole('button', { name: 'Agregar rol' }))
    expect(
      await screen.findByRole('menuitem', { name: 'Proveedor' }),
    ).toBeInTheDocument()
    expect(
      screen.queryByRole('menuitem', { name: 'Empleado' }),
    ).not.toBeInTheDocument()
    expect(
      screen.queryByRole('menuitem', { name: 'Socio' }),
    ).not.toBeInTheDocument()
  })

  it('confirms an operator adding Proveedor, sends an empty PUT, then focuses Roles', async () => {
    const initial = serveRoleParty(['customer'], true)
    let body: unknown
    server.use(
      http.put(rolePath, async ({ request }) => {
        body = await request.json()
        return HttpResponse.json({
          ...initial,
          roles: [...initial.roles, { role: 'supplier', reference_pay: null }],
        })
      }),
    )
    const user = userEvent.setup()
    renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    await user.click(screen.getByRole('button', { name: 'Agregar rol' }))
    await user.click(await screen.findByRole('menuitem', { name: 'Proveedor' }))
    expect(await screen.findByRole('alertdialog')).toBeInTheDocument()
    expect(
      screen.getByText('¿Sumar a «Juan Pérez» como proveedor?'),
    ).toBeInTheDocument()
    expect(
      screen.getByText(
        'Después, solo un administrador puede quitarle ese rol.',
      ),
    ).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Sumar proveedor' }))
    expect(
      await screen.findByText('«Juan Pérez» ahora también es proveedor.'),
    ).toBeInTheDocument()
    expect(body).toEqual({})
    expect(screen.getByRole('heading', { name: 'Roles' })).toHaveFocus()
    expect(screen.getByText('Proveedor')).toBeInTheDocument()
  })

  it.each(['supplier', 'partner'] as const)(
    'lets an administrator add %s without confirmation',
    async (role) => {
      const initial = serveRoleParty(['customer'])
      let requestCount = 0
      let requestPath = ''
      let requestBody: unknown
      server.use(
        http.put(rolePath, async ({ request }) => {
          requestCount += 1
          requestPath = new URL(request.url).pathname
          requestBody = await request.json()
          return HttpResponse.json({
            ...initial,
            roles: [...initial.roles, { role, reference_pay: null }],
          })
        }),
      )
      const user = userEvent.setup()
      renderApp([`/parties/${partyId}`])
      await screen.findByRole('heading', { name: 'Juan Pérez' })
      await user.click(screen.getByRole('button', { name: 'Agregar rol' }))
      await user.click(
        await screen.findByRole('menuitem', { name: roleName[role] }),
      )
      expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument()
      expect(
        await screen.findByText(
          `«Juan Pérez» ahora también es ${roleName[role].toLocaleLowerCase()}.`,
        ),
      ).toBeInTheDocument()
      expect(requestCount).toBe(1)
      expect(requestPath).toBe(`/api/v1/parties/${partyId}/roles/${role}`)
      expect(requestBody).toEqual({})
    },
  )

  it('assigns Empleado with an empty PUT and returns focus to Agregar rol', async () => {
    const initial = serveRoleParty(['customer'])
    let requestBody: unknown
    server.use(
      http.put(rolePath, async ({ request }) => {
        requestBody = await request.json()
        return HttpResponse.json({
          ...initial,
          roles: [...initial.roles, { role: 'employee', reference_pay: null }],
        })
      }),
    )
    const user = userEvent.setup()
    renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    const addRole = screen.getByRole('button', { name: 'Agregar rol' })
    await user.click(addRole)
    await user.click(await screen.findByRole('menuitem', { name: 'Empleado' }))
    expect(await screen.findByRole('dialog')).toBeInTheDocument()
    expect(
      screen.getByRole('heading', { name: 'Agregar como empleado' }),
    ).toBeInTheDocument()
    expect(
      screen.getByText('El dato de referencia es opcional.'),
    ).toBeInTheDocument()
    expect(screen.getByRole('textbox', { name: 'Importe' })).toHaveValue('')
    expect(
      screen.getByRole('radiogroup', { name: 'Moneda (base: ARS)' }),
    ).toBeInTheDocument()
    expect(
      within(
        screen.getByRole('radiogroup', { name: 'Moneda (base: ARS)' }),
      ).getByRole('radio', { name: 'ARS (base)' }),
    ).toBeChecked()
    expect(
      screen.getByRole('radiogroup', {
        name: 'Período del dato de referencia',
      }),
    ).toBeInTheDocument()
    expect(
      screen.getByRole('button', { name: 'Agregar como empleado' }),
    ).toBeInTheDocument()
    expect(
      screen.getAllByRole('button', { name: 'Agregar como empleado' }),
    ).toHaveLength(1)
    await user.click(
      screen.getByRole('button', { name: 'Agregar como empleado' }),
    )
    expect(
      await screen.findByText('«Juan Pérez» ahora también es empleado.'),
    ).toBeInTheDocument()
    expect(requestBody).toEqual({})
    expect(addRole).toHaveFocus()
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  // T-003-F402 (003/BR-F9): C-11 assign only adds the employee after explicit submit.
  it('assigns Empleado with reference pay when C-11 has an amount', async () => {
    const initial = serveRoleParty(['customer'])
    let requestBody: unknown
    server.use(
      http.put(rolePath, async ({ request }) => {
        requestBody = await request.json()
        return HttpResponse.json({
          ...initial,
          roles: [
            ...initial.roles,
            {
              role: 'employee',
              reference_pay: {
                amount: { amount_cents: 2500000, currency: 'ARS' },
                period: 'day',
              },
            },
          ],
        })
      }),
    )
    const user = userEvent.setup()
    renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    await user.click(screen.getByRole('button', { name: 'Agregar rol' }))
    await user.click(await screen.findByRole('menuitem', { name: 'Empleado' }))
    await user.type(
      await screen.findByRole('textbox', { name: 'Importe' }),
      '25.000',
    )
    await user.click(screen.getByRole('radio', { name: 'Por día' }))
    await user.click(
      screen.getByRole('button', { name: 'Agregar como empleado' }),
    )
    expect(
      await screen.findByText(/Dato de referencia: ARS\s+25\.000,00 por día/),
    ).toBeInTheDocument()
    expect(requestBody).toEqual({
      reference_pay: {
        amount: { amount_cents: 2500000, currency: 'ARS' },
        period: 'day',
      },
    })
  })

  // T-003-F402 (003/INV-F5): C-11 parses decimal text as exact integer cents.
  it('converts a decimal amount to cents in the C-11 assignment request', async () => {
    const initial = serveRoleParty(['customer'])
    let requestBody: unknown
    server.use(
      http.put(rolePath, async ({ request }) => {
        requestBody = await request.json()
        return HttpResponse.json({
          ...initial,
          roles: [
            ...initial.roles,
            {
              role: 'employee',
              reference_pay: {
                amount: { amount_cents: 150, currency: 'ARS' },
                period: 'day',
              },
            },
          ],
        })
      }),
    )
    const user = userEvent.setup()
    renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    await user.click(screen.getByRole('button', { name: 'Agregar rol' }))
    await user.click(await screen.findByRole('menuitem', { name: 'Empleado' }))
    await user.type(
      await screen.findByRole('textbox', { name: 'Importe' }),
      '1.5',
    )
    await user.click(screen.getByRole('radio', { name: 'Por día' }))
    await user.click(
      screen.getByRole('button', { name: 'Agregar como empleado' }),
    )
    expect(
      await screen.findByText(/Dato de referencia: ARS\s+1,50 por día/),
    ).toBeInTheDocument()
    expect(requestBody).toEqual({
      reference_pay: {
        amount: { amount_cents: 150, currency: 'ARS' },
        period: 'day',
      },
    })
  })

  // T-003-F402 (003/BR-F9): overlarge reference pay stays on C-11 with a field error.
  it('shows the amount limit error without sending a role assignment', async () => {
    serveRoleParty(['customer'])
    let requests = 0
    server.use(
      http.put(rolePath, () => {
        requests += 1
        return HttpResponse.json(
          buildParty({
            id: partyId,
            roles: [{ role: 'customer', reference_pay: null }],
          }),
        )
      }),
    )
    const user = userEvent.setup()
    renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    await user.click(screen.getByRole('button', { name: 'Agregar rol' }))
    await user.click(await screen.findByRole('menuitem', { name: 'Empleado' }))
    await user.type(
      await screen.findByRole('textbox', { name: 'Importe' }),
      '90.071.992.547.409,92',
    )
    await user.click(screen.getByRole('radio', { name: 'Por día' }))
    await user.click(
      screen.getByRole('button', { name: 'Agregar como empleado' }),
    )
    expect(
      await screen.findByText('El importe es demasiado grande.'),
    ).toBeInTheDocument()
    expect(screen.getByRole('dialog')).toBeInTheDocument()
    expect(requests).toBe(0)
  })

  // T-003-F402 (003/BR-F9): server amount validation is attached to the amount field.
  it('shows a 422 amount error in Importe and keeps C-11 open', async () => {
    serveRoleParty(['customer'])
    let requestBody: unknown
    server.use(
      http.put(rolePath, async ({ request }) => {
        requestBody = await request.json()
        return HttpResponse.json(
          {
            type: '/problems/validation-failed',
            status: 422,
            title: 'Validation failed',
            code: 'validation_failed',
            errors: [
              {
                field: 'reference_pay.amount.amount_cents',
                code: 'invalid_value',
              },
            ],
          },
          {
            status: 422,
            headers: { 'Content-Type': 'application/problem+json' },
          },
        )
      }),
    )
    const user = userEvent.setup()
    renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    await user.click(screen.getByRole('button', { name: 'Agregar rol' }))
    await user.click(await screen.findByRole('menuitem', { name: 'Empleado' }))
    await user.type(
      await screen.findByRole('textbox', { name: 'Importe' }),
      '25.000',
    )
    await user.click(screen.getByRole('radio', { name: 'Por día' }))
    await user.click(
      screen.getByRole('button', { name: 'Agregar como empleado' }),
    )
    expect(
      await screen.findByText('El importe es demasiado grande.'),
    ).toBeInTheDocument()
    expect(screen.getByRole('dialog')).toBeInTheDocument()
    expect(screen.getByRole('textbox', { name: 'Importe' })).toHaveFocus()
    expect(requestBody).toEqual({
      reference_pay: {
        amount: { amount_cents: 2500000, currency: 'ARS' },
        period: 'day',
      },
    })
  })

  // T-003-F402 (003/BR-F9): canceling assignment leaves the role unchanged.
  it.each(['Cancelar', 'Escape'] as const)(
    'closes C-11 with %s without assigning Empleado',
    async (dismiss) => {
      serveRoleParty(['customer'])
      let requests = 0
      server.use(
        http.put(rolePath, () => {
          requests += 1
          return HttpResponse.json(
            buildParty({
              id: partyId,
              roles: [{ role: 'customer', reference_pay: null }],
            }),
          )
        }),
      )
      const user = userEvent.setup()
      renderApp([`/parties/${partyId}`])
      await screen.findByRole('heading', { name: 'Juan Pérez' })
      await user.click(screen.getByRole('button', { name: 'Agregar rol' }))
      await user.click(
        await screen.findByRole('menuitem', { name: 'Empleado' }),
      )
      if (dismiss === 'Cancelar')
        await user.click(
          await screen.findByRole('button', { name: 'Cancelar' }),
        )
      else await user.keyboard('{Escape}')
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
      expect(screen.queryByText('Empleado')).not.toBeInTheDocument()
      expect(screen.getByRole('button', { name: 'Agregar rol' })).toHaveFocus()
      expect(requests).toBe(0)
    },
  )

  // T-003-F402 (003/BR-F9): employees without reference pay can load it through C-11 edit mode.
  it('shows the empty reference state and opens C-11 without a delete action', async () => {
    serveRoleParty(['employee'])
    const user = userEvent.setup()
    renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    const roles = screen.getByRole('region', { name: 'Roles' })
    expect(
      within(roles).getByText('Sin dato de referencia'),
    ).toBeInTheDocument()
    await user.click(
      within(roles).getByRole('button', { name: 'Cargar dato de referencia' }),
    )
    expect(
      await screen.findByRole('heading', { name: 'Cargar dato de referencia' }),
    ).toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: 'Borrar dato de referencia' }),
    ).not.toBeInTheDocument()
  })

  // T-003-F402 (003/BR-F9): C-11 blocks an amount without a period before sending a request.
  it('requires a period in C-11 when an amount is entered', async () => {
    const initial = buildParty({
      id: partyId,
      roles: [{ role: 'employee', reference_pay: null }],
    })
    let puts = 0
    servePartyDetails({ session: adminPartySession(), parties: [initial] })
    server.use(
      http.get(`${base}/me`, () => HttpResponse.json(adminPartySession())),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
      http.put(rolePath, () => {
        puts += 1
        return HttpResponse.json(initial)
      }),
    )
    const user = userEvent.setup()
    renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    await user.click(
      screen.getByRole('button', { name: 'Cargar dato de referencia' }),
    )
    await user.type(screen.getByRole('textbox', { name: 'Importe' }), '25.000')
    await user.click(
      screen.getByRole('button', { name: 'Guardar dato de referencia' }),
    )
    expect(await screen.findByText('Elegí el período.')).toBeInTheDocument()
    expect(puts).toBe(0)
  })

  // T-003-F402 (003/BR-F9, INV-F9): losing employee permission on a 403 closes C-11 and moves focus to connected role content.
  it('closes C-11 and hides reference pay when a 403 refresh revokes employee permission', async () => {
    const initial = buildParty({
      id: partyId,
      roles: [
        { role: 'customer', reference_pay: null },
        {
          role: 'employee',
          reference_pay: {
            amount: { amount_cents: 2500000, currency: 'ARS' },
            period: 'day',
          },
        },
      ],
    })
    let sessionReads = 0
    let detailReads = 0
    servePartyDetails({ session: adminPartySession(), parties: [initial] })
    server.use(
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
      http.get(`${base}/me`, () => {
        sessionReads += 1
        return HttpResponse.json(
          sessionReads === 1
            ? adminPartySession()
            : { ...operatorPartySession(), permissions: ['customers.manage'] },
        )
      }),
      http.get(partyPath, () => {
        detailReads += 1
        return HttpResponse.json(initial)
      }),
      http.put(rolePath, () =>
        HttpResponse.json(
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
        ),
      ),
    )
    const user = userEvent.setup()
    const { queryClient } = renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    await user.click(
      screen.getByRole('button', { name: 'Cambiar dato de referencia' }),
    )
    expect(
      await screen.findByRole('heading', {
        name: 'Cambiar dato de referencia',
      }),
    ).toBeInTheDocument()
    await user.click(
      screen.getByRole('button', { name: 'Guardar dato de referencia' }),
    )
    expect(
      await screen.findByText('No tenés permiso para cambiar ese rol.'),
    ).toBeInTheDocument()
    await waitFor(() => expect(sessionReads).toBeGreaterThan(1))
    await waitFor(() => expect(detailReads).toBeGreaterThan(1))
    await waitFor(() =>
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument(),
    )
    await waitFor(() =>
      expect(
        queryClient.isFetching({ queryKey: ['parties', 'detail', partyId] }),
      ).toBe(0),
    )
    expect(screen.queryByText(/25\.000,00/)).not.toBeInTheDocument()
    expect(screen.queryByText('Empleado')).not.toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Roles' })).toHaveFocus()
  })

  // T-003-F402 (003/BR-F9): reference changes are visible from the server response.
  it('edits and clears reference pay with the role PUT and keeps the visible row current', async () => {
    const initial = buildParty({
      id: partyId,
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
    let requestBody: unknown
    server.use(
      http.get(`${base}/me`, () => HttpResponse.json(adminPartySession())),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
    )
    servePartyDetails({ session: adminPartySession(), parties: [initial] })
    server.use(
      http.put(rolePath, async ({ request }) => {
        requestBody = await request.json()
        return HttpResponse.json({
          ...initial,
          roles: [{ role: 'employee', reference_pay: null }],
        })
      }),
    )
    const user = userEvent.setup()
    renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    await user.click(
      screen.getByRole('button', { name: 'Cambiar dato de referencia' }),
    )
    expect(
      await screen.findByRole('heading', {
        name: 'Cambiar dato de referencia',
      }),
    ).toBeInTheDocument()
    await user.click(
      screen.getByRole('button', { name: 'Borrar dato de referencia' }),
    )
    expect(
      await screen.findByText('Sin dato de referencia'),
    ).toBeInTheDocument()
    expect(requestBody).toEqual({ reference_pay: null })
  })

  // T-003-F402 (003/BR-F9, INV-F9): changing a pay value updates the visible row and returns focus.
  it('changes the reference period and returns focus to its trigger', async () => {
    const initial = buildParty({
      id: partyId,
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
    let requestBody: unknown
    const session = adminPartySession()
    server.use(
      http.get(`${base}/me`, () => HttpResponse.json(session)),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
    )
    servePartyDetails({ session, parties: [initial] })
    server.use(
      http.put(rolePath, async ({ request }) => {
        requestBody = await request.json()
        return HttpResponse.json({
          ...initial,
          roles: [
            {
              role: 'employee',
              reference_pay: {
                amount: { amount_cents: 2500000, currency: 'ARS' },
                period: 'month',
              },
            },
          ],
        })
      }),
    )
    const user = userEvent.setup()
    renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    const trigger = screen.getByRole('button', {
      name: 'Cambiar dato de referencia',
    })
    await user.click(trigger)
    await user.click(screen.getByRole('radio', { name: 'Por mes' }))
    await user.click(
      screen.getByRole('button', { name: 'Guardar dato de referencia' }),
    )
    expect(
      await screen.findByText(/Dato de referencia: ARS\s+25\.000,00 por mes/),
    ).toBeInTheDocument()
    expect(requestBody).toEqual({
      reference_pay: {
        amount: { amount_cents: 2500000, currency: 'ARS' },
        period: 'month',
      },
    })
    expect(trigger).toHaveFocus()
  })

  it('confirms removing Proveedor, updates the visible card on 204, and focuses Agregar rol before refetch settles', async () => {
    const initial = serveRoleParty(['customer', 'supplier'])
    let releaseRead!: () => void
    const readGate = new Promise<void>((resolve) => {
      releaseRead = resolve
    })
    let detailReads = 0
    server.use(
      http.delete(rolePath, () => new HttpResponse(null, { status: 204 })),
      http.get(partyPath, async () => {
        detailReads += 1
        if (detailReads > 1) await readGate
        return HttpResponse.json(initial)
      }),
    )
    const user = userEvent.setup()
    const { queryClient } = renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    const roles = screen.getByRole('region', { name: 'Roles' })
    await user.click(
      within(roles).getByRole('button', { name: 'Quitar rol de Proveedor' }),
    )
    expect(await screen.findByRole('alertdialog')).toBeInTheDocument()
    expect(
      screen.getByText(/¿Quitarle el rol de proveedor a «Juan Pérez»\?/),
    ).toBeInTheDocument()
    expect(
      screen.getByText(
        'Conserva su historia: si se lo volvés a asignar, la recupera.',
      ),
    ).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Quitar rol' }))
    try {
      expect(
        await screen.findByText(
          'Le quitaste el rol de proveedor a «Juan Pérez».',
        ),
      ).toBeInTheDocument()
      await waitFor(() =>
        expect(
          within(screen.getByRole('region', { name: 'Roles' })).queryByText(
            'Proveedor',
          ),
        ).not.toBeInTheDocument(),
      )
      expect(screen.getByRole('button', { name: 'Agregar rol' })).toHaveFocus()
      await waitFor(() => expect(detailReads).toBeGreaterThan(1))
    } finally {
      releaseRead()
      await waitFor(() =>
        expect(
          queryClient.isFetching({ queryKey: ['parties', 'detail', partyId] }),
        ).toBe(0),
      )
    }
  })

  // T-004-F501 (004/ui.md §13.1, "409 quitar rol de {cliente}", P-3): the 409 of removing the customer
  // role can also be caused by unarchived projects, so it no longer claims it was the only role.
  describe('409 al quitar un rol', () => {
    const refuseRemoval = () =>
      server.use(
        http.delete(rolePath, () =>
          HttpResponse.json(
            {
              type: '/problems/invalid-state',
              status: 409,
              title: 'Conflict',
              code: 'invalid_state',
            },
            {
              status: 409,
              headers: { 'Content-Type': 'application/problem+json' },
            },
          ),
        ),
      )
    const removeRole = async (name: string) => {
      const user = userEvent.setup()
      renderApp([`/parties/${partyId}`])
      await screen.findByRole('heading', { name: 'Juan Pérez' })
      await user.click(screen.getByRole('button', { name }))
      await user.click(
        await screen.findByRole('button', { name: 'Quitar rol' }),
      )
    }

    it('says the customer may have unarchived projects, with the default terms', async () => {
      serveRoleParty(['customer', 'supplier'])
      refuseRemoval()
      await removeRole('Quitar rol de Cliente')
      expect(
        await screen.findByText('No pudimos quitar el rol de cliente.'),
      ).toBeVisible()
      expect(
        screen.getByText(
          'Puede que sea su único rol o que tenga proyectos sin archivar.',
        ),
      ).toBeVisible()
      expect(screen.queryByText('No se puede quitar el único rol.')).toBeNull()
    })

    it('uses the configured terms for the customer and the project', async () => {
      serveRoleParty(['customer', 'supplier'])
      server.use(
        http.get(`${base}/settings/labels`, () =>
          HttpResponse.json(buildRenamedLabels()),
        ),
      )
      refuseRemoval()
      await removeRole('Quitar rol de Comitente')
      expect(
        await screen.findByText('No pudimos quitar el rol de comitente.'),
      ).toBeVisible()
      expect(
        screen.getByText(
          'Puede que sea su único rol o que tenga obras sin archivar.',
        ),
      ).toBeVisible()
    })

    it('keeps the only-role text for any other role', async () => {
      serveRoleParty(['customer', 'supplier'])
      refuseRemoval()
      await removeRole('Quitar rol de Proveedor')
      expect(
        await screen.findByText('No se puede quitar el único rol.'),
      ).toBeVisible()
      expect(screen.getByText('Para darlo de baja, archivalo.')).toBeVisible()
    })
  })

  // T-003-F401 (003/INV-F9): no close, 409, or refetch ordering may leave focus on the removed trigger or body.
  it.each(['error-before-refetch', 'refetch-before-error'] as const)(
    'focuses Agregar rol after invalid-state refetch removes the trigger (%s)',
    async (order) => {
      const initial = serveRoleParty(['customer', 'supplier'])
      const deleteGate = gate()
      const refetchGate = gate()
      const refetchArrived = gate()
      let detailReads = 0
      server.use(
        http.get(partyPath, async ({ request }) => {
          detailReads += 1
          if (detailReads === 1) return HttpResponse.json(initial)
          if (detailReads === 2) {
            refetchArrived.open()
            if ((await waitForGateOrAbort(request, refetchGate)) === 'aborted')
              return HttpResponse.error()
          }
          return HttpResponse.json({
            ...initial,
            roles: [{ role: 'customer', reference_pay: null }],
          })
        }),
        http.delete(rolePath, async ({ request }) => {
          if ((await waitForGateOrAbort(request, deleteGate)) === 'aborted')
            return HttpResponse.error()
          return HttpResponse.json(
            {
              type: '/problems/invalid-state',
              status: 409,
              title: 'Conflict',
              code: 'invalid_state',
            },
            {
              status: 409,
              headers: { 'Content-Type': 'application/problem+json' },
            },
          )
        }),
      )
      const user = userEvent.setup()
      const { queryClient } = renderApp([`/parties/${partyId}`])
      try {
        await screen.findByRole('heading', { name: 'Juan Pérez' })
        const removeButton = screen.getByRole('button', {
          name: 'Quitar rol de Proveedor',
        })
        await user.click(removeButton)
        await user.click(
          await screen.findByRole('button', { name: 'Quitar rol' }),
        )
        await waitFor(() =>
          expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument(),
        )

        if (order === 'refetch-before-error') {
          const manualRefetch = queryClient.invalidateQueries({
            queryKey: ['parties', 'detail', partyId],
            exact: true,
          })
          await refetchArrived.opened
          refetchGate.open()
          await manualRefetch
          deleteGate.open()
        } else {
          deleteGate.open()
          await refetchArrived.opened
          refetchGate.open()
          await screen.findByText('No se puede quitar el único rol.')
        }

        expect(
          await screen.findByText('Para darlo de baja, archivalo.'),
        ).toBeInTheDocument()
        await waitFor(() =>
          expect(
            queryClient.isFetching({
              queryKey: ['parties', 'detail', partyId],
            }),
          ).toBe(0),
        )
        expect(removeButton).not.toBeInTheDocument()
        expect(
          screen.getByRole('button', { name: 'Agregar rol' }),
        ).toHaveFocus()
        expect(document.activeElement).not.toBe(document.body)
        expect(detailReads).toBeGreaterThan(1)
      } finally {
        deleteGate.open()
        refetchGate.open()
        await waitFor(() =>
          expect(
            queryClient.isFetching({
              queryKey: ['parties', 'detail', partyId],
            }),
          ).toBe(0),
        )
        queryClient.clear()
      }
    },
  )

  it('shows employee reference pay inside its role row beside other roles', async () => {
    const party = buildParty({
      id: partyId,
      roles: [
        { role: 'customer', reference_pay: null },
        {
          role: 'employee',
          reference_pay: {
            amount: { amount_cents: 2500000, currency: 'ARS' },
            period: 'day',
          },
        },
        { role: 'partner', reference_pay: null },
      ],
    })
    const session = adminPartySession()
    server.use(
      http.get(`${base}/me`, () => HttpResponse.json(session)),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
    )
    servePartyDetails({ session, parties: [party] })
    renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })

    const roles = screen.getByRole('region', { name: 'Roles' })
    const employeeRow = within(roles).getByRole('listitem', {
      name: /Empleado/,
    })
    expect(
      within(employeeRow).getByText(
        /Dato de referencia: ARS\s+25\.000,00 por día/,
      ),
    ).toBeInTheDocument()
    expect(
      within(employeeRow).getByRole('button', {
        name: 'Cambiar dato de referencia',
      }),
    ).toBeInTheDocument()
    expect(
      within(roles).getByRole('listitem', { name: /Cliente/ }),
    ).toBeInTheDocument()
    expect(
      within(roles).getByRole('listitem', { name: /Socio/ }),
    ).toBeInTheDocument()
    expect(
      within(roles).getByText(/Dato de referencia: ARS\s+25\.000,00 por día/),
    ).toBeInTheDocument()
  })

  it('shows the neutral forbidden toast and reloads the session after a 403', async () => {
    let reads = 0
    const initial = serveRoleParty(['customer', 'supplier'])
    server.use(
      http.delete(rolePath, () =>
        HttpResponse.json(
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
        ),
      ),
      http.get(`${base}/me`, () => {
        reads += 1
        return HttpResponse.json(adminPartySession())
      }),
    )
    const user = userEvent.setup()
    const { queryClient } = renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    await user.click(
      screen.getByRole('button', { name: 'Quitar rol de Proveedor' }),
    )
    await user.click(await screen.findByRole('button', { name: 'Quitar rol' }))
    expect(
      await screen.findByText('No tenés permiso para cambiar ese rol.'),
    ).toBeInTheDocument()
    await waitFor(() => expect(reads).toBeGreaterThan(1))
    expect(queryClient.getQueryData(['parties', 'detail', partyId])).toEqual(
      initial,
    )
    expect(
      within(screen.getByRole('region', { name: 'Roles' })).getByText(
        'Proveedor',
      ),
    ).toBeInTheDocument()
    expect(
      screen.queryByText(/empleado|socio|rol oculto/i),
    ).not.toBeInTheDocument()
  })

  // T-003-F401 (003/INV-F9, INV-F14): after a role 403, apply the reread session and detail before choosing focus.
  it.each(['assign', 'remove'] as const)(
    'rereads the party after a %s 403 and chooses a connected role focus target',
    async (action) => {
      const initial = serveRoleParty(['customer', 'supplier'])
      let sessionReads = 0
      let detailReads = 0
      server.use(
        http.get(`${base}/me`, () => {
          sessionReads += 1
          return HttpResponse.json(
            sessionReads === 1 ? adminPartySession() : operatorPartySession(),
          )
        }),
        http.get(partyPath, () => {
          detailReads += 1
          if (detailReads === 1) return HttpResponse.json(initial)
          return HttpResponse.json(initial)
        }),
        http.put(rolePath, () =>
          HttpResponse.json(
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
          ),
        ),
        http.delete(rolePath, () =>
          HttpResponse.json(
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
          ),
        ),
      )
      const user = userEvent.setup()
      renderApp([`/parties/${partyId}`])
      await screen.findByRole('heading', { name: 'Juan Pérez' })
      if (action === 'remove') {
        await user.click(
          screen.getByRole('button', { name: 'Quitar rol de Proveedor' }),
        )
        await user.click(
          await screen.findByRole('button', { name: 'Quitar rol' }),
        )
      } else {
        await user.click(screen.getByRole('button', { name: 'Agregar rol' }))
        await user.click(await screen.findByRole('menuitem', { name: 'Socio' }))
      }
      expect(
        await screen.findByText('No tenés permiso para cambiar ese rol.'),
      ).toBeInTheDocument()
      expect(sessionReads).toBeGreaterThan(1)
      expect(detailReads).toBeGreaterThan(1)
      if (action === 'remove')
        expect(
          screen.getByRole('button', { name: 'Quitar rol de Cliente' }),
        ).toHaveFocus()
      else
        expect(
          screen.getByRole('button', { name: 'Quitar rol de Cliente' }),
        ).toHaveFocus()
    },
  )

  it('keeps pending controls operable only after the DELETE response and restores focus', async () => {
    const initial = serveRoleParty(['customer', 'supplier'])
    const deleteGate = gate()
    server.use(
      http.delete(rolePath, async ({ request }) => {
        if ((await waitForGateOrAbort(request, deleteGate)) === 'aborted')
          return HttpResponse.error()
        return new HttpResponse(null, { status: 204 })
      }),
    )
    const user = userEvent.setup()
    const { queryClient } = renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    const roles = screen.getByRole('region', { name: 'Roles' })
    const remove = within(roles).getByRole('button', {
      name: 'Quitar rol de Proveedor',
    })
    await user.click(remove)
    await user.click(await screen.findByRole('button', { name: 'Quitar rol' }))
    try {
      expect(
        await screen.findByRole('button', { name: 'Quitando…' }),
      ).toHaveAttribute('aria-disabled', 'true')
      expect(
        screen.getByRole('button', { name: 'Agregar rol' }),
      ).toHaveAttribute('aria-disabled', 'true')
      expect(screen.getByRole('link', { name: 'Editar' })).toHaveAttribute(
        'aria-disabled',
        'true',
      )
      expect(screen.getByRole('link', { name: 'Editar' })).toHaveAttribute(
        'tabindex',
        '-1',
      )
      expect(screen.getByRole('button', { name: 'Quitando…' })).toHaveFocus()
      await user.click(screen.getByRole('link', { name: 'Editar' }))
      expect(
        screen.getByRole('heading', { name: 'Juan Pérez' }),
      ).toBeInTheDocument()
    } finally {
      deleteGate.open()
    }
    expect(
      await screen.findByText(
        'Le quitaste el rol de proveedor a «Juan Pérez».',
      ),
    ).toBeInTheDocument()
    expect(
      screen.getByRole('button', { name: 'Agregar rol' }),
    ).not.toHaveAttribute('aria-disabled', 'true')
    await waitFor(() =>
      expect(
        queryClient.isFetching({ queryKey: ['parties', 'detail', partyId] }),
      ).toBe(0),
    )
    expect(initial.name).toBe('Juan Pérez')
  })

  it('returns focus to Quitar when the role confirmation is cancelled', async () => {
    serveRoleParty(['customer', 'supplier'])
    const user = userEvent.setup()
    renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    const remove = screen.getByRole('button', {
      name: 'Quitar rol de Proveedor',
    })
    await user.click(remove)
    await user.click(await screen.findByRole('button', { name: 'Cancelar' }))
    expect(remove).toHaveFocus()
  })

  // T-003-F402 (003/BR-F9): an operator cannot see employee role data, even when the API payload includes it.
  it('does not render employee or partner text or reference pay for the operator even if the API payload contains hidden roles', async () => {
    const party = buildParty({
      id: partyId,
      roles: ['customer', 'employee', 'partner'].map((role) => ({
        role: role as 'customer' | 'employee' | 'partner',
        reference_pay:
          role === 'employee'
            ? {
                amount: { amount_cents: 2500000, currency: 'ARS' },
                period: 'day',
              }
            : null,
      })),
    })
    const session = operatorPartySession()
    server.use(
      http.get(`${base}/me`, () => HttpResponse.json(session)),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
    )
    server.use(http.get(partyPath, () => HttpResponse.json(party)))
    renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    expect(screen.queryByText(/Empleado|Socio/)).not.toBeInTheDocument()
    expect(screen.queryByText(/25\.000,00/)).not.toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: 'Cambiar dato de referencia' }),
    ).not.toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: 'Cargar dato de referencia' }),
    ).not.toBeInTheDocument()
  })

  // T-003-F401 (003/INV-F10): the role-control invariant counts only roles visible under the current session.
  it('does not offer removal of the sole visible role after permissions shrink while a hidden role remains cached', async () => {
    const party = buildParty({
      id: partyId,
      roles: [
        { role: 'customer', reference_pay: null },
        { role: 'employee', reference_pay: null },
      ],
    })
    let sessionReads = 0
    let detailReads = 0
    server.use(
      http.get(`${base}/me`, () => {
        sessionReads += 1
        return HttpResponse.json(
          sessionReads === 1
            ? adminPartySession()
            : {
                ...operatorPartySession(),
                permissions: ['customers.manage'],
              },
        )
      }),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
      http.get(partyPath, () => {
        detailReads += 1
        return HttpResponse.json(party)
      }),
      http.delete(rolePath, () =>
        HttpResponse.json(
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
        ),
      ),
    )
    const user = userEvent.setup()
    renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    await user.click(
      screen.getByRole('button', { name: 'Quitar rol de Empleado' }),
    )
    await user.click(await screen.findByRole('button', { name: 'Quitar rol' }))
    await waitFor(() => expect(sessionReads).toBeGreaterThan(1))
    await waitFor(() => expect(detailReads).toBeGreaterThan(1))
    expect(screen.queryByText('Empleado')).not.toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: 'Quitar rol de Cliente' }),
    ).not.toBeInTheDocument()
    expect(screen.getByText('Cliente')).toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: 'Agregar rol' }),
    ).not.toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Roles' })).toHaveFocus()
  })

  // T-003-F401 (003/INV-F9): when the removed last control has no next neighbor, use the previous control.
  it('focuses the previous removable role after removing the last role in the list', async () => {
    const initial = serveRoleParty(['customer', 'supplier', 'partner'])
    let detailReads = 0
    server.use(
      http.delete(rolePath, () => new HttpResponse(null, { status: 204 })),
      http.get(partyPath, () => {
        detailReads += 1
        return HttpResponse.json(
          detailReads === 1
            ? initial
            : {
                ...initial,
                roles: initial.roles.filter(({ role }) => role !== 'partner'),
              },
        )
      }),
    )
    const user = userEvent.setup()
    renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    await user.click(
      screen.getByRole('button', { name: 'Quitar rol de Socio' }),
    )
    await user.click(await screen.findByRole('button', { name: 'Quitar rol' }))
    expect(
      await screen.findByText('Le quitaste el rol de socio a «Juan Pérez».', {
        exact: false,
      }),
    ).toBeInTheDocument()
    expect(
      screen.getByRole('button', { name: 'Quitar rol de Proveedor' }),
    ).toHaveFocus()
  })

  // T-003-F401 (003/INV-F14): a 403 detail reread after the session loses customers.manage lands on ForbiddenState.
  it.each(['assign', 'remove'] as const)(
    'focuses ForbiddenState after a %s 403 rereads the detail as forbidden',
    async (action) => {
      const initial = serveRoleParty(['customer', 'supplier'])
      const noCustomerAccess = {
        ...operatorPartySession(),
        permissions: operatorPartySession().permissions.filter(
          (permission) => permission !== 'customers.manage',
        ),
      }
      let sessionReads = 0
      let detailReads = 0
      const requests: string[] = []
      const forbidden = {
        type: '/problems/forbidden',
        status: 403,
        title: 'Forbidden',
        code: 'forbidden',
      }
      server.use(
        http.get(`${base}/me`, () => {
          sessionReads += 1
          requests.push('session')
          return HttpResponse.json(
            sessionReads === 1 ? adminPartySession() : noCustomerAccess,
          )
        }),
        http.get(partyPath, () => {
          detailReads += 1
          requests.push('detail')
          return detailReads === 1
            ? HttpResponse.json(initial)
            : HttpResponse.json(forbidden, {
                status: 403,
                headers: { 'Content-Type': 'application/problem+json' },
              })
        }),
        http.put(rolePath, () => {
          requests.push('mutation')
          return HttpResponse.json(forbidden, {
            status: 403,
            headers: { 'Content-Type': 'application/problem+json' },
          })
        }),
        http.delete(rolePath, () => {
          requests.push('mutation')
          return HttpResponse.json(forbidden, {
            status: 403,
            headers: { 'Content-Type': 'application/problem+json' },
          })
        }),
      )
      const user = userEvent.setup()
      renderApp([`/parties/${partyId}`])
      await screen.findByRole('heading', { name: 'Juan Pérez' })
      if (action === 'assign') {
        await user.click(screen.getByRole('button', { name: 'Agregar rol' }))
        await user.click(await screen.findByRole('menuitem', { name: 'Socio' }))
      } else {
        await user.click(
          screen.getByRole('button', { name: 'Quitar rol de Proveedor' }),
        )
        await user.click(
          await screen.findByRole('button', { name: 'Quitar rol' }),
        )
      }
      const forbiddenHeading = await screen.findByRole('heading', {
        name: 'No tenés acceso a esta sección',
      })
      const mutationIndex = requests.indexOf('mutation')
      expect(requests.slice(mutationIndex, mutationIndex + 3)).toEqual([
        'mutation',
        'session',
        'detail',
      ])
      await waitFor(() => expect(sessionReads).toBeGreaterThan(1))
      await waitFor(() => expect(detailReads).toBeGreaterThan(1))
      expect(forbiddenHeading).toHaveFocus()
      expect(
        screen.queryByRole('heading', { name: 'Juan Pérez' }),
      ).not.toBeInTheDocument()
    },
  )

  // T-003-F401 (003/INV-F9): focus the next connected removable role before Agregar rol after a removal.
  it('focuses the next removable role after removing an intermediate role', async () => {
    const initial = serveRoleParty(['customer', 'supplier', 'partner'])
    let detailReads = 0
    server.use(
      http.delete(rolePath, () => new HttpResponse(null, { status: 204 })),
      http.get(partyPath, () => {
        detailReads += 1
        return HttpResponse.json(
          detailReads === 1
            ? initial
            : {
                ...initial,
                roles: initial.roles.filter(({ role }) => role !== 'supplier'),
              },
        )
      }),
    )
    const user = userEvent.setup()
    renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    await user.click(
      screen.getByRole('button', { name: 'Quitar rol de Proveedor' }),
    )
    await user.click(await screen.findByRole('button', { name: 'Quitar rol' }))
    expect(
      await screen.findByText(
        'Le quitaste el rol de proveedor a «Juan Pérez».',
      ),
    ).toBeInTheDocument()
    expect(
      screen.getByRole('button', { name: 'Quitar rol de Socio' }),
    ).toHaveFocus()
  })
})
