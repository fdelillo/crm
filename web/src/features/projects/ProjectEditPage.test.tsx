import { act, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { beforeAll, describe, expect, it } from 'vitest'
import { queryKeys } from '@/api/queryKeys'
import { base, problemResponse } from '@/test/company'
import { buildRenamedLabels } from '@/test/fixtures'
import { gate } from '@/test/gate'
import { server } from '@/test/msw/server'
import { juan, laura } from '@/test/parties'
import {
  adminProjectSession,
  buildProject,
  operatorProjectSession,
  serveProjects,
} from '@/test/projects'
import { renderApp } from '@/test/renderApp'

// The record opens after a save: load its lazy route before the test clock starts.
beforeAll(async () => {
  await Promise.all([import('./ProjectPage'), import('./ProjectsPage')])
})

const project = buildProject({
  address: 'Calle Falsa 123',
  description: 'Con isla',
  estimated_delivery_date: '2026-12-24',
})
const editPath = (id = project.id) => `/projects/${id}/edit`
const nameField = () =>
  screen.findByRole('textbox', { name: 'Nombre del proyecto' })
const save = () => screen.getByRole('button', { name: 'Guardar' })
const reason = () =>
  screen.getByRole('textbox', { name: 'Motivo del cambio de moneda' })
const heading = () =>
  screen.findByRole('heading', { level: 1, name: 'Editar datos' })
const field = (label: RegExp) => screen.getByLabelText(label)

// T-004-F202 (004/S-27, FR-001, FR-016, INV-F4, INV-F5, INV-F16): the correction of a saved project.
describe('edit project', () => {
  describe('opening', () => {
    it('shows loading, then the full form with the saved values and no stage to choose', async () => {
      const held = gate()
      serveProjects({
        projects: [project],
        detailAnswer: async () => {
          await held.opened
          return undefined
        },
      })
      renderApp([editPath()])
      expect(
        await screen.findByRole('region', { name: 'Cargando proyecto' }),
      ).toHaveAttribute('aria-busy', 'true')
      held.open()
      await heading()
      expect(await nameField()).toHaveValue('Cocina integral')
      expect(field(/^Dirección/u)).toHaveValue('Calle Falsa 123')
      expect(field(/^Descripción/u)).toHaveValue('Con isla')
      expect(field(/^Entrega estimada/u)).toHaveValue('2026-12-24')
      expect(screen.getByRole('radio', { name: 'ARS' })).toBeChecked()
      expect(screen.queryByRole('button', { name: 'Más datos' })).toBeNull()
      expect(
        within(screen.getByRole('group', { name: 'Cliente' })).getByText(
          'Juan Pérez',
        ),
      ).toBeVisible()
      expect(screen.queryByText(/etapa inicial/u)).toBeNull()
      expect(screen.getByRole('link', { name: 'Cancelar' })).toHaveAttribute(
        'href',
        `/projects/${project.id}`,
      )
    })

    // T-004-F602 (004/NFR-F2, ui.md §18/§19): the number and the name under the title are data of the
    // person: a name of one long word wraps instead of widening the page at 320 px.
    it('lets the number and the name under the title wrap, whatever the length of the word', async () => {
      const longName = 'L'.repeat(120)
      serveProjects({ projects: [buildProject({ name: longName })] })
      renderApp([editPath()])
      await heading()
      expect(screen.getByText(`P-0001 · ${longName}`)).toHaveClass(
        '[overflow-wrap:anywhere]',
      )
    })

    it('explains the permanent rule for customer and currency, with the configured names', async () => {
      serveProjects({ projects: [project] })
      renderApp([editPath()])
      await heading()
      expect(
        screen.getByText(
          'Se pueden corregir antes de comprometer el proyecto. Desde el primer presupuesto enviado, el cliente queda fijo. Los importes y planes guardados pueden impedir ambas correcciones.',
        ),
      ).toBeVisible()
    })

    it('uses the gender of a renamed company in that rule', async () => {
      serveProjects({ projects: [project] })
      server.use(
        http.get(`${base}/settings/labels`, () =>
          HttpResponse.json(buildRenamedLabels()),
        ),
      )
      renderApp([editPath()])
      await heading()
      expect(
        screen.getByText(
          'Se pueden corregir antes de comprometer la obra. Desde la primera cotización enviada, el comitente queda fijo. Los importes y planes guardados pueden impedir ambas correcciones.',
        ),
      ).toBeVisible()
    })

    it('offers customer and currency even when the project looks committed: the server decides', async () => {
      const committed = buildProject({
        origin: 'ongoing',
        capabilities: {
          financial_summary: true,
          adjustment_history: true,
          adjustments: true,
          payment_schedule: true,
          costs: true,
        },
      })
      serveProjects({ projects: [committed] })
      renderApp([editPath(committed.id)])
      await heading()
      expect(screen.getByRole('radio', { name: 'USD' })).toBeEnabled()
      expect(
        screen.getByRole('button', { name: 'Cambiar cliente' }),
      ).toBeEnabled()
    })

    it('says not found with the configured name and offers the way back', async () => {
      serveProjects({ projects: [] })
      renderApp([editPath()])
      expect(
        await screen.findByText('No encontramos este proyecto.'),
      ).toBeVisible()
      expect(
        screen.getByRole('link', { name: 'Volver a proyectos' }),
      ).toHaveAttribute('href', '/projects')
    })

    // T-004-F501 (004/ui.md §13.1, 404 de una escritura): a write that answers 404 is the confirmation
    // that access was lost, so the cached record is not shown even if the reread also answers 404.
    it('leaves the form for the not found screen when the save answers 404 and the reread does too', async () => {
      const user = userEvent.setup()
      let gone = false
      serveProjects({
        projects: [project],
        updateAnswer: () => {
          gone = true
          return problemResponse('not_found', 404)
        },
        detailAnswer: () =>
          gone ? problemResponse('not_found', 404) : undefined,
      })
      renderApp([editPath()])
      const name = await nameField()
      await user.clear(name)
      await user.type(name, 'Cocina y comedor')
      await user.click(save())
      expect(
        await screen.findByText('No encontramos este proyecto.'),
      ).toBeVisible()
      expect(
        screen.queryByRole('textbox', { name: 'Nombre del proyecto' }),
      ).toBeNull()
    })

    it('retries a failed read and shows no empty form meanwhile', async () => {
      const user = userEvent.setup()
      let failing = true
      serveProjects({
        projects: [project],
        detailAnswer: () =>
          failing ? problemResponse('internal', 500) : undefined,
      })
      renderApp([editPath()])
      expect(
        await screen.findByText('No pudimos cargar esta información.'),
      ).toBeVisible()
      expect(
        screen.queryByRole('textbox', { name: 'Nombre del proyecto' }),
      ).toBeNull()
      failing = false
      await user.click(screen.getByRole('button', { name: 'Reintentar' }))
      expect(await nameField()).toHaveValue('Cocina integral')
    })

    it('shows no permission only after the server refuses and the session confirms it', async () => {
      serveProjects({
        projects: [project],
        session: operatorProjectSession({ permissions: [] }),
        detailAnswer: () => problemResponse('forbidden', 403),
      })
      renderApp([editPath()])
      expect(
        await screen.findByRole('heading', {
          name: 'No tenés acceso a esta sección',
        }),
      ).toBeVisible()
    })

    it('does not edit an archived project: it points to the record', async () => {
      const archived = buildProject({ archived: true })
      serveProjects({ projects: [archived] })
      renderApp([editPath(archived.id)])
      await heading()
      expect(screen.getByText('Solo se puede consultar.')).toBeVisible()
      expect(screen.getByRole('link', { name: 'Ir a ficha' })).toHaveAttribute(
        'href',
        `/projects/${archived.id}`,
      )
      expect(screen.queryByRole('form', { name: 'Editar datos' })).toBeNull()
    })
  })

  describe('saving only what changed', () => {
    it('goes back to the record without a request or a toast when nothing changed', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [project] })
      const { router } = renderApp([editPath()])
      await nameField()
      await user.click(save())
      await waitFor(() =>
        expect(router.state.location.pathname).toBe(`/projects/${project.id}`),
      )
      expect(server_.updates).toEqual([])
      expect(screen.queryByText('Guardaste los cambios.')).toBeNull()
    })

    it('sends only the changed field with the revision and opens the confirmed record', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [project] })
      const { router } = renderApp([editPath()])
      const name = await nameField()
      await user.clear(name)
      await user.type(name, '  Cocina y comedor ')
      await user.click(save())
      expect(
        await screen.findByRole('heading', {
          level: 1,
          name: 'P-0001 · Cocina y comedor',
        }),
      ).toBeVisible()
      expect(server_.updates).toEqual([
        {
          id: project.id,
          body: { expected_revision: 1, name: 'Cocina y comedor' },
        },
      ])
      expect(await screen.findByText('Guardaste los cambios.')).toBeVisible()
      // The 200 seeds the record; the form is replaced in the history.
      expect(server_.detailRequests).toHaveLength(1)
      await act(async () => {
        await router.navigate(-1)
      })
      expect(router.state.location.pathname).not.toBe(editPath())
    })

    it('clears the optional fields with null and leaves the untouched ones out', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [project] })
      renderApp([editPath()])
      await nameField()
      await user.clear(field(/^Dirección/u))
      await user.clear(field(/^Descripción/u))
      await user.clear(field(/^Entrega estimada/u))
      await user.click(save())
      await screen.findByRole('heading', { level: 1, name: /Cocina integral/u })
      expect(server_.updates.map(({ body }) => body)).toEqual([
        {
          expected_revision: 1,
          address: null,
          description: null,
          estimated_delivery_date: null,
        },
      ])
    })

    it('changes the customer through the picker', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [project] })
      renderApp([editPath()])
      await nameField()
      await user.click(screen.getByRole('button', { name: 'Cambiar cliente' }))
      const group = screen.getByRole('group', { name: 'Cliente' })
      await user.click(
        await within(group).findByRole('button', { name: /Laura Díaz/u }),
      )
      await user.click(save())
      await screen.findByRole('heading', { level: 1, name: /Cocina integral/u })
      expect(server_.updates[0]?.body).toEqual({
        expected_revision: 1,
        customer_id: laura().id,
      })
    })

    it('shows the server warnings of a confirmed change on the record, with no invented numbers', async () => {
      const user = userEvent.setup()
      serveProjects({
        projects: [project],
        updateWarnings: [
          'draft_quotes_currency_changed',
          'sent_quotes_invalidated',
        ],
      })
      renderApp([editPath()])
      await nameField()
      await user.click(screen.getByRole('radio', { name: 'USD' }))
      await user.type(reason(), 'Cobra en dólares')
      await user.click(save())
      await user.click(
        await screen.findByRole('button', { name: 'Cambiar moneda y guardar' }),
      )
      expect(
        await screen.findByText(
          'Se actualizó la moneda de los borradores. Revisá sus precios.',
        ),
      ).toBeVisible()
      expect(
        screen.getByText(
          /anteriores ya no se pueden aprobar y sus enlaces se revocaron/u,
        ),
      ).toBeVisible()
    })
  })

  describe('changing the currency', () => {
    it('asks for a reason only when the currency really changes, and asks again to confirm', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [project] })
      renderApp([editPath()])
      await nameField()
      expect(
        screen.queryByRole('textbox', { name: 'Motivo del cambio de moneda' }),
      ).toBeNull()
      await user.click(screen.getByRole('radio', { name: 'USD' }))
      expect(
        screen.getByText(
          /No convierte precios ni movimientos\. Los borradores deben revisarse; los presupuestos enviados anteriores dejan de poder aprobarse y sus enlaces se revocan\. Volver a la moneda anterior no los rehabilita\. Si necesitás cotizar de nuevo, emití otro presupuesto con fechas nuevas\./u,
        ),
      ).toBeVisible()
      await user.click(save())
      expect(
        await screen.findByText('Escribí el motivo del cambio de moneda.'),
      ).toBeVisible()
      expect(reason()).toHaveFocus()
      expect(server_.updates).toEqual([])
      expect(screen.queryByRole('alertdialog')).toBeNull()

      await user.type(reason(), 'Cobra en dólares')
      await user.click(save())
      const dialog = await screen.findByRole('alertdialog')
      expect(dialog).toHaveTextContent('USD')
      expect(dialog).not.toHaveTextContent('Cobra en dólares')
      expect(server_.updates).toEqual([])
      await user.click(
        within(dialog).getByRole('button', {
          name: 'Cambiar moneda y guardar',
        }),
      )
      await screen.findByRole('heading', { level: 1, name: /Cocina integral/u })
      expect(server_.updates).toHaveLength(1)
      expect(server_.updates[0]?.body).toEqual({
        expected_revision: 1,
        currency: 'USD',
        currency_change_reason: 'Cobra en dólares',
      })
    })

    it('keeps the reason and returns the focus to Moneda when the confirmation is canceled', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [project] })
      renderApp([editPath()])
      await nameField()
      await user.click(screen.getByRole('radio', { name: 'USD' }))
      await user.type(reason(), 'Cobra en dólares')
      await user.click(save())
      const dialog = await screen.findByRole('alertdialog')
      await user.click(within(dialog).getByRole('button', { name: 'Cancelar' }))
      await waitFor(() => expect(screen.queryByRole('alertdialog')).toBeNull())
      expect(screen.getByRole('radio', { name: 'USD' })).toHaveFocus()
      expect(reason()).toHaveValue('Cobra en dólares')
      expect(server_.updates).toEqual([])
    })

    it('drops the reason from the payload when the currency goes back to the saved one', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [project] })
      renderApp([editPath()])
      const name = await nameField()
      await user.click(screen.getByRole('radio', { name: 'USD' }))
      await user.type(reason(), 'Cobra en dólares')
      await user.click(screen.getByRole('radio', { name: 'ARS' }))
      expect(
        screen.queryByRole('textbox', { name: 'Motivo del cambio de moneda' }),
      ).toBeNull()
      await user.type(name, ' 2')
      await user.click(save())
      await screen.findByRole('heading', {
        level: 1,
        name: /Cocina integral 2/u,
      })
      expect(server_.updates[0]?.body).toEqual({
        expected_revision: 1,
        name: 'Cocina integral 2',
      })
    })

    it('puts the focus on the reason when the server refuses it, with the text intact', async () => {
      const user = userEvent.setup()
      serveProjects({
        projects: [project],
        updateAnswer: () =>
          problemResponse('validation_failed', 422, {
            errors: [
              { field: 'currency_change_reason', code: 'invalid_value' },
            ],
          }),
      })
      renderApp([editPath()])
      await nameField()
      await user.click(screen.getByRole('radio', { name: 'USD' }))
      await user.type(reason(), 'Cobra en dólares')
      await user.click(save())
      await user.click(
        await screen.findByRole('button', { name: 'Cambiar moneda y guardar' }),
      )
      expect(
        await screen.findByText('Escribí el motivo del cambio de moneda.'),
      ).toBeVisible()
      await waitFor(() => expect(reason()).toHaveFocus())
      expect(reason()).toHaveValue('Cobra en dólares')
      expect(screen.queryByRole('alertdialog')).toBeNull()
    })
  })

  describe('conflicts and uncertain answers', () => {
    it('says a conflict neutrally, keeps the draft and sends nothing else', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({
        projects: [project],
        updateAnswer: () => problemResponse('invalid_state', 409),
      })
      renderApp([editPath()])
      const name = await nameField()
      await user.clear(name)
      await user.type(name, 'Otro nombre')
      await user.click(save())
      expect(
        await screen.findByText('No pudimos guardar el cambio.'),
      ).toBeVisible()
      expect(
        screen.getByText(
          'El estado puede haber cambiado o esta corrección puede no estar permitida.',
        ),
      ).toBeVisible()
      expect(screen.queryByText(/otra persona/u)).toBeNull()
      expect(name).toHaveValue('Otro nombre')
      expect(server_.updates).toHaveLength(1)
    })

    it('rereads on request and, with nothing new, keeps the draft without merging or resending', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({
        projects: [project],
        updateAnswer: () => problemResponse('invalid_state', 409),
      })
      renderApp([editPath()])
      const name = await nameField()
      await user.clear(name)
      await user.type(name, 'Otro nombre')
      await user.click(save())
      await user.click(
        await screen.findByRole('button', {
          name: 'Actualizar datos para revisar',
        }),
      )
      await waitFor(() => expect(server_.detailRequests).toHaveLength(2))
      expect(screen.queryByText('Hay datos nuevos para revisar.')).toBeNull()
      expect(name).toHaveValue('Otro nombre')
      expect(server_.updates).toHaveLength(1)
    })

    it('shows what changed remotely, compares with the draft and edits again on the new revision', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({
        projects: [project],
        updateAnswer: (_id, _body, attempt) =>
          attempt === 1 ? problemResponse('invalid_state', 409) : undefined,
      })
      renderApp([editPath()])
      const name = await nameField()
      await user.clear(name)
      await user.type(name, 'Mi nombre')
      server_.projects[0] = {
        ...project,
        name: 'Nombre remoto',
        revision: 2,
      }
      await user.click(save())
      await user.click(
        await screen.findByRole('button', {
          name: 'Actualizar datos para revisar',
        }),
      )
      expect(
        await screen.findByText('Hay datos nuevos para revisar.'),
      ).toBeVisible()
      expect(name).toHaveValue('Mi nombre')
      await user.click(screen.getByRole('button', { name: 'Comparar' }))
      const comparison = screen.getByRole('group', { name: 'Comparación' })
      expect(within(comparison).getByText('Nombre del proyecto')).toBeVisible()
      expect(within(comparison).getByText(/Nombre remoto/u)).toBeVisible()
      expect(within(comparison).getByText(/Mi nombre/u)).toBeVisible()
      // Nothing was merged or resent by looking.
      expect(server_.updates).toHaveLength(1)
      await user.click(screen.getByRole('button', { name: 'Volver a editar' }))
      expect(name).toHaveValue('Mi nombre')
      await user.click(save())
      await screen.findByRole('heading', { level: 1, name: /Mi nombre/u })
      expect(server_.updates[1]?.body).toEqual({
        expected_revision: 2,
        name: 'Mi nombre',
      })
    })

    it('discards the draft for the saved data only after confirming when there are changes', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [project] })
      const { queryClient } = renderApp([editPath()])
      const name = await nameField()
      await user.clear(name)
      await user.type(name, 'Mi nombre')
      server_.projects[0] = { ...project, name: 'Nombre remoto', revision: 2 }
      await act(async () => {
        await queryClient.invalidateQueries({
          queryKey: queryKeys.projects.detail(project.id),
        })
      })
      // A refetch never overwrites what the person typed.
      expect(
        await screen.findByText('Hay datos nuevos para revisar.'),
      ).toBeVisible()
      expect(name).toHaveValue('Mi nombre')
      // T-004-F602: the long recovery action wraps and grows instead of imposing a single line.
      expect(
        screen.getByRole('button', {
          name: 'Descartar mis cambios y usar lo guardado',
        }),
      ).toHaveClass(
        'h-auto',
        'min-h-11',
        'min-w-0',
        'max-w-full',
        'whitespace-normal',
        '[overflow-wrap:anywhere]',
      )
      await user.click(
        screen.getByRole('button', {
          name: 'Descartar mis cambios y usar lo guardado',
        }),
      )
      const dialog = await screen.findByRole('alertdialog')
      await user.click(
        within(dialog).getByRole('button', {
          name: 'Descartar y usar lo guardado',
        }),
      )
      await waitFor(() => expect(name).toHaveValue('Nombre remoto'))
      expect(screen.queryByText('Hay datos nuevos para revisar.')).toBeNull()
      expect(server_.updates).toEqual([])
    })

    it('after a lost answer asks to review the record and never resends by itself', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({
        projects: [project],
        updateAnswer: () => HttpResponse.error(),
      })
      renderApp([editPath()])
      const name = await nameField()
      await user.clear(name)
      await user.type(name, 'Otro nombre')
      await user.click(save())
      expect(
        await screen.findByText('No pudimos confirmar si se guardó.'),
      ).toBeVisible()
      expect(screen.queryByRole('button', { name: 'Guardar' })).toBeNull()
      expect(server_.updates).toHaveLength(1)
      expect(Object.keys(server_.updates[0]!.body)).not.toContain('request_id')
      await user.click(
        screen.getByRole('button', { name: 'Actualizar datos para revisar' }),
      )
      await waitFor(() => expect(server_.detailRequests).toHaveLength(2))
      // Unchanged on the server, so the person may save again, on purpose.
      await waitFor(() => expect(save()).toBeVisible())
      expect(name).toHaveValue('Otro nombre')
      expect(server_.updates).toHaveLength(1)
    })

    it('blocks Guardar while another write of the same project is in flight', async () => {
      const user = userEvent.setup()
      const held = gate()
      serveProjects({
        projects: [project],
        holdWrite: async () => held.opened,
      })
      renderApp([editPath()])
      const name = await nameField()
      await user.clear(name)
      await user.type(name, 'Otro nombre')
      await user.click(save())
      expect(
        await screen.findByRole('button', { name: 'Guardando…' }),
      ).toBeDisabled()
      expect(name).toHaveAttribute('readonly')
      held.open()
      await screen.findByRole('heading', { level: 1, name: /Otro nombre/u })
    })
  })

  describe('leaving', () => {
    it('asks before leaving with changes and keeps them when the person stays', async () => {
      const user = userEvent.setup()
      serveProjects({ projects: [project] })
      renderApp([editPath()])
      const name = await nameField()
      await user.type(name, ' 2')
      await user.click(screen.getByRole('link', { name: 'Cancelar' }))
      const dialog = await screen.findByRole('alertdialog')
      await user.click(within(dialog).getByRole('button', { name: 'Quedarme' }))
      expect(name).toHaveValue('Cocina integral 2')
    })

    it('opens the editor from the record', async () => {
      const user = userEvent.setup()
      serveProjects({ projects: [project] })
      renderApp([`/projects/${project.id}`])
      await user.click(await screen.findByRole('link', { name: 'Editar' }))
      await heading()
    })

    it('does not offer to edit an archived project from the record', async () => {
      const archived = buildProject({ archived: true })
      serveProjects({ projects: [archived] })
      renderApp([`/projects/${archived.id}`])
      await screen.findByRole('heading', { level: 1, name: /Cocina integral/u })
      expect(screen.queryByRole('link', { name: 'Editar' })).toBeNull()
    })
  })

  it.each([
    ['administrator', adminProjectSession],
    ['operator', operatorProjectSession],
  ])('lets the %s correct a project', async (_role, session) => {
    const user = userEvent.setup()
    const server_ = serveProjects({ session: session(), projects: [project] })
    renderApp([editPath()])
    await user.type(await nameField(), ' 2')
    await user.click(save())
    await screen.findByRole('heading', { level: 1, name: /Cocina integral 2/u })
    expect(server_.updates).toHaveLength(1)
    expect(juan().name).toBe('Juan Pérez')
  })

  // T-004-F202 (004/returnTo, review of PR 124): the way back to the filtered list survives editing,
  // whether the person cancels, goes back or saves. The term lives only in history state.
  describe('the way back to the list', () => {
    const listSearch = () =>
      screen.getByRole('searchbox', {
        name: 'Buscar por nombre, número o dirección',
      })
    async function openEditFromFilteredList(
      user: ReturnType<typeof userEvent.setup>,
    ) {
      const cocina = buildProject({ name: 'Cocina integral' })
      serveProjects({ projects: [cocina] })
      const view = renderApp(['/projects?view=list&status=open'])
      await screen.findByRole('link', { name: /Cocina integral/u })
      await user.type(listSearch(), 'coc{Enter}')
      await user.click(
        await screen.findByRole('link', { name: /Cocina integral/u }),
      )
      await screen.findByRole('heading', { level: 1, name: /Cocina integral/u })
      await user.click(screen.getByRole('link', { name: 'Editar' }))
      await heading()
      return view
    }
    async function expectFilteredList(
      user: ReturnType<typeof userEvent.setup>,
      router: Awaited<ReturnType<typeof openEditFromFilteredList>>['router'],
    ) {
      await screen.findByRole('heading', { level: 1, name: /Cocina integral/u })
      await user.click(screen.getByRole('link', { name: '← Proyectos' }))
      await screen.findByRole('heading', { level: 1, name: 'Proyectos' })
      expect(router.state.location.search).toBe('?view=list&status=open')
      expect(router.state.location.state).toEqual({ projectSearch: 'coc' })
      expect(listSearch()).toHaveValue('coc')
    }

    it.each([
      ['Cancelar', 'link', 'Cancelar'],
      ['← Ficha', 'link', '← Ficha'],
    ] as const)(
      'keeps filters and term after %s',
      async (_label, role, name) => {
        const user = userEvent.setup()
        const { router } = await openEditFromFilteredList(user)
        await user.click(screen.getByRole(role, { name }))
        await expectFilteredList(user, router)
      },
    )

    it('keeps filters and term after saving', async () => {
      const user = userEvent.setup()
      const { router } = await openEditFromFilteredList(user)
      const name = await nameField()
      await user.clear(name)
      await user.type(name, 'Cocina nueva')
      await user.click(save())
      await screen.findByRole('heading', { level: 1, name: /Cocina nueva/u })
      await user.click(screen.getByRole('link', { name: '← Proyectos' }))
      await screen.findByRole('heading', { level: 1, name: 'Proyectos' })
      expect(router.state.location.search).toBe('?view=list&status=open')
      expect(router.state.location.state).toEqual({ projectSearch: 'coc' })
    })

    it('drops an unsafe query from the state and keeps the term out of the URL', async () => {
      const user = userEvent.setup()
      serveProjects({ projects: [project] })
      const { router } = renderApp([
        {
          pathname: editPath(),
          state: { returnTo: { search: '?x=<script>', projectSearch: 'coc' } },
        },
      ])
      await heading()
      await user.click(screen.getByRole('link', { name: 'Cancelar' }))
      await screen.findByRole('heading', { level: 1, name: /Cocina integral/u })
      await user.click(screen.getByRole('link', { name: '← Proyectos' }))
      await screen.findByRole('heading', { level: 1, name: 'Proyectos' })
      expect(router.state.location.search).toBe('')
      expect(router.state.location.state).toEqual({ projectSearch: 'coc' })
    })
  })
})
