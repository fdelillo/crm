import { act, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it, vi } from 'vitest'
import * as format from '@/lib/format'
import { base, problemResponse } from '@/test/company'
import { genericStages } from '@/test/configuration'
import { buildRenamedLabels } from '@/test/fixtures'
import { gate } from '@/test/gate'
import { server } from '@/test/msw/server'
import {
  adminProjectSession,
  buildNote,
  buildProject,
  operatorProjectSession,
  projectUuid,
  serveProjects,
  stageReference,
} from '@/test/projects'
import { renderApp } from '@/test/renderApp'

import {
  ProjectNotes as ProjectNotesView,
  type ProjectNotesProps,
} from './components/ProjectNotes'

const project = buildProject()
const closedProject = buildProject({
  stage: stageReference(genericStages()[3]!),
  closed: true,
})
const archivedProject = buildProject({ archived: true })
const noteAt = (n: number, overrides = {}) =>
  buildNote({
    id: projectUuid(800 + n),
    body: `Nota número ${n}`,
    created_at: `2026-11-${String(n).padStart(2, '0')}T12:00:00Z`,
    ...overrides,
  })

const heading = (name: string | RegExp) =>
  screen.findByRole('heading', { level: 1, name })
const region = () => screen.findByRole('region', { name: 'Notas' })
const composer = () => screen.findByRole('textbox', { name: 'Nota' })
const addButton = () => screen.getByRole('button', { name: 'Agregar nota' })
const noteItems = async () => within(await region()).getAllByRole('listitem')

async function openNotes(user: ReturnType<typeof userEvent.setup>) {
  await heading(/Cocina integral/u)
  await user.click(
    within(screen.getByRole('navigation', { name: 'Secciones' })).getByRole(
      'link',
      { name: 'Notas' },
    ),
  )
  await composer()
}

async function writeNote(
  user: ReturnType<typeof userEvent.setup>,
  text: string,
) {
  const field = await composer()
  await user.click(field)
  await user.paste(text)
}

// T-004-F301 (004/C-23, US-6.1, FR-006, P-5): the log of a project, read and appended to.
describe('project notes', () => {
  describe('reading', () => {
    it('asks for nothing until Notas is chosen, then lists newest first with author and date', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({
        projects: [project],
        notes: {
          [project.id]: [
            noteAt(3, {
              author: { id: projectUuid(7), name: 'Ana Gómez (desactivada)' },
              created_at: '2026-11-04T01:30:00Z',
            }),
            noteAt(2),
            noteAt(1),
          ],
        },
      })
      renderApp([`/projects/${project.id}`])
      await heading(/Cocina integral/u)
      expect(server_.noteListRequests).toEqual([])
      await openNotes(user)
      expect(
        await screen.findByRole('heading', { level: 2, name: 'Notas' }),
      ).toHaveFocus()
      const rows = await noteItems()
      expect(rows).toHaveLength(3)
      expect(rows[0]).toHaveTextContent('Nota número 3')
      expect(rows[0]).toHaveTextContent('Ana Gómez (desactivada)')
      // 01:30 UTC is still the previous evening in Buenos Aires.
      expect(rows[0]).toHaveTextContent(/3\/11(\/2026)?, 22:30/u)
      expect(rows[2]).toHaveTextContent('Nota número 1')
      expect(server_.noteListRequests).toHaveLength(1)
      expect(server_.noteListRequests[0]?.searchParams.get('limit')).toBe('20')
    })

    it('shows the text literally: markup stays text, spaces and breaks stay, and nothing can be edited', async () => {
      const user = userEvent.setup()
      serveProjects({
        projects: [project],
        notes: {
          [project.id]: [
            noteAt(1, {
              body: '<b>negrita</b> <img src=x onerror=alert(1)>\n  sangría  http://ejemplo.test',
              author: { id: projectUuid(7), name: '<i>Ana</i>' },
            }),
          ],
        },
      })
      renderApp([`/projects/${project.id}`])
      await openNotes(user)
      const [row] = await noteItems()
      expect(
        within(row!).getByText(/negrita/u, { selector: 'p' }).textContent,
      ).toBe(
        '<b>negrita</b> <img src=x onerror=alert(1)>\n  sangría  http://ejemplo.test',
      )
      expect(row).toHaveTextContent('<i>Ana</i>')
      expect(within(row!).queryByRole('link')).toBeNull()
      expect(row!.querySelector('b, i, img, a')).toBeNull()
      expect(
        screen.queryByRole('button', { name: /editar|borrar|eliminar/iu }),
      ).toBeNull()
      expect(within(row!).queryByRole('button')).toBeNull()
    })

    it('shows a loading list while the compositor is already usable', async () => {
      const user = userEvent.setup()
      const held = gate()
      serveProjects({
        projects: [project],
        holdNotes: async (kind) => {
          if (kind === 'list') await held.opened
        },
      })
      renderApp([`/projects/${project.id}`])
      await heading(/Cocina integral/u)
      await user.click(screen.getByRole('link', { name: 'Notas' }))
      try {
        expect(
          await screen.findByRole('region', { name: 'Cargando notas' }),
        ).toHaveAttribute('aria-busy', 'true')
        await writeNote(user, 'Ya puedo escribir')
        expect(await composer()).toHaveValue('Ya puedo escribir')
      } finally {
        held.open()
      }
      expect(await screen.findByText('Todavía no hay notas.')).toBeVisible()
      expect(await composer()).toHaveValue('Ya puedo escribir')
    })

    it('says there are no notes and invites to write the first one', async () => {
      const user = userEvent.setup()
      serveProjects({ projects: [project] })
      renderApp([`/projects/${project.id}`])
      await openNotes(user)
      expect(await screen.findByText('Todavía no hay notas.')).toBeVisible()
      expect(screen.getByText('Agregá la primera nota.')).toBeVisible()
    })

    it('reads an archived project without a compositor and without inviting to write', async () => {
      const user = userEvent.setup()
      serveProjects({
        projects: [archivedProject],
        notes: { [archivedProject.id]: [noteAt(1)] },
      })
      renderApp([`/projects/${archivedProject.id}?section=notes`])
      await heading(/Cocina integral/u)
      expect(await screen.findByText('Nota número 1')).toBeVisible()
      expect(screen.queryByRole('textbox', { name: 'Nota' })).toBeNull()
      expect(screen.queryByRole('button', { name: 'Agregar nota' })).toBeNull()
      expect(
        screen.getByText(
          'Archivado: solo consulta. Para agregar o editar, restauralo.',
        ),
      ).toBeVisible()
      void user
    })

    it('does not invite to write in an empty archived log', async () => {
      serveProjects({ projects: [archivedProject] })
      renderApp([`/projects/${archivedProject.id}?section=notes`])
      expect(await screen.findByText('Todavía no hay notas.')).toBeVisible()
      expect(screen.queryByText('Agregá la primera nota.')).toBeNull()
    })

    it('keeps the draft when the list fails and loads it again on retry', async () => {
      const user = userEvent.setup()
      let failing = true
      serveProjects({
        projects: [project],
        notes: { [project.id]: [noteAt(1)] },
        noteListAnswer: () =>
          failing ? problemResponse('internal', 500) : undefined,
      })
      renderApp([`/projects/${project.id}`])
      await openNotes(user)
      await writeNote(user, 'Borrador intacto')
      expect(
        await screen.findByText('No pudimos cargar esta información.'),
      ).toBeVisible()
      expect(await composer()).toHaveValue('Borrador intacto')
      failing = false
      await user.click(screen.getByRole('button', { name: 'Reintentar' }))
      expect(await screen.findByText('Nota número 1')).toBeVisible()
      expect(await composer()).toHaveValue('Borrador intacto')
    })

    it('keeps the notes it had when a refresh fails, and says so', async () => {
      const user = userEvent.setup()
      let failing = false
      const server_ = serveProjects({
        projects: [project],
        notes: { [project.id]: [noteAt(1)] },
        noteListAnswer: () =>
          failing ? problemResponse('internal', 500) : undefined,
      })
      const { queryClient } = renderApp([`/projects/${project.id}`])
      await openNotes(user)
      expect(await screen.findByText('Nota número 1')).toBeVisible()
      failing = true
      await act(() =>
        queryClient.invalidateQueries({
          queryKey: ['projects', project.id, 'notes'],
        }),
      )
      expect(
        await screen.findByText('No pudimos actualizar esta información.'),
      ).toBeVisible()
      expect(screen.getByText('Nota número 1')).toBeVisible()
      failing = false
      await user.click(screen.getByRole('button', { name: 'Reintentar' }))
      await waitFor(() =>
        expect(
          screen.queryByText('No pudimos actualizar esta información.'),
        ).toBeNull(),
      )
      expect(server_.noteListRequests.length).toBeGreaterThan(2)
    })

    it('pages by twenty, keeps what it has when more fails, and keeps the draft', async () => {
      const user = userEvent.setup()
      const many = Array.from({ length: 25 }, (_, index) => noteAt(25 - index))
      let failing = true
      const server_ = serveProjects({
        projects: [project],
        notes: { [project.id]: many },
        noteListAnswer: (url) =>
          failing && url.searchParams.get('offset') === '20'
            ? problemResponse('internal', 500)
            : undefined,
      })
      renderApp([`/projects/${project.id}`])
      await openNotes(user)
      await writeNote(user, 'Sigo escribiendo')
      expect(await noteItems()).toHaveLength(20)
      await user.click(
        screen.getByRole('button', { name: 'Ver más resultados' }),
      )
      expect(
        await screen.findByText('No pudimos cargar más resultados.'),
      ).toBeVisible()
      expect(await noteItems()).toHaveLength(20)
      expect(await composer()).toHaveValue('Sigo escribiendo')
      failing = false
      await user.click(screen.getByRole('button', { name: 'Reintentar' }))
      await waitFor(async () => expect(await noteItems()).toHaveLength(25))
      const firstNew = screen.getByText('Nota número 5')
      expect(firstNew).toHaveFocus()
      expect(firstNew).toHaveAttribute('tabindex', '-1')
      expect(screen.getByText('Nota número 25')).not.toHaveAttribute('tabindex')
      await user.type(await composer(), ' más')
      expect(firstNew).toHaveAttribute('tabindex', '-1')
      expect(
        server_.noteListRequests.map((url) => url.searchParams.get('offset')),
      ).toEqual(['0', '20', '20'])
    })
  })

  // T-004-F604 (004/NFR-F4): prevent repeated date work as the log grows, using the real HTTP flow.
  describe('date formatting work', () => {
    it('keeps existing note dates while typing and validating an empty submission', async () => {
      const user = userEvent.setup()
      const existing = [noteAt(2), noteAt(1)]
      const dateFormat = vi.spyOn(format, 'formatDateTime')
      serveProjects({ projects: [project], notes: { [project.id]: existing } })
      renderApp([`/projects/${project.id}?section=notes`])
      await screen.findByText('Nota número 1')
      dateFormat.mockClear()

      await user.click(addButton())
      expect(await composer()).toHaveFocus()
      await user.type(await composer(), 'Nueva nota')
      expect(await composer()).toHaveValue('Nueva nota')
      expect(
        dateFormat.mock.calls.filter(([iso]) =>
          existing.some((note) => note.created_at === iso),
        ),
      ).toEqual([])
    })

    it('formats only the added note after pending and confirmed submission', async () => {
      const user = userEvent.setup()
      const existing = [noteAt(2), noteAt(1)]
      const held = gate()
      const dateFormat = vi.spyOn(format, 'formatDateTime')
      serveProjects({
        projects: [project],
        notes: { [project.id]: existing },
        holdNotes: async (kind) => {
          if (kind === 'create') await held.opened
        },
      })
      renderApp([`/projects/${project.id}?section=notes`])
      await screen.findByText('Nota número 1')
      await writeNote(user, 'Nota recién agregada')
      dateFormat.mockClear()
      try {
        await user.click(addButton())
        expect(
          await screen.findByRole('button', { name: 'Agregando…' }),
        ).toBeVisible()
        expect(
          dateFormat.mock.calls.filter(([iso]) =>
            existing.some((note) => note.created_at === iso),
          ),
        ).toEqual([])
      } finally {
        held.open()
      }
      expect(await screen.findByText('Nota recién agregada')).toBeVisible()
      await waitFor(async () => expect(await composer()).toHaveFocus())
      expect(await noteItems()).toHaveLength(3)
      expect(
        dateFormat.mock.calls.filter(([iso]) =>
          existing.some((note) => note.created_at === iso),
        ),
      ).toEqual([])
      expect(
        dateFormat.mock.calls.filter(([iso]) => iso === '2026-11-03T12:00:00Z'),
      ).toHaveLength(1)
    })
  })

  describe('writing', () => {
    it.each([
      ['administrator', adminProjectSession],
      ['operator', operatorProjectSession],
    ])(
      'adds a note as the %s with one request, shows it first and returns to the field',
      async (_role, session) => {
        const user = userEvent.setup()
        const server_ = serveProjects({
          session: session(),
          projects: [project],
          notes: { [project.id]: [noteAt(1)] },
        })
        renderApp([`/projects/${project.id}`])
        await openNotes(user)
        expect(
          screen.getByText(
            'La ven quienes trabajan en este proyecto. Una vez guardada se corrige agregando otra nota.',
          ),
        ).toBeVisible()
        await writeNote(user, '  Llamó el cliente\n  y confirmó  ')
        await user.click(addButton())
        expect(await screen.findByText('Agregaste la nota.')).toBeVisible()
        expect(server_.noteCreates).toHaveLength(1)
        expect(server_.noteCreates[0]).toEqual({
          id: project.id,
          body: {
            request_id: expect.stringMatching(/^[0-9a-f-]{36}$/u),
            body: 'Llamó el cliente\n  y confirmó',
          },
        })
        const rows = await waitFor(async () => {
          const found = await noteItems()
          expect(found).toHaveLength(2)
          return found
        })
        expect(rows[0]).toHaveTextContent('Llamó el cliente')
        expect(rows[1]).toHaveTextContent('Nota número 1')
        expect(await composer()).toHaveValue('')
        expect(await composer()).toHaveFocus()
      },
    )

    it('adds to a closed project from the keyboard alone, announcing it once', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [closedProject] })
      renderApp([`/projects/${closedProject.id}`])
      await openNotes(user)
      await user.tab()
      expect(await composer()).toHaveFocus()
      await user.keyboard('Entrega firmada')
      await user.tab()
      expect(addButton()).toHaveFocus()
      await user.keyboard('{Enter}')
      expect(await screen.findByText('Agregaste la nota.')).toBeVisible()
      expect(server_.noteCreates).toHaveLength(1)
      expect(await screen.findByText('Entrega firmada')).toBeVisible()
      expect(await composer()).toHaveFocus()
      // The toast says it; the list does not add its own count on top.
      expect(screen.getAllByText('Agregaste la nota.')).toHaveLength(1)
      const live = within(await region()).getAllByRole('status')
      expect(live.map((node) => node.textContent)).toEqual([''])
    })

    it('uses the configured name of the project in the help', async () => {
      const user = userEvent.setup()
      serveProjects({ projects: [project] })
      server.use(
        http.get(`${base}/settings/labels`, () =>
          HttpResponse.json(buildRenamedLabels()),
        ),
      )
      renderApp([`/projects/${project.id}`])
      await heading(/Cocina integral/u)
      await user.click(screen.getByRole('link', { name: 'Notas' }))
      expect(
        await screen.findByText(
          'La ven quienes trabajan en esta obra. Una vez guardada se corrige agregando otra nota.',
        ),
      ).toBeVisible()
    })

    it('counts what was written without announcing every key', async () => {
      const user = userEvent.setup()
      serveProjects({ projects: [project] })
      renderApp([`/projects/${project.id}`])
      await openNotes(user)
      await writeNote(user, 'Hola 😀')
      const counter = screen.getByText('6 de 2.000.')
      expect(counter).toBeVisible()
      expect(
        counter.closest('[aria-live], [role="status"], [role="alert"]'),
      ).toBeNull()
      expect(await composer()).toHaveAccessibleDescription(
        /La ven quienes trabajan.*6 de 2\.000\./u,
      )
    })

    it('does not send an empty note or one of blanks, and marks the field', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [project] })
      renderApp([`/projects/${project.id}`])
      await openNotes(user)
      await user.click(addButton())
      expect(await screen.findByText('Escribí la nota.')).toBeVisible()
      expect(await composer()).toBeInvalid()
      expect(await composer()).toHaveFocus()
      await writeNote(user, ' \n    ')
      await user.click(addButton())
      expect(screen.getByText('Escribí la nota.')).toBeVisible()
      expect(server_.noteCreates).toEqual([])
    })

    it('limits to 2.000 code points, revalidating as the text changes after the first attempt', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [project] })
      renderApp([`/projects/${project.id}`])
      await openNotes(user)
      await writeNote(user, 'a'.repeat(2001))
      // No error per key before the first attempt.
      expect(screen.queryByText(/demasiado largo/u)).toBeNull()
      await user.click(addButton())
      expect(
        await screen.findByText(
          'Es demasiado largo (máximo 2.000 caracteres).',
        ),
      ).toBeVisible()
      expect(server_.noteCreates).toEqual([])
      await user.type(await composer(), '{Backspace}')
      await waitFor(() =>
        expect(screen.queryByText(/demasiado largo/u)).toBeNull(),
      )
      await user.click(addButton())
      expect(await screen.findByText('Agregaste la nota.')).toBeVisible()
      expect(server_.noteCreates[0]?.body.body).toHaveLength(2000)
    })

    it('does not send text the server would take as malformed', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [project] })
      renderApp([`/projects/${project.id}`])
      await openNotes(user)
      await writeNote(user, 'roto \ud83d')
      await user.click(addButton())
      expect(await screen.findByText('Revisá este dato.')).toBeVisible()
      expect(server_.noteCreates).toEqual([])
    })

    it('sends one request for a double click and for Enter on the button while it waits', async () => {
      const user = userEvent.setup()
      const held = gate()
      const server_ = serveProjects({
        projects: [project],
        holdNotes: async (kind) => {
          if (kind === 'create') await held.opened
        },
      })
      renderApp([`/projects/${project.id}`])
      await openNotes(user)
      await writeNote(user, 'Una sola vez')
      try {
        await user.dblClick(addButton())
        await waitFor(() => expect(server_.noteCreates).toHaveLength(1))
        expect(await composer()).toHaveAttribute('readonly')
        expect(screen.getByRole('button', { name: 'Agregando…' })).toBeVisible()
        await user.keyboard('{Enter}')
      } finally {
        held.open()
      }
      expect(await screen.findByText('Agregaste la nota.')).toBeVisible()
      expect(server_.noteCreates).toHaveLength(1)
      expect(server_.notes[project.id]).toHaveLength(1)
    })

    it('says the wait with the gender of the configured project', async () => {
      const user = userEvent.setup()
      const held = gate()
      serveProjects({
        projects: [project],
        holdNotes: async (kind) => {
          if (kind === 'create') await held.opened
        },
      })
      server.use(
        http.get(`${base}/settings/labels`, () =>
          HttpResponse.json(buildRenamedLabels()),
        ),
      )
      renderApp([`/projects/${project.id}`])
      await openNotes(user)
      await writeNote(user, 'Texto')
      try {
        await user.click(addButton())
        await screen.findByRole('button', { name: 'Agregando…' })
        expect(
          screen.getByRole('link', { name: 'Editar' }),
        ).toHaveAccessibleDescription(
          'Hay otro cambio de esta obra en curso. Esperá a que termine.',
        )
      } finally {
        held.open()
      }
      await screen.findByText('Agregaste la nota.')
    })

    it('freezes the text while it is sent and blocks the other writes of the project', async () => {
      const user = userEvent.setup()
      const held = gate()
      serveProjects({
        projects: [project],
        holdNotes: async (kind) => {
          if (kind === 'create') await held.opened
        },
      })
      renderApp([`/projects/${project.id}`])
      await openNotes(user)
      await writeNote(user, 'Texto congelado')
      try {
        await user.click(addButton())
        await screen.findByRole('button', { name: 'Agregando…' })
        const stage = screen.getByRole('button', { name: 'Cambiar etapa' })
        expect(stage).toHaveAttribute('aria-disabled', 'true')
        await user.click(stage)
        expect(screen.queryByRole('dialog')).toBeNull()
        const edit = screen.getByRole('link', { name: 'Editar' })
        expect(edit).toHaveAttribute('aria-disabled', 'true')
        // jsdom has no stylesheet: the look is the one of the shared Button, the same as the stage button.
        for (const control of [stage, edit]) {
          expect(control).toHaveAttribute('data-slot', 'button')
          expect(control.className).toContain('aria-disabled:bg-muted')
          expect(control.className).toContain(
            'aria-disabled:text-muted-foreground',
          )
        }
        expect(edit).toHaveAccessibleDescription(
          'Hay otro cambio de este proyecto en curso. Esperá a que termine.',
        )
        await user.click(edit)
        expect(
          screen.getByRole('heading', { level: 1, name: /Cocina integral/u }),
        ).toBeVisible()
        await user.type(await composer(), 'no entra')
        expect(await composer()).toHaveValue('Texto congelado')
      } finally {
        held.open()
      }
      await screen.findByText('Agregaste la nota.')
      await waitFor(() =>
        expect(
          screen.getByRole('button', { name: 'Cambiar etapa' }),
        ).not.toHaveAttribute('aria-disabled'),
      )
      expect(screen.getByRole('link', { name: 'Editar' })).not.toHaveAttribute(
        'aria-disabled',
      )
    })
  })

  describe('rejections and uncertain answers', () => {
    it('shows a server rejection of the text next to the field, keeps the draft and sends a new command next', async () => {
      const user = userEvent.setup()
      let first = true
      const server_ = serveProjects({
        projects: [project],
        noteAnswer: () => {
          if (!first) return undefined
          first = false
          return problemResponse('validation_failed', 422, {
            errors: [{ field: 'body', code: 'invalid_value' }],
          })
        },
      })
      renderApp([`/projects/${project.id}`])
      await openNotes(user)
      await writeNote(user, 'Rechazada')
      await user.click(addButton())
      const field = await composer()
      await waitFor(() => expect(field).toBeInvalid())
      expect(screen.getByText('Revisá este dato.')).toBeVisible()
      expect(field).toHaveValue('Rechazada')
      expect(field).toHaveFocus()
      await user.click(addButton())
      expect(await screen.findByText('Agregaste la nota.')).toBeVisible()
      expect(server_.noteCreates).toHaveLength(2)
      // A rejection is final: the next attempt is another command.
      expect(server_.noteCreates[1]?.body.request_id).not.toBe(
        server_.noteCreates[0]?.body.request_id,
      )
    })

    it('says a conflict neutrally, keeps the draft, rereads the project and does not send it again', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({
        projects: [project],
        noteAnswer: () => problemResponse('invalid_state', 409),
      })
      renderApp([`/projects/${project.id}`])
      await openNotes(user)
      await writeNote(user, 'Conflicto')
      const reads = server_.detailRequests.length
      await user.click(addButton())
      expect(
        await screen.findByText('No pudimos agregar la nota.'),
      ).toBeVisible()
      expect(
        screen.getByText(
          'Revisá el estado del proyecto antes de volver a intentar.',
        ),
      ).toBeVisible()
      expect(await composer()).toHaveValue('Conflicto')
      await waitFor(() =>
        expect(server_.detailRequests.length).toBeGreaterThan(reads),
      )
      expect(server_.noteCreates).toHaveLength(1)
    })

    it('names the configured project, in its gender, in the refused note', async () => {
      const user = userEvent.setup()
      serveProjects({
        projects: [project],
        noteAnswer: () => problemResponse('invalid_state', 409),
      })
      server.use(
        http.get(`${base}/settings/labels`, () =>
          HttpResponse.json(buildRenamedLabels()),
        ),
      )
      renderApp([`/projects/${project.id}`])
      await openNotes(user)
      await writeNote(user, 'Conflicto')
      await user.click(addButton())
      expect(
        await screen.findByText('No pudimos agregar la nota.'),
      ).toBeVisible()
      expect(
        screen.getByText(
          'Revisá el estado de la obra antes de volver a intentar.',
        ),
      ).toBeVisible()
    })

    it('keeps the draft readable when the project turned out to be archived', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [project] })
      renderApp([`/projects/${project.id}`])
      await openNotes(user)
      await writeNote(user, 'Texto que no quiero perder')
      // Someone else archived it meanwhile: the server refuses and the record read again says so.
      server_.projects[0] = { ...project, archived: true, revision: 2 }
      await user.click(addButton())
      expect(
        await screen.findByText('No pudimos agregar la nota.'),
      ).toBeVisible()
      expect(
        await screen.findByText(
          'Archivado: solo consulta. Para agregar o editar, restauralo.',
        ),
      ).toBeVisible()
      const field = await composer()
      expect(field).toHaveValue('Texto que no quiero perder')
      expect(field).toHaveAttribute('readonly')
      expect(screen.queryByRole('button', { name: 'Agregar nota' })).toBeNull()
      expect(server_.noteCreates).toHaveLength(1)
    })

    it('does not claim failure when the answer is lost, and resends the very same request', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({
        projects: [project],
        // The first attempt is stored, then its answer is lost.
        noteAnswerAfterStoring: (_id, _body, attempt) =>
          attempt === 1 ? HttpResponse.error() : undefined,
      })
      renderApp([`/projects/${project.id}`])
      await openNotes(user)
      await writeNote(user, 'Respuesta perdida')
      await user.click(addButton())
      expect(
        await screen.findByText('No pudimos confirmar si se guardó.'),
      ).toBeVisible()
      expect(screen.queryByText('Agregaste la nota.')).toBeNull()
      // The button that sent it is gone: its place, and the focus, go to the same request.
      expect(
        screen.getByRole('button', { name: 'Reintentar el mismo envío' }),
      ).toHaveFocus()
      expect(await composer()).toHaveValue('Respuesta perdida')
      expect(await composer()).toHaveAttribute('readonly')
      expect(screen.queryByRole('button', { name: 'Agregar nota' })).toBeNull()
      // Nothing is resent by itself, not even when the connection comes back.
      window.dispatchEvent(new Event('online'))
      await new Promise((resolve) => setTimeout(resolve, 50))
      expect(server_.noteCreates).toHaveLength(1)
      await user.click(
        screen.getByRole('button', { name: 'Reintentar el mismo envío' }),
      )
      expect(await screen.findByText('Agregaste la nota.')).toBeVisible()
      expect(server_.noteCreates).toHaveLength(2)
      expect(server_.noteCreates[1]).toEqual(server_.noteCreates[0])
      expect(server_.notes[project.id]).toHaveLength(1)
      await waitFor(async () => expect(await noteItems()).toHaveLength(1))
      expect(await composer()).toHaveValue('')
      expect(await composer()).toHaveFocus()
    })

    // T-004-F301 (004/ui.md §13.1 red/503, §11.4): the notice offers to read the record again without
    // resolving the attempt; a similar note in the list is not a confirmation.
    it('reads the record and the notes again from the uncertain notice without losing the attempt', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({
        projects: [project],
        noteAnswerAfterStoring: (_id, _body, attempt) =>
          attempt === 1 ? HttpResponse.error() : undefined,
      })
      renderApp([`/projects/${project.id}`])
      await openNotes(user)
      await screen.findByText('Todavía no hay notas.')
      await writeNote(user, 'Respuesta perdida')
      await user.click(addButton())
      await screen.findByText('No pudimos confirmar si se guardó.')
      const detailReads = server_.detailRequests.length
      const noteReads = server_.noteListRequests.length
      await user.click(screen.getByRole('button', { name: 'Revisar ficha' }))
      // The note the server did store shows up in the list, with nothing sent again.
      await waitFor(async () => expect(await noteItems()).toHaveLength(1))
      expect(server_.detailRequests.length).toBeGreaterThan(detailReads)
      expect(server_.noteListRequests.length).toBeGreaterThan(noteReads)
      expect(server_.noteCreates).toHaveLength(1)
      // The notice, the frozen text and the attempt are still there: a lookalike is no confirmation.
      expect(
        screen.getByText('No pudimos confirmar si se guardó.'),
      ).toBeVisible()
      expect(screen.queryByText('Agregaste la nota.')).toBeNull()
      expect(await composer()).toHaveValue('Respuesta perdida')
      expect(await composer()).toHaveAttribute('readonly')
      expect(
        screen.getByRole('button', { name: 'Editar este envío' }),
      ).toBeVisible()
      // Resending still sends the very same request, which the server answers as the one it stored.
      await user.click(
        screen.getByRole('button', { name: 'Reintentar el mismo envío' }),
      )
      expect(await screen.findByText('Agregaste la nota.')).toBeVisible()
      expect(server_.noteCreates).toHaveLength(2)
      expect(server_.noteCreates[1]).toEqual(server_.noteCreates[0])
      expect(server_.notes[project.id]).toHaveLength(1)
    })

    it('treats a server failure like a lost answer', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({
        projects: [project],
        noteAnswer: (_id, _body, attempt) =>
          attempt === 1
            ? problemResponse('service_unavailable', 503)
            : undefined,
      })
      renderApp([`/projects/${project.id}`])
      await openNotes(user)
      await writeNote(user, 'Servidor caído')
      await user.click(addButton())
      await user.click(
        await screen.findByRole('button', {
          name: 'Reintentar el mismo envío',
        }),
      )
      expect(await screen.findByText('Agregaste la nota.')).toBeVisible()
      expect(server_.noteCreates[1]).toEqual(server_.noteCreates[0])
    })

    it('lets the person edit an uncertain attempt after warning that it may duplicate, with a new request', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({
        projects: [project],
        noteAnswerAfterStoring: (_id, _body, attempt) =>
          attempt === 1 ? HttpResponse.error() : undefined,
      })
      renderApp([`/projects/${project.id}`])
      await openNotes(user)
      await writeNote(user, 'Primera versión')
      await user.click(addButton())
      expect(await screen.findByText(/puede quedar duplicada/u)).toBeVisible()
      await user.click(
        screen.getByRole('button', { name: 'Editar este envío' }),
      )
      const field = await composer()
      expect(field).toHaveFocus()
      expect(field).not.toHaveAttribute('readonly')
      await user.type(field, ' corregida')
      await user.click(addButton())
      expect(await screen.findByText('Agregaste la nota.')).toBeVisible()
      expect(server_.noteCreates[1]?.body.request_id).not.toBe(
        server_.noteCreates[0]?.body.request_id,
      )
    })

    it('goes to the login on a 401 and does not send the note again', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({
        projects: [project],
        noteAnswer: () => problemResponse('unauthenticated', 401),
      })
      const { router } = renderApp([`/projects/${project.id}`])
      await openNotes(user)
      await writeNote(user, 'Sesión vencida')
      await user.click(addButton())
      await waitFor(() => expect(router.state.location.pathname).toBe('/login'))
      expect(server_.noteCreates).toHaveLength(1)
      expect(screen.queryByRole('alertdialog')).toBeNull()
    })

    it('asks before leaving with an unsent draft and keeps it when the person stays', async () => {
      const user = userEvent.setup()
      serveProjects({ projects: [project] })
      renderApp([`/projects/${project.id}`])
      await openNotes(user)
      await writeNote(user, 'Sin guardar')
      await user.click(screen.getByRole('link', { name: 'Etapas' }))
      expect(
        await screen.findByRole('alertdialog', {
          name: 'Tenés cambios sin guardar. ¿Salir igual?',
        }),
      ).toBeVisible()
      await user.click(screen.getByRole('button', { name: 'Quedarme' }))
      expect(await composer()).toHaveValue('Sin guardar')
      await user.click(screen.getByRole('link', { name: 'Etapas' }))
      await user.click(await screen.findByRole('button', { name: 'Salir' }))
      expect(
        await screen.findByRole('heading', {
          level: 2,
          name: 'Historial de etapas',
        }),
      ).toBeVisible()
    })

    it('leaves without asking once the note was saved', async () => {
      const user = userEvent.setup()
      serveProjects({ projects: [project] })
      renderApp([`/projects/${project.id}`])
      await openNotes(user)
      await writeNote(user, 'Guardada')
      await user.click(addButton())
      await screen.findByText('Agregaste la nota.')
      await user.click(screen.getByRole('link', { name: 'Etapas' }))
      expect(
        await screen.findByRole('heading', {
          level: 2,
          name: 'Historial de etapas',
        }),
      ).toBeVisible()
    })
  })

  describe('the revision after a note', () => {
    it('reads the project again and unlocks the other writes with the new revision', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [project] })
      renderApp([`/projects/${project.id}`])
      await openNotes(user)
      const reads = server_.detailRequests.length
      await writeNote(user, 'Sube la revisión')
      await user.click(addButton())
      await screen.findByText('Agregaste la nota.')
      await waitFor(() =>
        expect(server_.detailRequests.length).toBeGreaterThan(reads),
      )
      expect(screen.queryByText(/pudimos actualizar la ficha/u)).toBeNull()
      // The next edit starts from the revision the note left.
      await user.click(screen.getByRole('link', { name: 'Editar' }))
      await screen.findByRole('heading', { level: 1, name: 'Editar datos' })
      await user.clear(
        await screen.findByRole('textbox', { name: 'Nombre del proyecto' }),
      )
      await user.type(
        screen.getByRole('textbox', { name: 'Nombre del proyecto' }),
        'Cocina nueva',
      )
      await user.click(screen.getByRole('button', { name: 'Guardar' }))
      await heading(/Cocina nueva/u)
      expect(server_.updates).toHaveLength(1)
      expect(server_.updates[0]?.body.expected_revision).toBe(2)
    })

    it('says the note was saved when the project cannot be read again, blocks the writes that need the revision and recovers on retry', async () => {
      const user = userEvent.setup()
      let failing = false
      const server_ = serveProjects({
        projects: [project],
        detailAnswer: () => (failing ? HttpResponse.error() : undefined),
      })
      renderApp([`/projects/${project.id}`])
      await openNotes(user)
      await writeNote(user, 'Se guarda igual')
      failing = true
      await user.click(addButton())
      expect(
        await screen.findByText(
          'El cambio se guardó, pero no pudimos actualizar la ficha.',
        ),
      ).toBeVisible()
      // The note itself is not repeated, and the field is free for the next one.
      expect(server_.noteCreates).toHaveLength(1)
      expect(await composer()).toHaveValue('')
      expect(
        screen.queryByText('No pudimos actualizar esta información.'),
      ).toBeNull()
      expect(
        screen.getByRole('button', { name: 'Cambiar etapa' }),
      ).toHaveAttribute('aria-disabled', 'true')
      expect(screen.getByRole('link', { name: 'Editar' })).toHaveAttribute(
        'aria-disabled',
        'true',
      )
      expect(
        screen.getByRole('button', { name: 'Cambiar etapa' }),
      ).toHaveAccessibleDescription(
        /^El cambio se guardó, pero no pudimos actualizar la ficha\./u,
      )
      failing = false
      const retry = screen.getByRole('button', {
        name: 'Reintentar actualización',
      })
      await user.click(retry)
      await waitFor(() =>
        expect(screen.queryByText(/pudimos actualizar la ficha/u)).toBeNull(),
      )
      expect(
        await screen.findByRole('heading', { level: 2, name: 'Notas' }),
      ).toHaveFocus()
      expect(screen.getByRole('link', { name: 'Editar' })).not.toHaveAttribute(
        'aria-disabled',
      )
      expect(
        screen.getByRole('button', { name: 'Cambiar etapa' }),
      ).not.toHaveAttribute('aria-disabled')
      expect(server_.noteCreates).toHaveLength(1)
    })

    it('does not accept an older read as the revision of the note', async () => {
      const user = userEvent.setup()
      let stale = false
      serveProjects({
        projects: [project],
        // A read that still sees the project before the note.
        detailAnswer: () =>
          stale ? Response.json({ project, warnings: [] }) : undefined,
      })
      renderApp([`/projects/${project.id}`])
      await openNotes(user)
      await writeNote(user, 'Lectura vieja')
      stale = true
      await user.click(addButton())
      expect(
        await screen.findByText(
          'El cambio se guardó, pero no pudimos actualizar la ficha.',
        ),
      ).toBeVisible()
      expect(
        screen.getByRole('button', { name: 'Cambiar etapa' }),
      ).toHaveAttribute('aria-disabled', 'true')
      // Still blocked after a retry that sees the same old record, and the focus stays on the retry.
      const retry = screen.getByRole('button', {
        name: 'Reintentar actualización',
      })
      await user.click(retry)
      expect(
        await screen.findByRole('button', { name: 'Reintentar actualización' }),
      ).toHaveFocus()
      stale = false
      await user.click(
        screen.getByRole('button', { name: 'Reintentar actualización' }),
      )
      await waitFor(() =>
        expect(screen.queryByText(/pudimos actualizar la ficha/u)).toBeNull(),
      )
    })
  })
})

// T-004-F604 (ADR-023): memoized notes still update the implicit current year on a view render.
it('updates note years after midnight in the company zone with unchanged note props', () => {
  vi.useFakeTimers()
  try {
    vi.setSystemTime(new Date('2026-12-31T23:00:00Z'))
    const props: ProjectNotesProps = {
      state: {
        status: 'success',
        value: [noteAt(1, { created_at: '2026-12-31T23:00:00Z' })],
        refreshing: false,
      },
      pages: {
        hasMore: false,
        pending: false,
        error: null,
        onMore: vi.fn(),
        onRetry: vi.fn(),
        buttonRef: null,
        headingRef: null,
        retryRef: null,
        firstNewId: null,
        firstNewRef: null,
        announcement: '',
      },
      headingRef: null,
      help: '',
      body: '',
      onBodyChange: vi.fn(),
      readOnly: true,
      pending: false,
      blockedReason: null,
      uncertain: false,
      fieldError: null,
      generalError: null,
      announcement: '',
      onSubmit: vi.fn(),
      onRetrySame: vi.fn(),
      onEditAttempt: vi.fn(),
      onRetryRefresh: vi.fn(),
      onReview: vi.fn(),
      composerRef: null,
      retrySameRef: null,
      timeZone: 'America/Argentina/Buenos_Aires',
    }
    const view = render(<ProjectNotesView {...props} />)
    expect(screen.getByText(/31\/12, 20:00/u)).toBeVisible()
    vi.setSystemTime(new Date('2027-01-01T02:59:00Z'))
    view.rerender(<ProjectNotesView {...props} />)
    expect(screen.getByText(/31\/12, 20:00/u)).toBeVisible()
    vi.setSystemTime(new Date('2027-01-01T03:01:00Z'))
    view.rerender(<ProjectNotesView {...props} />)
    expect(screen.getByText(/31\/12\/2026, 20:00/u)).toBeVisible()
  } finally {
    vi.useRealTimers()
  }
})
