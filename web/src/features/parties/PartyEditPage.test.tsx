import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import type { Party, PartyUpdate } from '@/api/types'
import { base } from '@/test/company'
import { queryKeys } from '@/api/queryKeys'
import { server } from '@/test/msw/server'
import { renderApp } from '@/test/renderApp'
import { adminPartySession, buildParty } from '@/test/parties'

const partyId = '0199bada-0000-7000-8000-000000000001'
const detailUrl = `${base}/parties/${partyId}`

function serveEdit(party = buildParty()) {
  const updates: PartyUpdate[] = []
  let current = party
  server.use(
    http.get(`${base}/me`, () => HttpResponse.json(adminPartySession())),
    http.get(`${base}/tenant`, () =>
      HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
    ),
    http.get(detailUrl, () => HttpResponse.json(current)),
    http.patch(detailUrl, async ({ request }) => {
      const update = (await request.json()) as PartyUpdate
      updates.push(update)
      current = { ...current, ...update } as Party
      return HttpResponse.json(current)
    }),
  )
  return { updates, getParty: () => current }
}

// T-003-F204 (003/INV-F5): editing submits only changes against the form's original base.
describe('edición de datos del tercero', () => {
  it('opens from the detail action with cached data, an accessible form name, and no role controls', async () => {
    const party = buildParty()
    serveEdit(party)
    const { queryClient, router } = renderApp([`/parties/${partyId}`])
    queryClient.setQueryData(queryKeys.parties.detail(partyId), party)
    await screen.findByRole('heading', { name: party.name })
    await userEvent
      .setup()
      .click(await screen.findByRole('link', { name: 'Editar' }))
    await waitFor(() =>
      expect(router.state.location.pathname).toBe(`/parties/${partyId}/edit`),
    )
    const heading = await screen.findByRole('heading', { name: 'Editar datos' })
    expect(heading).toBeVisible()
    await waitFor(() => expect(heading).toHaveFocus())
    expect(screen.getByText(party.name)).toBeVisible()
    expect(screen.getByRole('button', { name: 'Más datos' })).toHaveAttribute(
      'aria-expanded',
      'true',
    )
    expect(
      screen.getByRole('form', { name: 'Editar datos' }),
    ).toBeInTheDocument()
    expect(
      screen.queryByRole('group', { name: 'Roles' }),
    ).not.toBeInTheDocument()
    expect(
      screen.queryByRole('region', { name: 'Cargando los datos' }),
    ).not.toBeInTheDocument()
    expect(screen.getByRole('textbox', { name: 'CUIT o DNI' })).toBeVisible()
  })

  it('loads directly, changes only the primary phone, then replaces to the updated detail', async () => {
    const { updates } = serveEdit()
    const { router } = renderApp([`/parties/${partyId}/edit`])
    expect(
      await screen.findByRole('region', { name: 'Cargando los datos' }),
    ).toBeInTheDocument()
    const phone = await screen.findByRole('textbox', {
      name: 'Teléfono 1 · Principal',
    })
    await userEvent.setup().clear(phone)
    await userEvent.setup().type(phone, '11 2222-3333')
    await userEvent
      .setup()
      .click(screen.getByRole('button', { name: 'Guardar cambios' }))
    await waitFor(() =>
      expect(updates).toEqual([
        { phones: [{ number: '11 2222-3333', label: 'Celular' }] },
      ]),
    )
    await waitFor(() =>
      expect(router.state.location.pathname).toBe(`/parties/${partyId}`),
    )
    expect(
      await screen.findByText('Guardamos los cambios de «Juan Pérez».'),
    ).toBeInTheDocument()
  })

  it('does not send an update when unchanged and reports the result', async () => {
    const { updates } = serveEdit()
    renderApp([`/parties/${partyId}/edit`])
    await screen.findByRole('form', { name: 'Editar datos' })
    await userEvent
      .setup()
      .click(screen.getByRole('button', { name: 'Guardar cambios' }))
    expect(
      await screen.findByText('No hay cambios para guardar.'),
    ).toBeInTheDocument()
    expect(updates).toHaveLength(0)
  })

  it('rejects removing the only phone without email without sending a request', async () => {
    const { updates } = serveEdit(buildParty({ email: null }))
    renderApp([`/parties/${partyId}/edit`])
    const phone = await screen.findByRole('textbox', {
      name: 'Teléfono 1 · Principal',
    })
    await userEvent.setup().clear(phone)
    await userEvent
      .setup()
      .click(screen.getByRole('button', { name: 'Guardar cambios' }))
    expect(
      await screen.findByText(/Cargá al menos un teléfono o un email/),
    ).toBeInTheDocument()
    expect(updates).toHaveLength(0)
  })

  it('shows not found after a 404 while saving', async () => {
    serveEdit()
    server.use(
      http.patch(detailUrl, () =>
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
    renderApp([`/parties/${partyId}/edit`])
    const name = await screen.findByRole('textbox', {
      name: 'Nombre o razón social',
    })
    await userEvent.setup().clear(name)
    await userEvent.setup().type(name, 'Otro nombre')
    await userEvent
      .setup()
      .click(screen.getByRole('button', { name: 'Guardar cambios' }))
    expect(
      await screen.findByRole('heading', {
        name: 'No encontramos a esta persona o empresa',
      }),
    ).toBeInTheDocument()
  })

  it('keeps the original patch base when a refetch brings a changed email', async () => {
    const { updates } = serveEdit()
    let reads = 0
    server.use(
      http.get(detailUrl, () => {
        reads += 1
        return HttpResponse.json(
          reads === 1
            ? buildParty()
            : buildParty({ email: 'otro@example.test' }),
        )
      }),
    )
    const { queryClient } = renderApp([`/parties/${partyId}/edit`])
    const name = await screen.findByRole('textbox', {
      name: 'Nombre o razón social',
    })
    await queryClient.invalidateQueries({
      queryKey: queryKeys.parties.detail(partyId),
    })
    await waitFor(() =>
      expect(screen.getByRole('textbox', { name: 'Email' })).toHaveValue(
        'juan@example.test',
      ),
    )
    await userEvent.setup().clear(name)
    await userEvent.setup().type(name, 'Juan Actualizado')
    await userEvent
      .setup()
      .click(screen.getByRole('button', { name: 'Guardar cambios' }))
    await waitFor(() => expect(updates).toEqual([{ name: 'Juan Actualizado' }]))
  })

  it('maps a 422 phone error to the edited row and preserves the form', async () => {
    serveEdit()
    server.use(
      http.patch(detailUrl, () =>
        HttpResponse.json(
          {
            type: '/problems/validation-failed',
            status: 422,
            title: 'Validation failed',
            code: 'validation_failed',
            errors: [{ field: 'phones.0.number', code: 'invalid_value' }],
          },
          {
            status: 422,
            headers: { 'Content-Type': 'application/problem+json' },
          },
        ),
      ),
    )
    renderApp([`/parties/${partyId}/edit`])
    const phone = await screen.findByRole('textbox', {
      name: 'Teléfono 1 · Principal',
    })
    await userEvent.setup().clear(phone)
    await userEvent.setup().type(phone, '11 2222-3333')
    await userEvent
      .setup()
      .click(screen.getByRole('button', { name: 'Guardar cambios' }))
    expect(
      await screen.findByText('Ese número ya está en la lista.'),
    ).toBeInTheDocument()
    expect(phone).toHaveValue('11 2222-3333')
  })

  it('keeps the archived notice without a restore action and still allows saving', async () => {
    const { updates } = serveEdit(buildParty({ archived: true }))
    renderApp([`/parties/${partyId}/edit`])
    expect(
      await screen.findByText(
        'No aparece en la agenda ni se ofrece para operaciones nuevas. Podés editarlo y cambiar sus roles.',
      ),
    ).toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: /Restaurar/u }),
    ).not.toBeInTheDocument()
    const name = screen.getByRole('textbox', { name: 'Nombre o razón social' })
    await userEvent.setup().clear(name)
    await userEvent.setup().type(name, 'Juan Archivado')
    await userEvent
      .setup()
      .click(screen.getByRole('button', { name: 'Guardar cambios' }))
    await waitFor(() => expect(updates).toEqual([{ name: 'Juan Archivado' }]))
  })

  it('asks before leaving with unsaved changes and keeps the edit page when canceled', async () => {
    serveEdit()
    const user = userEvent.setup()
    const { router } = renderApp([`/parties/${partyId}/edit`])
    const name = await screen.findByRole('textbox', {
      name: 'Nombre o razón social',
    })
    await user.clear(name)
    await user.type(name, 'Juan Cambiado')
    await user.click(screen.getByRole('link', { name: '← Ficha' }))
    expect(
      await screen.findByRole('alertdialog', {
        name: 'Tenés cambios sin guardar. ¿Salir igual?',
      }),
    ).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Quedarme' }))
    expect(router.state.location.pathname).toBe(`/parties/${partyId}/edit`)
    expect(name).toHaveValue('Juan Cambiado')
  })

  it('uses the party write key and per-party queue for its mutation', async () => {
    serveEdit()
    const { queryClient } = renderApp([`/parties/${partyId}/edit`])
    const name = await screen.findByRole('textbox', {
      name: 'Nombre o razón social',
    })
    await userEvent.setup().clear(name)
    await userEvent.setup().type(name, 'Juan Actualizado')
    await userEvent
      .setup()
      .click(screen.getByRole('button', { name: 'Guardar cambios' }))
    await waitFor(() =>
      expect(
        queryClient
          .getMutationCache()
          .findAll({ mutationKey: queryKeys.parties.write(partyId) }),
      ).toHaveLength(1),
    )
    const mutation = queryClient
      .getMutationCache()
      .findAll({ mutationKey: queryKeys.parties.write(partyId) })[0]
    expect(mutation?.options.scope?.id).toBe(`party:${partyId}`)
  })

  it('shows forbidden only after the detail request and refreshed session deny access', async () => {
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
      http.get(detailUrl, () => {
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
    renderApp([`/parties/${partyId}/edit`])
    expect(
      await screen.findByRole('heading', {
        name: 'No tenés acceso a esta sección',
      }),
    ).toBeInTheDocument()
    expect(detailReads).toBe(1)
    expect(sessionReads).toBeGreaterThanOrEqual(2)
  })
})
