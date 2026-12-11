import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { base, problemResponse } from '@/test/company'
import { genericStages } from '@/test/configuration'
import { buildRenamedLabels } from '@/test/fixtures'
import { gate } from '@/test/gate'
import { server } from '@/test/msw/server'
import {
  buildCurrencyChange,
  buildProject,
  buildStageChange,
  projectUuid,
  serveProjects,
} from '@/test/projects'
import { renderApp } from '@/test/renderApp'

const stages = genericStages()
const project = buildProject()
const snapshot = (index: number, name?: string) => ({
  id: stages[index]!.id,
  name: name ?? stages[index]!.name,
  type: stages[index]!.type,
})
const stageHistory = [
  buildStageChange({
    id: projectUuid(903),
    from: snapshot(1, 'Aprobado (nombre viejo)'),
    to: snapshot(3),
    created_at: '2026-11-04T01:30:00Z',
    author: { id: projectUuid(7), name: 'Ana Gómez (desactivada)' },
  }),
  buildStageChange({
    id: projectUuid(902),
    from: snapshot(0),
    to: snapshot(1, 'Aprobado (nombre viejo)'),
    created_at: '2026-11-03T12:00:00Z',
  }),
  buildStageChange({
    id: projectUuid(901),
    from: null,
    to: snapshot(0, 'Presupuesto inicial'),
    created_at: '2026-11-02T12:00:00Z',
  }),
]
const section = (name: string) => screen.findByRole('region', { name })
const open = async (
  user: ReturnType<typeof userEvent.setup>,
  link: 'Etapas' | 'Moneda',
) => {
  await screen.findByRole('heading', { level: 1, name: /Cocina integral/u })
  await user.click(
    within(screen.getByRole('navigation', { name: 'Secciones' })).getByRole(
      'link',
      { name: link },
    ),
  )
}

// T-004-F203 (004/C-22, DD-F15, INV-F9, INV-F11): two histories, each with its own list and paging.
describe('project histories', () => {
  it('asks for nothing until a history is chosen, then only for that one', async () => {
    const user = userEvent.setup()
    const server_ = serveProjects({ projects: [project] })
    renderApp([`/projects/${project.id}`])
    await screen.findByRole('heading', { level: 1, name: /Cocina integral/u })
    expect(server_.historyRequests).toEqual([])
    await open(user, 'Moneda')
    await section('Historial de moneda')
    expect(server_.historyRequests.map((line) => line.split(' ')[0])).toEqual([
      'currency',
    ])
  })

  it('lists the stage changes newest first with the names and types as they were, author and date', async () => {
    const user = userEvent.setup()
    serveProjects({
      projects: [project],
      stageChanges: { [project.id]: stageHistory },
    })
    renderApp([`/projects/${project.id}`])
    await open(user, 'Etapas')
    const heading = await screen.findByRole('heading', {
      level: 2,
      name: 'Historial de etapas',
    })
    expect(heading).toHaveFocus()
    const rows = within(await section('Historial de etapas')).getAllByRole(
      'listitem',
    )
    expect(rows).toHaveLength(3)
    expect(rows[0]).toHaveTextContent('De Aprobado (nombre viejo) a Finalizado')
    expect(rows[0]).toHaveTextContent('Cerrado · Ganado')
    expect(rows[0]).toHaveTextContent('Ana Gómez (desactivada)')
    // 01:30 UTC is still the previous evening in Buenos Aires.
    expect(rows[0]).toHaveTextContent(/3\/11(\/2026)?, 22:30/u)
    expect(rows[2]).toHaveTextContent('Creado en Presupuesto inicial')
    expect(rows[2]).not.toHaveTextContent(/De .* a /u)
  })

  it('says the creation in the gender of the configured project', async () => {
    const user = userEvent.setup()
    serveProjects({
      projects: [project],
      stageChanges: { [project.id]: stageHistory },
    })
    server.use(
      http.get(`${base}/settings/labels`, () =>
        HttpResponse.json(buildRenamedLabels()),
      ),
    )
    renderApp([`/projects/${project.id}`])
    await open(user, 'Etapas')
    const rows = within(await section('Historial de etapas')).getAllByRole(
      'listitem',
    )
    expect(rows[2]).toHaveTextContent('Creada en Presupuesto inicial')
  })

  it('writes the currency changes literally, with the reason as it was typed and no conversion', async () => {
    const user = userEvent.setup()
    serveProjects({
      projects: [project],
      currencyChanges: {
        [project.id]: [
          buildCurrencyChange({
            reason: 'Paga en dólares\n  y  en efectivo',
          }),
        ],
      },
    })
    renderApp([`/projects/${project.id}`])
    await open(user, 'Moneda')
    const region = await section('Historial de moneda')
    const row = await within(region).findByRole('listitem')
    expect(row).toHaveTextContent('De ARS a USD')
    expect(row).toHaveTextContent('Ana Gómez')
    expect(within(row).getByText(/Paga en dólares/u).textContent).toBe(
      'Motivo: Paga en dólares\n  y  en efectivo',
    )
    expect(row).not.toHaveTextContent(/convert|equivale|cotizaci/iu)
  })

  it('says what is missing without inventing an event', async () => {
    const user = userEvent.setup()
    serveProjects({ projects: [project] })
    renderApp([`/projects/${project.id}`])
    await open(user, 'Moneda')
    expect(
      await screen.findByText('La moneda no cambió desde el alta.'),
    ).toBeVisible()
    await user.click(screen.getByRole('link', { name: 'Etapas' }))
    expect(
      await screen.findByText('No hay cambios de etapa para mostrar.'),
    ).toBeVisible()
    expect(
      within(
        screen.getByRole('region', { name: 'Historial de etapas' }),
      ).queryByRole('listitem'),
    ).toBeNull()
  })

  it('shows loading inside the section, and an error that keeps the record and the navigation', async () => {
    const user = userEvent.setup()
    const held = gate()
    let failing = true
    serveProjects({
      projects: [project],
      holdHistory: async () => held.opened,
      historyAnswer: () =>
        failing ? problemResponse('internal', 500) : undefined,
    })
    renderApp([`/projects/${project.id}`])
    await open(user, 'Etapas')
    expect(
      await screen.findByRole('region', {
        name: 'Cargando historial de etapas',
      }),
    ).toHaveAttribute('aria-busy', 'true')
    held.open()
    expect(
      await screen.findByText('No pudimos cargar esta información.'),
    ).toBeVisible()
    expect(
      screen.getByRole('heading', { level: 1, name: /Cocina integral/u }),
    ).toBeVisible()
    expect(screen.getByRole('link', { name: 'Moneda' })).toBeVisible()
    failing = false
    await user.click(screen.getByRole('button', { name: 'Reintentar' }))
    expect(
      await screen.findByText('No hay cambios de etapa para mostrar.'),
    ).toBeVisible()
  })

  it('pages in twenties, keeps the rows when the next page fails and never merges the two histories', async () => {
    const user = userEvent.setup()
    const many = Array.from({ length: 25 }, (_, index) =>
      buildStageChange({
        id: projectUuid(1_000 + index),
        from: snapshot(0),
        to: snapshot(1),
        created_at: `2026-11-${String(28 - (index % 25)).padStart(2, '0')}T12:00:00Z`,
      }),
    )
    let failing = true
    const server_ = serveProjects({
      projects: [project],
      stageChanges: { [project.id]: many },
      currencyChanges: { [project.id]: [buildCurrencyChange()] },
      historyAnswer: (kind, url) =>
        failing && kind === 'stage' && url.searchParams.get('offset') === '20'
          ? problemResponse('service_unavailable', 503)
          : undefined,
    })
    renderApp([`/projects/${project.id}`])
    await open(user, 'Etapas')
    const region = await section('Historial de etapas')
    await waitFor(() =>
      expect(within(region).getAllByRole('listitem')).toHaveLength(20),
    )
    await user.click(within(region).getByRole('button', { name: /Ver más/u }))
    expect(
      await within(region).findByText('No pudimos cargar más resultados.'),
    ).toBeVisible()
    expect(within(region).getAllByRole('listitem')).toHaveLength(20)
    failing = false
    await user.click(within(region).getByRole('button', { name: 'Reintentar' }))
    await waitFor(() =>
      expect(within(region).getAllByRole('listitem')).toHaveLength(25),
    )
    expect(
      server_.historyRequests.every((line) => line.startsWith('stage')),
    ).toBe(true)
  })

  it('hands the focus to the section heading when the last page brings nothing new', async () => {
    const user = userEvent.setup()
    const twenty = Array.from({ length: 20 }, (_, index) =>
      buildStageChange({
        id: projectUuid(1_000 + index),
        from: snapshot(0),
        to: snapshot(1),
      }),
    )
    serveProjects({
      projects: [project],
      historyAnswer: (_kind, url) =>
        HttpResponse.json(
          url.searchParams.get('offset') === '20'
            ? { items: [], has_more: false }
            : { items: twenty, has_more: true },
        ),
    })
    renderApp([`/projects/${project.id}`])
    await open(user, 'Etapas')
    const region = await section('Historial de etapas')
    await user.click(
      await within(region).findByRole('button', { name: /Ver más/u }),
    )
    await waitFor(() =>
      expect(
        screen.getByRole('heading', { level: 2, name: 'Historial de etapas' }),
      ).toHaveFocus(),
    )
    expect(
      within(region).queryByRole('button', { name: /Ver más/u }),
    ).toBeNull()
  })

  it('also shows both histories for an archived project', async () => {
    const user = userEvent.setup()
    const archived = buildProject({ archived: true })
    serveProjects({
      projects: [archived],
      currencyChanges: { [archived.id]: [buildCurrencyChange()] },
    })
    renderApp([`/projects/${archived.id}`])
    await open(user, 'Moneda')
    expect(await screen.findByText('De ARS a USD')).toBeVisible()
  })

  it('shows the new currency event after a correction, without a stale list', async () => {
    const user = userEvent.setup()
    serveProjects({ projects: [project] })
    renderApp([`/projects/${project.id}?section=currency`], {
      configureQueryClient: (client) =>
        client.setDefaultOptions({
          ...client.getDefaultOptions(),
          queries: { ...client.getDefaultOptions().queries, gcTime: 60_000 },
        }),
    })
    expect(
      await screen.findByText('La moneda no cambió desde el alta.'),
    ).toBeVisible()
    await user.click(screen.getByRole('link', { name: 'Editar' }))
    await user.click(await screen.findByRole('radio', { name: 'USD' }))
    await user.type(
      screen.getByRole('textbox', { name: 'Motivo del cambio de moneda' }),
      'Cobra en dólares',
    )
    await user.click(screen.getByRole('button', { name: 'Guardar' }))
    await user.click(
      await screen.findByRole('button', { name: 'Cambiar moneda y guardar' }),
    )
    await screen.findByRole('heading', { level: 1, name: /Cocina integral/u })
    await user.click(screen.getByRole('link', { name: 'Moneda' }))
    expect(await screen.findByText('De ARS a USD')).toBeVisible()
    expect(screen.getByText('Motivo: Cobra en dólares')).toBeVisible()
  })
})
