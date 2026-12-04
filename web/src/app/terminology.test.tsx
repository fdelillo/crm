import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { beforeAll, beforeEach, describe, expect, it } from 'vitest'
import { problem } from '@/test/fixtures'
import { buildRenamedLabels } from '@/test/fixtures'
import { gate } from '@/test/gate'
import { server } from '@/test/msw/server'
import { renderApp } from '@/test/renderApp'
import { adminSession, serveSession } from '@/test/configuration'
import { base } from '@/test/company'

beforeAll(async () => {
  await Promise.all([
    import('@/features/users/pages'),
    import('@/features/dashboard/DashboardPage'),
    import('@/app/AppShell'),
  ])
})
beforeEach(() => serveSession(adminSession()))

const problemResponse = (status: number, code: string) =>
  HttpResponse.json(problem(code as 'unauthenticated', status), {
    status,
    headers: { 'Content-Type': 'application/problem+json' },
  })
const onlyUser = () =>
  http.get(`${base}/users`, () =>
    HttpResponse.json({
      items: [
        {
          id: adminSession().user.id,
          name: adminSession().user.name,
          email: adminSession().user.email,
          role: 'admin',
          status: 'active',
          invitation_expires_at: null,
        },
      ],
    }),
  )
const emptyStateText = (plural: RegExp) => screen.queryByText(plural)

// T-002-F501 (002/ADR-030, DD-F2, INV-F2, RF-5): the shell waits for the company names in <main>.
describe('terminology loading in the shell', () => {
  it('shows header and navigation at once and the loading indicator in main while the names load', async () => {
    const labels = gate()
    server.use(
      http.get(`${base}/settings/labels`, async () => {
        await labels.opened
        return HttpResponse.json(buildRenamedLabels())
      }),
      onlyUser(),
    )
    renderApp(['/settings/users'])
    expect(await screen.findByRole('link', { name: 'Inicio' })).toBeVisible()
    expect(screen.getByRole('link', { name: 'Ajustes' })).toBeVisible()
    const main = screen.getByRole('main')
    expect(within(main).getByRole('status', { name: 'Cargando' })).toBeVisible()
    expect(
      screen.queryByRole('heading', { name: 'Usuarios' }),
    ).not.toBeInTheDocument()
    labels.open()
    expect(
      await screen.findByRole('heading', { name: 'Usuarios' }),
    ).toBeVisible()
    expect(
      within(screen.getByRole('main')).queryByRole('status', {
        name: 'Cargando',
      }),
    ).not.toBeInTheDocument()
  })

  it('paints the screen with the renamed names and never with the defaults first', async () => {
    const labels = gate()
    server.use(
      http.get(`${base}/settings/labels`, async () => {
        await labels.opened
        return HttpResponse.json(buildRenamedLabels())
      }),
      onlyUser(),
    )
    renderApp(['/settings/users'])
    await screen.findByRole('link', { name: 'Inicio' })
    expect(emptyStateText(/proyectos/)).not.toBeInTheDocument()
    labels.open()
    expect(
      await screen.findByText(/para que cargue comitentes y obras\./),
    ).toBeVisible()
    expect(emptyStateText(/proyectos/)).not.toBeInTheDocument()
  })

  it('paints with the default names and no notice when the names cannot be read (500)', async () => {
    server.use(
      http.get(`${base}/settings/labels`, () =>
        problemResponse(500, 'internal'),
      ),
      onlyUser(),
    )
    renderApp(['/settings/users'])
    expect(
      await screen.findByText(/para que cargue clientes y proyectos\./),
    ).toBeVisible()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('leaves through the session exit of 001 on a 401', async () => {
    server.use(
      http.get(`${base}/settings/labels`, () =>
        problemResponse(401, 'unauthenticated'),
      ),
      onlyUser(),
    )
    const { router } = renderApp(['/settings/users'])
    await screen.findByText('Tu sesión se cerró. Ingresá de nuevo para seguir.')
    expect(router.state.location.search).toContain('reason=session_expired')
  })

  it('reads the names once per user while navigating, not again', async () => {
    let reads = 0
    server.use(
      http.get(`${base}/settings/labels`, () => {
        reads += 1
        return HttpResponse.json(buildRenamedLabels())
      }),
    )
    renderApp(['/'])
    await screen.findByRole('link', { name: 'Inicio' })
    await userEvent.click(screen.getByRole('link', { name: 'Ajustes' }))
    await screen.findByRole('heading', { name: 'Ajustes' })
    await userEvent.click(screen.getByRole('link', { name: 'Inicio' }))
    await screen.findByRole('heading', { name: /Hola/ })
    expect(reads).toBe(1)
  })

  it('does not read the names during a session exit', async () => {
    let reads = 0
    let loggedOut = false
    server.use(
      http.get(`${base}/settings/labels`, () => {
        reads += 1
        return loggedOut
          ? problemResponse(401, 'unauthenticated')
          : HttpResponse.json(buildRenamedLabels())
      }),
      http.get(`${base}/me`, () =>
        loggedOut
          ? problemResponse(401, 'unauthenticated')
          : HttpResponse.json(adminSession()),
      ),
      http.post(`${base}/auth/logout`, () => {
        loggedOut = true
        return new HttpResponse(null, { status: 204 })
      }),
    )
    renderApp(['/settings'])
    await screen.findByRole('heading', { name: 'Ajustes' })
    expect(reads).toBe(1)
    await userEvent.click(screen.getByRole('button', { name: 'Cerrar sesión' }))
    expect(await screen.findByText('Cerraste sesión.')).toBeVisible()
    await waitFor(() => expect(reads).toBe(1))
  })
})
