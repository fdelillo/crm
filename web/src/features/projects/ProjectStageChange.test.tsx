import { act, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { queryKeys } from '@/api/queryKeys'
import type { Project } from '@/api/types'
import { base, problemResponse } from '@/test/company'
import { genericStages } from '@/test/configuration'
import { buildLabels, buildRenamedLabels } from '@/test/fixtures'
import { gate } from '@/test/gate'
import { server } from '@/test/msw/server'
import { juan } from '@/test/parties'
import {
  adminProjectSession,
  buildProject,
  generatedProjects,
  serveProjects,
  stageReference,
} from '@/test/projects'
import { renderApp } from '@/test/renderApp'

const stages = genericStages()
const [, approved, , finished] = stages as [
  (typeof stages)[0],
  (typeof stages)[0],
  (typeof stages)[0],
  (typeof stages)[0],
  (typeof stages)[0],
]
const open = buildProject()
const closed = buildProject({
  stage: stageReference(finished),
  closed: true,
})
const trigger = () => screen.findByRole('button', { name: 'Cambiar etapa' })
const dialogOf = (number = 'P-0001') =>
  screen.findByRole('dialog', { name: `Cambiar etapa de ${number}` })
const save = (dialog: HTMLElement) =>
  within(dialog).getByRole('button', { name: 'Guardar' })
const choose = async (
  user: ReturnType<typeof userEvent.setup>,
  dialog: HTMLElement,
  name: RegExp,
) => user.click(await within(dialog).findByRole('radio', { name }))
const heading = (name: string | RegExp) =>
  screen.findByRole('heading', { level: 1, name })

async function openDialog(user: ReturnType<typeof userEvent.setup>) {
  await user.click(await trigger())
  return dialogOf()
}

// T-004-F203 (004/C-21, INV-F4, INV-F8, INV-F12, P-F4 A): change the stage of a project.
describe('change the stage of a project', () => {
  describe('the dialog', () => {
    it('offers only the active stages, marks the current one and closes without a request', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [open] })
      renderApp([`/projects/${open.id}`])
      await heading(/Cocina integral/u)
      const dialog = await openDialog(user)
      const radios = await within(dialog).findAllByRole('radio')
      expect(
        radios.map((radio) =>
          (radio.closest('label')?.textContent ?? '').trim(),
        ),
      ).toEqual([
        'Presupuesto · Abierta (actual)',
        'Aprobado · Abierta',
        'En curso · Abierta',
        'Finalizado · Cerrado · Ganado',
        'Perdido · Cerrado · Perdido',
      ])
      expect(
        within(dialog).getByRole('radio', { name: /Presupuesto/u }),
      ).toBeChecked()
      await user.click(within(dialog).getByRole('button', { name: 'Cancelar' }))
      await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
      expect(await trigger()).toHaveFocus()
      await user.click(await trigger())
      await dialogOf()
      await user.keyboard('{Escape}')
      await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
      expect(server_.moves).toEqual([])
    })

    it('asks for the stages only when the dialog opens, and shows loading inside it', async () => {
      const user = userEvent.setup()
      const held = gate()
      serveProjects({ projects: [open] })
      let requests = 0
      server.use(
        http.get(`${base}/stages`, async () => {
          requests += 1
          await held.opened
          return HttpResponse.json({ items: stages })
        }),
      )
      renderApp([`/projects/${open.id}`])
      await heading(/Cocina integral/u)
      expect(requests).toBe(0)
      const dialog = await openDialog(user)
      expect(await within(dialog).findByText('Cargando etapas')).toBeVisible()
      expect(save(dialog)).toBeDisabled()
      held.open()
      expect(
        await within(dialog).findByRole('radio', { name: /Aprobado/u }),
      ).toBeVisible()
      expect(save(dialog)).toBeEnabled()
    })

    it('explains a failed stage list inside the dialog and retries there', async () => {
      const user = userEvent.setup()
      serveProjects({ projects: [open] })
      let failing = true
      server.use(
        http.get(`${base}/stages`, () =>
          failing
            ? problemResponse('internal', 500)
            : HttpResponse.json({ items: stages }),
        ),
      )
      renderApp([`/projects/${open.id}`])
      await heading(/Cocina integral/u)
      const dialog = await openDialog(user)
      expect(
        await within(dialog).findByText('No pudimos cargar las etapas.'),
      ).toBeVisible()
      expect(save(dialog)).toBeDisabled()
      failing = false
      await user.click(
        within(dialog).getByRole('button', { name: 'Reintentar' }),
      )
      expect(
        await within(dialog).findByRole('radio', { name: /Aprobado/u }),
      ).toBeVisible()
      await user.click(within(dialog).getByRole('button', { name: 'Cancelar' }))
    })

    it('blocks choosing from a list that could not be confirmed and unblocks it after rereading', async () => {
      const user = userEvent.setup()
      serveProjects({ projects: [open] })
      let failing = false
      server.use(
        http.get(`${base}/stages`, () =>
          failing
            ? problemResponse('service_unavailable', 503)
            : HttpResponse.json({ items: stages }),
        ),
      )
      const { queryClient } = renderApp([`/projects/${open.id}`], {
        configureQueryClient: (client) =>
          client.setDefaultOptions({
            ...client.getDefaultOptions(),
            queries: { ...client.getDefaultOptions().queries, gcTime: 60_000 },
          }),
      })
      await heading(/Cocina integral/u)
      let dialog = await openDialog(user)
      await within(dialog).findByRole('radio', { name: /Aprobado/u })
      await user.click(within(dialog).getByRole('button', { name: 'Cancelar' }))
      await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
      failing = true
      await act(async () => {
        await queryClient.invalidateQueries({
          queryKey: queryKeys.settings.stages,
        })
      })
      dialog = await openDialog(user)
      await user.click(
        await within(dialog).findByRole('radio', { name: /Aprobado/u }),
      )
      expect(
        await within(dialog).findByText(
          'La lista de etapas puede estar desactualizada. Actualizala para elegir.',
        ),
      ).toBeVisible()
      expect(save(dialog)).toBeDisabled()
      const retry = within(dialog).getByRole('button', { name: 'Reintentar' })
      retry.focus()
      failing = false
      await user.click(retry)
      await waitFor(() => expect(save(dialog)).toBeEnabled())
      // The retry button went away with the warning: the focus moves to the choice, not to the body.
      await waitFor(() =>
        expect(
          within(dialog).getByRole('radio', { name: /Aprobado/u }),
        ).toHaveFocus(),
      )
    })
  })

  describe('moving', () => {
    it('sends nothing when the current stage stays chosen, and no success toast', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [open] })
      renderApp([`/projects/${open.id}`])
      await heading(/Cocina integral/u)
      const dialog = await openDialog(user)
      await within(dialog).findByRole('radio', { name: /Aprobado/u })
      await user.click(save(dialog))
      await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
      expect(server_.moves).toEqual([])
      expect(screen.queryByText(/Cambiaste la etapa/u)).toBeNull()
    })

    it('sends the revision and the stage, and shows the confirmed stage with a new history row', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [open] })
      renderApp([`/projects/${open.id}`], {
        configureQueryClient: (client) =>
          client.setDefaultOptions({
            ...client.getDefaultOptions(),
            queries: { ...client.getDefaultOptions().queries, gcTime: 60_000 },
          }),
      })
      await heading(/Cocina integral/u)
      const dialog = await openDialog(user)
      await choose(user, dialog, /Aprobado/u)
      await user.click(save(dialog))
      expect(
        await screen.findByText('Cambiaste la etapa a «Aprobado».'),
      ).toBeVisible()
      expect(server_.moves).toEqual([
        { id: open.id, body: { expected_revision: 1, stage_id: approved.id } },
      ])
      expect(screen.getByText('Aprobado · Abierta')).toBeVisible()
      expect(server_.detailRequests).toHaveLength(1)
      await user.click(screen.getByRole('link', { name: 'Etapas' }))
      expect(await screen.findByText('De Presupuesto a Aprobado')).toBeVisible()
    })

    it('lets the type of the stage decide, not its name', async () => {
      const user = userEvent.setup()
      const deceptive = stages.map((stage) =>
        stage.id === approved.id
          ? { ...stage, name: 'Ganado', type: 'open' as const }
          : stage.id === finished.id
            ? { ...stage, name: 'En marcha' }
            : stage,
      )
      const server_ = serveProjects({ projects: [open], stages: deceptive })
      renderApp([`/projects/${open.id}`])
      await heading(/Cocina integral/u)
      const dialog = await openDialog(user)
      await choose(user, dialog, /^Ganado ·/u)
      expect(within(dialog).queryByText(/Cerrar no/u)).toBeNull()
      await choose(user, dialog, /En marcha/u)
      expect(
        await within(dialog).findByText(
          /Todavía no podemos verificar el saldo/u,
        ),
      ).toBeVisible()
      await user.click(save(dialog))
      await screen.findByText('Cambiaste la etapa a «En marcha».')
      expect(screen.getByText('En marcha · Cerrado · Ganado')).toBeVisible()
      expect(server_.moves).toHaveLength(1)
    })
  })

  describe('closing does not touch the debt (P-F4 A)', () => {
    const withCapability = (overrides: Partial<Project> = {}) =>
      buildProject({
        capabilities: {
          financial_summary: true,
          adjustment_history: false,
          adjustments: false,
          payment_schedule: false,
          costs: false,
        },
        ...overrides,
      })

    it.each([
      [150_050, /Cerrar no cancela el saldo pendiente de ARS\s1\.500,50\./u],
      [0, /Cerrar no modifica los cobros ni la deuda\./u],
      [-2_500, /Hay saldo a favor de ARS\s25,00; el cierre no lo modifica\./u],
    ])(
      'warns before saving, with the known balance %i',
      async (balance, text) => {
        const user = userEvent.setup()
        const project = withCapability()
        const server_ = serveProjects({
          projects: [project],
          balanceCents: () => balance,
        })
        renderApp([`/projects/${project.id}`])
        await heading(/Cocina integral/u)
        const dialog = await openDialog(user)
        await within(dialog).findByRole('radio', { name: /Aprobado/u })
        expect(server_.financeRequests).toEqual([])
        await choose(user, dialog, /Finalizado/u)
        expect(await within(dialog).findByText(text)).toBeVisible()
        expect(server_.financeRequests).toEqual([project.id])
        // The notice is part of the dialog: one button confirms, and nothing was sent yet.
        expect(server_.moves).toEqual([])
        await user.click(save(dialog))
        await screen.findByText('Cambiaste la etapa a «Finalizado».')
        expect(server_.moves).toHaveLength(1)
      },
    )

    it('says it cannot verify the balance without the capability, and asks nothing financial', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [open] })
      renderApp([`/projects/${open.id}`])
      await heading(/Cocina integral/u)
      const dialog = await openDialog(user)
      await choose(user, dialog, /Perdido/u)
      expect(
        await within(dialog).findByText(
          'Todavía no podemos verificar el saldo. Cerrar no cancela lo que quede pendiente.',
        ),
      ).toBeVisible()
      expect(
        within(dialog).getByText(/no anula la deuda ni los cobros/u),
      ).toBeVisible()
      expect(server_.financeRequests).toEqual([])
      expect(server_.forbiddenRequests).toEqual([])
      expect(save(dialog)).toBeEnabled()
    })

    it('does not ask for the balance when the session cannot see balances', async () => {
      const user = userEvent.setup()
      const project = withCapability()
      const server_ = serveProjects({
        session: adminProjectSession({ permissions: ['projects.manage'] }),
        projects: [project],
        balanceCents: () => 100,
      })
      renderApp([`/projects/${project.id}`])
      await heading(/Cocina integral/u)
      const dialog = await openDialog(user)
      await choose(user, dialog, /Finalizado/u)
      expect(
        await within(dialog).findByText(
          /Todavía no podemos verificar el saldo/u,
        ),
      ).toBeVisible()
      expect(server_.financeRequests).toEqual([])
    })

    it('keeps the closing allowed when the balance cannot be read', async () => {
      const user = userEvent.setup()
      const project = withCapability()
      serveProjects({
        projects: [project],
        balanceCents: () => problemResponse('service_unavailable', 503),
      })
      renderApp([`/projects/${project.id}`])
      await heading(/Cocina integral/u)
      const dialog = await openDialog(user)
      await choose(user, dialog, /Finalizado/u)
      expect(
        await within(dialog).findByText(
          /Todavía no podemos verificar el saldo/u,
        ),
      ).toBeVisible()
      await user.click(save(dialog))
      await screen.findByText('Cambiaste la etapa a «Finalizado».')
    })

    it('shows the warnings of the server on the record after closing', async () => {
      const user = userEvent.setup()
      serveProjects({
        projects: [open],
        moveWarnings: ['pending_balance', 'financial_unavailable'],
      })
      renderApp([`/projects/${open.id}`])
      await heading(/Cocina integral/u)
      const dialog = await openDialog(user)
      await choose(user, dialog, /Finalizado/u)
      await user.click(save(dialog))
      expect(
        await screen.findByText('Cerrar no cancela el saldo pendiente.'),
      ).toBeVisible()
      expect(
        screen.getByText(
          'Todavía no podemos verificar el saldo. Cerrar no cancela lo que quede pendiente.',
        ),
      ).toBeVisible()
    })
  })

  describe('reopening', () => {
    it('says it with the gender of the configured project', async () => {
      const user = userEvent.setup()
      serveProjects({ projects: [closed] })
      server.use(
        http.get(`${base}/settings/labels`, () =>
          HttpResponse.json(buildRenamedLabels()),
        ),
      )
      renderApp([`/projects/${closed.id}`])
      await heading(/Cocina integral/u)
      const dialog = await openDialog(user)
      await choose(user, dialog, /En curso/u)
      expect(within(dialog).getByText('Vuelve a quedar abierta.')).toBeVisible()
    })

    it('says the work becomes open again and sends the move', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [closed] })
      renderApp([`/projects/${closed.id}`])
      await heading(/Cocina integral/u)
      const dialog = await openDialog(user)
      await choose(user, dialog, /En curso/u)
      expect(within(dialog).getByText('Vuelve a quedar abierto.')).toBeVisible()
      await user.click(save(dialog))
      await screen.findByText('Cambiaste la etapa a «En curso».')
      expect(server_.moves[0]?.body).toEqual({
        expected_revision: 1,
        stage_id: stages[2]!.id,
      })
    })

    // T-004-F301 review 2 (004/ui.md §3.1): the refusal agrees with the gender of the configured customer.
    it('says the refusal with a feminine archived customer', async () => {
      const user = userEvent.setup()
      const archived = buildProject({
        stage: stageReference(finished),
        closed: true,
        customer: {
          id: juan().id,
          name: juan().name,
          archived: true,
          role_active: true,
        },
      })
      serveProjects({ projects: [archived] })
      server.use(
        http.get(`${base}/settings/labels`, () =>
          HttpResponse.json(
            buildLabels({
              project: {
                singular: 'Obra',
                plural: 'Obras',
                gender: 'feminine',
              },
              customer: {
                singular: 'Clienta',
                plural: 'Clientas',
                gender: 'feminine',
              },
            }),
          ),
        ),
      )
      renderApp([`/projects/${archived.id}`])
      await heading(/Cocina integral/u)
      const dialog = await openDialog(user)
      await choose(user, dialog, /En curso/u)
      expect(
        within(dialog).getByText(
          'No se puede reabrir mientras la clienta esté archivada.',
        ),
      ).toBeVisible()
      expect(within(dialog).getByText('Vuelve a quedar abierta.')).toBeVisible()
    })

    it('does not offer to reopen with an inactive customer, and points to the Agenda', async () => {
      const user = userEvent.setup()
      const retired = buildProject({
        stage: stageReference(finished),
        closed: true,
        customer: {
          id: juan().id,
          name: juan().name,
          archived: true,
          role_active: false,
        },
      })
      const server_ = serveProjects({ projects: [retired] })
      renderApp([`/projects/${retired.id}`])
      await heading(/Cocina integral/u)
      const dialog = await openDialog(user)
      await choose(user, dialog, /En curso/u)
      expect(save(dialog)).toBeDisabled()
      expect(
        within(dialog).getByText(
          /No se puede reabrir mientras el cliente esté/u,
        ),
      ).toBeVisible()
      expect(
        within(dialog).getByRole('link', { name: 'Ver en Agenda' }),
      ).toHaveAttribute('href', `/parties/${juan().id}`)
      // Closing another way is still possible: only the reopening depends on the customer.
      await choose(user, dialog, /Perdido/u)
      expect(save(dialog)).toBeEnabled()
      expect(server_.moves).toEqual([])
    })
  })

  describe('rejections and uncertain answers', () => {
    it('says a conflict neutrally, keeps the choice, rereads and does not repeat the move', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({
        projects: [open],
        moveAnswer: () => problemResponse('invalid_state', 409),
      })
      renderApp([`/projects/${open.id}`])
      await heading(/Cocina integral/u)
      const dialog = await openDialog(user)
      await choose(user, dialog, /Aprobado/u)
      await user.click(save(dialog))
      expect(
        await within(dialog).findByText('No pudimos cambiar la etapa.'),
      ).toBeVisible()
      expect(
        within(dialog).getByText(
          'Revisá la etapa y el estado actual antes de volver a intentar.',
        ),
      ).toBeVisible()
      expect(
        within(dialog).getByRole('radio', { name: /Aprobado/u }),
      ).toBeChecked()
      await waitFor(() =>
        expect(server_.detailRequests.length).toBeGreaterThan(1),
      )
      expect(server_.moves).toHaveLength(1)
      expect(save(dialog)).toBeEnabled()
    })

    it('does not claim failure when the answer is lost, and rereads before anything else', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({
        projects: [open],
        moveAnswer: () => HttpResponse.error(),
      })
      renderApp([`/projects/${open.id}`])
      await heading(/Cocina integral/u)
      const dialog = await openDialog(user)
      await choose(user, dialog, /Aprobado/u)
      await user.click(save(dialog))
      expect(
        await within(dialog).findByText('No pudimos confirmar si se guardó.'),
      ).toBeVisible()
      await waitFor(() =>
        expect(server_.detailRequests.length).toBeGreaterThan(1),
      )
      expect(server_.moves).toHaveLength(1)
    })

    it('locks the dialog while saving: Esc and Cancelar do nothing', async () => {
      const user = userEvent.setup()
      const held = gate()
      serveProjects({ projects: [open], holdWrite: async () => held.opened })
      renderApp([`/projects/${open.id}`])
      await heading(/Cocina integral/u)
      const dialog = await openDialog(user)
      await choose(user, dialog, /Aprobado/u)
      await user.click(save(dialog))
      expect(
        await within(dialog).findByRole('button', { name: 'Guardando…' }),
      ).toBeDisabled()
      await user.keyboard('{Escape}')
      expect(screen.getByRole('dialog')).toBeVisible()
      expect(
        within(dialog).getByRole('button', { name: 'Cancelar' }),
      ).toBeDisabled()
      held.open()
      await screen.findByText('Cambiaste la etapa a «Aprobado».')
    })
  })

  describe('from a card', () => {
    const cards = generatedProjects(2)

    it('hands the focus to the heading of the column the card leaves', async () => {
      const user = userEvent.setup()
      serveProjects({ projects: cards })
      renderApp(['/projects'])
      await user.click(
        await screen.findByRole('button', { name: 'Cambiar etapa de P-0002' }),
      )
      const dialog = await dialogOf('P-0002')
      await choose(user, dialog, /Aprobado/u)
      await user.click(save(dialog))
      await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
      expect(
        screen.getByRole('heading', { level: 2, name: 'Presupuesto' }),
      ).toHaveFocus()
      const approvedColumn = screen.getByRole('region', { name: 'Aprobado' })
      expect(
        await within(approvedColumn).findByRole('link', {
          name: /Trabajo 002/u,
        }),
      ).toBeVisible()
    })

    it('hands the focus to the results heading of the list when the filters leave the row out', async () => {
      const user = userEvent.setup()
      serveProjects({ projects: cards })
      renderApp(['/projects?view=list&status=open'])
      await user.click(
        await screen.findByRole('button', { name: 'Cambiar etapa de P-0002' }),
      )
      const dialog = await dialogOf('P-0002')
      await choose(user, dialog, /Finalizado/u)
      await user.click(save(dialog))
      await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
      await waitFor(() =>
        expect(
          screen.getByRole('heading', { level: 2, name: 'Resultados' }),
        ).toHaveFocus(),
      )
      expect(screen.queryByRole('link', { name: /Trabajo 002/u })).toBeNull()
    })

    // T-004-F602 (004/INV-F9): the last row leaves the filtered list and the heading of the results leaves
    // with it; the focus goes to the heading of what the list says now, never to the body.
    it('hands the focus to the heading of the empty list when the last row leaves it', async () => {
      const user = userEvent.setup()
      serveProjects({ projects: [open] })
      renderApp(['/projects?view=list&status=open'])
      await user.click(
        await screen.findByRole('button', { name: 'Cambiar etapa de P-0001' }),
      )
      const dialog = await dialogOf()
      await choose(user, dialog, /Finalizado/u)
      await user.click(save(dialog))
      await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
      await waitFor(() =>
        expect(
          screen.getByRole('heading', {
            level: 2,
            name: 'No encontramos resultados con estos filtros.',
          }),
        ).toHaveFocus(),
      )
    })

    // T-004-F602 (004/INV-F9): a failed refetch must not consume the handoff to the empty heading.
    it('hands the focus to the empty heading after a failed refetch and a successful retry', async () => {
      const user = userEvent.setup()
      let reads = 0
      serveProjects({
        projects: [open],
        listAnswer: () => {
          reads += 1
          if (reads === 2) return problemResponse('internal', 500)
        },
      })
      renderApp([`/projects?view=list&stage_id=${open.stage.id}`])
      await user.click(
        await screen.findByRole('button', { name: 'Cambiar etapa de P-0001' }),
      )
      const dialog = await dialogOf()
      await choose(user, dialog, /Finalizado/u)
      await user.click(save(dialog))
      await screen.findByText('No pudimos actualizar esta información.')
      await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
      await user.click(screen.getByRole('button', { name: 'Reintentar' }))
      await waitFor(() =>
        expect(
          screen.getByRole('heading', {
            level: 2,
            name: 'No encontramos resultados con estos filtros.',
          }),
        ).toHaveFocus(),
      )
    })

    // T-004-F602 (004/INV-F9): tabbing through controls of the same results section continues the handoff.
    it('hands the focus to the empty heading after tabbing through refresh to retry', async () => {
      const user = userEvent.setup()
      let reads = 0
      serveProjects({
        projects: [open],
        listAnswer: () => {
          reads += 1
          if (reads === 2) return problemResponse('internal', 500)
        },
      })
      renderApp([`/projects?view=list&stage_id=${open.stage.id}`])
      await user.click(
        await screen.findByRole('button', { name: 'Cambiar etapa de P-0001' }),
      )
      const dialog = await dialogOf()
      await choose(user, dialog, /Finalizado/u)
      await user.click(save(dialog))
      await screen.findByText('No pudimos actualizar esta información.')
      await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
      await waitFor(() =>
        expect(
          screen.getByRole('heading', { level: 2, name: 'Resultados' }),
        ).toHaveFocus(),
      )
      await user.tab()
      expect(
        screen.getByRole('button', { name: 'Actualizar resultados' }),
      ).toHaveFocus()
      await user.tab()
      expect(screen.getByRole('button', { name: 'Reintentar' })).toHaveFocus()
      await user.keyboard('{Enter}')
      await waitFor(() =>
        expect(
          screen.getByRole('heading', {
            level: 2,
            name: 'No encontramos resultados con estos filtros.',
          }),
        ).toHaveFocus(),
      )
    })

    // T-004-F602 (INV-F9, DD-F22): returning to refresh during retry keeps the handoff when results empty.
    it('hands focus to the empty heading after retry and shift-tab to refresh', async () => {
      const user = userEvent.setup()
      const held = gate()
      let reads = 0
      serveProjects({
        projects: [open],
        listAnswer: async () => {
          reads += 1
          if (reads === 2) return problemResponse('internal', 500)
          if (reads === 3) await held.opened
        },
      })
      try {
        renderApp([`/projects?view=list&stage_id=${open.stage.id}`])
        await user.click(
          await screen.findByRole('button', {
            name: 'Cambiar etapa de P-0001',
          }),
        )
        const dialog = await screen.findByRole('dialog', {
          name: 'Cambiar etapa de P-0001',
        })
        await user.click(
          await within(dialog).findByRole('radio', { name: /Finalizado/u }),
        )
        await user.click(
          within(dialog).getByRole('button', { name: 'Guardar' }),
        )
        await screen.findByText('No pudimos actualizar esta información.')
        await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
        await waitFor(() =>
          expect(
            screen.getByRole('heading', { level: 2, name: 'Resultados' }),
          ).toHaveFocus(),
        )
        await user.tab()
        await user.tab()
        expect(screen.getByRole('button', { name: 'Reintentar' })).toHaveFocus()
        await user.keyboard('{Enter}')
        await waitFor(() => expect(reads).toBe(3))
        await user.tab({ shift: true })
        expect(
          screen.getByRole('button', { name: 'Actualizar resultados' }),
        ).toHaveFocus()
        held.open()
        const empty = await screen.findByRole('heading', {
          level: 2,
          name: 'No encontramos resultados con estos filtros.',
        })
        await waitFor(() => expect(empty).toHaveFocus())
      } finally {
        held.open()
      }
    })

    // T-004-F602 (INV-F9, DD-F22): tabbing to refresh during the move's reread preserves the empty-list handoff.
    it('hands focus to the empty heading after tabbing to refresh during a move reread', async () => {
      const user = userEvent.setup()
      const held = gate()
      let reads = 0
      const [from] = genericStages()
      serveProjects({
        projects: [buildProject()],
        listAnswer: async () => {
          reads += 1
          if (reads === 2) await held.opened
          return undefined
        },
      })
      try {
        renderApp([`/projects?view=list&stage_id=${from!.id}`])
        await user.click(
          await screen.findByRole('button', {
            name: 'Cambiar etapa de P-0001',
          }),
        )
        const dialog = await screen.findByRole('dialog', {
          name: 'Cambiar etapa de P-0001',
        })
        await user.click(
          await within(dialog).findByRole('radio', { name: /Aprobado/u }),
        )
        await user.click(
          within(dialog).getByRole('button', { name: 'Guardar' }),
        )
        await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
        await waitFor(() =>
          expect(
            screen.getByRole('heading', { level: 2, name: 'Resultados' }),
          ).toHaveFocus(),
        )
        await waitFor(() => expect(reads).toBe(2))
        await user.tab()
        expect(
          screen.getByRole('button', { name: 'Actualizar resultados' }),
        ).toHaveFocus()
        held.open()
        const empty = await screen.findByRole('heading', {
          level: 2,
          name: 'No encontramos resultados con estos filtros.',
        })
        await waitFor(() => expect(empty).toHaveFocus())
      } finally {
        held.open()
      }
    })

    // T-004-F602 (004/INV-F9): moving to another control cancels the handoff, even if that control later loses focus.
    it('cancels the empty heading handoff when the person focuses another control during retry', async () => {
      const user = userEvent.setup()
      const held = gate()
      let reads = 0
      serveProjects({
        projects: [open],
        listAnswer: async () => {
          reads += 1
          if (reads === 2) return problemResponse('internal', 500)
          if (reads === 3) await held.opened
        },
      })
      renderApp([`/projects?view=list&stage_id=${open.stage.id}`])
      await user.click(
        await screen.findByRole('button', { name: 'Cambiar etapa de P-0001' }),
      )
      const dialog = await dialogOf()
      await choose(user, dialog, /Finalizado/u)
      await user.click(save(dialog))
      await screen.findByText('No pudimos actualizar esta información.')
      await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
      await user.click(screen.getByRole('button', { name: 'Reintentar' }))
      await waitFor(() => expect(reads).toBe(3))
      const search = screen.getByRole('searchbox', {
        name: 'Buscar por nombre, número o dirección',
      })
      await user.click(search)
      expect(search).toHaveFocus()
      act(() => search.blur())
      held.open()
      const empty = await screen.findByRole('heading', {
        level: 2,
        name: 'No encontramos resultados con estos filtros.',
      })
      await waitFor(() =>
        expect(screen.queryByText('Actualizando resultados…')).toBeNull(),
      )
      expect(empty).not.toHaveFocus()
      expect(document.body).toHaveFocus()
    })

    // T-004-F602 (004/INV-F9): a successful nonempty read ends the move's handoff before unrelated later reads.
    it('cancels the empty heading handoff when rows return before a later empty read', async () => {
      const user = userEvent.setup()
      let reads = 0
      serveProjects({
        projects: [open],
        listAnswer: () => {
          reads += 1
          if (reads === 2) return problemResponse('internal', 500)
          if (reads === 3)
            return HttpResponse.json({ items: [open], has_more: false })
        },
      })
      const { queryClient } = renderApp([
        `/projects?view=list&stage_id=${open.stage.id}`,
      ])
      await user.click(
        await screen.findByRole('button', { name: 'Cambiar etapa de P-0001' }),
      )
      const dialog = await dialogOf()
      await choose(user, dialog, /Finalizado/u)
      await user.click(save(dialog))
      await screen.findByText('No pudimos actualizar esta información.')
      await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
      await user.click(screen.getByRole('button', { name: 'Reintentar' }))
      await waitFor(() =>
        expect(
          screen.queryByText('No pudimos actualizar esta información.'),
        ).toBeNull(),
      )
      expect(
        await screen.findByRole('link', { name: /Cocina integral/u }),
      ).toBeVisible()
      await act(async () => {
        await queryClient.invalidateQueries({
          queryKey: queryKeys.projects.lists,
        })
      })
      expect(
        await screen.findByRole('heading', {
          level: 2,
          name: 'No encontramos resultados con estos filtros.',
        }),
      ).not.toHaveFocus()
    })

    it('returns the focus to the button when the row stays in the list, and also on cancel', async () => {
      const user = userEvent.setup()
      serveProjects({ projects: cards })
      renderApp(['/projects?view=list'])
      const button = await screen.findByRole('button', {
        name: 'Cambiar etapa de P-0002',
      })
      await user.click(button)
      let dialog = await dialogOf('P-0002')
      await user.click(within(dialog).getByRole('button', { name: 'Cancelar' }))
      await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
      expect(button).toHaveFocus()
      await user.click(button)
      dialog = await dialogOf('P-0002')
      await choose(user, dialog, /Aprobado/u)
      await user.click(save(dialog))
      await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
      await waitFor(() =>
        expect(
          screen.getByRole('button', { name: 'Cambiar etapa de P-0002' }),
        ).toHaveFocus(),
      )
    })

    it('does not offer the change for an archived project', async () => {
      serveProjects({
        projects: [buildProject({ archived: true })],
      })
      renderApp(['/projects?view=list&archived=include'])
      await screen.findByRole('link', { name: /Cocina integral/u })
      expect(
        screen.queryByRole('button', { name: /Cambiar etapa/u }),
      ).toBeNull()
    })

    it('keeps rows of another combination out of reach while they are only a placeholder', async () => {
      const user = userEvent.setup()
      const held = gate()
      serveProjects({
        projects: cards,
        holdList: async (url) => {
          if (url.searchParams.get('status') === 'open') await held.opened
        },
      })
      renderApp(['/projects?view=list'])
      const button = await screen.findByRole('button', {
        name: 'Cambiar etapa de P-0002',
      })
      await user.selectOptions(
        screen.getByRole('combobox', { name: 'Estado' }),
        'open',
      )
      expect(await screen.findByText('Actualizando resultados…')).toBeVisible()
      expect(button).toHaveAttribute('aria-disabled', 'true')
      await user.click(button)
      expect(screen.queryByRole('dialog')).toBeNull()
      held.open()
      await waitFor(() => expect(button).not.toHaveAttribute('aria-disabled'))
    })
  })
})
