import { act, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import type { Project, Stage } from '@/api/types'
import { base, problemResponse } from '@/test/company'
import { genericStages } from '@/test/configuration'
import { buildRenamedLabels } from '@/test/fixtures'
import { gate } from '@/test/gate'
import { server } from '@/test/msw/server'
import {
  buildProject,
  generatedProjects,
  projectUuid,
  serveProjects,
  stageReference,
} from '@/test/projects'
import { renderApp } from '@/test/renderApp'
import { mockViewport } from '@/test/viewport'

const stages = genericStages()
// n projects P-xxxx of stage `index`, with ids that never collide with another stage's.
function inStage(index: number, count: number, stageList = stages): Project[] {
  return generatedProjects(count).map((project, position) => ({
    ...project,
    id: projectUuid(index * 1_000 + position),
    number: `P-${index}${String(position + 1).padStart(3, '0')}`,
    name: `Trabajo ${stageList[index]!.name} ${position + 1}`,
    stage: stageReference(stageList[index]!),
    closed: stageList[index]!.type !== 'open',
  }))
}
const column = (name: string) => screen.findByRole('region', { name })
const stageRequests = (server_: { listRequests: URL[] }) =>
  server_.listRequests.map((url) => url.searchParams.get('stage_id'))
const heading = () =>
  screen.findByRole('heading', { level: 1, name: 'Proyectos' })
const live = () =>
  screen
    .getAllByRole('status')
    .map((region) => region.textContent ?? '')
    .join('|')

// T-004-F201 (004/INV-F3, INV-F9, DD-F4, DD-F5, P-F1 A, P-F2 A): the board shows the work by stage.
describe('projects board', () => {
  it('shows one column per stage by position, never by name, and asks only the first three', async () => {
    const deceptive: Stage[] = [
      { ...stages[2]!, position: 3, name: 'Cierre', type: 'open' },
      { ...stages[0]!, position: 1, name: 'Ganado', type: 'open' },
      { ...stages[1]!, position: 2, name: 'Perdido', type: 'open' },
      { ...stages[3]!, position: 4 },
      { ...stages[4]!, position: 5 },
    ]
    const server_ = serveProjects({ stages: deceptive, projects: [] })
    renderApp(['/projects'])
    await heading()
    await screen.findAllByText('No hay proyectos en esta etapa.')
    const names = screen
      .getAllByRole('heading', { level: 2 })
      .map((item) => item.textContent)
    expect(names).toEqual([
      'Resultados',
      'Ganado',
      'Perdido',
      'Cierre',
      'Finalizado',
      'Perdido',
    ])
    expect(stageRequests(server_).sort()).toEqual(
      [stages[0]!.id, stages[1]!.id, stages[2]!.id].sort(),
    )
    expect(
      server_.listRequests.some((url) => !url.searchParams.has('stage_id')),
    ).toBe(false)
  })

  it('does not ask for the stages beyond the third until "Cargar etapa", and never says zero for them', async () => {
    const user = userEvent.setup()
    const server_ = serveProjects({ projects: inStage(3, 2) })
    renderApp(['/projects'])
    await heading()
    await screen.findAllByText('No hay proyectos en esta etapa.')
    const idle = within(await column('Finalizado'))
    expect(idle.queryByText(/cargados|0/u)).toBeNull()
    expect(
      screen.getByRole('button', { name: 'Cargar etapa Perdido' }),
    ).toBeVisible()
    expect(stageRequests(server_)).not.toContain(stages[3]!.id)
    await user.click(
      screen.getByRole('button', { name: 'Cargar etapa Finalizado' }),
    )
    expect(await idle.findByText('2 cargados')).toBeVisible()
    expect(stageRequests(server_)).toContain(stages[3]!.id)
    expect(stageRequests(server_)).not.toContain(stages[4]!.id)
  })

  it('sends every filter with each stage and keeps the same source as the list', async () => {
    const server_ = serveProjects({ projects: [] })
    renderApp([
      `/projects?status=open&overdue=1&archived=include&customer_id=${projectUuid(77)}`,
    ])
    await heading()
    await screen.findAllByText('No encontramos resultados con estos filtros.')
    expect(server_.listRequests).toHaveLength(3)
    for (const url of server_.listRequests) {
      expect(url.searchParams.get('status')).toBe('open')
      expect(url.searchParams.get('overdue')).toBe('true')
      expect(url.searchParams.get('archived')).toBe('include')
      expect(url.searchParams.get('customer_id')).toBe(projectUuid(77))
      expect(url.searchParams.get('limit')).toBe('20')
    }
  })

  it('filters by one stage and shows only that column', async () => {
    const server_ = serveProjects({ projects: inStage(1, 2) })
    renderApp([`/projects?stage_id=${stages[1]!.id}`])
    await heading()
    expect(await screen.findByText('2 cargados')).toBeVisible()
    expect(
      screen
        .getAllByRole('heading', { level: 2 })
        .map((item) => item.textContent),
    ).toEqual(['Resultados', 'Aprobado'])
    expect(stageRequests(server_)).toEqual([stages[1]!.id])
  })

  it('switches between Tablero and Lista with the same filters, and keeps the explicit list', async () => {
    const user = userEvent.setup()
    const server_ = serveProjects({ projects: inStage(0, 2) })
    const { router } = renderApp(['/projects?status=open'])
    await heading()
    expect(screen.getByRole('button', { name: 'Tablero' })).toHaveAttribute(
      'aria-pressed',
      'true',
    )
    await user.click(screen.getByRole('button', { name: 'Lista' }))
    expect(router.state.location.search).toBe('?view=list&status=open')
    const resultList = await screen.findByRole('list', { name: 'Resultados' })
    expect(within(resultList).getAllByRole('listitem')).toHaveLength(2)
    expect(server_.listRequests.at(-1)?.searchParams.has('stage_id')).toBe(
      false,
    )
    expect(screen.queryByRole('region', { name: 'Presupuesto' })).toBeNull()
    await user.click(screen.getByRole('button', { name: 'Tablero' }))
    expect(router.state.location.search).toBe('?status=open')
    expect(
      await screen.findByRole('region', { name: 'Presupuesto' }),
    ).toBeVisible()
  })

  describe('independent columns', () => {
    it('keeps each column in its own state while the others stay usable', async () => {
      const user = userEvent.setup()
      const held = gate()
      let broken = true
      const server_ = serveProjects({
        projects: inStage(0, 2),
        holdList: async (url) => {
          if (url.searchParams.get('stage_id') === stages[1]!.id)
            await held.opened
        },
        listAnswer: (url) =>
          broken && url.searchParams.get('stage_id') === stages[2]!.id
            ? problemResponse('internal', 500)
            : undefined,
      })
      renderApp(['/projects'])
      await heading()
      expect(
        await within(await column('Presupuesto')).findByText('2 cargados'),
      ).toBeVisible()
      expect(
        within(await column('Aprobado')).getByRole('group', {
          name: 'Cargando Aprobado',
        }),
      ).toHaveAttribute('aria-busy', 'true')
      const failed = within(await column('En curso'))
      expect(
        await failed.findByText('No pudimos cargar esta información.'),
      ).toBeVisible()
      expect(
        within(await column('Presupuesto')).getByRole('link', {
          name: /Trabajo Presupuesto 1/u,
        }),
      ).toBeVisible()
      broken = false
      await user.click(failed.getByRole('button', { name: 'Reintentar' }))
      expect(
        await failed.findByText('No hay proyectos en esta etapa.'),
      ).toBeVisible()
      held.open()
      expect(
        await within(await column('Aprobado')).findByText(
          'No hay proyectos en esta etapa.',
        ),
      ).toBeVisible()
      expect(
        stageRequests(server_).filter((id) => id === stages[2]!.id),
      ).toHaveLength(2)
    })

    it('says an empty column with the configured name of the projects', async () => {
      serveProjects({ projects: [] })
      server.use(
        http.get(`${base}/settings/labels`, () =>
          HttpResponse.json(buildRenamedLabels()),
        ),
      )
      renderApp(['/projects'])
      expect(
        (await screen.findAllByText('No hay obras en esta etapa.')).length,
      ).toBeGreaterThan(0)
    })

    it('invites to create in an empty column and explains where the new one starts', async () => {
      serveProjects({ projects: [] })
      renderApp(['/projects'])
      await heading()
      await screen.findAllByText('No hay proyectos en esta etapa.')
      expect(
        within(await column('Presupuesto')).getByRole('link', {
          name: 'Nuevo proyecto',
        }),
      ).toHaveAttribute('href', '/projects/new')
      expect(
        within(await column('Presupuesto')).queryByText(/etapa inicial/u),
      ).toBeNull()
      expect(
        within(await column('Aprobado')).getByText(
          'Se crea en la etapa inicial «Presupuesto».',
        ),
      ).toBeVisible()
    })

    it('offers to clear the filters in an empty column when a filter is active', async () => {
      const user = userEvent.setup()
      const { router } = renderApp(['/projects?status=open'])
      serveProjects({ projects: [] })
      await heading()
      await screen.findAllByText('No encontramos resultados con estos filtros.')
      await user.click(
        within(await column('Presupuesto')).getByRole('button', {
          name: 'Limpiar filtros',
        }),
      )
      expect(router.state.location.search).toBe('')
    })

    it('says the archived and overdue rows in words, with the address on demand and not inside the link', async () => {
      const user = userEvent.setup()
      const address = 'x'.repeat(300)
      serveProjects({
        projects: [
          buildProject({
            number: 'P-0001',
            address,
            delivery_overdue: true,
          }),
        ],
      })
      renderApp(['/projects'])
      const link = await screen.findByRole('link', {
        name: 'P-0001 · Cocina integral',
      })
      const toggle = screen.getByRole('button', {
        name: 'Ver dirección de P-0001',
      })
      expect(link.contains(toggle)).toBe(false)
      expect(screen.getByText(address)).not.toBeVisible()
      await user.click(toggle)
      expect(toggle).toHaveAttribute('aria-expanded', 'true')
      expect(screen.getByText(address)).toBeVisible()
      expect(screen.getByText('Entrega atrasada')).toBeVisible()
    })
  })

  describe('more rows per column', () => {
    it('adds the next page of one column only, without repeating a row', async () => {
      const user = userEvent.setup()
      const all = inStage(0, 21)
      const server_ = serveProjects({
        projects: all,
        listAnswer: (url) =>
          url.searchParams.get('stage_id') === stages[0]!.id &&
          url.searchParams.get('offset') === '20'
            ? HttpResponse.json({
                items: [all[1]!, all[0]!],
                has_more: false,
              })
            : undefined,
      })
      renderApp(['/projects'])
      await heading()
      const presupuesto = within(await column('Presupuesto'))
      expect(
        await presupuesto.findByText('20 cargados · Hay más'),
      ).toBeVisible()
      await user.click(
        presupuesto.getByRole('button', {
          name: 'Ver más resultados de Presupuesto',
        }),
      )
      expect(await presupuesto.findByText('21 cargados')).toBeVisible()
      expect(
        server_.listRequests
          .filter((url) => url.searchParams.get('offset') === '20')
          .map((url) => url.searchParams.get('stage_id')),
      ).toEqual([stages[0]!.id])
    })

    it('hands the focus to the column heading when its last page brings nothing, and says which column', async () => {
      const user = userEvent.setup()
      const all = inStage(0, 20)
      serveProjects({
        projects: all,
        listAnswer: (url) =>
          url.searchParams.get('stage_id') !== stages[0]!.id
            ? undefined
            : url.searchParams.get('offset') === '20'
              ? HttpResponse.json({ items: [all[0]!], has_more: false })
              : HttpResponse.json({
                  items: all.slice().reverse(),
                  has_more: true,
                }),
      })
      renderApp(['/projects'])
      await heading()
      const presupuesto = within(await column('Presupuesto'))
      await user.click(
        await presupuesto.findByRole('button', {
          name: 'Ver más resultados de Presupuesto',
        }),
      )
      await waitFor(() =>
        expect(
          screen.getByRole('heading', { level: 2, name: 'Presupuesto' }),
        ).toHaveFocus(),
      )
      expect(live()).toContain('Presupuesto: No hay más resultados.')
    })

    it('never takes the focus from a person who moved it while a column loaded', async () => {
      const held = gate()
      const user = userEvent.setup()
      serveProjects({
        projects: inStage(0, 25),
        holdList: async (url) => {
          if (url.searchParams.get('offset') === '20') await held.opened
        },
      })
      renderApp(['/projects'])
      await heading()
      const presupuesto = within(await column('Presupuesto'))
      await user.click(
        await presupuesto.findByRole('button', {
          name: 'Ver más resultados de Presupuesto',
        }),
      )
      const searchBox = screen.getByRole('searchbox', {
        name: 'Buscar por nombre, número o dirección',
      })
      searchBox.focus()
      held.open()
      expect(await presupuesto.findByText('25 cargados')).toBeVisible()
      expect(searchBox).toHaveFocus()
    })

    it('keeps the rows when the next page fails and retries only that column', async () => {
      const user = userEvent.setup()
      let failing = true
      serveProjects({
        projects: inStage(0, 25),
        listAnswer: (url) =>
          failing && url.searchParams.get('offset') === '20'
            ? problemResponse('service_unavailable', 503)
            : undefined,
      })
      renderApp(['/projects'])
      await heading()
      const presupuesto = within(await column('Presupuesto'))
      await user.click(
        await presupuesto.findByRole('button', {
          name: 'Ver más resultados de Presupuesto',
        }),
      )
      expect(
        await presupuesto.findByText('No pudimos cargar más resultados.'),
      ).toBeVisible()
      expect(presupuesto.getAllByRole('listitem')).toHaveLength(20)
      failing = false
      await user.click(presupuesto.getByRole('button', { name: 'Reintentar' }))
      expect(await presupuesto.findByText('25 cargados')).toBeVisible()
    })
  })

  describe('stage list errors', () => {
    it('blocks the board with its own retry and leaves the list available', async () => {
      const user = userEvent.setup()
      serveProjects({ projects: inStage(0, 1) })
      let failing = true
      server.use(
        http.get(`${base}/stages`, () =>
          failing
            ? problemResponse('internal', 500)
            : HttpResponse.json({ items: stages }),
        ),
      )
      renderApp(['/projects'])
      await heading()
      expect(
        await screen.findByText('No pudimos cargar esta información.'),
      ).toBeVisible()
      await user.click(screen.getByRole('button', { name: 'Lista' }))
      expect(
        await screen.findByRole('link', { name: /Trabajo Presupuesto 1/u }),
      ).toBeVisible()
      await user.click(screen.getByRole('button', { name: 'Tablero' }))
      failing = false
      await user.click(
        await screen.findByRole('button', { name: 'Reintentar' }),
      )
      expect(
        await within(await column('Presupuesto')).findByText('1 cargados'),
      ).toBeVisible()
    })
  })

  describe('narrow screens', () => {
    it('shows one stage at a time without touching the URL, and brings every column back when it widens', async () => {
      const user = userEvent.setup()
      const viewport = mockViewport(390)
      const server_ = serveProjects({
        projects: [...inStage(0, 2), ...inStage(2, 1)],
      })
      const { router } = renderApp(['/projects?status=open'])
      await heading()
      const picker = await screen.findByRole('combobox', {
        name: 'Etapa del tablero',
      })
      expect(picker).toHaveValue(stages[0]!.id)
      expect(
        await within(await column('Presupuesto')).findByText('2 cargados'),
      ).toBeVisible()
      expect(screen.queryByRole('region', { name: 'Aprobado' })).toBeNull()
      expect(stageRequests(server_)).toEqual([stages[0]!.id])
      await user.selectOptions(picker, stages[2]!.id)
      expect(
        await within(await column('En curso')).findByText('1 cargados'),
      ).toBeVisible()
      expect(screen.queryByRole('region', { name: 'Presupuesto' })).toBeNull()
      expect(live()).toContain('Mostrando «En curso».')
      expect(router.state.location.search).toBe('?status=open')
      expect(stageRequests(server_)).toEqual([stages[0]!.id, stages[2]!.id])

      act(() => viewport.set(1200))
      expect(
        await screen.findByRole('region', { name: 'Presupuesto' }),
      ).toBeVisible()
      expect(screen.getByRole('region', { name: 'Perdido' })).toBeVisible()
      expect(
        screen.getByRole('button', { name: 'Cargar etapa Finalizado' }),
      ).toBeVisible()
      expect(
        screen.queryByRole('combobox', { name: 'Etapa del tablero' }),
      ).toBeNull()
      expect(router.state.location.search).toBe('?status=open')
      expect(screen.getByRole('combobox', { name: 'Estado' })).toHaveValue(
        'open',
      )
    })

    it('falls back to a valid stage and says so when the chosen one is retired', async () => {
      const user = userEvent.setup()
      mockViewport(390)
      const list = genericStages()
      const { queryClient } = renderApp(['/projects'])
      serveProjects({ stages: list, projects: [] })
      await heading()
      const picker = await screen.findByRole('combobox', {
        name: 'Etapa del tablero',
      })
      await user.selectOptions(picker, stages[2]!.id)
      await within(await column('En curso')).findByText(
        'No hay proyectos en esta etapa.',
      )
      list.splice(2, 1)
      list.forEach((stage, index) => {
        stage.position = index + 1
      })
      await act(async () => {
        await queryClient.invalidateQueries({
          queryKey: ['settings', 'stages'],
        })
      })
      expect(
        await screen.findByRole('region', { name: 'Presupuesto' }),
      ).toBeVisible()
      expect(live()).toContain(
        'La etapa elegida ya no está disponible. Mostramos «Presupuesto».',
      )
      expect(screen.queryByRole('option', { name: 'En curso' })).toBeNull()
    })

    it('shows a single column without a picker when the filter already names the stage', async () => {
      mockViewport(390)
      serveProjects({ projects: inStage(1, 1) })
      renderApp([`/projects?stage_id=${stages[1]!.id}`])
      await heading()
      expect(
        await within(await column('Aprobado')).findByText('1 cargados'),
      ).toBeVisible()
      expect(
        screen.queryByRole('combobox', { name: 'Etapa del tablero' }),
      ).toBeNull()
    })
  })

  // T-004-F201 (004/returnTo, F1 review): a card of the board opens the record with the way back, and the
  // view and filters of the board survive the return.
  it('brings the person back to the same board and view after opening a record', async () => {
    const user = userEvent.setup()
    const project = inStage(0, 1)[0]!
    serveProjects({ projects: [project] })
    const { router } = renderApp(['/projects?status=open'])
    await user.click(
      await screen.findByRole('link', {
        name: new RegExp(project.number, 'u'),
      }),
    )
    await screen.findByRole('heading', { level: 1, name: /Trabajo/u })
    await user.click(screen.getByRole('link', { name: '← Proyectos' }))
    await heading()
    expect(router.state.location.pathname).toBe('/projects')
    expect(router.state.location.search).toBe('?status=open')
  })
})
