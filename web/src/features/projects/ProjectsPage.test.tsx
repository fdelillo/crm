import { act, fireEvent, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { focusManager } from '@tanstack/react-query'
import { http, HttpResponse } from 'msw'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Project } from '@/api/types'
import { base, problemResponse } from '@/test/company'
import { genericStages } from '@/test/configuration'
import { buildRenamedLabels } from '@/test/fixtures'
import { gate } from '@/test/gate'
import { server } from '@/test/msw/server'
import { juan, laura, vidrieria } from '@/test/parties'
import {
  adminProjectSession,
  buildProject,
  generatedProjects,
  operatorProjectSession,
  projectUuid,
  serveProjects,
  stageReference,
} from '@/test/projects'
import { renderApp } from '@/test/renderApp'

const heading = () =>
  screen.findByRole('heading', { level: 1, name: 'Proyectos' })
const resultsList = () => screen.getByRole('list', { name: 'Resultados' })
const rows = () => within(resultsList()).getAllByRole('listitem')
const search = () =>
  screen.getByRole('searchbox', {
    name: 'Buscar por nombre, número o dirección',
  })
const moreButton = () =>
  screen.getByRole('button', { name: /Ver más resultados|Cargando más/ })
const liveText = () =>
  screen
    .getAllByRole('status')
    .map((region) => region.textContent ?? '')
    .join('|')

// T-004-F102 (004/INV-F1, INV-F3, INV-F9, INV-F11): the list of projects as the person sees it.
describe('projects list', () => {
  beforeEach(() => {
    vi.useRealTimers()
  })

  it('shows loading, announces the settled results and lists newest first without money', async () => {
    const held = gate()
    const projects = [
      buildProject({
        id: projectUuid(1),
        number: 'P-0001',
        name: 'Cocina integral',
        estimated_delivery_date: '2026-12-24',
      }),
      buildProject({
        id: projectUuid(2),
        number: 'P-0002',
        name: 'Baño de visitas',
        currency: 'USD',
        customer: {
          id: vidrieria().id,
          name: vidrieria().name,
          archived: false,
          role_active: true,
        },
      }),
    ]
    serveProjects({ projects, holdList: () => held.opened })
    renderApp(['/projects?view=list'])
    await heading()
    expect(
      await screen.findByRole('region', { name: 'Cargando proyectos' }),
    ).toHaveAttribute('aria-busy', 'true')
    held.open()
    await screen.findByRole('link', { name: 'P-0002 · Baño de visitas' })
    const [newest, oldest] = rows()
    expect(within(newest!).getByRole('link')).toHaveTextContent(
      'P-0002 · Baño de visitas',
    )
    expect(newest).toHaveTextContent('Vidriería Norte')
    expect(newest).toHaveTextContent('Sin fecha de entrega')
    expect(newest).toHaveTextContent('Presupuesto')
    expect(newest).toHaveTextContent('Abierta')
    expect(newest).toHaveTextContent('USD')
    expect(oldest).toHaveTextContent('Entrega estimada: 24/12/2026')
    expect(oldest).toHaveTextContent('Juan Pérez')
    expect(resultsList()).toHaveTextContent(/^(?!.*\d+,\d{2})/)
    expect(screen.getByText('2 cargados')).toBeVisible()
    expect(liveText()).toContain('2 cargados.')
    expect(document.title).toBe('Proyectos · Empresa de prueba')
  })

  it.each([
    ['administrator', adminProjectSession],
    ['operator', operatorProjectSession],
  ])('opens a project from the list for the %s', async (_role, session) => {
    const project = buildProject()
    serveProjects({ session: session(), projects: [project] })
    renderApp(['/projects?view=list'])
    await heading()
    expect(
      await screen.findByRole('link', { name: 'P-0001 · Cocina integral' }),
    ).toHaveAttribute('href', `/projects/${project.id}`)
    expect(
      screen.getByRole('link', { name: '+ Nuevo proyecto' }),
    ).toHaveAttribute('href', '/projects/new')
    expect(
      within(
        screen.getByRole('navigation', { name: 'Navegación principal' }),
      ).getByRole('link', { name: 'Proyectos' }),
    ).toHaveAttribute('aria-current', 'page')
  })

  it('says what the stage is by its type, and flags overdue, archived and retired customers in words', async () => {
    const deceptive = {
      ...stageReference(genericStages()[3]!),
      name: 'Ganado',
      type: 'open' as const,
    }
    serveProjects({
      projects: [
        buildProject({
          id: projectUuid(1),
          number: 'P-0001',
          name: 'Engañoso',
          stage: deceptive,
          delivery_overdue: true,
          archived: true,
          closed: false,
          customer: {
            id: juan().id,
            name: juan().name,
            archived: true,
            role_active: false,
          },
        }),
        buildProject({
          id: projectUuid(2),
          number: 'P-0002',
          name: 'Terminado',
          stage: stageReference(genericStages()[3]!),
          closed: true,
        }),
      ],
      session: adminProjectSession(),
    })
    renderApp(['/projects?view=list&archived=include'])
    await screen.findByRole('link', { name: 'P-0001 · Engañoso' })
    const [closed, odd] = rows()
    expect(closed).toHaveTextContent('Finalizado')
    expect(closed).toHaveTextContent('Cerrado · Ganado')
    expect(odd).toHaveTextContent('Ganado')
    expect(odd).toHaveTextContent('Abierta')
    expect(odd).not.toHaveTextContent('Cerrado')
    expect(odd).toHaveTextContent('Entrega atrasada')
    expect(odd).toHaveTextContent('Archivado')
    expect(odd).toHaveTextContent('Cliente archivado')
    expect(odd).toHaveTextContent('Rol de cliente retirado')
  })

  it('reveals the address on demand, per card', async () => {
    serveProjects({
      projects: [
        buildProject({
          id: projectUuid(1),
          number: 'P-0001',
          name: 'Con dirección',
          address: 'Calle Falsa 123',
        }),
        buildProject({ id: projectUuid(2), number: 'P-0002', name: 'Sin' }),
      ],
    })
    const user = userEvent.setup()
    renderApp(['/projects?view=list'])
    await screen.findByRole('link', { name: 'P-0001 · Con dirección' })
    expect(screen.getByText('Calle Falsa 123')).not.toBeVisible()
    expect(
      screen.getAllByRole('button', { name: /Ver dirección/u }),
    ).toHaveLength(1)
    const toggle = screen.getByRole('button', {
      name: 'Ver dirección de P-0001',
    })
    expect(toggle).toHaveAttribute('aria-expanded', 'false')
    await user.click(toggle)
    expect(toggle).toHaveAttribute('aria-expanded', 'true')
    expect(screen.getByText('Calle Falsa 123')).toBeVisible()
  })

  it('uses the configured names and gender', async () => {
    serveProjects({ projects: [] })
    server.use(
      http.get(`${base}/settings/labels`, () =>
        HttpResponse.json(buildRenamedLabels()),
      ),
    )
    renderApp(['/projects?view=list'])
    expect(
      await screen.findByRole('heading', { level: 1, name: 'Obras' }),
    ).toBeVisible()
    expect(await screen.findByText('Todavía no hay obras.')).toBeVisible()
    expect(screen.getByRole('link', { name: '+ Nueva obra' })).toBeVisible()
    expect(
      screen.getByText(
        'Para buscar por comitente, usá el filtro de comitente.',
      ),
    ).toBeVisible()
  })

  describe('empty and error states', () => {
    it('invites to create the first one when there are none and no filters', async () => {
      serveProjects({ projects: [] })
      renderApp(['/projects?view=list'])
      await heading()
      expect(await screen.findByText('Todavía no hay proyectos.')).toBeVisible()
      expect(
        screen
          .getAllByRole('link', { name: /Nuevo proyecto/u })
          .map((l) => l.getAttribute('href')),
      ).toEqual(['/projects/new', '/projects/new'])
      expect(screen.queryByText(/\d+ cargados( · Hay más)?$/u)).toBeNull()
    })

    it('offers to clear filters, or to look in archived, when a filter leaves nothing', async () => {
      const user = userEvent.setup()
      serveProjects({ projects: [buildProject({ archived: true })] })
      const { router } = renderApp(['/projects?view=list&status=open'])
      await heading()
      expect(
        await screen.findByText('No encontramos resultados con estos filtros.'),
      ).toBeVisible()
      await user.click(
        screen.getByRole('button', { name: 'Buscar también en archivados' }),
      )
      expect(
        await screen.findByRole('link', { name: /Cocina integral/u }),
      ).toBeVisible()
      expect(router.state.location.search).toBe(
        '?view=list&status=open&archived=include',
      )
      await user.click(screen.getByRole('combobox', { name: 'Archivo' }))
      await user.selectOptions(
        screen.getByRole('combobox', { name: 'Archivo' }),
        'only',
      )
      await user.click(screen.getByRole('button', { name: 'Limpiar filtros' }))
      expect(router.state.location.search).toBe('?view=list')
    })

    it('retries on its own after a failed first read, with the filters intact', async () => {
      let attempts = 0
      const user = userEvent.setup()
      const server_ = serveProjects({
        projects: [buildProject()],
        listAnswer: () =>
          ++attempts === 1 ? problemResponse('internal', 500) : undefined,
      })
      const { router } = renderApp(['/projects?view=list&status=open'])
      await heading()
      expect(
        await screen.findByText('No pudimos cargar esta información.'),
      ).toBeVisible()
      expect(screen.queryByText('Todavía no hay proyectos.')).toBeNull()
      expect(screen.getByRole('combobox', { name: 'Estado' })).toHaveValue(
        'open',
      )
      await user.click(screen.getByRole('button', { name: 'Reintentar' }))
      expect(
        await screen.findByRole('link', { name: /Cocina integral/u }),
      ).toBeVisible()
      expect(router.state.location.search).toBe('?view=list&status=open')
      expect(server_.listRequests.at(-1)?.searchParams.get('status')).toBe(
        'open',
      )
    })

    // T-004-F602 (004/INV-F9): refresh must not recycle its focused button as an unrelated empty-state action.
    it('hands the focus to the empty heading when a refresh removes every filtered row', async () => {
      const user = userEvent.setup()
      let reads = 0
      serveProjects({
        projects: [buildProject()],
        listAnswer: () => {
          reads += 1
          if (reads > 1)
            return HttpResponse.json({ items: [], has_more: false })
        },
      })
      renderApp(['/projects?view=list&status=open'])
      await screen.findByRole('link', { name: /Cocina integral/u })
      const refresh = screen.getByRole('button', {
        name: 'Actualizar resultados',
      })
      await user.click(refresh)
      await waitFor(() =>
        expect(
          screen.getByRole('heading', {
            level: 2,
            name: 'No encontramos resultados con estos filtros.',
          }),
        ).toHaveFocus(),
      )
      expect(
        screen.getByRole('button', { name: 'Buscar también en archivados' }),
      ).not.toHaveFocus()
    })

    it('keeps the previous rows and says so when a refresh fails', async () => {
      let attempts = 0
      const user = userEvent.setup()
      serveProjects({
        projects: generatedProjects(2),
        listAnswer: () =>
          ++attempts > 1
            ? problemResponse('service_unavailable', 503)
            : undefined,
      })
      renderApp(['/projects?view=list'])
      await heading()
      await screen.findByRole('link', { name: /Trabajo 002/u })
      await user.click(
        screen.getByRole('button', { name: 'Actualizar resultados' }),
      )
      expect(
        await screen.findByText('No pudimos actualizar esta información.'),
      ).toBeVisible()
      expect(screen.getByRole('link', { name: /Trabajo 002/u })).toBeVisible()
    })

    // T-004-F602 (INV-F9, DD-F22): a recovered refresh hands focus from the removed retry to the results.
    it.each(['keyboard', 'click'] as const)(
      'hands the focus to the results heading after a successful refresh retry by %s',
      async (activation) => {
        const user = userEvent.setup()
        let reads = 0
        serveProjects({
          projects: [buildProject()],
          listAnswer: () => {
            reads += 1
            if (reads === 2) return problemResponse('internal', 500)
          },
        })
        renderApp(['/projects?view=list'])
        await screen.findByRole('link', { name: /Cocina integral/u })
        await user.click(
          screen.getByRole('button', { name: 'Actualizar resultados' }),
        )
        await screen.findByText('No pudimos actualizar esta información.')
        const retry = screen.getByRole('button', { name: 'Reintentar' })
        if (activation === 'keyboard') {
          await user.tab()
          expect(retry).toHaveFocus()
          await user.keyboard('{Enter}')
        } else await user.click(retry)
        await waitFor(() => expect(retry).not.toBeInTheDocument())
        expect(
          screen.getByRole('link', { name: /Cocina integral/u }),
        ).toBeVisible()
        expect(
          screen.getByRole('heading', { level: 2, name: 'Resultados' }),
        ).toHaveFocus()
      },
    )

    // T-004-F602 (INV-F9, DD-F22): an unfiltered empty list has the same focus destination.
    it.each([false, true])(
      'hands focus to the unfiltered empty heading after refresh (retry: %s)',
      async (retryFirst) => {
        const user = userEvent.setup()
        let reads = 0
        serveProjects({
          projects: [buildProject()],
          listAnswer: () => {
            reads += 1
            if (retryFirst && reads === 2)
              return problemResponse('internal', 500)
            if (reads > 1)
              return HttpResponse.json({ items: [], has_more: false })
          },
        })
        renderApp(['/projects?view=list'])
        await screen.findByRole('link', { name: /Cocina integral/u })
        await user.click(
          screen.getByRole('button', { name: 'Actualizar resultados' }),
        )
        if (retryFirst) {
          await screen.findByText('No pudimos actualizar esta información.')
          await user.tab()
          expect(
            screen.getByRole('button', { name: 'Reintentar' }),
          ).toHaveFocus()
          await user.keyboard('{Enter}')
        }
        await waitFor(() =>
          expect(
            screen.getByRole('heading', {
              level: 2,
              name: 'Todavía no hay proyectos.',
            }),
          ).toHaveFocus(),
        )
      },
    )

    // T-004-F602 (INV-F9, DD-F22): a direct blur to body preserves the pending retry handoff.
    it('hands focus to results when keyboard retry blurs directly to body and rows return', async () => {
      const user = userEvent.setup()
      const held = gate()
      let reads = 0
      serveProjects({
        projects: [buildProject()],
        listAnswer: async () => {
          reads += 1
          if (reads === 2) return problemResponse('internal', 500)
          if (reads === 3) await held.opened
        },
      })
      try {
        renderApp(['/projects?view=list'])
        await screen.findByRole('link', { name: /Cocina integral/u })
        await user.click(
          screen.getByRole('button', { name: 'Actualizar resultados' }),
        )
        await screen.findByText('No pudimos actualizar esta información.')
        const retry = screen.getByRole('button', { name: 'Reintentar' })
        await user.tab()
        expect(retry).toHaveFocus()
        await user.keyboard('{Enter}')
        await waitFor(() => expect(reads).toBe(3))
        act(() => retry.blur())
        expect(document.body).toHaveFocus()
        held.open()
        await waitFor(() => expect(retry).not.toBeInTheDocument())
        expect(
          screen.getByRole('heading', { level: 2, name: 'Resultados' }),
        ).toHaveFocus()
      } finally {
        held.open()
      }
    })

    // T-004-F602 (INV-F9, DD-F22): a failed retry only keeps a results handoff while its button keeps focus.
    it.each([true, false])(
      'preserves the focus after a failed retry and a later background recovery (blur after failure: %s)',
      async (blur) => {
        const user = userEvent.setup()
        let reads = 0
        const failedRetry = gate()
        serveProjects({
          projects: [buildProject()],
          listAnswer: async () => {
            reads += 1
            if (reads === 3) await failedRetry.opened
            if (reads === 2 || reads === 3)
              return problemResponse('internal', 500)
          },
        })
        renderApp(['/projects?view=list'])
        await screen.findByRole('link', { name: /Cocina integral/u })
        await user.click(
          screen.getByRole('button', { name: 'Actualizar resultados' }),
        )
        await screen.findByText('No pudimos actualizar esta información.')
        const retry = screen.getByRole('button', { name: 'Reintentar' })
        await user.tab()
        expect(retry).toHaveFocus()
        const results = screen
          .getByRole('heading', { level: 2, name: 'Resultados' })
          .closest('section')
        try {
          await user.keyboard('{Enter}')
          await waitFor(() =>
            expect(results).toHaveAttribute('aria-busy', 'true'),
          )
        } finally {
          failedRetry.open()
        }
        // The retained retry has now failed and the section has finished updating, before blur/refocus.
        await waitFor(() => expect(results).not.toHaveAttribute('aria-busy'))
        expect(reads).toBe(3)
        expect(
          screen.getByText('No pudimos actualizar esta información.'),
        ).toBeVisible()
        expect(retry).toHaveFocus()
        if (blur) {
          act(() => retry.blur())
          expect(document.body).toHaveFocus()
        } else {
          // jsdom does not emit window-focus events: reproduce the browser's element events
          // without changing activeElement when its window loses and regains system focus.
          act(() => {
            retry.dispatchEvent(new FocusEvent('blur', { relatedTarget: null }))
            retry.dispatchEvent(
              new FocusEvent('focusout', {
                bubbles: true,
                relatedTarget: null,
              }),
            )
            retry.dispatchEvent(
              new FocusEvent('focus', { relatedTarget: null }),
            )
            retry.dispatchEvent(
              new FocusEvent('focusin', { bubbles: true, relatedTarget: null }),
            )
          })
          expect(retry).toHaveFocus()
        }
        // The stale query is read again when the window regains focus, without another retry activation.
        const now = vi.spyOn(Date, 'now').mockReturnValue(Date.now() + 120_000)
        try {
          act(() => {
            focusManager.setFocused(false)
            focusManager.setFocused(true)
          })
          await waitFor(() => expect(retry).not.toBeInTheDocument())
          expect(reads).toBe(4)
          expect(
            screen.getByRole('link', { name: /Cocina integral/u }),
          ).toBeVisible()
          expect(
            blur
              ? document.body
              : screen.getByRole('heading', { level: 2, name: 'Resultados' }),
          ).toHaveFocus()
        } finally {
          now.mockRestore()
          focusManager.setFocused(undefined)
        }
      },
    )

    // T-004-F602 (INV-F9, DD-F22): system focus loss leaves the retry as activeElement.
    it('hands focus to results after a failed retry keeps element focus across window focus loss and recovery', async () => {
      const user = userEvent.setup()
      let reads = 0
      const failedRetry = gate()
      serveProjects({
        projects: [buildProject()],
        listAnswer: async () => {
          reads += 1
          if (reads === 3) await failedRetry.opened
          if (reads === 2 || reads === 3)
            return problemResponse('internal', 500)
        },
      })
      renderApp(['/projects?view=list'])
      await screen.findByRole('link', { name: /Cocina integral/u })
      await user.click(
        screen.getByRole('button', { name: 'Actualizar resultados' }),
      )
      await screen.findByText('No pudimos actualizar esta información.')
      const retry = screen.getByRole('button', { name: 'Reintentar' })
      await user.tab()
      expect(retry).toHaveFocus()
      const results = screen
        .getByRole('heading', { level: 2, name: 'Resultados' })
        .closest('section')
      try {
        await user.keyboard('{Enter}')
        await waitFor(() =>
          expect(results).toHaveAttribute('aria-busy', 'true'),
        )
      } finally {
        failedRetry.open()
      }
      await waitFor(() => expect(results).not.toHaveAttribute('aria-busy'))
      expect(reads).toBe(3)
      expect(retry).toHaveFocus()
      // A browser emits blur/focusout on system focus loss while activeElement stays on the button.
      act(() => {
        retry.dispatchEvent(new FocusEvent('blur', { relatedTarget: null }))
        retry.dispatchEvent(
          new FocusEvent('focusout', { bubbles: true, relatedTarget: null }),
        )
      })
      expect(retry).toHaveFocus()
      act(() => {
        retry.dispatchEvent(new FocusEvent('focus', { relatedTarget: null }))
        retry.dispatchEvent(
          new FocusEvent('focusin', { bubbles: true, relatedTarget: null }),
        )
      })
      const now = vi.spyOn(Date, 'now').mockReturnValue(Date.now() + 120_000)
      try {
        act(() => {
          focusManager.setFocused(false)
          focusManager.setFocused(true)
        })
        await waitFor(() => expect(retry).not.toBeInTheDocument())
        expect(reads).toBe(4)
        expect(
          screen.getByRole('heading', { level: 2, name: 'Resultados' }),
        ).toHaveFocus()
      } finally {
        now.mockRestore()
        focusManager.setFocused(undefined)
      }
    })

    // T-004-F602 (INV-F9): the list can empty while the closing dialog still holds the focus; the
    // dialog then gives it back to the heading that replaced the results, never to the body.
    it('hands the focus to the empty heading when the list empties before the stage dialog finishes closing', async () => {
      const user = userEvent.setup()
      const [from] = genericStages()
      serveProjects({ projects: [buildProject()] })
      renderApp([`/projects?view=list&stage_id=${from!.id}`])
      await screen.findByRole('link', { name: /Cocina integral/u })
      // The dialog stays in its exit animation: it keeps the focus while the list is already reread.
      let leaving = false
      const realStyle = window.getComputedStyle.bind(window)
      const spy = vi
        .spyOn(window, 'getComputedStyle')
        .mockImplementation((element, pseudo) => {
          const style = realStyle(element, pseudo)
          // Radix reads the animation name when it mounts and when it closes: a live view serves both.
          return element.getAttribute('role') === 'dialog'
            ? new Proxy(style, {
                get: (target, key) => {
                  if (key === 'animationName') return leaving ? 'exit' : 'none'
                  const value = Reflect.get(target, key) as unknown
                  return typeof value === 'function'
                    ? (value as () => unknown).bind(target)
                    : value
                },
              })
            : style
        })
      try {
        await user.click(
          screen.getByRole('button', { name: 'Cambiar etapa de P-0001' }),
        )
        const dialog = await screen.findByRole('dialog', {
          name: 'Cambiar etapa de P-0001',
        })
        await user.click(
          await within(dialog).findByRole('radio', { name: /Aprobado/u }),
        )
        leaving = true
        await user.click(
          within(dialog).getByRole('button', { name: 'Guardar' }),
        )
        // The open modal hides the page from the accessibility tree.
        await screen.findByRole('heading', {
          level: 2,
          name: 'No encontramos resultados con estos filtros.',
          hidden: true,
        })
        expect(dialog).toBeInTheDocument()
        const end = new Event('animationend', { bubbles: true })
        Object.defineProperty(end, 'animationName', { value: 'exit' })
        act(() => {
          dialog.dispatchEvent(end)
        })
        await waitFor(() => expect(dialog).not.toBeInTheDocument())
      } finally {
        spy.mockRestore()
      }
      await waitFor(() =>
        expect(
          screen.getByRole('heading', {
            level: 2,
            name: 'No encontramos resultados con estos filtros.',
          }),
        ).toHaveFocus(),
      )
    })

    // T-004-F602 (INV-F9, DD-F22): choosing another control during the exit animation cancels
    // the dialog's pending return to the replacement heading.
    it('preserves another control focused while the empty list stage dialog is closing', async () => {
      const user = userEvent.setup()
      const [from] = genericStages()
      serveProjects({ projects: [buildProject()] })
      renderApp([`/projects?view=list&stage_id=${from!.id}`])
      await screen.findByRole('link', { name: /Cocina integral/u })
      const searchInput = search()
      // The dialog stays in its exit animation: it keeps the focus while the list is already reread.
      let leaving = false
      const realStyle = window.getComputedStyle.bind(window)
      const spy = vi
        .spyOn(window, 'getComputedStyle')
        .mockImplementation((element, pseudo) => {
          const style = realStyle(element, pseudo)
          // Radix reads the animation name when it mounts and when it closes: a live view serves both.
          return element.getAttribute('role') === 'dialog'
            ? new Proxy(style, {
                get: (target, key) => {
                  if (key === 'animationName') return leaving ? 'exit' : 'none'
                  const value = Reflect.get(target, key) as unknown
                  return typeof value === 'function'
                    ? (value as () => unknown).bind(target)
                    : value
                },
              })
            : style
        })
      try {
        await user.click(
          screen.getByRole('button', { name: 'Cambiar etapa de P-0001' }),
        )
        const dialog = await screen.findByRole('dialog', {
          name: 'Cambiar etapa de P-0001',
        })
        await user.click(
          await within(dialog).findByRole('radio', { name: /Aprobado/u }),
        )
        leaving = true
        await user.click(
          within(dialog).getByRole('button', { name: 'Guardar' }),
        )
        // The open modal hides the page from the accessibility tree.
        await screen.findByRole('heading', {
          level: 2,
          name: 'No encontramos resultados con estos filtros.',
          hidden: true,
        })
        expect(dialog).toBeInTheDocument()
        act(() => searchInput.focus())
        expect(searchInput).toHaveFocus()
        const end = new Event('animationend', { bubbles: true })
        Object.defineProperty(end, 'animationName', { value: 'exit' })
        act(() => {
          dialog.dispatchEvent(end)
        })
        await waitFor(() => expect(dialog).not.toBeInTheDocument())
      } finally {
        spy.mockRestore()
      }
      expect(searchInput).toHaveFocus()
    })

    // T-004-F602 (INV-F9, DD-F22): choosing another control cancels/degrades the retry handoff, including a later blur to body.
    it.each([false, true])(
      'preserves focus chosen on a project link after refresh retry (then blur to body: %s)',
      async (blur) => {
        const user = userEvent.setup()
        const held = gate()
        let reads = 0
        serveProjects({
          projects: [buildProject()],
          listAnswer: async () => {
            reads += 1
            if (reads === 2) return problemResponse('internal', 500)
            if (reads === 3) await held.opened
          },
        })
        renderApp(['/projects?view=list'])
        const project = await screen.findByRole('link', {
          name: /Cocina integral/u,
        })
        await user.click(
          screen.getByRole('button', { name: 'Actualizar resultados' }),
        )
        await screen.findByText('No pudimos actualizar esta información.')
        const retry = screen.getByRole('button', { name: 'Reintentar' })
        await user.tab()
        expect(retry).toHaveFocus()
        await user.keyboard('{Enter}')
        await waitFor(() => expect(reads).toBe(3))
        await user.tab()
        expect(project).toHaveFocus()
        if (blur) act(() => project.blur())
        held.open()
        await waitFor(() => expect(retry).not.toBeInTheDocument())
        expect(blur ? document.body : project).toHaveFocus()
        expect(
          screen.getByRole('heading', { level: 2, name: 'Resultados' }),
        ).not.toHaveFocus()
      },
    )
  })

  describe('search', () => {
    it('asks for the settled term after 300 ms and never writes it in the URL', async () => {
      const observed: string[] = []
      serveProjects({
        projects: [buildProject()],
        holdList: (url) => {
          observed.push(url.searchParams.get('q') ?? '')
        },
      })
      const { router } = renderApp(['/projects?view=list'])
      await heading()
      await screen.findByRole('link', { name: /Cocina integral/u })
      vi.useFakeTimers()
      try {
        const type = (value: string) =>
          fireEvent.change(search(), { target: { value } })
        type('c')
        await act(async () => vi.advanceTimersByTimeAsync(100))
        type('coc')
        await act(async () => vi.advanceTimersByTimeAsync(299))
        expect(observed.filter(Boolean)).toEqual([])
        await act(async () => vi.advanceTimersByTimeAsync(1))
        vi.useRealTimers()
        await waitFor(() => expect(observed).toEqual(['', 'coc']))
      } finally {
        vi.useRealTimers()
      }
      expect(router.state.location.search).toBe('?view=list')
      expect(router.state.location.state).toMatchObject({
        projectSearch: 'coc',
      })
      expect(
        router.state.location.pathname + router.state.location.search,
      ).not.toContain('coc')
    })

    it('settles on Enter without waiting the debounce', async () => {
      const observed: string[] = []
      const user = userEvent.setup()
      serveProjects({
        projects: [buildProject()],
        holdList: (url) => {
          observed.push(url.searchParams.get('q') ?? '')
        },
      })
      renderApp(['/projects?view=list'])
      await heading()
      await screen.findByRole('link', { name: /Cocina integral/u })
      await user.type(search(), 'baño{Enter}')
      await waitFor(() => expect(observed).toContain('baño'))
      expect(
        await screen.findByText('No encontramos resultados con estos filtros.'),
      ).toBeVisible()
    })

    it('marks rows of the old term as updating until the new answer, and keeps the last one if an old answer arrives late', async () => {
      const slowOld = gate()
      const slowNew = gate()
      serveProjects({
        projects: [
          buildProject({
            id: projectUuid(1),
            number: 'P-0001',
            name: 'Cocina',
          }),
          buildProject({
            id: projectUuid(2),
            number: 'P-0002',
            name: 'Cochera',
          }),
        ],
        holdList: async (url) => {
          const q = url.searchParams.get('q')
          if (q === 'coc') await slowOld.opened
          if (q === 'coch') await slowNew.opened
        },
      })
      const user = userEvent.setup()
      renderApp(['/projects?view=list'])
      await heading()
      await screen.findByRole('link', { name: /Cocina/u })
      await user.type(search(), 'coc')
      await user.click(document.body)
      await user.type(search(), 'h{Enter}')
      slowNew.open()
      await waitFor(() =>
        expect(screen.queryByRole('link', { name: /Cocina/u })).toBeNull(),
      )
      expect(screen.getByRole('link', { name: /Cochera/u })).toBeVisible()
      slowOld.open()
      await act(async () => {
        await Promise.resolve()
      })
      expect(screen.getByRole('link', { name: /Cochera/u })).toBeVisible()
      expect(screen.queryByRole('link', { name: /Cocina/u })).toBeNull()
    })

    it('shows the rows of the previous term as updating, without changing them for another term', async () => {
      const held = gate()
      serveProjects({
        projects: [buildProject({ name: 'Cocina' })],
        holdList: async (url) => {
          if (url.searchParams.get('q') === 'zzz') await held.opened
        },
      })
      const user = userEvent.setup()
      renderApp(['/projects?view=list'])
      await heading()
      await screen.findByRole('link', { name: /Cocina/u })
      await user.type(search(), 'zzz{Enter}')
      expect(await screen.findByText('Actualizando resultados…')).toBeVisible()
      expect(resultsList()).toHaveAttribute('aria-busy', 'true')
      held.open()
      await waitFor(() =>
        expect(screen.queryByText('Actualizando resultados…')).toBeNull(),
      )
    })

    it('limits the term to 120 characters by code points', async () => {
      serveProjects({ projects: [] })
      const user = userEvent.setup()
      renderApp(['/projects?view=list'])
      await heading()
      await user.click(search())
      await user.paste('🏠'.repeat(125))
      expect(Array.from((search() as HTMLInputElement).value)).toHaveLength(120)
    })
  })

  describe('retrying a later page', () => {
    const failFirst = (
      empty: boolean,
    ): ((url: URL) => Response | undefined) => {
      let failed = false
      return (url) => {
        if (url.searchParams.get('offset') !== '20') return undefined
        if (!failed) {
          failed = true
          return problemResponse('service_unavailable', 503)
        }
        return empty
          ? HttpResponse.json({ items: [], has_more: false })
          : undefined
      }
    }

    it('hands the focus to the first new row when the retry brings rows', async () => {
      const user = userEvent.setup()
      serveProjects({
        projects: generatedProjects(25),
        listAnswer: failFirst(false),
      })
      renderApp(['/projects?view=list'])
      await heading()
      await screen.findByRole('link', { name: /Trabajo 025/u })
      await user.click(moreButton())
      await user.click(
        await screen.findByRole('button', { name: 'Reintentar' }),
      )
      await waitFor(() => expect(rows()).toHaveLength(25))
      await waitFor(() =>
        expect(
          screen.getByRole('link', { name: /Trabajo 005/u }),
        ).toHaveFocus(),
      )
    })

    it('hands the focus to the results heading when the retry brings nothing new', async () => {
      const user = userEvent.setup()
      serveProjects({
        projects: generatedProjects(21),
        listAnswer: failFirst(true),
      })
      renderApp(['/projects?view=list'])
      await heading()
      await screen.findByRole('link', { name: /Trabajo 021/u })
      await user.click(moreButton())
      await user.click(
        await screen.findByRole('button', { name: 'Reintentar' }),
      )
      await waitFor(() =>
        expect(
          screen.getByRole('heading', { name: 'Resultados' }),
        ).toHaveFocus(),
      )
      expect(document.body).not.toHaveFocus()
    })
  })

  describe('filters', () => {
    it('sends exactly the combined filters and writes only safe ones in the URL', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: generatedProjects(3) })
      const { router } = renderApp(['/projects?view=list'])
      await heading()
      await screen.findByRole('link', { name: /Trabajo 003/u })
      const stage = genericStages()[1]!
      await user.selectOptions(
        screen.getByRole('combobox', { name: 'Etapa' }),
        stage.id,
      )
      await user.selectOptions(
        screen.getByRole('combobox', { name: 'Estado' }),
        'open',
      )
      await user.selectOptions(
        screen.getByRole('combobox', { name: 'Archivo' }),
        'include',
      )
      await user.click(
        screen.getByRole('checkbox', { name: 'Solo entregas atrasadas' }),
      )
      await waitFor(() =>
        expect(
          Object.fromEntries(server_.listRequests.at(-1)!.searchParams),
        ).toEqual({
          stage_id: stage.id,
          status: 'open',
          archived: 'include',
          overdue: 'true',
          limit: '20',
          offset: '0',
        }),
      )
      expect(router.state.location.search).toBe(
        `?view=list&stage_id=${stage.id}&status=open&archived=include&overdue=1`,
      )
      expect(screen.getByRole('button', { name: 'Filtros (4)' })).toBeVisible()
    })

    it('normalizes an invalid URL without sending the broken query, and omits defaults', async () => {
      const server_ = serveProjects({
        projects: generatedProjects(1).map((project) => ({
          ...project,
          delivery_overdue: true,
        })),
      })
      const { router } = renderApp([
        '/projects?view=list&status=won&customer_id=Juan&archived=exclude&overdue=1',
      ])
      await heading()
      await screen.findByRole('link', { name: /Trabajo 001/u })
      expect(router.state.location.search).toBe('?view=list&overdue=1')
      expect(
        server_.listRequests.every(
          (url) =>
            !url.searchParams.has('status') &&
            !url.searchParams.has('customer_id'),
        ),
      ).toBe(true)
    })

    it('filters by customer with the picker and shows the chosen name', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({
        projects: [
          buildProject({
            id: projectUuid(1),
            number: 'P-0001',
            name: 'De Juan',
          }),
          buildProject({
            id: projectUuid(2),
            number: 'P-0002',
            name: 'De Laura',
            customer: {
              id: laura().id,
              name: laura().name,
              archived: false,
              role_active: true,
            },
          }),
        ],
        customers: [juan(), laura()],
      })
      const { router } = renderApp(['/projects?view=list'])
      await heading()
      await screen.findByRole('link', { name: /De Juan/u })
      const group = screen.getByRole('group', { name: 'Cliente' })
      await user.click(
        await within(group).findByRole('button', { name: /Laura Díaz/u }),
      )
      expect(
        await screen.findByRole('link', { name: /De Laura/u }),
      ).toBeVisible()
      expect(screen.queryByRole('link', { name: /De Juan/u })).toBeNull()
      expect(router.state.location.search).toBe(
        `?view=list&customer_id=${laura().id}`,
      )
      expect(within(group).getByText('Laura Díaz')).toBeVisible()
      expect(server_.listRequests.at(-1)?.searchParams.get('customer_id')).toBe(
        laura().id,
      )
      await user.click(
        within(group).getByRole('button', { name: 'Cambiar cliente' }),
      )
      expect(router.state.location.search).toBe('?view=list')
    })
  })

  describe('more results', () => {
    it('asks by pages received, announces what arrived and keeps the focus on the button while more remain', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: generatedProjects(45) })
      renderApp(['/projects?view=list'])
      await heading()
      await screen.findByRole('link', { name: /Trabajo 045/u })
      expect(screen.getByText('20 cargados · Hay más')).toBeVisible()
      await user.click(moreButton())
      await waitFor(() => expect(rows()).toHaveLength(40))
      expect(moreButton()).toHaveFocus()
      expect(liveText()).toContain('Se agregaron 20 resultados.')
      expect(
        server_.listRequests.map((url) => url.searchParams.get('offset')),
      ).toEqual(['0', '20'])
      await user.click(moreButton())
      await waitFor(() => expect(rows()).toHaveLength(45))
      expect(screen.queryByRole('button', { name: /Ver más/u })).toBeNull()
      expect(screen.getByRole('link', { name: /Trabajo 005/u })).toHaveFocus()
      expect(screen.getByText('45 cargados')).toBeVisible()
    })

    it('does not count a repeated row twice when the offset overlaps', async () => {
      const user = userEvent.setup()
      const all = generatedProjects(21)
      serveProjects({
        projects: all,
        listAnswer: (url) => {
          if (url.searchParams.get('offset') !== '20') return undefined
          const newest = [...all].sort((a, b) =>
            b.number.localeCompare(a.number),
          )
          return HttpResponse.json({
            items: [newest[19], newest[20]],
            has_more: false,
          })
        },
      })
      renderApp(['/projects?view=list'])
      await heading()
      await screen.findByRole('link', { name: /Trabajo 021/u })
      await user.click(moreButton())
      await waitFor(() => expect(rows()).toHaveLength(21))
      expect(screen.getByText('21 cargados')).toBeVisible()
    })

    it('says nothing new arrived and keeps the button when a page adds no rows but more remain', async () => {
      const user = userEvent.setup()
      const all = generatedProjects(20)
      serveProjects({
        projects: all,
        listAnswer: (url) =>
          url.searchParams.get('offset') === '20'
            ? HttpResponse.json({ items: [all[0]], has_more: true })
            : HttpResponse.json({
                items: all.slice().reverse(),
                has_more: true,
              }),
      })
      renderApp(['/projects?view=list'])
      await heading()
      await screen.findByRole('link', { name: /Trabajo 020/u })
      await user.click(moreButton())
      await waitFor(() =>
        expect(liveText()).toContain('No se agregaron resultados nuevos.'),
      )
      expect(moreButton()).toHaveFocus()
      expect(rows()).toHaveLength(20)
    })

    it('moves focus to the results heading when the last page has no new rows', async () => {
      const user = userEvent.setup()
      const all = generatedProjects(20)
      serveProjects({
        projects: all,
        listAnswer: (url) =>
          url.searchParams.get('offset') === '20'
            ? HttpResponse.json({ items: [all[0]], has_more: false })
            : HttpResponse.json({
                items: all.slice().reverse(),
                has_more: true,
              }),
      })
      renderApp(['/projects?view=list'])
      await heading()
      await screen.findByRole('link', { name: /Trabajo 020/u })
      await user.click(moreButton())
      await waitFor(() =>
        expect(
          screen.getByRole('heading', { level: 2, name: 'Resultados' }),
        ).toHaveFocus(),
      )
      expect(liveText()).toContain('No hay más resultados.')
    })

    it('never steals the focus when the person moved it while loading', async () => {
      const held = gate()
      const user = userEvent.setup()
      serveProjects({
        projects: generatedProjects(25),
        holdList: async (url) => {
          if (url.searchParams.get('offset') === '20') await held.opened
        },
      })
      renderApp(['/projects?view=list'])
      await heading()
      await screen.findByRole('link', { name: /Trabajo 025/u })
      await user.click(moreButton())
      search().focus()
      held.open()
      await waitFor(() => expect(rows()).toHaveLength(25))
      expect(search()).toHaveFocus()
    })

    it('keeps the rows and gives focus to Reintentar when a later page fails', async () => {
      const user = userEvent.setup()
      let failing = true
      serveProjects({
        projects: generatedProjects(25),
        listAnswer: (url) =>
          failing && url.searchParams.get('offset') === '20'
            ? problemResponse('service_unavailable', 503)
            : undefined,
      })
      renderApp(['/projects?view=list'])
      await heading()
      await screen.findByRole('link', { name: /Trabajo 025/u })
      await user.click(moreButton())
      expect(
        await screen.findByText('No pudimos cargar más resultados.'),
      ).toBeVisible()
      expect(rows()).toHaveLength(20)
      const retry = screen.getByRole('button', { name: 'Reintentar' })
      expect(retry).toHaveFocus()
      failing = false
      await user.click(retry)
      await waitFor(() => expect(rows()).toHaveLength(25))
    })
  })

  it('goes back from a project to the same search and filters', async () => {
    const user = userEvent.setup()
    serveProjects({
      projects: [
        buildProject({ id: projectUuid(1), number: 'P-0001', name: 'Cocina' }),
        buildProject({ id: projectUuid(2), number: 'P-0002', name: 'Cochera' }),
      ],
    })
    const { router } = renderApp(['/projects?view=list&status=open'])
    await heading()
    await screen.findByRole('link', { name: /Cocina/u })
    await user.type(search(), 'coc{Enter}')
    await user.click(await screen.findByRole('link', { name: /Cocina/u }))
    await screen.findByRole('heading', { level: 1, name: /Cocina/u })
    await act(async () => {
      await router.navigate(-1)
    })
    await heading()
    expect(router.state.location.search).toBe('?view=list&status=open')
    expect(search()).toHaveValue('coc')
    expect(await screen.findByRole('link', { name: /Cocina/u })).toBeVisible()
  })

  it('comes back with the visible link to the same search and filters', async () => {
    const user = userEvent.setup()
    serveProjects({
      projects: [
        buildProject({ id: projectUuid(1), number: 'P-0001', name: 'Cocina' }),
        buildProject({ id: projectUuid(2), number: 'P-0002', name: 'Cochera' }),
      ],
    })
    const { router } = renderApp(['/projects?status=open'])
    await heading()
    await screen.findByRole('link', { name: /Cocina/u })
    await user.type(search(), 'coc{Enter}')
    await user.click(await screen.findByRole('link', { name: /Cocina/u }))
    await screen.findByRole('heading', { level: 1, name: /Cocina/u })
    expect(router.state.location.search).toBe('')
    await user.click(screen.getByRole('link', { name: '← Proyectos' }))
    await heading()
    expect(router.state.location.search).toBe('?status=open')
    expect(search()).toHaveValue('coc')
    expect(await screen.findByRole('link', { name: /Cocina/u })).toBeVisible()
  })

  it('shows the sections only the real project permission allows, and asks the server on direct entry', async () => {
    const session = { ...adminProjectSession(), permissions: [] }
    serveProjects({
      session,
      projects: [],
      listAnswer: () => problemResponse('forbidden', 403),
    })
    renderApp(['/projects?view=list'])
    expect(
      await screen.findByRole('heading', {
        name: 'No tenés acceso a esta sección',
      }),
    ).toBeVisible()
  })

  it('keeps the project count honest: never a total, only what was loaded', async () => {
    serveProjects({
      projects: generatedProjects(20).concat(
        generatedProjects(1).map(
          (p) => ({ ...p, id: projectUuid(900), number: 'P-0900' }) as Project,
        ),
      ),
    })
    renderApp(['/projects?view=list'])
    await heading()
    await screen.findByText('20 cargados · Hay más')
    expect(screen.queryByText(/de 21|total/iu)).toBeNull()
  })
})
