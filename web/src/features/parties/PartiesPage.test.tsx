import {
  act,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import {
  createBrowserRouter,
  useNavigate,
  type RouteObject,
} from 'react-router'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Party } from '@/api/types'
import { Button } from '@/components/ui/button'
import { appRoutes } from '@/app/router'
import { buildRenamedLabels } from '@/test/fixtures'
import { base } from '@/test/company'
import { gate } from '@/test/gate'
import { server } from '@/test/msw/server'
import { renderApp } from '@/test/renderApp'
import { createTestQueryClient } from '@/test/queryClient'
import { Application } from '@/app/application'
import {
  adminPartySession,
  buildParty,
  carlos,
  generatedParties,
  juan,
  laura,
  operatorPartySession,
  servePartyDetails,
  serveParties,
  vidrieria,
} from '@/test/parties'
import * as partyRoute from './routeLazy'

const heading = () => screen.findByRole('heading', { level: 1, name: 'Agenda' })
const list = () => screen.getByRole('list', { name: 'Resultados' })
const rows = () => within(list()).getAllByRole('listitem')
const summaryFor = (party: Party) => ({
  id: party.id,
  name: party.name,
  kind: party.kind,
  roles: party.roles.map(({ role }) => role),
  primary_phone: party.phones[0] ?? null,
  email: party.email,
  archived: party.archived,
})

function PartyDetailStub() {
  const navigate = useNavigate()
  return (
    <main>
      <h1>Ficha stub</h1>
      <Button onClick={() => navigate(-1)}>Volver atrás</Button>
    </main>
  )
}

function routesWithPartyDetailStub(routes: RouteObject[]): RouteObject[] {
  return routes.flatMap((route) => {
    const cloned = route.children
      ? { ...route, children: routesWithPartyDetailStub(route.children) }
      : route
    if (route.path === 'parties') {
      return [
        cloned,
        { path: 'parties/:partyId', element: <PartyDetailStub /> },
      ]
    }
    return [cloned]
  })
}

// T-003-F202 (003/INV-F1, INV-F3, INV-F8, INV-F9, INV-F11): agenda behavior visible through routes and HTTP.
describe('agenda', () => {
  beforeEach(() => {
    vi.useRealTimers()
  })

  // T-003-F203 (003/DD-F14): agenda mounting calls the same lazy route loader used by navigation.
  it('preloads the S-21 route chunk when the agenda mounts', async () => {
    const newPartyRoute =
      appRoutes[0]?.children?.[4]?.children?.[0]?.children?.find(
        (route) => route.path === 'parties/new',
      )
    expect(newPartyRoute?.lazy).toBe(partyRoute.partyNewPageLazy)
    const preload = vi.spyOn(partyRoute, 'partyNewPageLazy')
    serveParties({ parties: [juan()] })
    renderApp(['/parties'])
    await heading()
    await waitFor(() => expect(preload).toHaveBeenCalled())
  })

  it('shows the Agenda link in the shell for both roles and marks it active', async () => {
    for (const session of [adminPartySession(), operatorPartySession()]) {
      serveParties({ session, parties: [juan()] })
      renderApp(['/parties'])
      const h1 = await heading()
      expect(h1).toHaveAttribute('tabindex', '-1')
      const nav = screen.getByRole('navigation', {
        name: 'Navegación principal',
      })
      expect(
        within(nav)
          .getAllByRole('link')
          .map((link) => link.textContent),
      ).toEqual(['Inicio', 'Agenda', 'Ajustes'])
      expect(within(nav).getByRole('link', { name: 'Agenda' })).toHaveAttribute(
        'aria-current',
        'page',
      )
      expect(within(nav).getByRole('link', { name: 'Agenda' })).toHaveAttribute(
        'href',
        '/parties',
      )
      await waitFor(() =>
        expect(document.title).toBe('Agenda · Empresa de prueba'),
      )
    }
  })

  it('focuses Agenda after navigating from Inicio', async () => {
    serveParties({ parties: [juan()] })
    const user = userEvent.setup()
    renderApp(['/'])
    await screen.findByRole('heading', {
      level: 1,
      name: 'Hola, Persona de prueba',
    })
    await user.click(screen.getByRole('link', { name: 'Agenda' }))
    const h1 = await heading()
    expect(h1).toHaveFocus()
  })

  // T-003-F203 (003/DD-F21, INV-F13): the arriving screen declares its field focus for RootLayout.
  it('focuses the new-party name after navigating from the agenda', async () => {
    const party = juan()
    serveParties({ parties: [party] })
    server.use(
      http.get(`${base}/parties/${party.id}`, () =>
        HttpResponse.json(buildParty({ id: party.id, name: party.name })),
      ),
    )
    const user = userEvent.setup()
    renderApp(['/parties'], { strictMode: true })
    await heading()
    await user.click(screen.getByRole('link', { name: /Nuevo cliente/u }))
    const name = await screen.findByRole('textbox', {
      name: 'Nombre o razón social',
    })
    expect(name).toHaveFocus()
    await waitFor(() => expect(name).toHaveFocus())
  })

  it('returns focus to Agenda after leaving the new-party form', async () => {
    serveParties({ parties: [] })
    const user = userEvent.setup()
    renderApp(['/parties'], { strictMode: true })
    await heading()
    await user.click(screen.getByRole('link', { name: /Nuevo cliente/u }))
    expect(
      await screen.findByRole('textbox', { name: 'Nombre o razón social' }),
    ).toHaveFocus()
    await user.click(screen.getByRole('link', { name: '← Agenda' }))
    const agendaHeading = await heading()
    expect(agendaHeading).toHaveFocus()
  })

  it('hides Agenda navigation when the session lacks its permission', async () => {
    const session = adminPartySession()
    session.permissions = []
    serveParties({ session, parties: [] })
    renderApp(['/parties'])
    await heading()
    expect(
      within(
        screen.getByRole('navigation', { name: 'Navegación principal' }),
      ).queryByRole('link', { name: 'Agenda' }),
    ).not.toBeInTheDocument()
  })

  // T-003-F203 (003/DD-F22, INV-F14): the server response decides whether the agenda is forbidden.
  it('shows ForbiddenState after a forbidden agenda request without customers.manage', async () => {
    const session = { ...adminPartySession(), permissions: [] }
    let sessionReads = 0
    let listReads = 0
    server.use(
      http.get(`${base}/me`, () => {
        sessionReads += 1
        return HttpResponse.json(session)
      }),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
      http.get(`${base}/parties`, () => {
        listReads += 1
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
    renderApp(['/parties'])
    expect(
      await screen.findByRole('heading', {
        name: 'No tenés acceso a esta sección',
      }),
    ).toBeInTheDocument()
    expect(listReads).toBe(1)
    expect(sessionReads).toBeGreaterThanOrEqual(2)
  })

  it('shows the agenda when the server returns 200 despite cached permissions', async () => {
    const session = { ...adminPartySession(), permissions: [] }
    const { requests } = serveParties({ session, parties: [] })
    renderApp(['/parties'])
    expect(await heading()).toBeInTheDocument()
    expect(await screen.findByText('Tu agenda está vacía.')).toBeVisible()
    expect(requests).toHaveLength(1)
    expect(
      screen.queryByRole('heading', {
        name: 'No tenés acceso a esta sección',
      }),
    ).toBeNull()
  })

  it('renders accessible contact actions and role labels in the server order', async () => {
    serveParties({ parties: [juan(), vidrieria(), laura()] })
    renderApp(['/parties'])
    await heading()
    await screen.findByRole('link', { name: 'Juan Pérez' })
    expect(
      screen
        .getAllByRole('status')
        .some((region) => region.textContent === '3 resultados.'),
    ).toBe(true)
    const links = within(list()).getAllByRole('link')
    expect(
      links
        .filter((link) =>
          ['Juan Pérez', 'Vidriería Norte'].includes(link.textContent ?? ''),
        )
        .map((link) => link.textContent),
    ).toEqual(['Juan Pérez', 'Vidriería Norte'])
    expect(screen.getByText('Cliente')).toBeVisible()
    expect(screen.getByText('Proveedor')).toBeVisible()
    expect(screen.getByText('Cliente · Proveedor')).toBeVisible()
    expect(
      screen.getByRole('link', { name: 'Llamar a Juan Pérez' }),
    ).toHaveAttribute('href', 'tel:1145678901')
    expect(
      screen.getByRole('link', {
        name: 'WhatsApp a Juan Pérez (se abre en otra pestaña)',
      }),
    ).toHaveAttribute('href', 'https://wa.me/5491145678901')
    expect(
      screen.getByRole('link', {
        name: 'WhatsApp a Juan Pérez (se abre en otra pestaña)',
      }),
    ).toHaveAttribute('target', '_blank')
    expect(
      screen.getByRole('link', {
        name: 'WhatsApp a Juan Pérez (se abre en otra pestaña)',
      }),
    ).toHaveAttribute('rel', 'noopener noreferrer')
    expect(
      screen.getByRole('link', { name: 'Llamar a Vidriería Norte' }),
    ).toHaveAttribute('href', 'tel:0111543210000')
    expect(
      screen.queryByRole('link', { name: /WhatsApp a Vidriería Norte/ }),
    ).not.toBeInTheDocument()
    expect(
      screen.queryByText('WhatsApp no disponible para este número.'),
    ).not.toBeInTheDocument()
  })

  it('allows an unbroken party name to wrap within the agenda row', async () => {
    const longName = 'L'.repeat(120)
    serveParties({ parties: [buildParty({ name: longName })] })
    renderApp(['/parties'])
    await heading()
    const partyLink = await screen.findByRole('link', {
      name: new RegExp(`^${longName}$`),
    })
    expect(partyLink).toHaveClass('max-w-full', '[overflow-wrap:anywhere]')
  })

  it('shows email instead of phone actions when a party has no phone', async () => {
    serveParties({ parties: [laura()] })
    renderApp(['/parties'])
    await heading()
    expect(await screen.findByText('laura@example.test')).toBeVisible()
    expect(
      screen.queryByRole('link', { name: /Llamar a Laura Díaz/ }),
    ).not.toBeInTheDocument()
    expect(
      screen.queryByRole('link', { name: /WhatsApp a Laura Díaz/ }),
    ).not.toBeInTheDocument()
  })

  // T-003-F602 (003/NFR-F6): the email-only branch wraps without widening the agenda row.
  it('allows a long unbroken email without a phone to wrap inside its agenda row', async () => {
    const email = `${'a'.repeat(241)}@example.test`
    serveParties({
      parties: [
        buildParty({
          name: 'Contacto sin teléfono',
          phones: [],
          email,
        }),
      ],
    })
    renderApp(['/parties'])
    await heading()

    const emailText = await screen.findByText(email, { exact: true })
    expect(emailText).toBeVisible()
    expect(emailText).toHaveClass('min-w-0', '[overflow-wrap:anywhere]')
    expect(
      screen.queryByRole('link', { name: /Llamar a Contacto sin teléfono/ }),
    ).not.toBeInTheDocument()
  })

  it('uses company terminology in filters, badges and the new-party action', async () => {
    serveParties({ parties: [laura()] })
    server.use(
      http.get(`${base}/settings/labels`, () =>
        HttpResponse.json(buildRenamedLabels()),
      ),
    )
    renderApp(['/parties'])
    await heading()
    await screen.findByRole('link', { name: 'Laura Díaz' })
    expect(screen.getByRole('radio', { name: 'Comitentes' })).toBeVisible()
    expect(
      screen.getByRole('link', { name: '+ Nuevo comitente' }),
    ).toBeVisible()
    expect(screen.getByText('Comitente · Proveedor')).toBeVisible()
  })

  it('debounces typing, keeps personal text out of the SPA URL, and stores it in history state', async () => {
    const observed: string[] = []
    serveParties({
      parties: [juan()],
      onList: (url) => observed.push(url.searchParams.get('q') ?? ''),
    })
    const { router } = renderApp(['/parties'])
    await heading()
    await screen.findByRole('link', { name: 'Juan Pérez' })
    const search = screen.getByRole('searchbox', { name: 'Buscar' })
    vi.useFakeTimers()
    try {
      const type = (value: string) =>
        fireEvent.change(search, { target: { value } })
      type('p')
      await act(async () => vi.advanceTimersByTimeAsync(100))
      type('pe')
      await act(async () => vi.advanceTimersByTimeAsync(100))
      type('per')
      await act(async () => vi.advanceTimersByTimeAsync(299))
      expect(observed.filter(Boolean)).toEqual([])
      await act(async () => vi.advanceTimersByTimeAsync(1))
      vi.useRealTimers()
      expect(await screen.findByText('No encontramos «per».')).toBeVisible()
      expect(observed).toEqual(['', 'per'])
    } finally {
      vi.useRealTimers()
    }
    expect(router.state.location.pathname).toBe('/parties')
    expect(router.state.location.search).toBe('')
    expect(router.state.location.state).toMatchObject({ partySearch: 'per' })
    expect(
      router.state.location.pathname + router.state.location.search,
    ).not.toContain('per')
  })

  it('persists search text to history state once, after 300 ms without typing', async () => {
    const heldSearch = gate()
    const observed: string[] = []
    serveParties({ parties: [juan()] })
    server.use(
      http.get(`${base}/parties`, async ({ request }) => {
        const q = new URL(request.url).searchParams.get('q') ?? ''
        if (q) {
          observed.push(q)
          await heldSearch.opened
          return HttpResponse.json({ items: [], has_more: false })
        }
        return HttpResponse.json({
          items: [summaryFor(juan())],
          has_more: false,
        })
      }),
    )
    const { router } = renderApp(['/parties'])
    await heading()
    await screen.findByRole('link', { name: 'Juan Pérez' })
    const navigate = vi.spyOn(router, 'navigate')
    vi.useFakeTimers()
    try {
      const search = screen.getByRole('searchbox', { name: 'Buscar' })
      fireEvent.change(search, { target: { value: 'p' } })
      fireEvent.change(search, { target: { value: 'pe' } })
      fireEvent.change(search, { target: { value: 'per' } })
      expect(router.state.location.state).not.toMatchObject({
        partySearch: 'per',
      })
      await act(async () => vi.advanceTimersByTimeAsync(299))
      expect(observed.filter(Boolean)).toEqual([])
      expect(router.state.location.state).not.toMatchObject({
        partySearch: 'per',
      })
      await act(async () => vi.advanceTimersByTimeAsync(1))
      expect(screen.getByRole('list', { name: 'Resultados' })).toHaveAttribute(
        'aria-busy',
        'true',
      )
      await act(async () => vi.advanceTimersByTimeAsync(0))
      await act(async () => {
        await Promise.resolve()
        await Promise.resolve()
        await Promise.resolve()
      })
      expect(observed).toEqual(['per'])
      expect(router.state.location.state).toMatchObject({ partySearch: 'per' })
      heldSearch.open()
      vi.useRealTimers()
      expect(await screen.findByText('No encontramos «per».')).toBeVisible()
      expect(router.state.location.state).toMatchObject({ partySearch: 'per' })
      expect(navigate).toHaveBeenCalledTimes(1)
    } finally {
      heldSearch.open()
      vi.useRealTimers()
      navigate.mockRestore()
    }
  })

  it('restores the settled search after opening a result and using browser history', async () => {
    const party = buildParty({
      id: '0199bada-0000-7000-8000-000000000111',
      name: 'Cliente y proveedor',
      roles: [
        { role: 'customer', reference_pay: null },
        { role: 'supplier', reference_pay: null },
      ],
    })
    serveParties({ parties: [party] })
    const detailRequests = servePartyDetails({ parties: [party] }).requests
    window.history.replaceState(null, '', '/parties')
    const router = createBrowserRouter(appRoutes)
    const queryClient = createTestQueryClient({
      onUnauthenticated: () => undefined,
      onForbidden: () => undefined,
    })
    render(<Application router={router} queryClient={queryClient} />)
    const user = userEvent.setup()

    try {
      await heading()
      const search = screen.getByRole('searchbox', { name: 'Buscar' })
      const result = await screen.findByRole('link', {
        name: /^Cliente y proveedor$/u,
      })

      vi.useFakeTimers()
      act(() => search.focus())
      fireEvent.change(search, {
        target: { value: 'cliente y proveedor' },
      })
      expect(window.history.state.usr).not.toMatchObject({
        partySearch: 'cliente y proveedor',
      })
      await act(async () => vi.advanceTimersByTimeAsync(300))
      await act(async () => {
        await Promise.resolve()
        await Promise.resolve()
        await Promise.resolve()
      })
      expect(window.history.state.usr).toMatchObject({
        partySearch: 'cliente y proveedor',
      })
      vi.useRealTimers()
      await user.click(result)
      expect(
        await screen.findByRole('heading', {
          level: 1,
          name: 'Cliente y proveedor',
        }),
      ).toBeVisible()
      expect(router.state.location.pathname).toBe(`/parties/${party.id}`)
      expect(detailRequests).toEqual([party.id])

      await act(async () => router.navigate(-1))

      expect(router.state.location.state).toMatchObject({
        partySearch: 'cliente y proveedor',
      })
      expect(screen.getByRole('searchbox', { name: 'Buscar' })).toHaveValue(
        'cliente y proveedor',
      )
      expect(window.location.pathname + window.location.search).toBe('/parties')
      expect(window.location.href).not.toContain('cliente y proveedor')
    } finally {
      vi.useRealTimers()
      router.dispose()
      queryClient.clear()
    }
  })

  it('restores the in-flight search after browser back from a party row', async () => {
    const heldSearch = gate()
    const searchStarted = gate()
    const observed: string[] = []
    const party = buildParty({
      id: '0199bada-0000-7000-8000-000000000112',
      name: 'Cliente y proveedor',
      roles: [
        { role: 'customer', reference_pay: null },
        { role: 'supplier', reference_pay: null },
      ],
    })
    serveParties({ parties: [party] })
    server.use(
      http.get(`${base}/parties`, async ({ request }) => {
        const q = new URL(request.url).searchParams.get('q') ?? ''
        observed.push(q)
        if (q === 'cliente') {
          searchStarted.open()
          await heldSearch.opened
        }
        return HttpResponse.json({
          items: q ? [] : [summaryFor(party)],
          has_more: false,
        })
      }),
    )
    servePartyDetails({ parties: [party] })
    window.history.replaceState(null, '', '/parties')
    const router = createBrowserRouter(appRoutes)
    const queryClient = createTestQueryClient({
      onUnauthenticated: () => undefined,
      onForbidden: () => undefined,
    })
    render(<Application router={router} queryClient={queryClient} />)

    try {
      await heading()
      const search = screen.getByRole('searchbox', { name: 'Buscar' })
      await screen.findByRole('link', {
        name: /^Cliente y proveedor$/u,
      })

      vi.useFakeTimers()
      act(() => search.focus())
      fireEvent.change(search, { target: { value: 'cliente' } })
      await act(async () => vi.advanceTimersByTimeAsync(300))
      expect(screen.getByRole('list', { name: 'Resultados' })).toHaveAttribute(
        'aria-busy',
        'true',
      )
      await act(async () => vi.advanceTimersByTimeAsync(0))
      await act(async () => searchStarted.opened)
      expect(observed).toEqual(['', 'cliente'])

      vi.useRealTimers()
      let stopListening!: () => void
      const detailNavigation = new Promise<void>((resolve) => {
        stopListening = router.subscribe((state) => {
          if (state.location.pathname === `/parties/${party.id}`) {
            stopListening()
            resolve()
          }
        })
      })
      act(() => {
        fireEvent.blur(search)
        fireEvent.click(
          screen.getByRole('link', { name: /^Cliente y proveedor$/u }),
        )
      })
      await act(async () => detailNavigation)
      expect(observed).toEqual(['', 'cliente'])
      expect(router.state.location.pathname).toBe(`/parties/${party.id}`)

      const backNavigation = new Promise<void>((resolve) => {
        window.addEventListener('popstate', () => resolve(), { once: true })
      })
      act(() => window.history.back())
      await backNavigation
      expect(window.location.pathname).toBe('/parties')
      expect(router.state.location.state).toMatchObject({
        partySearch: 'cliente',
      })
      expect(
        await screen.findByRole('searchbox', { name: 'Buscar' }),
      ).toHaveValue('cliente')
    } finally {
      heldSearch.open()
      vi.useRealTimers()
      router.dispose()
      queryClient.clear()
    }
  })

  it('keeps prior rows busy during a search and never lets an older response replace the current term', async () => {
    const old = gate()
    let heldTerm = ''
    serveParties({ parties: [juan(), vidrieria(), laura()] })
    server.use(
      http.get(`${base}/parties`, async ({ request }) => {
        const url = new URL(request.url)
        const q = url.searchParams.get('q') ?? ''
        if (q === 'per' && !heldTerm) {
          heldTerm = q
          await old.opened
        }
        return HttpResponse.json({
          items:
            q === 'pere'
              ? [
                  {
                    id: '0199bada-0000-7000-8000-000000000001',
                    name: 'Pedro Perez',
                    kind: 'person',
                    roles: ['customer'],
                    primary_phone: null,
                    email: null,
                    archived: false,
                  },
                ]
              : q
                ? []
                : [
                    summaryFor(juan()),
                    summaryFor(vidrieria()),
                    summaryFor(laura()),
                  ],
          has_more: false,
        })
      }),
    )
    const user = userEvent.setup()
    renderApp(['/parties'])
    await heading()
    expect(
      await screen.findByRole('link', { name: 'Juan Pérez' }),
    ).toBeVisible()
    const search = screen.getByRole('searchbox', { name: 'Buscar' })
    try {
      expect(
        screen.getAllByRole('status').map((region) => region.textContent),
      ).toContain('3 resultados.')
      await user.type(search, 'per')
      await waitFor(() =>
        expect(
          screen.getByRole('list', { name: 'Resultados' }),
        ).toHaveAttribute('aria-busy', 'true'),
      )
      expect(screen.getAllByText('Buscando…')[0]).toBeVisible()
      await user.type(search, 'e')
      await waitFor(() =>
        expect(screen.getByRole('link', { name: 'Pedro Perez' })).toBeVisible(),
      )
      expect(
        screen.getByRole('list', { name: 'Resultados' }),
      ).not.toHaveAttribute('aria-busy')
      expect(
        screen.getAllByRole('status').map((region) => region.textContent),
      ).toContain('1 resultados.')
      old.open()
      expect(
        await screen.findByRole('link', { name: 'Pedro Perez' }),
      ).toBeVisible()
      expect(
        screen.queryByRole('link', { name: 'Juan Pérez' }),
      ).not.toBeInTheDocument()
    } finally {
      old.open()
    }
  })

  it('replaces stale rows with a retryable error when a new search fails', async () => {
    let failed = false
    serveParties({ parties: [juan()] })
    server.use(
      http.get(`${base}/parties`, ({ request }) => {
        const url = new URL(request.url)
        if (failed && url.searchParams.has('q'))
          return HttpResponse.json(
            {
              type: '/problems/internal',
              title: 'Error',
              status: 503,
              code: 'internal',
            },
            { status: 503 },
          )
        return HttpResponse.json({
          items: [
            {
              id: '0199bada-0000-7000-8000-000000000001',
              name: 'Juan Pérez',
              kind: 'person',
              roles: ['customer'],
              primary_phone: null,
              email: null,
              archived: false,
            },
          ],
          has_more: false,
        })
      }),
    )
    const user = userEvent.setup()
    renderApp(['/parties'])
    await heading()
    await screen.findByRole('link', { name: 'Juan Pérez' })
    failed = true
    await user.type(screen.getByRole('searchbox', { name: 'Buscar' }), 'per')
    expect(await screen.findByText('No pudimos buscar «per».')).toBeVisible()
    expect(
      screen.queryByRole('link', { name: 'Juan Pérez' }),
    ).not.toBeInTheDocument()
    failed = false
    await user.click(screen.getByRole('button', { name: 'Reintentar' }))
    expect(
      await screen.findByRole('link', { name: 'Juan Pérez' }),
    ).toBeVisible()
  })

  it('shows empty, filtered, and no-results states with their next actions', async () => {
    serveParties({ parties: [] })
    const user = userEvent.setup()
    const { router } = renderApp(['/parties'], { strictMode: true })
    await heading()
    expect(await screen.findByText('Tu agenda está vacía.')).toBeVisible()
    expect(
      screen.getAllByRole('link', { name: '+ Nuevo cliente' })[0],
    ).toHaveAttribute('href', '/parties/new?role=customer')
    serveParties({ parties: [] })
    await user.click(screen.getByRole('radio', { name: 'Proveedores' }))
    expect(router.state.location.search).toBe('?role=supplier')
    expect(
      await screen.findByText('No hay proveedores en tu agenda.'),
    ).toBeVisible()
    await user.type(screen.getByRole('searchbox', { name: 'Buscar' }), 'zzz')
    expect(await screen.findByText('No encontramos «zzz».')).toBeVisible()
    expect(
      screen.getByRole('link', { name: 'Cargar a «zzz»' }),
    ).toHaveAttribute('href', '/parties/new?role=supplier')
    const focusedFields: HTMLElement[] = []
    const recordFocusedField = (event: FocusEvent) => {
      if (event.target instanceof HTMLInputElement)
        focusedFields.push(event.target)
    }
    document.addEventListener('focusin', recordFocusedField, true)
    await user.click(screen.getByRole('link', { name: 'Cargar a «zzz»' }))
    await waitFor(() =>
      expect(router.state.location.pathname).toBe('/parties/new'),
    )
    expect(router.state.location.pathname).toBe('/parties/new')
    expect(router.state.location.search).toBe('?role=supplier')
    expect(router.state.location.state).toMatchObject({
      prefill: { name: 'zzz' },
    })
    expect(router.state.location.search).not.toContain('zzz')
    expect(
      await screen.findByRole('textbox', { name: 'Nombre o razón social' }),
    ).toHaveValue('zzz')
    await waitFor(() =>
      expect(
        screen.getByRole('textbox', { name: 'Teléfono 1 · Principal' }),
      ).toHaveFocus(),
    )
    document.removeEventListener('focusin', recordFocusedField, true)
    expect(focusedFields).toContain(
      screen.getByRole('textbox', { name: 'Teléfono 1 · Principal' }),
    )
  })

  // T-003-F501 (003/FR-006, BR-F15, BR-F21): archived parties are opt-in through the URL filter.
  it('includes archived parties on request and preserves the search and role filters', async () => {
    const archived = buildParty({
      id: '0199bada-0000-7000-8000-000000000006',
      name: 'J. Perez',
      archived: true,
    })
    const { requests } = serveParties({ parties: [juan(), archived] })
    const user = userEvent.setup()
    const { router } = renderApp(['/parties?role=customer'])
    await heading()
    expect(
      await screen.findByRole('link', { name: 'Juan Pérez' }),
    ).toBeVisible()
    expect(
      screen.queryByRole('link', { name: 'J. Perez' }),
    ).not.toBeInTheDocument()

    await user.click(
      screen.getByRole('checkbox', { name: 'Incluir archivados' }),
    )
    expect(router.state.location.search).toBe(
      '?role=customer&include_archived=1',
    )
    expect(await screen.findByRole('link', { name: 'J. Perez' })).toBeVisible()
    expect(screen.getByText('Cliente · Archivado')).toBeInTheDocument()
    await waitFor(() =>
      expect(requests.at(-1)?.searchParams.get('include_archived')).toBe(
        'true',
      ),
    )
  })

  // T-003-F501 (003/BR-F15, ADR-033): asking to search archived parties retains the search in history state.
  it('repeats an empty search with archived parties while keeping personal text out of the URL', async () => {
    const archived = buildParty({
      id: '0199bada-0000-7000-8000-000000000006',
      name: 'J. Perez',
      archived: true,
    })
    const { requests } = serveParties({ parties: [archived] })
    const user = userEvent.setup()
    const { router } = renderApp(['/parties'])
    await heading()
    await user.type(screen.getByRole('searchbox', { name: 'Buscar' }), 'per')
    expect(await screen.findByText('No encontramos «per».')).toBeVisible()
    await user.click(
      screen.getByRole('button', { name: 'Buscar también en archivados' }),
    )
    expect(await screen.findByRole('link', { name: 'J. Perez' })).toBeVisible()
    await waitFor(() =>
      expect(requests.at(-1)?.searchParams.get('include_archived')).toBe(
        'true',
      ),
    )
    expect(router.state.location.search).toBe('?include_archived=1')
    expect(router.state.location.state).toMatchObject({ partySearch: 'per' })
    expect(router.state.location.search).not.toContain('per')
  })

  it('passes a numeric phone search to the add link as navigation state', async () => {
    serveParties({ parties: [] })
    const { router } = renderApp(['/parties'])
    await heading()
    await screen.findByText('Tu agenda está vacía.')
    fireEvent.change(screen.getByRole('searchbox', { name: 'Buscar' }), {
      target: { value: '8901 2345' },
    })
    const add = await screen.findByRole('link', {
      name: 'Cargar a «8901 2345»',
    })
    await userEvent.setup().click(add)
    await waitFor(() =>
      expect(router.state.location.pathname).toBe('/parties/new'),
    )
    expect(router.state.location.pathname).toBe('/parties/new')
    expect(router.state.location.search).toBe('?role=customer')
    expect(router.state.location.state).toMatchObject({
      prefill: { phone: '8901 2345' },
    })
    expect(
      router.state.location.pathname + router.state.location.search,
    ).not.toContain('8901')
    expect(
      await screen.findByRole('textbox', { name: 'Teléfono 1 · Principal' }),
    ).toHaveValue('8901 2345')
    await waitFor(() =>
      expect(
        screen.getByRole('textbox', { name: 'Nombre o razón social' }),
      ).toHaveFocus(),
    )
  })

  it('filters visible roles for operators and ignores a role they cannot see', async () => {
    const requestedRoles: (string | null)[] = []
    serveParties({
      session: operatorPartySession(),
      parties: [juan(), vidrieria(), carlos()],
      onList: (url) => requestedRoles.push(url.searchParams.get('role')),
    })
    const { router } = renderApp(['/parties?role=employee'])
    await heading()
    expect(screen.getByRole('radio', { name: 'Todos' })).toHaveAttribute(
      'aria-checked',
      'true',
    )
    expect(
      await screen.findByRole('link', { name: 'Juan Pérez' }),
    ).toBeVisible()
    expect(screen.getByRole('link', { name: 'Vidriería Norte' })).toBeVisible()
    expect(screen.queryByText('Empleado')).not.toBeInTheDocument()
    expect(router.state.location.search).toBe('')
    expect(
      requestedRoles.every((requestedRole) => requestedRole === null),
    ).toBe(true)
  })

  it('derives filter options from permissions, not the account role', async () => {
    const session = adminPartySession()
    session.permissions = ['customers.manage', 'suppliers.view_contact']
    serveParties({ session, parties: [juan(), vidrieria()] })
    renderApp(['/parties'])
    await heading()
    expect(screen.getByRole('radio', { name: 'Clientes' })).toBeVisible()
    expect(screen.getByRole('radio', { name: 'Proveedores' })).toBeVisible()
    expect(
      screen.queryByRole('radio', { name: 'Empleados' }),
    ).not.toBeInTheDocument()
    expect(
      screen.queryByRole('radio', { name: 'Socios' }),
    ).not.toBeInTheDocument()
  })

  it('lets the visible filter label activate its radio option', async () => {
    serveParties({ parties: [juan(), vidrieria()] })
    const user = userEvent.setup()
    renderApp(['/parties'])
    await heading()
    await user.click(screen.getByText('Proveedores', { selector: 'label' }))
    expect(screen.getByRole('radio', { name: 'Proveedores' })).toHaveAttribute(
      'aria-checked',
      'true',
    )
  })

  it('loads more pages, deduplicates repeated rows, and hands focus off when no new row arrives', async () => {
    const first = [juan(), vidrieria()]
    let call = 0
    serveParties({ parties: first })
    server.use(
      http.get(`${base}/parties`, ({ request }) => {
        const offset = Number(
          new URL(request.url).searchParams.get('offset') ?? 0,
        )
        call += 1
        if (offset === 0)
          return HttpResponse.json({
            items: first.map((p) => ({
              id: p.id,
              name: p.name,
              kind: p.kind,
              roles: p.roles.map((r) => r.role),
              primary_phone: p.phones[0] ?? null,
              email: p.email,
              archived: false,
            })),
            has_more: true,
          })
        return HttpResponse.json({
          items: [
            {
              id: first[1]!.id,
              name: first[1]!.name,
              kind: 'company',
              roles: ['supplier'],
              primary_phone: first[1]!.phones[0],
              email: null,
              archived: false,
            },
          ],
          has_more: false,
        })
      }),
    )
    const user = userEvent.setup()
    renderApp(['/parties'])
    await heading()
    const more = await screen.findByRole('button', {
      name: 'Ver más resultados',
    })
    await user.click(more)
    await waitFor(() =>
      expect(
        screen.queryByRole('button', { name: 'Ver más resultados' }),
      ).not.toBeInTheDocument(),
    )
    expect(rows()).toHaveLength(2)
    expect(
      await screen.findByRole('link', { name: 'Vidriería Norte' }),
    ).toBeVisible()
    expect(
      screen.getByRole('heading', { level: 2, name: 'Resultados' }),
    ).toHaveFocus()
    expect(
      screen
        .getAllByRole('status')
        .some((region) => region.textContent === 'No hay más resultados.'),
    ).toBe(true)
    expect(call).toBeGreaterThanOrEqual(2)
  })

  it('keeps loaded rows and focuses retry after the next page fails', async () => {
    let fail = true
    serveParties({ parties: [juan()] })
    server.use(
      http.get(`${base}/parties`, ({ request }) => {
        const offset = Number(
          new URL(request.url).searchParams.get('offset') ?? 0,
        )
        if (offset === 0) {
          return HttpResponse.json({
            items: [
              {
                id: juan().id,
                name: 'Juan Pérez',
                kind: 'person',
                roles: ['customer'],
                primary_phone: juan().phones[0],
                email: juan().email,
                archived: false,
              },
            ],
            has_more: true,
          })
        }
        return fail
          ? HttpResponse.json(
              {
                type: '/problems/internal',
                title: 'Error',
                status: 503,
                code: 'internal',
              },
              { status: 503 },
            )
          : HttpResponse.json({ items: [], has_more: false })
      }),
    )
    const user = userEvent.setup()
    renderApp(['/parties'])
    await heading()
    await screen.findByRole('link', { name: 'Juan Pérez' })
    await user.click(screen.getByRole('button', { name: 'Ver más resultados' }))
    const retry = await screen.findByRole('button', { name: 'Reintentar' })
    await waitFor(() => expect(retry).toHaveFocus())
    expect(screen.getByRole('link', { name: 'Juan Pérez' })).toBeVisible()
    fail = false
    await user.click(retry)
    await waitFor(() =>
      expect(
        screen.getByRole('heading', { level: 2, name: 'Resultados' }),
      ).toHaveFocus(),
    )
  })

  it('requests offset 20, appends twenty rows, and keeps focus on the next-page button', async () => {
    const parties = generatedParties(40)
    const offsets: number[] = []
    serveParties({ parties })
    server.use(
      http.get(`${base}/parties`, ({ request }) => {
        const offset = Number(
          new URL(request.url).searchParams.get('offset') ?? 0,
        )
        offsets.push(offset)
        return HttpResponse.json({
          items: parties.slice(offset, offset + 20).map(summaryFor),
          has_more: true,
        })
      }),
    )
    const user = userEvent.setup()
    renderApp(['/parties'])
    await heading()
    const more = await screen.findByRole('button', {
      name: 'Ver más resultados',
    })
    await user.click(more)
    await waitFor(() => expect(rows()).toHaveLength(40))
    expect(offsets).toEqual([0, 20])
    expect(
      screen.getByRole('button', { name: 'Ver más resultados' }),
    ).toHaveFocus()
    expect(
      screen
        .getAllByRole('status')
        .some((region) => region.textContent === 'Se agregaron 20 resultados.'),
    ).toBe(true)
  })

  it('does not send a second next-page request after a rapid double activation', async () => {
    const held = gate()
    const offsets: number[] = []
    serveParties({ parties: generatedParties(40) })
    server.use(
      http.get(`${base}/parties`, async ({ request }) => {
        const offset = Number(
          new URL(request.url).searchParams.get('offset') ?? 0,
        )
        offsets.push(offset)
        if (offset === 20) await held.opened
        const parties = generatedParties(40)
        return HttpResponse.json({
          items: parties.slice(offset, offset + 20).map(summaryFor),
          has_more: true,
        })
      }),
    )
    const user = userEvent.setup()
    renderApp(['/parties'])
    await heading()
    const more = await screen.findByRole('button', {
      name: 'Ver más resultados',
    })
    try {
      await user.click(more)
      await waitFor(() => expect(more).toHaveAttribute('aria-disabled', 'true'))
      await user.click(more)
      expect(offsets.filter((offset) => offset === 20)).toHaveLength(1)
    } finally {
      held.open()
    }
    await waitFor(() => expect(rows()).toHaveLength(40))
  })

  it('keeps focus on the search and announces fresh results when filters change during a held next page', async () => {
    const held = gate()
    const matchingParty = {
      id: '0199bada-0000-7000-8000-000000000001',
      name: 'Pedro Perez',
      kind: 'person' as const,
      roles: ['customer' as const],
      primary_phone: null,
      email: null,
      archived: false,
    }
    serveParties({ parties: [juan()] })
    // T-003-F202 (003/INV-F11): a cancelled next-page request must not answer after filters change.
    const respondedOffsets: number[] = []
    const abortedOffsets: number[] = []
    server.use(
      http.get(`${base}/parties`, async ({ request }) => {
        const url = new URL(request.url)
        const q = url.searchParams.get('q')
        const offset = Number(url.searchParams.get('offset') ?? 0)
        if (offset > 0) {
          const released = await Promise.race([
            held.opened.then(() => 'opened' as const),
            new Promise<'aborted'>((resolve) => {
              if (request.signal.aborted) {
                resolve('aborted')
              } else {
                request.signal.addEventListener(
                  'abort',
                  () => {
                    abortedOffsets.push(offset)
                    resolve('aborted')
                  },
                  { once: true },
                )
              }
            }),
          ])
          if (released === 'aborted') return HttpResponse.error()
        }
        respondedOffsets.push(offset)
        return HttpResponse.json(
          q
            ? { items: [matchingParty], has_more: false }
            : {
                items: offset === 0 ? [summaryFor(juan())] : [],
                has_more: !q,
              },
        )
      }),
    )
    const user = userEvent.setup()
    renderApp(['/parties'])
    await heading()
    const search = screen.getByRole('searchbox', { name: 'Buscar' })
    await screen.findByRole('link', { name: 'Juan Pérez' })
    await user.click(screen.getByRole('button', { name: 'Ver más resultados' }))
    await waitFor(() =>
      expect(
        screen.getByRole('button', { name: 'Cargando más…' }),
      ).toHaveAttribute('aria-disabled', 'true'),
    )
    try {
      await user.type(search, 'per')
      expect(
        await screen.findByRole('link', { name: 'Pedro Perez' }),
      ).toBeVisible()
      expect(search).toHaveFocus()
      expect(
        screen.getAllByRole('status').map((region) => region.textContent),
      ).toContain('1 resultados.')
    } finally {
      held.open()
    }
    expect(respondedOffsets).not.toContain(20)
    expect(abortedOffsets).toContain(20)
    expect(respondedOffsets).toContain(0)
  })

  it('keeps focus in the search when a held next page resolves while typing', async () => {
    const held = gate()
    const parties = generatedParties(6)
    serveParties({ parties: parties.slice(0, 1) })
    server.use(
      http.get(`${base}/parties`, async ({ request }) => {
        const offset = Number(
          new URL(request.url).searchParams.get('offset') ?? 0,
        )
        if (offset > 0) await held.opened
        return HttpResponse.json({
          items: (offset > 0 ? parties.slice(1) : parties.slice(0, 1)).map(
            summaryFor,
          ),
          has_more: offset === 0,
        })
      }),
    )
    const user = userEvent.setup()
    renderApp(['/parties'])
    await heading()
    await screen.findByRole('link', { name: parties[0]!.name })
    await user.click(screen.getByRole('button', { name: 'Ver más resultados' }))
    const search = screen.getByRole('searchbox', { name: 'Buscar' })
    try {
      await user.click(search)
      await user.type(search, 'Te')
      held.open()
      await screen.findByRole('link', { name: parties[5]!.name })
      expect(search).toHaveFocus()
      await user.type(search, 'r')
      expect(search).toHaveValue('Ter')
    } finally {
      held.open()
    }
  })

  it('does not hand focus from the search to a row when search text is unchanged', async () => {
    const held = gate()
    const parties = generatedParties(2)
    serveParties({ parties: parties.slice(0, 1) })
    server.use(
      http.get(`${base}/parties`, async ({ request }) => {
        const offset = Number(
          new URL(request.url).searchParams.get('offset') ?? 0,
        )
        if (offset > 0) await held.opened
        return HttpResponse.json({
          items: (offset > 0 ? parties.slice(1) : parties.slice(0, 1)).map(
            summaryFor,
          ),
          has_more: offset === 0,
        })
      }),
    )
    const user = userEvent.setup()
    renderApp(['/parties'])
    await heading()
    await screen.findByRole('link', { name: parties[0]!.name })
    await user.click(screen.getByRole('button', { name: 'Ver más resultados' }))
    const search = screen.getByRole('searchbox', { name: 'Buscar' })
    try {
      await user.click(search)
      held.open()
      await screen.findByRole('link', { name: parties[1]!.name })
      expect(search).toHaveFocus()
    } finally {
      held.open()
    }
  })

  it('focuses the first newly loaded row when the last page has new rows', async () => {
    const parties = generatedParties(3)
    serveParties({ parties })
    server.use(
      http.get(`${base}/parties`, ({ request }) => {
        const offset = Number(
          new URL(request.url).searchParams.get('offset') ?? 0,
        )
        return HttpResponse.json({
          items: (offset === 0 ? parties.slice(0, 1) : parties.slice(1, 2)).map(
            summaryFor,
          ),
          has_more: offset === 0,
        })
      }),
    )
    const user = userEvent.setup()
    renderApp(['/parties'])
    await heading()
    await user.click(
      await screen.findByRole('button', { name: 'Ver más resultados' }),
    )
    const firstNew = await screen.findByRole('link', {
      name: parties[1]!.name,
    })
    await waitFor(() => expect(firstNew).toHaveFocus())
    expect(
      screen.queryByRole('button', { name: 'Ver más resultados' }),
    ).not.toBeInTheDocument()
    expect(rows()).toHaveLength(2)
  })

  it('uses Enter to load an empty last page, retaining rows and focusing Results', async () => {
    serveParties({ parties: [juan()] })
    server.use(
      http.get(`${base}/parties`, ({ request }) => {
        const offset = Number(
          new URL(request.url).searchParams.get('offset') ?? 0,
        )
        return offset === 0
          ? HttpResponse.json({
              items: [summaryFor(juan())],
              has_more: true,
            })
          : HttpResponse.json({ items: [], has_more: false })
      }),
    )
    const user = userEvent.setup()
    renderApp(['/parties'])
    await heading()
    const more = await screen.findByRole('button', {
      name: 'Ver más resultados',
    })
    more.focus()
    await user.keyboard('{Enter}')
    await waitFor(() =>
      expect(
        screen.queryByRole('button', { name: 'Ver más resultados' }),
      ).not.toBeInTheDocument(),
    )
    expect(
      screen.getByRole('heading', { level: 2, name: 'Resultados' }),
    ).toHaveFocus()
    expect(rows()).toHaveLength(1)
    expect(
      screen
        .getAllByRole('status')
        .some((region) => region.textContent === 'No hay más resultados.'),
    ).toBe(true)
  })

  it('keeps focus on Ver más and announces duplicate-only pages while more remain', async () => {
    const party = juan()
    serveParties({ parties: [party] })
    server.use(
      http.get(`${base}/parties`, ({ request }) => {
        const offset = Number(
          new URL(request.url).searchParams.get('offset') ?? 0,
        )
        return HttpResponse.json({
          items: [summaryFor(party)],
          has_more: offset === 0 || offset === 20,
        })
      }),
    )
    const user = userEvent.setup()
    renderApp(['/parties'])
    await heading()
    await user.click(
      await screen.findByRole('button', { name: 'Ver más resultados' }),
    )
    const more = screen.getByRole('button', { name: 'Ver más resultados' })
    await waitFor(() => expect(more).toHaveFocus())
    expect(rows()).toHaveLength(1)
    expect(
      screen
        .getAllByRole('status')
        .some(
          (region) =>
            region.textContent === 'No se agregaron resultados nuevos.',
        ),
    ).toBe(true)
  })

  it('shows the initial loading and an error with retry', async () => {
    const held = gate()
    let fail = true
    serveParties({ parties: [juan()] })
    server.use(
      http.get(`${base}/parties`, async () => {
        await held.opened
        return fail
          ? HttpResponse.json(
              {
                type: '/problems/internal',
                title: 'Error',
                status: 503,
                code: 'internal',
              },
              { status: 503 },
            )
          : HttpResponse.json({
              items: [
                {
                  id: juan().id,
                  name: 'Juan Pérez',
                  kind: 'person',
                  roles: ['customer'],
                  primary_phone: juan().phones[0]!,
                  email: 'juan@example.test',
                  archived: false,
                },
              ],
              has_more: false,
            })
      }),
    )
    renderApp(['/parties'])
    const loading = await screen.findByRole('region', {
      name: 'Cargando la agenda',
    })
    expect(loading).toHaveAttribute('aria-busy', 'true')
    held.open()
    expect(
      await screen.findByText('No pudimos cargar la agenda.'),
    ).toBeVisible()
    const user = userEvent.setup()
    fail = false
    await user.click(screen.getByRole('button', { name: 'Reintentar' }))
    expect(
      await screen.findByRole('link', { name: 'Juan Pérez' }),
    ).toBeVisible()
  })

  it('offers the customer and supplier filter names and hides employee/partner filters from operators', async () => {
    serveParties({ session: operatorPartySession(), parties: [juan()] })
    renderApp(['/parties'])
    await heading()
    const filters = screen.getByRole('group', { name: 'Mostrar' })
    expect(
      within(filters)
        .getAllByRole('radio')
        .map((radio) => radio.getAttribute('aria-label') ?? radio.textContent),
    ).toHaveLength(3)
    expect(
      screen.queryByRole('radio', { name: 'Empleados' }),
    ).not.toBeInTheDocument()
    expect(
      screen.queryByRole('radio', { name: 'Socios' }),
    ).not.toBeInTheDocument()
  })

  it('shows all administrator filters and sends the term with the selected role', async () => {
    const requests: URL[] = []
    serveParties({
      parties: [juan(), vidrieria()],
      onList: (url) => requests.push(url),
    })
    const user = userEvent.setup()
    const { router } = renderApp(['/parties'])
    await heading()
    const filters = screen.getByRole('group', { name: 'Mostrar' })
    expect(within(filters).getAllByRole('radio')).toHaveLength(5)
    expect(screen.getByRole('radio', { name: 'Empleados' })).toBeVisible()
    expect(screen.getByRole('radio', { name: 'Socios' })).toBeVisible()

    await user.type(screen.getByRole('searchbox', { name: 'Buscar' }), 'Juan')
    await waitFor(() =>
      expect(requests.some((url) => url.searchParams.get('q') === 'Juan')).toBe(
        true,
      ),
    )
    await user.click(screen.getByRole('radio', { name: 'Proveedores' }))
    expect(router.state.location.search).toBe('?role=supplier')
    expect(
      screen.getByRole('link', { name: '+ Nuevo proveedor' }),
    ).toHaveAttribute('href', '/parties/new?role=supplier')
    await waitFor(() =>
      expect(
        requests.some(
          (url) =>
            url.searchParams.get('q') === 'Juan' &&
            url.searchParams.get('role') === 'supplier',
        ),
      ).toBe(true),
    )
  })

  it('restores the search and cached rows after returning from a detail route', async () => {
    serveParties({ parties: [juan()] })
    const user = userEvent.setup()
    const routes = routesWithPartyDetailStub(appRoutes)
    const { router } = renderApp(['/parties'], { routes })
    await heading()
    const search = screen.getByRole('searchbox', { name: 'Buscar' })
    await user.type(search, 'Juan')
    await screen.findByRole('link', { name: 'Juan Pérez' })
    await waitFor(() =>
      expect(router.state.location.state).toMatchObject({
        partySearch: 'Juan',
      }),
    )
    await user.click(screen.getByRole('link', { name: 'Juan Pérez' }))
    expect(
      await screen.findByRole('heading', { name: 'Ficha stub' }),
    ).toBeVisible()
    await user.click(screen.getByRole('button', { name: 'Volver atrás' }))
    await heading()
    expect(screen.getByRole('searchbox', { name: 'Buscar' })).toHaveValue(
      'Juan',
    )
    expect(screen.getByRole('link', { name: 'Juan Pérez' })).toBeVisible()
    expect(
      screen.queryByRole('region', { name: 'Cargando la agenda' }),
    ).not.toBeInTheDocument()
  })
})
