import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { base, problemResponse } from '@/test/company'
import { buildRenamedLabels } from '@/test/fixtures'
import { gate } from '@/test/gate'
import { server } from '@/test/msw/server'
import { buildParty, juan, laura, vidrieria } from '@/test/parties'
import {
  adminProjectSession,
  buildProject,
  generatedProjects,
  operatorProjectSession,
  projectUuid,
  serveProjects,
} from '@/test/projects'
import { renderApp } from '@/test/renderApp'

const projectsSection = () => screen.findByRole('region', { name: 'Proyectos' })
const partyHeading = (name: string) =>
  screen.findByRole('heading', { level: 1, name })

// T-004-F203 (004/S-22, DD-F16, FR-014): the projects of a customer, read from the same list as S-24.
describe('projects of a customer', () => {
  it('lists them with the same filtered read as the projects screen, with no money', async () => {
    const mine = generatedProjects(2).map((project) => ({
      ...project,
      estimated_delivery_date: '2026-12-24',
    }))
    const other = buildProject({
      id: projectUuid(900),
      number: 'P-0900',
      name: 'De otra persona',
      customer: {
        id: laura().id,
        name: laura().name,
        archived: false,
        role_active: true,
      },
    })
    const server_ = serveProjects({ projects: [...mine, other] })
    renderApp([`/parties/${juan().id}`])
    await partyHeading('Juan Pérez')
    const region = await projectsSection()
    expect(
      await within(region).findByRole('link', { name: /Trabajo 002/u }),
    ).toHaveAttribute('href', `/projects/${mine[1]!.id}`)
    expect(within(region).queryByText(/De otra persona/u)).toBeNull()
    expect(
      within(region).getAllByText('Entrega estimada: 24/12/2026'),
    ).toHaveLength(2)
    expect(region).toHaveTextContent('Presupuesto · Abierta')
    expect(region).not.toHaveTextContent(/saldo|\d+,\d{2}|costo/iu)
    const url = server_.listRequests.at(-1)!
    expect(Object.fromEntries(url.searchParams)).toEqual({
      customer_id: juan().id,
      limit: '20',
      offset: '0',
    })
  })

  it('goes to the whole list and to a new project by the id of the customer, never by its name', async () => {
    serveProjects({ projects: [] })
    renderApp([`/parties/${juan().id}`])
    const region = await projectsSection()
    expect(
      within(region).getByRole('link', { name: 'Ver todos' }),
    ).toHaveAttribute('href', `/projects?customer_id=${juan().id}`)
    expect(
      within(region).getByRole('link', { name: 'Nuevo proyecto' }),
    ).toHaveAttribute('href', `/projects/new?customer_id=${juan().id}`)
  })

  it('says there are none, in words', async () => {
    serveProjects({ projects: [] })
    renderApp([`/parties/${juan().id}`])
    expect(
      await screen.findByText('No hay proyectos para este cliente.'),
    ).toBeVisible()
  })

  it('shows loading and a local error without taking the card down', async () => {
    const user = userEvent.setup()
    const held = gate()
    let failing = true
    serveProjects({
      projects: [buildProject()],
      holdList: async () => held.opened,
      listAnswer: () =>
        failing ? problemResponse('internal', 500) : undefined,
    })
    renderApp([`/parties/${juan().id}`])
    await partyHeading('Juan Pérez')
    expect(
      await screen.findByRole('region', { name: 'Cargando proyectos' }),
    ).toHaveAttribute('aria-busy', 'true')
    held.open()
    expect(
      await screen.findByText('No pudimos cargar esta información.'),
    ).toBeVisible()
    expect(
      screen.getByRole('heading', { level: 2, name: 'Datos' }),
    ).toBeVisible()
    failing = false
    await user.click(screen.getByRole('button', { name: 'Reintentar' }))
    expect(
      await screen.findByRole('link', { name: /Cocina integral/u }),
    ).toBeVisible()
  })

  it('pages by twenty, with the focus rules of every list', async () => {
    const user = userEvent.setup()
    serveProjects({ projects: generatedProjects(25) })
    renderApp([`/parties/${juan().id}`])
    const region = await projectsSection()
    await waitFor(() =>
      expect(within(region).getAllByRole('listitem')).toHaveLength(20),
    )
    await user.click(
      within(region).getByRole('button', { name: 'Ver más resultados' }),
    )
    await waitFor(() =>
      expect(within(region).getAllByRole('listitem')).toHaveLength(25),
    )
    expect(
      within(region).queryByRole('button', { name: 'Ver más resultados' }),
    ).toBeNull()
    expect(
      within(region).getByRole('link', { name: /Trabajo 005/u }),
    ).toHaveFocus()
  })

  it('keeps the projects of an archived customer to read, without offering a new one', async () => {
    const archived = buildParty({ archived: true })
    serveProjects({
      customers: [archived],
      projects: [
        buildProject({
          customer: {
            id: archived.id,
            name: archived.name,
            archived: true,
            role_active: true,
          },
        }),
      ],
    })
    renderApp([`/parties/${archived.id}`])
    const region = await projectsSection()
    expect(
      await within(region).findByRole('link', { name: /Cocina integral/u }),
    ).toBeVisible()
    expect(
      within(region).queryByRole('link', { name: 'Nuevo proyecto' }),
    ).toBeNull()
    expect(
      within(region).getByRole('link', { name: 'Ver todos' }),
    ).toBeVisible()
  })

  it('does not show the section, nor ask for it, for a party that is not a customer or without the permission', async () => {
    const server_ = serveProjects({ projects: [], customers: [vidrieria()] })
    renderApp([`/parties/${vidrieria().id}`])
    await partyHeading('Vidriería Norte')
    expect(screen.queryByRole('region', { name: 'Proyectos' })).toBeNull()
    expect(server_.listRequests).toEqual([])
  })

  it('does not ask for projects when the session cannot manage them', async () => {
    const server_ = serveProjects({
      session: operatorProjectSession({
        permissions: ['customers.manage'],
      }),
      projects: [],
    })
    renderApp([`/parties/${juan().id}`])
    await partyHeading('Juan Pérez')
    expect(screen.queryByRole('region', { name: 'Proyectos' })).toBeNull()
    expect(server_.listRequests).toEqual([])
  })

  it('uses the configured names and gender', async () => {
    serveProjects({ projects: [], session: adminProjectSession() })
    server.use(
      http.get(`${base}/settings/labels`, () =>
        HttpResponse.json(buildRenamedLabels()),
      ),
    )
    renderApp([`/parties/${juan().id}`])
    const region = await screen.findByRole('region', { name: 'Obras' })
    expect(
      await within(region).findByText('No hay obras para este comitente.'),
    ).toBeVisible()
    expect(
      within(region).getByRole('link', { name: 'Nueva obra' }),
    ).toBeVisible()
  })
})
