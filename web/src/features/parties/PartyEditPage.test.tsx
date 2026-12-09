import { act, fireEvent, screen, waitFor } from '@testing-library/react'
import { useEffect, useState } from 'react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it, vi } from 'vitest'
import type { RouteObject } from 'react-router'
import { appRoutes } from '@/app/router'
import { Button } from '@/components/ui/button'
import type { Party, PartyUpdate } from '@/api/types'
import { base } from '@/test/company'
import { queryKeys } from '@/api/queryKeys'
import { gate } from '@/test/gate'
import { server } from '@/test/msw/server'
import { renderApp } from '@/test/renderApp'
import { adminPartySession, buildParty } from '@/test/parties'
import { useUpdateParty } from './api'
import { PartyEditPage } from './PartyEditPage'

const partyId = '0199bada-0000-7000-8000-000000000001'
const detailUrl = `${base}/parties/${partyId}`

function PartyWriteProbe() {
  const update = useUpdateParty(partyId)
  return (
    <Button onClick={() => update.mutate({ name: 'Primera escritura' })}>
      Iniciar otra escritura
    </Button>
  )
}

const routesWithWriteProbe: RouteObject[] = [
  { path: '/party-write-probe', element: <PartyWriteProbe /> },
]

function DelayedPartyEdit() {
  const [ready, setReady] = useState(false)
  useEffect(() => {
    const timer = window.setTimeout(() => setReady(true), 1)
    return () => window.clearTimeout(timer)
  }, [])
  return ready ? <PartyEditPage /> : <p role="status">Cargando el editor</p>
}

function routesWithDelayedPartyEdit(): RouteObject[] {
  const delayEdit = (routes: RouteObject[]): RouteObject[] =>
    routes.map((route) => {
      if (route.path === 'parties/:partyId/edit') {
        return { ...route, lazy: undefined, element: <DelayedPartyEdit /> }
      }
      return route.children
        ? { ...route, children: delayEdit(route.children) }
        : route
    })
  return delayEdit(appRoutes)
}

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
    let detailReads = 0
    const responseGate = gate()
    let finishDetailRequest!: () => void
    const detailRequestEnded = new Promise<void>((resolve) => {
      finishDetailRequest = resolve
    })
    server.use(
      http.get(`${base}/me`, () => HttpResponse.json(adminPartySession())),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
      http.get(detailUrl, async ({ request }) => {
        detailReads += 1
        if (detailReads === 1) return HttpResponse.json(party)
        const requestAborted = request.signal.aborted
          ? Promise.resolve()
          : new Promise<void>((resolve) =>
              request.signal.addEventListener('abort', () => resolve(), {
                once: true,
              }),
            )
        await Promise.race([responseGate.opened, requestAborted])
        finishDetailRequest()
        return HttpResponse.json(party)
      }),
    )
    const { queryClient, router } = renderApp([`/parties/${partyId}`], {
      routes: routesWithDelayedPartyEdit(),
      configureQueryClient: (client) => {
        const defaults = client.getDefaultOptions()
        client.setDefaultOptions({
          ...defaults,
          queries: { ...defaults.queries, gcTime: 300_000 },
        })
      },
    })
    await screen.findByRole('heading', { name: party.name })
    const editLink = await screen.findByRole('link', { name: 'Editar' })
    vi.useFakeTimers()
    try {
      fireEvent.click(editLink)
      await act(async () => vi.advanceTimersByTimeAsync(1))
      vi.useRealTimers()
      await waitFor(() =>
        expect(router.state.location.pathname).toBe(`/parties/${partyId}/edit`),
      )
      const heading = await screen.findByRole('heading', {
        name: 'Editar datos',
      })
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
      // T-003-F204 (003/INV-F5): cached detail data avoids another read on the ficha-to-edit transition.
      expect(detailReads).toBe(1)
    } finally {
      vi.useRealTimers()
      await queryClient.cancelQueries({
        queryKey: queryKeys.parties.detail(partyId),
        exact: true,
      })
      responseGate.open()
      if (detailReads > 1) await detailRequestEnded
    }
  })

  it('saves from the detail page, refreshes the cached agenda, and replaces the edit history entry', async () => {
    let current = buildParty()
    let detailReads = 0
    const updates: PartyUpdate[] = []
    const listReads: URL[] = []
    const patchGate = gate()
    let patchInFlight = false
    let startPatch!: () => void
    let finishPatch!: () => void
    const patchStarted = new Promise<void>((resolve) => {
      startPatch = resolve
    })
    const patchEnded = new Promise<void>((resolve) => {
      finishPatch = resolve
    })
    server.use(
      http.get(`${base}/me`, () => HttpResponse.json(adminPartySession())),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
      http.get(`${base}/parties`, ({ request }) => {
        listReads.push(new URL(request.url))
        return HttpResponse.json({
          items: [
            {
              id: current.id,
              name: current.name,
              kind: current.kind,
              roles: current.roles.map(({ role }) => role),
              primary_phone: current.phones[0] ?? null,
              email: current.email,
              archived: current.archived,
            },
          ],
          has_more: false,
        })
      }),
      http.get(detailUrl, () => {
        detailReads += 1
        return HttpResponse.json(current)
      }),
      http.patch(detailUrl, async ({ request }) => {
        const update = (await request.json()) as PartyUpdate
        updates.push(update)
        patchInFlight = true
        startPatch()
        try {
          await Promise.race([
            patchGate.opened,
            new Promise<void>((resolve) =>
              request.signal.addEventListener('abort', () => resolve(), {
                once: true,
              }),
            ),
          ])
          current = { ...current, ...update } as Party
        } finally {
          patchInFlight = false
          finishPatch()
        }
        return HttpResponse.json(current)
      }),
    )
    const user = userEvent.setup()
    const { router, queryClient } = renderApp(['/parties'], {
      configureQueryClient: (client) =>
        client.setDefaultOptions({ queries: { gcTime: 300_000 } }),
    })
    try {
      await user.click(await screen.findByRole('link', { name: 'Juan Pérez' }))
      await screen.findByRole('heading', { name: 'Juan Pérez' })
      await user.click(screen.getByRole('link', { name: 'Editar' }))
      const phone = await screen.findByRole('textbox', {
        name: 'Teléfono 1 · Principal',
      })
      await user.clear(phone)
      await user.type(phone, '11 2222-3333')
      await user.click(screen.getByRole('button', { name: 'Guardar cambios' }))
      await patchStarted
      expect(listReads).toHaveLength(1)
      // T-003-F204 (003/INV-F5): the PATCH body contains only changed fields.
      await waitFor(() =>
        expect(updates).toEqual([
          { phones: [{ number: '11 2222-3333', label: 'Celular' }] },
        ]),
      )
      patchGate.open()
      await patchEnded
      expect(
        await screen.findByText('Guardamos los cambios de «Juan Pérez».'),
      ).toBeInTheDocument()
      await waitFor(() =>
        expect(router.state.location.pathname).toBe(`/parties/${partyId}`),
      )
      expect(
        await screen.findByRole('link', { name: 'Llamar al 11 2222-3333' }),
      ).toBeVisible()
      expect(detailReads).toBe(1)

      await router.navigate(-1)
      expect(router.state.location.pathname).toBe(`/parties/${partyId}`)
      expect(
        screen.queryByRole('form', { name: 'Editar datos' }),
      ).not.toBeInTheDocument()
      await user.click(screen.getByRole('link', { name: '← Agenda' }))
      expect(router.state.location.pathname).toBe('/parties')
      // T-003-F204 (003/INV-F5): the list is fresh during the held PATCH; this waits for the updated GET result.
      await waitFor(() =>
        expect(
          screen.getByRole('link', { name: 'Llamar a Juan Pérez' }),
        ).toHaveAttribute('href', 'tel:1122223333'),
      )
      expect(listReads).toHaveLength(2)
      expect(detailReads).toBe(1)
    } finally {
      patchGate.open()
      if (patchInFlight) await patchEnded
      if (updates.length > 0)
        await waitFor(() =>
          expect(
            queryClient
              .getMutationCache()
              .findAll({ mutationKey: queryKeys.parties.write(partyId) })[0]
              ?.state.status,
          ).toBe('success'),
        )
    }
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
    const { queryClient, router } = renderApp([`/parties/${partyId}/edit`])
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
    await screen.findByText('Guardamos los cambios de «Juan Actualizado».')
    await waitFor(() =>
      expect(router.state.location.pathname).toBe(`/parties/${partyId}`),
    )
  })

  // T-003-F204 (003/INV-F5): server phone indexes address non-empty payload rows, not form row positions.
  it('maps a 422 phone error past an empty row and preserves the form', async () => {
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
    const user = userEvent.setup()
    const firstPhone = await screen.findByRole('textbox', {
      name: 'Teléfono 1 · Principal',
    })
    await user.clear(firstPhone)
    await user.clear(
      screen.getByRole('textbox', { name: 'Etiqueta (opcional)' }),
    )
    await user.click(
      screen.getByRole('button', { name: 'Agregar otro teléfono' }),
    )
    const secondPhone = screen.getByRole('textbox', {
      name: 'Teléfono 2',
    })
    await user.type(secondPhone, '11 2222-3333')
    await user.click(screen.getByRole('button', { name: 'Guardar cambios' }))
    expect(
      await screen.findByText('Ese número ya está en la lista.'),
    ).toBeInTheDocument()
    expect(firstPhone).toHaveValue('')
    expect(secondPhone).toHaveValue('11 2222-3333')
    expect(firstPhone).not.toHaveAccessibleDescription(
      'Ese número ya está en la lista.',
    )
    expect(secondPhone).toHaveAccessibleDescription(
      'Ese número ya está en la lista.',
    )
  })

  it('keeps the archived notice without a restore action and still allows saving', async () => {
    const { updates } = serveEdit(buildParty({ archived: true }))
    const { router } = renderApp([`/parties/${partyId}/edit`])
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
    await screen.findByText('Guardamos los cambios de «Juan Archivado».')
    await waitFor(() =>
      expect(router.state.location.pathname).toBe(`/parties/${partyId}`),
    )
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

  // T-003-F204 (003/INV-F4, BR-F16): another live write keeps S-23 submit disabled until it settles.
  it('disables saving while another write for the same party is held', async () => {
    const held = gate()
    let firstWriteInFlight = false
    let firstSignal: AbortSignal | undefined
    let finishFirstRequest!: () => void
    const firstRequestEnded = new Promise<void>((resolve) => {
      finishFirstRequest = resolve
    })
    const updates: PartyUpdate[] = []
    let current = buildParty()
    server.use(
      http.get(`${base}/me`, () => HttpResponse.json(adminPartySession())),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
      http.get(detailUrl, () => HttpResponse.json(current)),
      http.patch(detailUrl, async ({ request }) => {
        const update = (await request.json()) as PartyUpdate
        updates.push(update)
        if (updates.length === 1) {
          firstSignal = request.signal
          firstWriteInFlight = true
          try {
            await Promise.race([
              held.opened,
              new Promise<void>((resolve) =>
                request.signal.addEventListener('abort', () => resolve(), {
                  once: true,
                }),
              ),
            ])
          } finally {
            firstWriteInFlight = false
            finishFirstRequest()
          }
        }
        current = { ...current, ...update } as Party
        return HttpResponse.json(current)
      }),
    )
    const { router, queryClient } = renderApp(['/party-write-probe'], {
      routes: [...appRoutes, ...routesWithWriteProbe],
      configureQueryClient: (client) =>
        client.setDefaultOptions({ queries: { gcTime: 300_000 } }),
    })
    try {
      await userEvent
        .setup()
        .click(screen.getByRole('button', { name: 'Iniciar otra escritura' }))
      await waitFor(() => expect(firstWriteInFlight).toBe(true))
      await router.navigate(`/parties/${partyId}/edit`)
      const phone = await screen.findByRole('textbox', {
        name: 'Teléfono 1 · Principal',
      })
      const user = userEvent.setup()
      await user.clear(phone)
      await user.type(phone, '11 2222-3333')
      const save = screen.getByRole('button', { name: 'Guardar cambios' })
      expect(save).toBeDisabled()
      expect(updates).toEqual([{ name: 'Primera escritura' }])
      expect(firstSignal?.aborted).toBe(false)

      held.open()
      await firstRequestEnded
      await waitFor(() => expect(firstWriteInFlight).toBe(false))
      await waitFor(() =>
        expect(
          queryClient
            .getMutationCache()
            .findAll({ mutationKey: queryKeys.parties.write(partyId) })[0]
            ?.state.status,
        ).toBe('success'),
      )
      expect(save).toBeEnabled()
      await user.click(save)
      await screen.findByText('Guardamos los cambios de «Primera escritura».')
      await waitFor(() =>
        expect(updates).toEqual([
          { name: 'Primera escritura' },
          { phones: [{ number: '11 2222-3333', label: 'Celular' }] },
        ]),
      )
      await waitFor(() =>
        expect(router.state.location.pathname).toBe(`/parties/${partyId}`),
      )
      const mutation = queryClient
        .getMutationCache()
        .findAll({ mutationKey: queryKeys.parties.write(partyId) })[0]
      expect(mutation?.options.scope?.id).toBe(`party:${partyId}`)
    } finally {
      held.open()
      if (firstWriteInFlight) await firstRequestEnded
    }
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
