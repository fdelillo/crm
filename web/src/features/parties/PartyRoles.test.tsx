import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { base } from '@/test/company'
import { server } from '@/test/msw/server'
import { renderApp } from '@/test/renderApp'
import {
  adminPartySession,
  buildParty,
  operatorPartySession,
  servePartyDetails,
} from '@/test/parties'

const partyId = '0199bada-0000-7000-8000-000000000001'
const partyPath = `${base}/parties/${partyId}`
const rolePath = `${partyPath}/roles/:role`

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
      server.use(
        http.put(rolePath, ({ request }) => {
          requestCount += 1
          requestPath = new URL(request.url).pathname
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
    expect(
      await screen.findByText('«Juan Pérez» ahora también es empleado.'),
    ).toBeInTheDocument()
    expect(requestBody).toEqual({})
    expect(addRole).toHaveFocus()
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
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

  it('keeps focus on Roles when an invalid-state refetch removes the trigger', async () => {
    const initial = serveRoleParty(['customer', 'supplier'])
    let detailReads = 0
    server.use(
      http.get(partyPath, () => {
        detailReads += 1
        return HttpResponse.json(
          detailReads === 1
            ? initial
            : {
                ...initial,
                roles: [{ role: 'customer', reference_pay: null }],
              },
        )
      }),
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
    const user = userEvent.setup()
    const { queryClient } = renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    const removeButton = screen.getByRole('button', {
      name: 'Quitar rol de Proveedor',
    })
    await user.click(removeButton)
    await user.click(await screen.findByRole('button', { name: 'Quitar rol' }))
    expect(
      await screen.findByText('No se puede quitar el único rol.'),
    ).toBeInTheDocument()
    expect(
      await screen.findByText('Para darlo de baja, archivalo.'),
    ).toBeInTheDocument()
    await waitFor(() => expect(detailReads).toBeGreaterThan(1))
    await waitFor(() =>
      expect(
        queryClient.isFetching({ queryKey: ['parties', 'detail', partyId] }),
      ).toBe(0),
    )
    expect(removeButton).not.toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Roles' })).toHaveFocus()
  })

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

  it('keeps pending controls operable only after the DELETE response and restores focus', async () => {
    const initial = serveRoleParty(['customer', 'supplier'])
    let releaseDelete!: () => void
    const deleteGate = new Promise<void>((resolve) => {
      releaseDelete = resolve
    })
    server.use(
      http.delete(rolePath, async () => {
        await deleteGate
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
      expect(screen.getByRole('button', { name: 'Quitando…' })).toHaveFocus()
    } finally {
      releaseDelete()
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

  it('does not render employee or partner text for the operator even if the API payload contains hidden roles', async () => {
    const party = buildParty({
      id: partyId,
      roles: ['customer', 'employee', 'partner'].map((role) => ({
        role: role as 'customer' | 'employee' | 'partner',
        reference_pay: null,
      })),
    })
    const session = operatorPartySession()
    server.use(
      http.get(`${base}/me`, () => HttpResponse.json(session)),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
    )
    servePartyDetails({ session, parties: [party] })
    renderApp([`/parties/${partyId}`])
    await screen.findByRole('heading', { name: 'Juan Pérez' })
    expect(screen.queryByText(/Empleado|Socio/)).not.toBeInTheDocument()
  })
})
