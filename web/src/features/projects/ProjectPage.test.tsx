import { act, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { queryKeys } from '@/api/queryKeys'
import { base, problemResponse } from '@/test/company'
import { genericStages } from '@/test/configuration'
import { buildRenamedLabels } from '@/test/fixtures'
import { server } from '@/test/msw/server'
import { juan } from '@/test/parties'
import {
  adminProjectSession,
  buildProject,
  operatorProjectSession,
  projectUuid,
  serveProjects,
  stageReference,
} from '@/test/projects'
import { renderApp } from '@/test/renderApp'

const project = buildProject({
  address: 'Calle Falsa 123',
  description: 'Con isla\ny dos piletas',
  estimated_delivery_date: '2026-12-24',
})
const title = (item = project) => `${item.number} · ${item.name}`
const h1 = (name: string | RegExp) =>
  screen.findByRole('heading', { level: 1, name })

// T-004-F103 (004/S-26, FR-002, INV-F7, INV-F11, ui.md §14.3): the record of a project, read from the server.
describe('project record', () => {
  it('shows loading and then the data of the project, with the number first', async () => {
    serveProjects({ projects: [project] })
    renderApp([`/projects/${project.id}`])
    expect(
      await screen.findByRole('region', { name: 'Cargando proyecto' }),
    ).toHaveAttribute('aria-busy', 'true')
    expect(await h1(title())).toBeVisible()
    expect(document.title).toBe(`${title()} · Empresa de prueba`)
    expect(screen.getByText('Juan Pérez')).toBeVisible()
    expect(screen.getByText('Presupuesto · Abierta')).toBeVisible()
    expect(screen.getByText('Entrega estimada: 24/12/2026')).toBeVisible()
    const data = screen.getByRole('region', { name: 'Datos' })
    expect(within(data).getByText('Calle Falsa 123')).toBeVisible()
    expect(within(data).getByText(/Con isla/u)).toBeVisible()
    expect(within(data).getByText('ARS')).toBeVisible()
    expect(within(data).queryByText('Cargado en curso')).toBeNull()
    expect(screen.getByRole('link', { name: '← Proyectos' })).toHaveAttribute(
      'href',
      '/projects',
    )
  })

  it('writes the missing values in words, never as zero or an invented date', async () => {
    const bare = buildProject()
    serveProjects({ projects: [bare] })
    renderApp([`/projects/${bare.id}`])
    await h1(title(bare))
    const data = screen.getByRole('region', { name: 'Datos' })
    expect(within(data).getByText('Sin dirección')).toBeVisible()
    expect(within(data).getByText('Sin fecha de entrega')).toBeVisible()
    expect(within(data).getByText('Sin descripción')).toBeVisible()
    expect(screen.queryByText(/ARS 0|0,00/u)).toBeNull()
  })

  it('shows created and updated in the company time zone, and the origin only for loaded-in-progress work', async () => {
    const ongoing = buildProject({
      origin: 'ongoing',
      created_at: '2026-11-02T01:30:00Z',
      updated_at: '2026-11-03T12:00:00Z',
    })
    serveProjects({ projects: [ongoing] })
    renderApp([`/projects/${ongoing.id}`])
    await h1(title(ongoing))
    const data = screen.getByRole('region', { name: 'Datos' })
    expect(within(data).getByText('Cargado en curso')).toBeVisible()
    // 01:30 UTC is still the previous evening in Buenos Aires.
    expect(within(data).getByText(/^1\/11(\/2026)?, 22:30$/u)).toBeVisible()
    expect(within(data).getByText(/^3\/11(\/2026)?, 09:00$/u)).toBeVisible()
  })

  it('names the stage by type, and says overdue and archived in words', async () => {
    const odd = buildProject({
      stage: { ...stageReference(genericStages()[4]!), name: 'Ganado' },
      closed: true,
      delivery_overdue: true,
      archived: true,
    })
    serveProjects({ projects: [odd] })
    renderApp([`/projects/${odd.id}`])
    await h1(title(odd))
    expect(screen.getByText('Ganado · Cerrado · Perdido')).toBeVisible()
    expect(screen.getByText('Entrega atrasada')).toBeVisible()
    expect(
      screen.getByText(
        'Archivado: solo consulta. Para agregar o editar, restauralo.',
      ),
    ).toBeVisible()
    expect(screen.getByRole('button', { name: 'Restaurar' })).toBeVisible()
    expect(
      screen.queryByRole('button', {
        name: /Archivar|Editar|Cambiar etapa/u,
      }),
    ).toBeNull()
    expect(screen.queryByRole('link', { name: 'Editar' })).toBeNull()
  })

  it('flags an archived customer or a retired role without guessing other roles', async () => {
    const retired = buildProject({
      customer: {
        id: juan().id,
        name: juan().name,
        archived: true,
        role_active: false,
      },
    })
    serveProjects({ projects: [retired] })
    renderApp([`/projects/${retired.id}`])
    await h1(title(retired))
    expect(
      screen.getByText('Cliente archivado · Rol de cliente retirado'),
    ).toBeVisible()
  })

  it('uses the configured names and gender', async () => {
    serveProjects({ projects: [] })
    server.use(
      http.get(`${base}/settings/labels`, () =>
        HttpResponse.json(buildRenamedLabels()),
      ),
    )
    renderApp([`/projects/${projectUuid(77)}`])
    expect(await h1('No encontramos esta obra.')).toBeVisible()
    expect(
      screen.getByRole('link', { name: 'Volver a obras' }),
    ).toHaveAttribute('href', '/projects')
  })

  // T-004-F301 review (004/ui.md §3.1): the origin concords with the configured project.
  it('says the origin in the gender of the configured project', async () => {
    const ongoing = buildProject({ origin: 'ongoing' })
    serveProjects({ projects: [ongoing] })
    server.use(
      http.get(`${base}/settings/labels`, () =>
        HttpResponse.json(buildRenamedLabels()),
      ),
    )
    renderApp([`/projects/${ongoing.id}`])
    await h1(title(ongoing))
    expect(
      within(screen.getByRole('region', { name: 'Datos' })).getByText(
        'Cargada en curso',
      ),
    ).toBeVisible()
  })

  describe('availability of the money sections (the server says false, not zero)', () => {
    it('tells the administrator, in each section, that it is not available yet, and asks for nothing financial', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({
        session: adminProjectSession(),
        projects: [project],
      })
      const { router } = renderApp([`/projects/${project.id}`])
      await h1(title())
      const sections = screen.getByRole('navigation', { name: 'Secciones' })
      expect(
        within(sections)
          .getAllByRole('link')
          .map((link) => link.textContent),
      ).toEqual([
        'Datos',
        'Etapas',
        'Moneda',
        'Notas',
        'Archivos',
        'Comercial',
        'Cuotas',
        'Costos',
      ])
      expect(
        within(sections).getByRole('link', { name: 'Datos' }),
      ).toHaveAttribute('aria-current', 'page')
      await user.click(
        within(sections).getByRole('link', { name: 'Comercial' }),
      )
      const heading = await screen.findByRole('heading', {
        level: 2,
        name: 'Comercial',
      })
      expect(heading).toHaveFocus()
      expect(router.state.location.search).toBe('?section=commercial')
      expect(
        screen.getByText(
          'Todavía no disponible. Podés seguir usando los datos, las etapas, las notas y los archivos.',
        ),
      ).toBeVisible()
      await user.click(within(sections).getByRole('link', { name: 'Costos' }))
      expect(
        await screen.findByRole('heading', { level: 2, name: 'Costos' }),
      ).toHaveFocus()
      expect(screen.getByText(/^Todavía no disponible/u)).toBeVisible()
      expect(screen.queryByText(/ARS 0|USD 0|0,00|%/u)).toBeNull()
      expect(server_.forbiddenRequests).toEqual([])
    })

    it('never offers costs to the operator, and a direct link only says there is no permission', async () => {
      const server_ = serveProjects({
        session: operatorProjectSession(),
        projects: [project],
      })
      renderApp([`/projects/${project.id}?section=costs`])
      await h1(title())
      const sections = screen.getByRole('navigation', { name: 'Secciones' })
      expect(
        within(sections)
          .getAllByRole('link')
          .map((link) => link.textContent),
      ).toEqual([
        'Datos',
        'Etapas',
        'Moneda',
        'Notas',
        'Archivos',
        'Comercial',
        'Cuotas',
      ])
      // Reached by the URL, the region only says there is no permission.
      expect(
        screen.getByRole('heading', { level: 2, name: 'Costos' }),
      ).toBeVisible()
      expect(screen.getByText('Sin permiso.')).toBeVisible()
      expect(screen.queryByText(/Todavía no disponible/u)).toBeNull()
      expect(server_.forbiddenRequests).toEqual([])
    })

    it('does not offer a section that is available but not built yet', async () => {
      const live = buildProject({
        capabilities: {
          financial_summary: true,
          adjustment_history: true,
          adjustments: true,
          payment_schedule: true,
          costs: true,
        },
      })
      const server_ = serveProjects({ projects: [live] })
      renderApp([`/projects/${live.id}`])
      await h1(title(live))
      expect(
        within(screen.getByRole('navigation', { name: 'Secciones' }))
          .getAllByRole('link')
          .map((link) => link.textContent),
      ).toEqual(['Datos', 'Etapas', 'Moneda', 'Notas', 'Archivos'])
      expect(server_.forbiddenRequests).toEqual([])
    })
  })

  it('keeps the warnings that the server returned, in words', async () => {
    serveProjects({
      projects: [project],
      warnings: ['draft_quotes_currency_changed', 'sent_quotes_invalidated'],
    })
    renderApp([`/projects/${project.id}`])
    await h1(title())
    expect(
      screen.getByText(
        'Se actualizó la moneda de los borradores. Revisá sus precios.',
      ),
    ).toBeVisible()
    expect(
      screen.getByText(
        'Los presupuestos enviados anteriores ya no se pueden aprobar y sus enlaces se revocaron. Emití uno nuevo con sus propias fechas.',
      ),
    ).toBeVisible()
  })

  describe('errors', () => {
    it.each([
      ['an unknown id', projectUuid(404)],
      ['a malformed id', 'no-es-un-id'],
    ])('answers the same neutral text for %s', async (_label, id) => {
      serveProjects({ projects: [project] })
      renderApp([`/projects/${id}`])
      expect(await h1('No encontramos este proyecto.')).toBeVisible()
      expect(
        screen.getByRole('link', { name: 'Volver a proyectos' }),
      ).toHaveAttribute('href', '/projects')
      expect(screen.queryByText(/otra empresa/iu)).toBeNull()
    })

    it('shows the forbidden state only after the server refuses and the session lacks the permission', async () => {
      serveProjects({
        session: { ...adminProjectSession(), permissions: [] },
        projects: [project],
        detailAnswer: () => problemResponse('forbidden', 403),
      })
      renderApp([`/projects/${project.id}`])
      expect(
        await screen.findByRole('heading', {
          name: 'No tenés acceso a esta sección',
        }),
      ).toBeVisible()
    })

    it('retries a failed first read in place', async () => {
      const user = userEvent.setup()
      let attempts = 0
      serveProjects({
        projects: [project],
        detailAnswer: () =>
          ++attempts === 1 ? problemResponse('internal', 500) : undefined,
      })
      renderApp([`/projects/${project.id}`])
      expect(
        await screen.findByText('No pudimos cargar esta información.'),
      ).toBeVisible()
      expect(screen.getByRole('link', { name: '← Proyectos' })).toBeVisible()
      await user.click(screen.getByRole('button', { name: 'Reintentar' }))
      expect(await h1(title())).toBeVisible()
    })

    it('keeps the last data, marked, when a refresh fails', async () => {
      let failing = false
      serveProjects({
        projects: [project],
        detailAnswer: () =>
          failing ? problemResponse('service_unavailable', 503) : undefined,
      })
      const { queryClient } = renderApp([`/projects/${project.id}`])
      await h1(title())
      failing = true
      await act(async () => {
        await queryClient.invalidateQueries({
          queryKey: queryKeys.projects.detail(project.id),
        })
      })
      expect(
        await screen.findByText('No pudimos actualizar esta información.'),
      ).toBeVisible()
      expect(
        screen.getByRole('heading', { level: 1, name: title() }),
      ).toBeVisible()
      expect(screen.getByText('Calle Falsa 123')).toBeVisible()
    })
  })
})
