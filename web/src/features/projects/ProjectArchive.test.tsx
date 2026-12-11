import { act, fireEvent, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it, vi } from 'vitest'
import { queryKeys } from '@/api/queryKeys'
import type { Project, ProjectFilters } from '@/api/types'
import { base, problemResponse } from '@/test/company'
import { genericStages } from '@/test/configuration'
import { buildLabels, buildRenamedLabels } from '@/test/fixtures'
import { gate } from '@/test/gate'
import { server } from '@/test/msw/server'
import { juan } from '@/test/parties'
import {
  attachmentUuid,
  buildAttachment,
  serveAttachments,
} from '@/test/projectAttachments'
import {
  adminProjectSession,
  buildFinance,
  buildNote,
  buildProject,
  serveProjects,
  stageReference,
  type ProjectServerOptions,
} from '@/test/projects'
import { renderApp } from '@/test/renderApp'

const stages = genericStages()
const active = buildProject()
const archived = buildProject({ archived: true, revision: 4 })
const noticeText =
  'Archivado: solo consulta. Para agregar o editar, restauralo.'
const conflictTitle = 'No pudimos completar esta acción.'
const conflictText = 'Revisá el estado del proyecto y de su cliente.'
const uncertainTitle = 'No pudimos confirmar si se guardó.'
const archiveButton = () => screen.findByRole('button', { name: 'Archivar' })
const restoreButton = () => screen.findByRole('button', { name: 'Restaurar' })
const confirmDialog = () => screen.findByRole('alertdialog')
const confirm = async (user: ReturnType<typeof userEvent.setup>) =>
  user.click(
    within(await confirmDialog()).getByRole('button', { name: 'Archivar' }),
  )
const heading = (name: string | RegExp = /Cocina integral/u) =>
  screen.findByRole('heading', { level: 1, name })
const archivedNotice = async () =>
  (await screen.findByText(noticeText)).closest<HTMLElement>('[tabindex="-1"]')!
const renamed = () =>
  server.use(
    http.get(`${base}/settings/labels`, () =>
      HttpResponse.json(buildRenamedLabels()),
    ),
  )

function open(options: ProjectServerOptions, project: Project = active) {
  const server_ = serveProjects({ projects: [project], ...options })
  const view = renderApp([`/projects/${project.id}`])
  return { server_, ...view }
}

// T-004-F501 (004/C-25, US-7.1, FR-011, INV-F4, INV-F8, INV-F9): archive a project from its record.
describe('archive a project', () => {
  it('asks first, names no reason, and cancels with the button or Escape without sending anything', async () => {
    const user = userEvent.setup()
    const { server_ } = open({})
    await heading()
    await user.click(await archiveButton())
    const dialog = await confirmDialog()
    expect(within(dialog).getByText('¿Archivar este proyecto?')).toBeVisible()
    expect(
      within(dialog).getByText(
        'Deja de aparecer en las listas habituales. Conserva su etapa, notas, archivos y operaciones. No cancela presupuestos ni deuda.',
      ),
    ).toBeVisible()
    expect(within(dialog).queryByRole('textbox')).toBeNull()
    await user.click(within(dialog).getByRole('button', { name: 'Cancelar' }))
    await waitFor(() => expect(screen.queryByRole('alertdialog')).toBeNull())
    expect(await archiveButton()).toHaveFocus()
    await user.click(await archiveButton())
    await confirmDialog()
    await user.keyboard('{Escape}')
    await waitFor(() => expect(screen.queryByRole('alertdialog')).toBeNull())
    expect(await archiveButton()).toHaveFocus()
    expect(server_.archives).toEqual([])
  })

  it('opens the question from the keyboard and uses the configured names and gender', async () => {
    const user = userEvent.setup()
    renamed()
    open({})
    await heading()
    ;(await archiveButton()).focus()
    await user.keyboard('{Enter}')
    const dialog = await confirmDialog()
    expect(within(dialog).getByText('¿Archivar esta obra?')).toBeVisible()
    expect(
      within(dialog).getByText(/No cancela cotizaciones ni deuda\.$/u),
    ).toBeVisible()
  })

  it('sends the revision once, shows Archivando… with Cancelar disabled, and never repeats a double click', async () => {
    const user = userEvent.setup()
    const held = gate()
    const { server_ } = open({
      holdWrite: async (kind) => {
        if (kind === 'archive') await held.opened
      },
    })
    await heading()
    await user.click(await archiveButton())
    const dialog = await confirmDialog()
    await user.dblClick(
      within(dialog).getByRole('button', { name: 'Archivar' }),
    )
    const pending = await within(dialog).findByRole('button', {
      name: 'Archivando…',
    })
    expect(pending).toBeDisabled()
    expect(
      within(dialog).getByRole('button', { name: 'Cancelar' }),
    ).toBeDisabled()
    held.open()
    await archivedNotice()
    expect(server_.archives).toEqual([
      { id: active.id, operation: 'archive', body: { expected_revision: 1 } },
    ])
  })

  it.each([
    ['an open one', buildProject()],
    [
      'a closed one',
      buildProject({ stage: stageReference(stages[3]!), closed: true }),
    ],
  ])(
    'archives %s keeping its data and stage, and gives the focus to the notice',
    async (_name, project) => {
      const user = userEvent.setup()
      const { server_ } = open({}, project)
      await heading()
      await user.click(await archiveButton())
      await confirm(user)
      const notice = await archivedNotice()
      await waitFor(() => expect(notice).toHaveFocus())
      expect(screen.queryByRole('alertdialog')).toBeNull()
      expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent(
        `${project.number} · ${project.name}`,
      )
      expect(
        screen.getByText(
          `${project.stage.name} · ${project.closed ? 'Cerrado · Ganado' : 'Abierta'}`,
        ),
      ).toBeVisible()
      expect(
        screen.queryByRole('button', { name: /Archivar|Cambiar etapa/u }),
      ).toBeNull()
      expect(screen.queryByRole('link', { name: 'Editar' })).toBeNull()
      expect(screen.getByRole('button', { name: 'Restaurar' })).toBeVisible()
      expect(server_.forbiddenRequests).toEqual([])
      expect(server_.moves).toEqual([])
    },
  )

  it.each([
    ['a known balance', () => 25_000_00],
    [
      'a balance that cannot be read',
      () => problemResponse('service_unavailable', 503),
    ],
  ])(
    'does not look at money to archive with %s',
    async (_name, balanceCents) => {
      const user = userEvent.setup()
      const withBalance = buildProject({
        capabilities: { ...active.capabilities, financial_summary: true },
      })
      const { server_ } = open({ balanceCents }, withBalance)
      await heading()
      await user.click(await archiveButton())
      await confirm(user)
      await archivedNotice()
      expect(server_.financeRequests).toEqual([])
      expect(server_.forbiddenRequests).toEqual([])
      expect(server_.archives).toHaveLength(1)
    },
  )

  it('says it with the gender of a configured project', async () => {
    const user = userEvent.setup()
    renamed()
    open({})
    await heading()
    await user.click(await archiveButton())
    await confirm(user)
    expect(
      await screen.findByText(
        'Archivada: solo consulta. Para agregar o editar, restaurala.',
      ),
    ).toBeVisible()
  })

  it('keeps the record read-only: no new content, but history is still readable and a file can be retired', async () => {
    const user = userEvent.setup()
    const file = buildAttachment({ id: attachmentUuid(1) })
    const server_ = serveProjects({
      projects: [active],
      notes: { [active.id]: [buildNote({ body: 'Nota anterior' })] },
    })
    const files = serveAttachments(server_, {
      attachments: { [active.id]: [file] },
    })
    renderApp([`/projects/${active.id}`])
    await heading()
    await user.click(await archiveButton())
    await confirm(user)
    await archivedNotice()
    await user.click(screen.getByRole('link', { name: 'Notas' }))
    expect(await screen.findByText('Nota anterior')).toBeVisible()
    expect(screen.queryByRole('textbox', { name: 'Nota' })).toBeNull()
    expect(screen.queryByRole('button', { name: 'Agregar nota' })).toBeNull()
    await user.click(screen.getByRole('link', { name: 'Etapas' }))
    expect(
      await screen.findByRole('region', { name: 'Historial de etapas' }),
    ).toBeVisible()
    await user.click(screen.getByRole('link', { name: 'Archivos' }))
    await screen.findByText(file.download_name)
    expect(screen.queryByRole('button', { name: 'Agregar archivo' })).toBeNull()
    await user.click(
      screen.getByRole('button', { name: `Retirar ${file.download_name}` }),
    )
    await user.click(
      within(await confirmDialog()).getByRole('button', { name: 'Retirar' }),
    )
    await screen.findByText('Todavía no hay archivos.')
    expect(files.removals).toEqual([file.id])
    // The project stays archived and nothing but the file moved.
    expect(server_.archives).toHaveLength(1)
    expect(screen.getByText(noticeText)).toBeVisible()
  })

  it('does not offer to edit an archived record by its address', async () => {
    const { server_ } = open({}, archived)
    await screen.findByText(noticeText)
    expect(server_.updates).toEqual([])
    expect(screen.queryByRole('link', { name: 'Editar' })).toBeNull()
    expect(screen.queryByRole('button', { name: 'Archivar' })).toBeNull()
  })

  it('marks every list as stale, whatever its filters, and S-22 with them', async () => {
    const user = userEvent.setup()
    const combos: ProjectFilters[] = (
      ['exclude', 'include', 'only'] as const
    ).map((archivedFilter) => ({
      q: '',
      customer_id: null,
      stage_id: null,
      status: 'all',
      archived: archivedFilter,
      overdue: false,
    }))
    const withCustomer: ProjectFilters = {
      ...combos[0]!,
      customer_id: juan().id,
    }
    const serveClient = serveProjects({ projects: [active] })
    void serveClient
    const { queryClient } = renderApp([`/projects/${active.id}`])
    // Lists nobody watches are kept, so what the archive does to them can be read.
    queryClient.setQueryDefaults(queryKeys.projects.lists, { gcTime: Infinity })
    for (const filters of [...combos, withCustomer])
      queryClient.setQueryData(queryKeys.projects.list(filters), {
        pages: [{ items: [], has_more: false }],
        pageParams: [0],
      })
    await heading()
    await user.click(await archiveButton())
    await confirm(user)
    await archivedNotice()
    for (const filters of [...combos, withCustomer])
      expect(
        queryClient.getQueryState(queryKeys.projects.list(filters))
          ?.isInvalidated,
      ).toBe(true)
  })

  it('leaves the list and enters the archived ones, and the record is still there', async () => {
    const user = userEvent.setup()
    serveProjects({ projects: [active] })
    renderApp(['/projects?view=list'])
    await user.click(
      await screen.findByRole('link', { name: /Cocina integral/u }),
    )
    await heading()
    await user.click(await archiveButton())
    await confirm(user)
    await archivedNotice()
    await user.click(screen.getByRole('link', { name: '← Proyectos' }))
    await screen.findByText('Todavía no hay proyectos.')
    expect(screen.queryByRole('link', { name: /Cocina integral/u })).toBeNull()
    await user.selectOptions(
      screen.getByRole('combobox', { name: 'Archivo' }),
      'only',
    )
    await user.click(
      await screen.findByRole('link', { name: /Cocina integral/u }),
    )
    expect(await screen.findByText(noticeText)).toBeVisible()
  })

  describe('when the server refuses or is lost', () => {
    it('says a 409 without a cause, offers to read again, keeps the state and never resends', async () => {
      const user = userEvent.setup()
      const { server_ } = open({
        archiveAnswer: () => problemResponse('invalid_state', 409),
      })
      await heading()
      await user.click(await archiveButton())
      await confirm(user)
      const alert = await screen.findByRole('alert')
      expect(within(alert).getByText(conflictTitle)).toBeVisible()
      expect(within(alert).getByText(conflictText)).toBeVisible()
      expect(screen.queryByText(/borrar|eliminar|anulad/iu)).toBeNull()
      expect(screen.queryByRole('alertdialog')).toBeNull()
      expect(await archiveButton()).toHaveFocus()
      expect(server_.archives).toHaveLength(1)
      await user.click(
        within(alert).getByRole('button', { name: 'Actualizar datos' }),
      )
      await waitFor(() => expect(screen.queryByRole('alert')).toBeNull())
      expect(await archiveButton()).toHaveFocus()
      expect(server_.archives).toHaveLength(1)
    })

    it('says the conflict with the configured names', async () => {
      const user = userEvent.setup()
      renamed()
      open({ archiveAnswer: () => problemResponse('invalid_state', 409) })
      await heading()
      await user.click(await archiveButton())
      await confirm(user)
      expect(
        await screen.findByText(
          'Revisá el estado de la obra y de su comitente.',
        ),
      ).toBeVisible()
    })

    it('puts the focus on the notice of a refused action and offers no way to force it', async () => {
      const user = userEvent.setup()
      open({ archiveAnswer: () => problemResponse('forbidden', 403) })
      await heading()
      await user.click(await archiveButton())
      await confirm(user)
      const alert = await screen.findByRole('alert')
      expect(
        within(alert).getByText('No tenés permiso para hacer esto.'),
      ).toBeVisible()
      await waitFor(() => expect(alert.parentElement).toHaveFocus())
      expect(within(alert).queryByRole('button')).toBeNull()
    })

    it('leaves a session that expired to the central exit, with no notice of its own', async () => {
      const user = userEvent.setup()
      const onUnauthenticated = vi.fn()
      serveProjects({
        projects: [active],
        archiveAnswer: () => problemResponse('unauthenticated', 401),
      })
      renderApp([`/projects/${active.id}`], { onUnauthenticated })
      await heading()
      await user.click(await archiveButton())
      await confirm(user)
      await waitFor(() => expect(onUnauthenticated).toHaveBeenCalled())
      expect(screen.queryByText(conflictTitle)).toBeNull()
    })

    it('leaves to the not found screen when the project is gone', async () => {
      const user = userEvent.setup()
      let gone = false
      open({
        archiveAnswer: () => {
          gone = true
          return problemResponse('not_found', 404)
        },
        detailAnswer: () =>
          gone ? problemResponse('not_found', 404) : undefined,
      })
      await heading()
      await user.click(await archiveButton())
      await confirm(user)
      expect(
        await screen.findByRole('heading', {
          level: 1,
          name: 'No encontramos este proyecto.',
        }),
      ).toBeVisible()
    })

    // T-004-F501 (004/ui.md §13.1, 404 de una escritura): the 404 of a write drops the cached record at
    // once; if the reread fails too, the load error shows, never the name from the cache.
    it('never shows the cached record after a 404 even when the reread fails', async () => {
      const user = userEvent.setup()
      let gone = false
      open({
        archiveAnswer: () => {
          gone = true
          return problemResponse('not_found', 404)
        },
        detailAnswer: () => (gone ? HttpResponse.error() : undefined),
      })
      await heading()
      await user.click(await archiveButton())
      await confirm(user)
      expect(
        await screen.findByText('No pudimos cargar esta información.'),
      ).toBeVisible()
      expect(screen.queryByText(/Cocina integral/u)).toBeNull()
    })

    // T-004-F501 (004/ui.md §13.1, 403 archivar/restaurar): the refused action is not offered again
    // while the record stays open.
    it('does not offer Archivar again after the server refuses it', async () => {
      const user = userEvent.setup()
      open({ archiveAnswer: () => problemResponse('forbidden', 403) })
      await heading()
      await user.click(await archiveButton())
      await confirm(user)
      await screen.findByRole('alert')
      expect(screen.queryByRole('button', { name: 'Archivar' })).toBeNull()
    })

    it('does not offer Restaurar again after the server refuses it', async () => {
      const user = userEvent.setup()
      open({ archiveAnswer: () => problemResponse('forbidden', 403) }, archived)
      await user.click(await restoreButton())
      const alert = await screen.findByRole('alert')
      expect(
        within(alert).getByText('No tenés permiso para hacer esto.'),
      ).toBeVisible()
      expect(screen.queryByRole('button', { name: 'Restaurar' })).toBeNull()
    })

    it.each([
      ['a lost answer', () => HttpResponse.error()],
      ['a server that failed', () => problemResponse('internal', 500)],
    ])(
      'does not claim failure after %s: it asks to check the state and never resends',
      async (_name, answer) => {
        const user = userEvent.setup()
        const { server_ } = open({ archiveAnswer: answer })
        await heading()
        await user.click(await archiveButton())
        await confirm(user)
        const alert = await screen.findByRole('alert')
        expect(within(alert).getByText(uncertainTitle)).toBeVisible()
        expect(
          within(alert).getByText(
            'Revisá el estado actual antes de volver a intentar.',
          ),
        ).toBeVisible()
        expect(server_.archives).toHaveLength(1)
        await act(() => new Promise((resolve) => setTimeout(resolve, 50)))
        expect(server_.archives).toHaveLength(1)
      },
    )
  })

  it('archives with the revision that the previous write of the project produced', async () => {
    const user = userEvent.setup()
    const held = gate()
    const { server_ } = open({
      holdWrite: async (kind) => {
        if (kind === 'move') await held.opened
      },
    })
    await heading()
    await user.click(
      await screen.findByRole('button', { name: 'Cambiar etapa' }),
    )
    await user.click(await screen.findByRole('radio', { name: /Aprobado/u }))
    await user.click(screen.getByRole('button', { name: 'Guardar' }))
    await waitFor(() => expect(server_.moves).toHaveLength(1))
    held.open()
    await screen.findByText('Aprobado · Abierta')
    await user.click(await archiveButton())
    await confirm(user)
    await archivedNotice()
    // The archive left with the revision the move produced, after the move had answered.
    expect(server_.archives[0]?.body.expected_revision).toBe(2)
  })

  it('does not open the question while another write of the record is on its way', async () => {
    const user = userEvent.setup()
    const held = gate()
    open({
      holdWrite: async (kind) => {
        if (kind === 'move') await held.opened
      },
    })
    await heading()
    await user.click(
      await screen.findByRole('button', { name: 'Cambiar etapa' }),
    )
    await user.click(await screen.findByRole('radio', { name: /Aprobado/u }))
    await user.click(screen.getByRole('button', { name: 'Guardar' }))
    const trigger = await screen.findByRole('button', {
      name: 'Archivar',
      hidden: true,
    })
    await waitFor(() =>
      expect(trigger).toHaveAttribute('aria-disabled', 'true'),
    )
    expect(trigger).toHaveAccessibleDescription(
      'Hay otro cambio de este proyecto en curso. Esperá a que termine.',
    )
    fireEvent.click(trigger)
    expect(screen.queryByRole('alertdialog')).toBeNull()
    held.open()
  })
})

// T-004-F501 (004/C-25, US-7.3, FR-013, BR-04): restore keeps the number and the stage, and the server
// decides whether the customer allows it.
describe('restore a project', () => {
  it('sends DELETE with the revision in the body, shows Restaurando… and keeps number and stage', async () => {
    const user = userEvent.setup()
    const held = gate()
    const { server_ } = open(
      {
        holdWrite: async (kind) => {
          if (kind === 'restore') await held.opened
        },
      },
      archived,
    )
    await restoreButton()
    await user.click(await restoreButton())
    expect(
      await screen.findByRole('button', { name: 'Restaurando…' }),
    ).toHaveAttribute('aria-disabled', 'true')
    await user.click(screen.getByRole('button', { name: 'Restaurando…' }))
    held.open()
    expect(
      await screen.findByRole('button', { name: 'Archivar' }),
    ).toBeVisible()
    expect(server_.archives).toEqual([
      { id: archived.id, operation: 'restore', body: { expected_revision: 4 } },
    ])
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent(
      'P-0001 · Cocina integral',
    )
    expect(screen.getByText('Presupuesto · Abierta')).toBeVisible()
    expect(screen.queryByText(noticeText)).toBeNull()
  })

  it('brings back the actions and moves the focus to the one that replaces Restaurar', async () => {
    const user = userEvent.setup()
    open({}, archived)
    await user.click(await restoreButton())
    const trigger = await archiveButton()
    await waitFor(() => expect(trigger).toHaveFocus())
    expect(screen.getByRole('button', { name: 'Cambiar etapa' })).toBeVisible()
    expect(screen.getByRole('link', { name: 'Editar' })).toBeVisible()
  })

  // T-004-F501 (004/ui.md §14.7): a toast after each 200 that changes the state, none otherwise.
  it('says it in a toast after archiving and after restoring', async () => {
    const user = userEvent.setup()
    open({})
    await heading()
    await user.click(await archiveButton())
    await confirm(user)
    expect(await screen.findByText('Archivaste el proyecto.')).toBeVisible()
    await user.click(await restoreButton())
    expect(await screen.findByText('Restauraste el proyecto.')).toBeVisible()
  })

  it('words the toasts with the configured name and gender', async () => {
    const user = userEvent.setup()
    renamed()
    open({})
    await user.click(await archiveButton())
    await confirm(user)
    expect(await screen.findByText('Archivaste la obra.')).toBeVisible()
  })

  it('shows no toast when the command is refused', async () => {
    const user = userEvent.setup()
    open({ archiveAnswer: () => problemResponse('invalid_state', 409) })
    await heading()
    await user.click(await archiveButton())
    await confirm(user)
    await screen.findByText(conflictTitle)
    expect(screen.queryByText('Archivaste el proyecto.')).toBeNull()
  })

  it('restores with the keyboard', async () => {
    const user = userEvent.setup()
    open({}, archived)
    ;(await restoreButton()).focus()
    await user.keyboard('{Enter}')
    await archiveButton()
  })

  it('invalidates every list on restore too', async () => {
    const user = userEvent.setup()
    const filters: ProjectFilters = {
      q: '',
      customer_id: null,
      stage_id: null,
      status: 'all',
      archived: 'only',
      overdue: false,
    }
    serveProjects({ projects: [archived] })
    const { queryClient } = renderApp([`/projects/${archived.id}`])
    queryClient.setQueryDefaults(queryKeys.projects.lists, { gcTime: Infinity })
    queryClient.setQueryData(queryKeys.projects.list(filters), {
      pages: [{ items: [archived], has_more: false }],
      pageParams: [0],
    })
    await user.click(await restoreButton())
    await archiveButton()
    expect(
      queryClient.getQueryState(queryKeys.projects.list(filters))
        ?.isInvalidated,
    ).toBe(true)
  })

  it.each([
    [
      'an archived customer',
      { archived: true, role_active: true },
      'Cliente archivado: para restaurar este proyecto, primero restauralo en Agenda.',
    ],
    [
      'an archived customer whose role was also retired (archived rules)',
      { archived: true, role_active: false },
      'Cliente archivado: para restaurar este proyecto, primero restauralo en Agenda.',
    ],
    [
      'a customer whose role was retired',
      { archived: false, role_active: false },
      'Rol de cliente retirado: para restaurar este proyecto, primero agregá ese rol en Agenda.',
    ],
  ])(
    'explains %s next to Restaurar, links to the Agenda and lets the server decide',
    async (_name, flags, text) => {
      const user = userEvent.setup()
      const inactive = buildProject({
        archived: true,
        revision: 4,
        customer: { id: juan().id, name: juan().name, ...flags },
      })
      const { server_ } = open({}, inactive)
      expect(await screen.findByText(text)).toBeVisible()
      expect(await restoreButton()).toHaveAccessibleDescription(text)
      expect(
        screen.getByRole('link', { name: 'Ver en Agenda' }),
      ).toHaveAttribute('href', `/parties/${juan().id}`)
      await user.click(await restoreButton())
      expect(await screen.findByText(conflictTitle)).toBeVisible()
      expect(screen.getByText(conflictText)).toBeVisible()
      // The customer is never restored on the way, and the project stays archived.
      expect(server_.archives).toHaveLength(1)
      expect(screen.getByText(noticeText)).toBeVisible()
      expect(
        screen.queryByText(text, { selector: '[role="alert"] *' }),
      ).toBeNull()
    },
  )

  it('says the explanation with the gender of the configured customer', async () => {
    renamed()
    const inactive = buildProject({
      archived: true,
      customer: {
        id: juan().id,
        name: juan().name,
        archived: true,
        role_active: true,
      },
    })
    open({}, inactive)
    expect(
      await screen.findByText(
        'Comitente archivado: para restaurar esta obra, primero restauralo en Agenda.',
      ),
    ).toBeVisible()
  })

  it('uses the feminine form for a feminine customer', async () => {
    server.use(
      http.get(`${base}/settings/labels`, () =>
        HttpResponse.json(
          buildLabels({
            customer: {
              singular: 'Clienta',
              plural: 'Clientas',
              gender: 'feminine',
            },
          }),
        ),
      ),
    )
    const inactive = buildProject({
      archived: true,
      customer: {
        id: juan().id,
        name: juan().name,
        archived: true,
        role_active: true,
      },
    })
    open({}, inactive)
    expect(
      await screen.findByText(
        'Clienta archivada: para restaurar este proyecto, primero restaurala en Agenda.',
      ),
    ).toBeVisible()
  })

  it('says a refusal of an initial record that was voided with the same neutral text, with no cause invented', async () => {
    const user = userEvent.setup()
    open(
      { archiveAnswer: () => problemResponse('invalid_state', 409) },
      archived,
    )
    await user.click(await restoreButton())
    const alert = await screen.findByRole('alert')
    expect(within(alert).getByText(conflictTitle)).toBeVisible()
    expect(alert).not.toHaveTextContent(/anul|apertura|alta inicial/iu)
    expect(
      within(alert).queryByRole('button', { name: /borrar|eliminar/iu }),
    ).toBeNull()
    // The button stays where it was, with the focus on it.
    expect(await restoreButton()).toHaveFocus()
  })

  it('puts the focus on the notice of a refused restore', async () => {
    const user = userEvent.setup()
    open({ archiveAnswer: () => problemResponse('forbidden', 403) }, archived)
    await user.click(await restoreButton())
    const alert = await screen.findByRole('alert')
    await waitFor(() => expect(alert.parentElement).toHaveFocus())
  })

  it('does not resend after a lost answer, and a reread settles the state', async () => {
    const user = userEvent.setup()
    let lost = true
    const { server_ } = open(
      {
        archiveAnswer: () => (lost ? HttpResponse.error() : undefined),
      },
      archived,
    )
    await user.click(await restoreButton())
    expect(await screen.findByText(uncertainTitle)).toBeVisible()
    lost = false
    await user.click(screen.getByRole('button', { name: 'Actualizar datos' }))
    await waitFor(() => expect(screen.queryByText(uncertainTitle)).toBeNull())
    expect(server_.archives).toHaveLength(1)
    expect(await restoreButton()).toHaveFocus()
  })

  it('closes the question when a reread shows the project already archived, and sends nothing', async () => {
    const user = userEvent.setup()
    let reread = false
    const { server_, queryClient } = open({
      detailAnswer: () =>
        reread
          ? HttpResponse.json({
              project: { ...active, archived: true, revision: 2 },
              warnings: [],
            })
          : undefined,
    })
    await heading()
    await user.click(await archiveButton())
    await confirmDialog()
    // Another session archived it while the question was open.
    reread = true
    await act(() =>
      queryClient.invalidateQueries({
        queryKey: queryKeys.projects.detail(active.id),
      }),
    )
    await waitFor(() => expect(screen.queryByRole('alertdialog')).toBeNull())
    expect(await screen.findByText(noticeText)).toBeVisible()
    expect(server_.archives).toEqual([])
    expect(screen.queryByText('Archivaste el proyecto.')).toBeNull()
  })

  it('keeps the commercial reads out: restoring is not a financial operation', async () => {
    const user = userEvent.setup()
    const { server_ } = open({}, archived)
    await user.click(await restoreButton())
    await archiveButton()
    expect(server_.forbiddenRequests).toEqual([])
    expect(server_.financeRequests).toEqual([])
    expect(adminProjectSession().permissions).toContain('projects.manage')
    expect(buildFinance(archived, 0).project_id).toBe(archived.id)
  })
})
