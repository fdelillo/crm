import { act, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import {
  onlineManager,
  QueryClientProvider,
  useIsMutating,
  type QueryClient,
} from '@tanstack/react-query'
import { render } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import type { UserEvent } from '@testing-library/user-event'
import { afterEach, beforeAll, describe, expect, it } from 'vitest'
import { queryKeys } from '@/api/queryKeys'
import { base, problemResponse } from '@/test/company'
import {
  buildStage,
  fourStages,
  genericStages,
  operatorSession,
  serveStages,
  stageId,
  type StagesServer,
  type StagesServerOptions,
} from '@/test/configuration'
import { server } from '@/test/msw/server'
import { gate } from '@/test/gate'
import { createTestQueryClient } from '@/test/queryClient'
import { renderApp } from '@/test/renderApp'
import {
  actionsTrigger,
  liveRegion,
  openActionsMenu,
  preloadStagesModules,
  runRowAction,
  stageOrder,
} from '@/test/stageScreen'
import {
  isStageListUnconfirmed,
  STAGE_MUTATION_KEY,
  StageListUnconfirmedError,
  useCreateStage,
  useMoveStage,
  useUpdateStage,
} from './api'

const four = fourStages()
const id = (name: string) => stageId(name, four)

async function renderFour(options: StagesServerOptions = {}) {
  const stages = serveStages({ stages: fourStages(), ...options })
  const view = renderApp(['/settings/stages'])
  await screen.findByRole('heading', {
    level: 1,
    name: 'Etapas de los proyectos',
  })
  await screen.findByText('Presupuesto')
  return { ...view, stages, user: userEvent.setup() }
}

const move = (name: string, position: number) => ({
  call: `POST /stages/${id(name)}/move`,
  body: { position },
})
const moves = (stages: { writes: Array<{ call: string }> }) =>
  stages.writes.filter((write) => write.call.endsWith('/move'))

const itemNamed = (label: string) =>
  screen.getByRole('menuitem', { name: label })

// T-002-F202 (002/INV-F3, INV-F11, BR-F14, DD-F10, DD-F14, S-F7): stage writes leave one at a time,
// and no position is computed over a list that a pending write is about to change.
describe('Stage writes: queue and consecutive moves', () => {
  beforeAll(preloadStagesModules)

  it('disables every move while another one waits, and sends nothing when they are activated', async () => {
    const held = gate()
    const { user, stages } = await renderFour({ holdMoveResponse: held.opened })
    await runRowAction(user, 'Finalizado', 'Subir')
    await waitFor(() => expect(moves(stages)).toHaveLength(1))
    expect(stages.writes).toEqual([move('Finalizado', 3)])

    await openActionsMenu(user, 'En curso')
    expect(liveRegion()).toHaveTextContent('Moviendo «Finalizado»…')
    for (const label of ['Subir', 'Bajar', 'Mover a otra posición…'])
      expect(itemNamed(label)).toHaveAttribute('aria-disabled', 'true')
    for (const label of ['Editar', 'Eliminar'])
      expect(itemNamed(label)).not.toHaveAttribute('aria-disabled')
    // The menu takes the focus into itself, on its first enabled item, never on a disabled one.
    expect(itemNamed('Editar')).toHaveFocus()
    expect(
      screen.getByRole('button', {
        name: 'Acciones para En curso',
        hidden: true,
      }),
    ).not.toBeDisabled()

    await user.click(itemNamed('Subir'))
    expect(itemNamed('Subir')).toBeVisible()
    expect(stages.writes).toEqual([move('Finalizado', 3)])

    await user.keyboard('{Escape}')
    await waitFor(async () =>
      expect(await actionsTrigger('En curso')).toHaveFocus(),
    )
    held.open()
    await waitFor(() =>
      expect(liveRegion()).toHaveTextContent(
        '«Finalizado» quedó en la posición 3 de 4.',
      ),
    )
  })

  it('computes the second move with the confirmed list and leaves the focus where the user put it', async () => {
    const held = gate()
    const { user, stages } = await renderFour({ holdMoveResponse: held.opened })
    await runRowAction(user, 'Finalizado', 'Subir')
    await waitFor(() => expect(moves(stages)).toHaveLength(1))
    await openActionsMenu(user, 'En curso')
    await user.click(itemNamed('Subir'))
    await user.keyboard('{Escape}')
    const trigger = await actionsTrigger('En curso')
    await waitFor(() => expect(trigger).toHaveFocus())

    held.open()
    await waitFor(() =>
      expect(stageOrder()).toEqual([
        'Presupuesto',
        'Aprobado',
        'Finalizado',
        'En curso',
      ]),
    )
    expect(liveRegion()).toHaveTextContent(
      '«Finalizado» quedó en la posición 3 de 4.',
    )
    // The focus does not jump to the moved row: it stays where the Escape left it.
    expect(trigger).toHaveFocus()
    await openActionsMenu(user, 'Presupuesto')
    for (const label of ['Bajar', 'Mover a otra posición…'])
      expect(itemNamed(label)).not.toHaveAttribute('aria-disabled')
    await user.keyboard('{Escape}')

    await runRowAction(user, 'En curso', 'Subir')
    await waitFor(() =>
      expect(stageOrder()).toEqual([
        'Presupuesto',
        'Aprobado',
        'En curso',
        'Finalizado',
      ]),
    )
    expect(stages.writes).toEqual([move('Finalizado', 3), move('En curso', 3)])
    expect(liveRegion()).toHaveTextContent(
      '«En curso» quedó en la posición 3 de 4.',
    )
  })

  it('blocks "Agregar etapa" while a move waits, keeps what was typed and sends the position of the new list', async () => {
    const held = gate()
    const { user, stages } = await renderFour({ holdMoveResponse: held.opened })
    await runRowAction(user, 'Finalizado', 'Subir')
    await waitFor(() => expect(moves(stages)).toHaveLength(1))

    await user.click(
      await screen.findByRole('button', { name: '+ Agregar etapa' }),
    )
    await user.type(
      await screen.findByRole('textbox', { name: 'Nombre' }),
      'Instalación',
    )
    const submit = screen.getByRole('button', { name: 'Agregar etapa' })
    expect(submit).toBeDisabled()
    expect(submit).toHaveAccessibleDescription(
      'Esperá a que termine el cambio de orden.',
    )
    expect(screen.getByRole('textbox', { name: 'Nombre' })).toHaveValue(
      'Instalación',
    )
    expect(
      stages.writes.filter((write) => write.call === 'POST /stages'),
    ).toEqual([])

    held.open()
    await waitFor(() => expect(submit).toBeEnabled())
    expect(submit).not.toHaveAccessibleDescription(
      'Esperá a que termine el cambio de orden.',
    )
    await user.click(submit)
    await screen.findByText('Agregaste la etapa «Instalación».')
    // Finalizado is now third: the stage goes before it, in position 3.
    expect(stages.writes.at(-1)).toEqual({
      call: 'POST /stages',
      body: { name: 'Instalación', type: 'open', color: 'gray', position: 3 },
    })
  })

  it('sends an edit made during a move only after the move was answered', async () => {
    const held = gate()
    const { user, stages } = await renderFour({ holdMoveResponse: held.opened })
    await runRowAction(user, 'Finalizado', 'Subir')
    await waitFor(() => expect(moves(stages)).toHaveLength(1))

    await runRowAction(user, 'Aprobado', 'Editar')
    const name = await screen.findByRole('textbox', { name: 'Nombre' })
    await user.clear(name)
    await user.type(name, 'Aceptado')
    await user.click(screen.getByRole('button', { name: 'Guardar etapa' }))
    // Waiting in the queue: the PATCH has not left.
    await screen.findByRole('button', { name: 'Guardando…' })
    expect(stages.writes).toEqual([move('Finalizado', 3)])

    held.open()
    await screen.findByText('Guardamos la etapa «Aceptado».')
    expect(stages.timeline).toEqual([
      `POST /stages/${id('Finalizado')}/move`,
      'move answered',
      `PATCH /stages/${id('Aprobado')}`,
    ])
    expect(stageOrder()).toEqual([
      'Presupuesto',
      'Aceptado',
      'Finalizado',
      'En curso',
    ])
  })

  it('keeps the answer of a move when a read that left before it answers after it', async () => {
    const heldRead = gate()
    const { user, stages, queryClient } = await renderFour({
      holdReadResponse: heldRead.opened,
    })
    // A read in flight, like the one a tab focus starts: it already took its snapshot of the old list.
    await act(async () => {
      void queryClient.refetchQueries({ queryKey: queryKeys.settings.stages })
    })
    await waitFor(() => expect(stages.reads).toBe(2))

    await runRowAction(user, 'Finalizado', 'Subir')
    await waitFor(() =>
      expect(liveRegion()).toHaveTextContent(
        '«Finalizado» quedó en la posición 3 de 4.',
      ),
    )
    heldRead.open()
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 50))
    })
    expect(stageOrder()).toEqual([
      'Presupuesto',
      'Aprobado',
      'Finalizado',
      'En curso',
    ])
  })

  it('counts a mutation that waits in the queue (S-F7)', async () => {
    const held = gate()
    serveStages({ stages: fourStages(), holdMoveResponse: held.opened })
    const client = createTestQueryClient()
    let counted = -1
    function Probe() {
      counted = useIsMutating({ mutationKey: STAGE_MUTATION_KEY })
      const moveStage = useMoveStage()
      const updateStage = useUpdateStage()
      return (
        <>
          <button
            onClick={() => {
              moveStage.mutate({ stageId: id('Finalizado'), position: 3 })
              updateStage.mutate({
                stageId: id('Aprobado'),
                changes: { name: 'Aceptado' },
              })
            }}
          >
            Escribir
          </button>
          <p>
            {moveStage.isSuccess && updateStage.isSuccess
              ? 'Terminó'
              : 'Esperando'}
          </p>
        </>
      )
    }
    render(
      <QueryClientProvider client={client}>
        <Probe />
      </QueryClientProvider>,
    )
    await userEvent
      .setup()
      .click(screen.getByRole('button', { name: 'Escribir' }))
    // One is on the wire and the other waits behind it: both count.
    await waitFor(() => expect(counted).toBe(2))
    held.open()
    await screen.findByText('Terminó')
    await waitFor(() => expect(counted).toBe(0))
  })

  it('shows the pending text only in the row being written', async () => {
    const held = gate()
    const { user } = await renderFour({ holdMoveResponse: held.opened })
    await runRowAction(user, 'Finalizado', 'Subir')
    await waitFor(() =>
      expect(
        within(
          screen.getByText('Finalizado', { selector: 'p' }).closest('li')!,
        ).getByText(/Moviendo…/),
      ).toBeVisible(),
    )
    expect(screen.getAllByText(/Moviendo…/)).toHaveLength(1)
    held.open()
  })
})

// T-002-F202 (002/BR-F15, INV-F6, INV-F11, INV-F12, DD-F15, S-F8; PR #79 review 2): a list whose
// reload failed is not used to move, delete or place a stage. "Failed reload" = the `GET /stages`
// that follows the write answers 503; the test that has no write invalidates the list itself.
describe('Unconfirmed stage list', () => {
  beforeAll(preloadStagesModules)
  afterEach(() => {
    onlineManager.setOnline(true)
    stopLosingFocusOnDisable?.()
    stopLosingFocusOnDisable = undefined
  })

  // jsdom keeps the focus on a button that becomes disabled; a browser drops it at that moment (to
  // <body>, or to the dialog container when a Radix FocusScope is around). This does the same and
  // synchronously, so the order of events of a real browser does not depend on the timing of the run.
  let stopLosingFocusOnDisable: (() => void) | undefined
  function losesFocusWhenDisabled() {
    const original = Element.prototype.setAttribute
    Element.prototype.setAttribute = function (name: string, value: string) {
      // Before the change: jsdom does not blur an element that is no longer focusable.
      if (
        name === 'disabled' &&
        this instanceof HTMLButtonElement &&
        document.activeElement === this
      )
        this.blur()
      original.call(this, name, value)
    }
    stopLosingFocusOnDisable = () => {
      Element.prototype.setAttribute = original
    }
  }

  const generic = genericStages()
  const gid = (name: string) => stageId(name, generic)
  const noticeTitle = 'No pudimos actualizar las etapas.'
  const adminNotice =
    'Puede que la lista no esté al día. Hasta que se actualice, no podés agregar, mover ni eliminar etapas.'
  const alertOf = (title: string) =>
    screen.getByText(title, { selector: 'p' }).closest('[role="alert"]')!
  const row = (name: string) =>
    screen.getByText(name, { selector: 'p' }).closest('li')!
  const retryButton = () => screen.getByRole('button', { name: 'Reintentar' })
  const writesOf = (stages: StagesServer, prefix: string) =>
    stages.writes.filter((write) => write.call.startsWith(prefix))
  const orderItems = ['Subir', 'Bajar', 'Mover a otra posición…', 'Eliminar']

  async function renderGeneric(
    options: StagesServerOptions = {},
    configureQueryClient?: (client: QueryClient) => void,
  ) {
    const stages = serveStages(options)
    const view = renderApp(['/settings/stages'], { configureQueryClient })
    await screen.findByRole('heading', {
      level: 1,
      name: 'Etapas de los proyectos',
    })
    await screen.findByText('Presupuesto')
    return { ...view, stages, user: userEvent.setup() }
  }

  /** An invalidation whose read fails: the list on screen stays, but no read confirmed it. */
  async function invalidateWithFailedRead(
    client: QueryClient,
    stages: StagesServer,
  ) {
    stages.failReads = true
    await act(async () => {
      await client.invalidateQueries({ queryKey: queryKeys.settings.stages })
    })
    await screen.findByText(noticeTitle)
  }

  /** The list the server holds after "Nueva" was added before «En curso». */
  const withNueva = () => {
    const list = genericStages()
    list.splice(
      2,
      0,
      buildStage({ id: 'nueva-1', name: 'Nueva', color: 'orange' }),
    )
    return list.map((stage, index) => ({ ...stage, position: index + 1 }))
  }

  async function addNuevaWithFailedReload(
    user: UserEvent,
    stages: StagesServer,
  ) {
    stages.failReads = true
    await user.click(
      await screen.findByRole('button', { name: '+ Agregar etapa' }),
    )
    await user.type(
      await screen.findByRole('textbox', { name: 'Nombre' }),
      'Nueva',
    )
    await user.click(screen.getByRole('combobox', { name: 'Ubicación' }))
    await user.click(
      await screen.findByRole('option', { name: 'Antes de «En curso»' }),
    )
    await user.click(screen.getByRole('button', { name: 'Agregar etapa' }))
    await screen.findByText('Agregaste la etapa «Nueva».')
    await screen.findByText(noticeTitle)
  }

  async function expectOrderItemsDisabled(user: UserEvent, name: string) {
    await openActionsMenu(user, name)
    for (const label of orderItems)
      if (screen.queryByRole('menuitem', { name: label }))
        expect(itemNamed(label)).toHaveAttribute('aria-disabled', 'true')
    expect(itemNamed('Editar')).not.toHaveAttribute('aria-disabled')
    await user.keyboard('{Escape}')
  }

  it('shows the notice, keeps the old list and returns the focus to "+ Agregar etapa" when the reload after a POST fails', async () => {
    const { user, stages } = await renderGeneric()
    await addNuevaWithFailedReload(user, stages)

    expect(writesOf(stages, 'POST /stages')).toEqual([
      expect.objectContaining({
        body: expect.objectContaining({ name: 'Nueva', position: 3 }),
      }),
    ])
    expect(stageOrder()).toEqual([
      'Presupuesto',
      'Aprobado',
      'En curso',
      'Finalizado',
      'Perdido',
    ])
    const alert = alertOf(noticeTitle)
    expect(alert).toHaveAttribute('role', 'alert')
    expect(within(alert as HTMLElement).getByText(adminNotice)).toBeVisible()
    expect(retryButton()).toBeEnabled()
    await waitFor(async () =>
      expect(
        await screen.findByRole('button', { name: '+ Agregar etapa' }),
      ).toHaveFocus(),
    )
  })

  it('disables the order-dependent items, keeps "Editar" and opens nothing when they are activated', async () => {
    const { user, stages, queryClient } = await renderGeneric()
    await invalidateWithFailedRead(queryClient, stages)

    await openActionsMenu(user, 'Aprobado')
    for (const label of orderItems)
      expect(itemNamed(label)).toHaveAttribute('aria-disabled', 'true')
    expect(itemNamed('Editar')).not.toHaveAttribute('aria-disabled')
    await user.click(itemNamed('Eliminar'))
    await user.click(itemNamed('Subir'))
    expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument()
    expect(stages.writes).toEqual([])
    expect(
      screen.getByRole('button', {
        name: 'Acciones para Aprobado',
        hidden: true,
      }),
    ).not.toBeDisabled()
  })

  it('uses the list that "Reintentar" brings: the notice goes, the live region says so and the focus moves on', async () => {
    const heldRead = gate()
    const { user, stages, queryClient } = await renderGeneric()
    await invalidateWithFailedRead(queryClient, stages)
    stages.failReads = false
    stages.stages = withNueva()
    stages.holdNextRead = heldRead.opened

    await user.click(retryButton())
    const retrying = await screen.findByRole('button', {
      name: 'Reintentando…',
    })
    expect(retrying).toBeDisabled()
    expect(screen.getByText(noticeTitle)).toBeVisible()
    heldRead.open()
    await waitFor(() =>
      expect(screen.queryByText(noticeTitle)).not.toBeInTheDocument(),
    )
    expect(liveRegion()).toHaveTextContent('Actualizamos las etapas.')
    expect(
      await screen.findByRole('button', { name: '+ Agregar etapa' }),
    ).toHaveFocus()
    expect(stageOrder()).toContain('Nueva')

    // The review scenario: now the focus after a delete is chosen over the confirmed order.
    await runRowAction(user, 'Aprobado', 'Eliminar')
    await user.click(await screen.findByRole('button', { name: 'Eliminar' }))
    await screen.findByText('Eliminaste la etapa «Aprobado».')
    await waitFor(async () =>
      expect(await actionsTrigger('Nueva')).toHaveFocus(),
    )
    expect(stageOrder()).toEqual([
      'Presupuesto',
      'Nueva',
      'En curso',
      'Finalizado',
      'Perdido',
    ])
  })

  it('does not send the DELETE of a stage from the old list after a failed reload', async () => {
    const { user, stages } = await renderGeneric()
    await addNuevaWithFailedReload(user, stages)
    await openActionsMenu(user, 'Aprobado')
    await user.click(itemNamed('Eliminar'))
    expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument()
    expect(writesOf(stages, 'DELETE')).toEqual([])
    expect(
      screen.getByRole('button', {
        name: 'Acciones para En curso',
        hidden: true,
      }),
    ).not.toHaveFocus()
  })

  it('moves with the position of the confirmed list, never with the old one', async () => {
    const { user, stages } = await renderGeneric()
    await addNuevaWithFailedReload(user, stages)
    await openActionsMenu(user, 'En curso')
    await user.click(itemNamed('Subir'))
    // A request would leave right after the click: give it the time to arrive.
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 50))
    })
    expect(writesOf(stages, 'POST /stages/')).toEqual([])
    await user.keyboard('{Escape}')

    stages.failReads = false
    await user.click(retryButton())
    await waitFor(() => expect(stageOrder()).toContain('Nueva'))
    await runRowAction(user, 'En curso', 'Subir')
    await waitFor(() =>
      expect(writesOf(stages, 'POST /stages/')).toHaveLength(1),
    )
    expect(writesOf(stages, 'POST /stages/')[0]).toEqual({
      call: `POST /stages/${stages.stages.find((stage) => stage.name === 'En curso')!.id}/move`,
      body: { position: 3 },
    })
  })

  it('blocks "Agregar etapa" inside the dialog, keeps what was typed and places the stage with the new list', async () => {
    losesFocusWhenDisabled()
    const { user, stages, queryClient } = await renderGeneric()
    await invalidateWithFailedRead(queryClient, stages)
    await user.click(
      await screen.findByRole('button', { name: '+ Agregar etapa' }),
    )
    const dialog = await screen.findByRole('dialog', { name: 'Nueva etapa' })
    await user.type(
      within(dialog).getByRole('textbox', { name: 'Nombre' }),
      'Instalación',
    )
    const submit = within(dialog).getByRole('button', { name: 'Agregar etapa' })
    expect(submit).toBeDisabled()
    expect(submit).toHaveAccessibleDescription(
      'Primero tiene que actualizarse la lista de etapas.',
    )
    const alert = within(dialog).getByRole('alert')
    expect(alert).toHaveTextContent(noticeTitle)
    expect(alert).toHaveTextContent(
      'Para agregarla en el lugar correcto, primero tiene que actualizarse la lista. Lo que escribiste se conserva.',
    )
    expect(writesOf(stages, 'POST')).toEqual([])

    stages.failReads = false
    stages.stages = withNueva()
    // Finalizado moves from the 4th to the 5th place: the old list would send position 4.
    await user.click(within(dialog).getByRole('button', { name: 'Reintentar' }))
    await waitFor(() => expect(submit).toBeEnabled())
    expect(within(dialog).queryByRole('alert')).not.toBeInTheDocument()
    expect(submit).toHaveFocus()
    expect(within(dialog).getByRole('textbox', { name: 'Nombre' })).toHaveValue(
      'Instalación',
    )
    await user.click(submit)
    await screen.findByText('Agregaste la etapa «Instalación».')
    expect(writesOf(stages, 'POST /stages')[0]?.body).toEqual(
      expect.objectContaining({ name: 'Instalación', position: 5 }),
    )
  })

  // T-002-F202 (INV-F6, §18 "Lista no confirmada"; PR #79 review 3): "Reintentar" is disabled while it
  // reads, and a browser takes the focus away from a button that gets disabled.
  it('moves the focus to "+ Agregar etapa" when "Reintentar" lost it while reading and the read worked', async () => {
    losesFocusWhenDisabled()
    const heldRead = gate()
    const { user, stages, queryClient } = await renderGeneric()
    await invalidateWithFailedRead(queryClient, stages)
    stages.failReads = false
    stages.stages = withNueva()
    stages.holdNextRead = heldRead.opened

    await user.click(retryButton())
    await screen.findByRole('button', { name: 'Reintentando…' })
    await waitFor(() => expect(document.body).toHaveFocus())
    heldRead.open()
    await waitFor(() =>
      expect(screen.queryByText(noticeTitle)).not.toBeInTheDocument(),
    )
    await waitFor(() =>
      expect(
        screen.getByRole('button', { name: '+ Agregar etapa' }),
      ).toHaveFocus(),
    )
  })

  it('puts the focus back on "Reintentar" when it lost it while reading and the read failed again', async () => {
    losesFocusWhenDisabled()
    const heldRead = gate()
    const { user, stages, queryClient } = await renderGeneric()
    await invalidateWithFailedRead(queryClient, stages)
    stages.holdNextRead = heldRead.opened

    await user.click(retryButton())
    await screen.findByRole('button', { name: 'Reintentando…' })
    await waitFor(() => expect(document.body).toHaveFocus())
    heldRead.open()
    await waitFor(() => expect(retryButton()).toBeEnabled())
    expect(retryButton()).toHaveFocus()
    expect(screen.getByText(noticeTitle)).toBeVisible()
  })

  it('does not take the focus from the control the person chose while the list is read', async () => {
    losesFocusWhenDisabled()
    const heldRead = gate()
    const { user, stages, queryClient } = await renderGeneric()
    await invalidateWithFailedRead(queryClient, stages)
    stages.failReads = false
    stages.stages = withNueva()
    stages.holdNextRead = heldRead.opened

    await user.click(retryButton())
    await screen.findByRole('button', { name: 'Reintentando…' })
    const chosen = screen.getByRole('button', {
      name: 'Acciones para Aprobado',
      hidden: true,
    })
    await act(async () => chosen.focus())
    heldRead.open()
    await waitFor(() =>
      expect(screen.queryByText(noticeTitle)).not.toBeInTheDocument(),
    )
    expect(chosen).toHaveFocus()
  })

  it('does not take the focus from the control the person chose after a failed read either', async () => {
    losesFocusWhenDisabled()
    const heldRead = gate()
    const { user, stages, queryClient } = await renderGeneric()
    await invalidateWithFailedRead(queryClient, stages)
    stages.holdNextRead = heldRead.opened

    await user.click(retryButton())
    await screen.findByRole('button', { name: 'Reintentando…' })
    const chosen = screen.getByRole('button', {
      name: '+ Agregar etapa',
    })
    await act(async () => chosen.focus())
    heldRead.open()
    await waitFor(() => expect(retryButton()).toBeEnabled())
    expect(chosen).toHaveFocus()
  })

  it('puts the focus back on "Reintentar" inside the dialog when the read failed again', async () => {
    losesFocusWhenDisabled()
    const heldRead = gate()
    const { user, stages, queryClient } = await renderGeneric()
    await invalidateWithFailedRead(queryClient, stages)
    await user.click(
      await screen.findByRole('button', { name: '+ Agregar etapa' }),
    )
    const dialog = await screen.findByRole('dialog', { name: 'Nueva etapa' })
    stages.holdNextRead = heldRead.opened
    await user.click(within(dialog).getByRole('button', { name: 'Reintentar' }))
    await within(dialog).findByRole('button', { name: 'Reintentando…' })
    heldRead.open()
    const retry = await within(dialog).findByRole('button', {
      name: 'Reintentar',
    })
    await waitFor(() => expect(retry).toBeEnabled())
    expect(retry).toHaveFocus()
  })

  it('does not take the focus from the field the person chose inside the dialog while the list is read', async () => {
    losesFocusWhenDisabled()
    const heldRead = gate()
    const { user, stages, queryClient } = await renderGeneric()
    await invalidateWithFailedRead(queryClient, stages)
    await user.click(
      await screen.findByRole('button', { name: '+ Agregar etapa' }),
    )
    const dialog = await screen.findByRole('dialog', { name: 'Nueva etapa' })
    stages.failReads = false
    stages.stages = withNueva()
    stages.holdNextRead = heldRead.opened
    await user.click(within(dialog).getByRole('button', { name: 'Reintentar' }))
    await within(dialog).findByRole('button', { name: 'Reintentando…' })
    const name = within(dialog).getByRole('textbox', { name: 'Nombre' })
    await act(async () => name.focus())
    heldRead.open()
    await waitFor(() =>
      expect(within(dialog).queryByRole('alert')).not.toBeInTheDocument(),
    )
    expect(name).toHaveFocus()
  })

  it('blocks "Mover" when the list stops being confirmed with the dialog open', async () => {
    const { user, stages, queryClient } = await renderGeneric()
    await runRowAction(user, 'En curso', 'Mover a otra posición…')
    const dialog = await screen.findByRole('dialog', {
      name: 'Mover «En curso»',
    })
    stages.failReads = true
    await act(async () => {
      await queryClient.invalidateQueries({
        queryKey: queryKeys.settings.stages,
      })
    })
    const submit = within(dialog).getByRole('button', { name: 'Mover' })
    await waitFor(() => expect(submit).toBeDisabled())
    expect(submit).toHaveAccessibleDescription(
      'Primero tiene que actualizarse la lista de etapas.',
    )
    expect(within(dialog).getByRole('alert')).toHaveTextContent(
      'Para moverla, primero tiene que actualizarse la lista.',
    )
    expect(
      within(dialog).getByRole('button', { name: 'Reintentar' }),
    ).toBeEnabled()
    expect(writesOf(stages, 'POST /stages/')).toEqual([])
  })

  it('does not send a DELETE that waits in the queue when the list is unconfirmed by the time it leaves', async () => {
    const heldMove = gate()
    const { user, stages } = await renderFour()
    server.use(
      http.post(`${base}/stages/:stageId/move`, async () => {
        await heldMove.opened
        return problemResponse('invalid_state', 409)
      }),
    )
    stages.failReads = true
    await runRowAction(user, 'Finalizado', 'Subir')
    await runRowAction(user, 'Aprobado', 'Eliminar')
    await user.click(await screen.findByRole('button', { name: 'Eliminar' }))
    expect(writesOf(stages, 'DELETE')).toEqual([])

    heldMove.open()
    await screen.findByText(
      'No eliminamos «Aprobado»: la lista de etapas no está al día. Actualizala con «Reintentar» y probá de nuevo.',
    )
    expect(writesOf(stages, 'DELETE')).toEqual([])
    expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument()
    await screen.findByText(noticeTitle)
    await waitFor(async () =>
      expect(await actionsTrigger('Aprobado')).toHaveFocus(),
    )
  })

  it('fails create and move without a request when they leave the queue with an unconfirmed list', async () => {
    const stages = serveStages()
    const client = createTestQueryClient()
    // The test client collects a query with no observer at once: this one has to stay.
    client.setQueryDefaults(queryKeys.settings.stages, { gcTime: 60_000 })
    client.setQueryData(queryKeys.settings.stages, genericStages())
    // No observer: the invalidation marks the list and reads nothing (S-F8).
    await client.invalidateQueries({ queryKey: queryKeys.settings.stages })
    expect(isStageListUnconfirmed(client)).toBe(true)
    const outcome: string[] = []
    function Probe() {
      const createStage = useCreateStage()
      const moveStage = useMoveStage()
      const run = async (write: () => Promise<unknown>) => {
        try {
          await write()
          outcome.push('sent')
        } catch (error) {
          outcome.push(
            error instanceof StageListUnconfirmedError
              ? 'unconfirmed'
              : 'other',
          )
        }
      }
      return (
        <button
          onClick={() => {
            void run(() =>
              createStage.mutateAsync({
                name: 'Nueva',
                type: 'open',
                color: 'orange',
                position: 3,
              }),
            )
            void run(() =>
              moveStage.mutateAsync({ stageId: gid('Aprobado'), position: 3 }),
            )
          }}
        >
          Escribir
        </button>
      )
    }
    render(
      <QueryClientProvider client={client}>
        <Probe />
      </QueryClientProvider>,
    )
    await userEvent
      .setup()
      .click(screen.getByRole('button', { name: 'Escribir' }))
    await waitFor(() => expect(outcome).toHaveLength(2))
    expect(outcome).toEqual(['unconfirmed', 'unconfirmed'])
    expect(stages.writes).toEqual([])
  })

  it('sends the focus to "Reintentar" after a DELETE whose reload failed, and then to the stage that follows', async () => {
    const { user, stages } = await renderGeneric()
    stages.failReads = true
    await runRowAction(user, 'Aprobado', 'Eliminar')
    await user.click(await screen.findByRole('button', { name: 'Eliminar' }))
    await screen.findByText('Eliminaste la etapa «Aprobado».')
    await screen.findByText(noticeTitle)
    expect(stageOrder()).toContain('Aprobado')
    await waitFor(() => expect(retryButton()).toHaveFocus())
    expect(document.body).not.toHaveFocus()

    stages.failReads = false
    await user.click(retryButton())
    await waitFor(() => expect(stageOrder()).not.toContain('Aprobado'))
    await waitFor(async () =>
      expect(await actionsTrigger('En curso')).toHaveFocus(),
    )
    expect(gid('Aprobado')).toBeTruthy()
  })

  it('sends an edit made with an unconfirmed list but reads the list again instead of writing the answer over it', async () => {
    const { user, stages, queryClient } = await renderGeneric()
    await invalidateWithFailedRead(queryClient, stages)
    const readsBefore = stages.reads
    await runRowAction(user, 'Perdido', 'Editar')
    const name = await screen.findByRole('textbox', { name: 'Nombre' })
    await user.clear(name)
    await user.type(name, 'Descartado')
    await user.click(screen.getByRole('button', { name: 'Guardar etapa' }))
    await screen.findByText('Guardamos la etapa «Descartado».')

    expect(writesOf(stages, 'PATCH')).toEqual([
      { call: `PATCH /stages/${gid('Perdido')}`, body: { name: 'Descartado' } },
    ])
    expect(stages.reads).toBeGreaterThan(readsBefore)
    expect(stageOrder()).toContain('Perdido')
    expect(screen.getByText(noticeTitle)).toBeVisible()
    await expectOrderItemsDisabled(user, 'Aprobado')

    stages.failReads = false
    await user.click(retryButton())
    await waitFor(() => expect(stageOrder()).toContain('Descartado'))
    expect(screen.queryByText(noticeTitle)).not.toBeInTheDocument()
  })

  // T-002-F302 (follow-up of T-002-F202, 002/BR-F15 point 3, BR-F3): editing a stage over an
  // unconfirmed list sends the PATCH and lets the server decide the name and the pipeline rules.
  describe('editing over an unconfirmed list', () => {
    const patches = (stages: StagesServer) => writesOf(stages, 'PATCH')

    /** "Aprobado" is deleted on the server and the reload fails: the screen still shows it. */
    async function deleteAprobadoWithFailedReload(
      user: UserEvent,
      stages: StagesServer,
    ) {
      stages.failReads = true
      await runRowAction(user, 'Aprobado', 'Eliminar')
      await user.click(await screen.findByRole('button', { name: 'Eliminar' }))
      await screen.findByText('Eliminaste la etapa «Aprobado».')
      await screen.findByText(noticeTitle)
      expect(stageOrder()).toContain('Aprobado')
    }

    async function renameEnCurso(user: UserEvent, name: string) {
      await runRowAction(user, 'En curso', 'Editar')
      const field = await screen.findByRole('textbox', { name: 'Nombre' })
      await user.clear(field)
      await user.type(field, name)
      return field
    }

    /** "Entregada" was added before «Finalizado» on the server and the reload failed. */
    async function addEntregadaWithFailedReload(
      user: UserEvent,
      stages: StagesServer,
    ) {
      stages.failReads = true
      await user.click(
        await screen.findByRole('button', { name: '+ Agregar etapa' }),
      )
      await user.type(
        await screen.findByRole('textbox', { name: 'Nombre' }),
        'Entregada',
      )
      await user.click(screen.getByRole('radio', { name: 'Cierre ganado' }))
      await user.click(screen.getByRole('combobox', { name: 'Ubicación' }))
      await user.click(
        await screen.findByRole('option', { name: 'Antes de «Finalizado»' }),
      )
      await user.click(screen.getByRole('button', { name: 'Agregar etapa' }))
      await screen.findByText('Agregaste la etapa «Entregada».')
      await screen.findByText(noticeTitle)
      expect(stageOrder()).not.toContain('Entregada')
    }

    async function openFinalizadoAsOpen(user: UserEvent) {
      await runRowAction(user, 'Finalizado', 'Editar')
      await user.click(await screen.findByRole('radio', { name: 'Abierta' }))
    }

    const nameTaken = () =>
      server.use(
        http.patch(`${base}/stages/:stageId`, () =>
          problemResponse('name_taken', 409),
        ),
      )
    const invalidState = () =>
      server.use(
        http.patch(`${base}/stages/:stageId`, () =>
          problemResponse('invalid_state', 409),
        ),
      )

    it('does not check the name against the old list: the PATCH goes out and the new list is read', async () => {
      const { user, stages } = await renderGeneric()
      await deleteAprobadoWithFailedReload(user, stages)
      await renameEnCurso(user, 'Aprobado')
      expect(screen.queryByText('Ya hay una etapa con ese nombre.')).toBeNull()
      stages.failReads = false
      await user.click(screen.getByRole('button', { name: 'Guardar etapa' }))
      await screen.findByText('Guardamos la etapa «Aprobado».')
      expect(patches(stages)).toEqual([
        {
          call: `PATCH /stages/${gid('En curso')}`,
          body: { name: 'Aprobado' },
        },
      ])
      await waitFor(() =>
        expect(screen.queryByText(noticeTitle)).not.toBeInTheDocument(),
      )
      expect(stageOrder()).toEqual([
        'Presupuesto',
        'Aprobado',
        'Finalizado',
        'Perdido',
      ])
    })

    it('shows the server 409 name_taken in "Nombre" with the focus there and reads the list', async () => {
      const { user, stages } = await renderGeneric()
      await deleteAprobadoWithFailedReload(user, stages)
      nameTaken()
      const field = await renameEnCurso(user, 'Aprobado')
      const readsBefore = stages.reads
      await user.click(screen.getByRole('button', { name: 'Guardar etapa' }))
      expect(
        await screen.findByText('Ya hay una etapa con ese nombre.'),
      ).toBeVisible()
      expect(field).toHaveFocus()
      expect(field).toHaveValue('Aprobado')
      await waitFor(() => expect(stages.reads).toBeGreaterThan(readsBefore))
    })

    it('still blocks a repeated name without a request when the list is confirmed', async () => {
      const { user, stages } = await renderGeneric()
      await renameEnCurso(user, 'presupuesto')
      await user.click(screen.getByRole('button', { name: 'Guardar etapa' }))
      expect(
        await screen.findByText('Ya hay una etapa con ese nombre.'),
      ).toBeVisible()
      expect(patches(stages)).toEqual([])
    })

    it('does not apply the pipeline rules of the old list to a type change: the PATCH goes out', async () => {
      const { user, stages } = await renderGeneric()
      await addEntregadaWithFailedReload(user, stages)
      await openFinalizadoAsOpen(user)
      expect(
        screen.queryByText(
          'Tiene que quedar al menos una etapa de cierre ganado.',
        ),
      ).toBeNull()
      stages.failReads = false
      await user.click(screen.getByRole('button', { name: 'Guardar etapa' }))
      await screen.findByText('Guardamos la etapa «Finalizado».')
      expect(patches(stages)).toEqual([
        { call: `PATCH /stages/${gid('Finalizado')}`, body: { type: 'open' } },
      ])
      await waitFor(() =>
        expect(screen.queryByText(noticeTitle)).not.toBeInTheDocument(),
      )
      expect(stageOrder()).toContain('Entregada')
      expect(row('Finalizado')).toHaveTextContent('Abierta')
    })

    // This case sequences two mutations, a failed list reload and another confirmed read.
    it('shows the server 409 invalid_state in the dialog, keeps the choice and reads the list', async () => {
      const { user, stages } = await renderGeneric()
      await addEntregadaWithFailedReload(user, stages)
      invalidState()
      await openFinalizadoAsOpen(user)
      const readsBefore = stages.reads
      await user.click(screen.getByRole('button', { name: 'Guardar etapa' }))
      const dialog = await screen.findByRole('dialog', { name: 'Editar etapa' })
      expect(
        await within(dialog).findByText(
          'No pudimos hacer ese cambio en las etapas.',
        ),
      ).toBeVisible()
      expect(
        within(dialog).getByRole('radio', { name: 'Abierta' }),
      ).toBeChecked()
      await waitFor(() => expect(stages.reads).toBeGreaterThan(readsBefore))
    }, 15_000)

    it('still blocks a type change that breaks the pipeline when the list is confirmed', async () => {
      const { user, stages } = await renderGeneric()
      await openFinalizadoAsOpen(user)
      await user.click(screen.getByRole('button', { name: 'Guardar etapa' }))
      expect(
        await screen.findByText(
          'Tiene que quedar al menos una etapa de cierre ganado.',
        ),
      ).toBeVisible()
      expect(patches(stages)).toEqual([])
    })

    it('keeps "Agregar etapa" blocked over the old list and sends the POST with a name that the old list had', async () => {
      const { user, stages } = await renderGeneric()
      await deleteAprobadoWithFailedReload(user, stages)
      await user.click(screen.getByRole('button', { name: '+ Agregar etapa' }))
      const dialog = await screen.findByRole('dialog', { name: 'Nueva etapa' })
      await user.type(
        within(dialog).getByRole('textbox', { name: 'Nombre' }),
        'Aprobado',
      )
      const submit = within(dialog).getByRole('button', {
        name: 'Agregar etapa',
      })
      expect(submit).toBeDisabled()
      expect(writesOf(stages, 'POST')).toEqual([])
      expect(
        within(dialog).queryByText('Ya hay una etapa con ese nombre.'),
      ).toBeNull()

      stages.failReads = false
      await user.click(
        within(dialog).getByRole('button', { name: 'Reintentar' }),
      )
      await waitFor(() => expect(submit).toBeEnabled())
      await user.click(submit)
      await screen.findByText('Agregaste la etapa «Aprobado».')
      expect(writesOf(stages, 'POST /stages')[0]?.body).toEqual(
        expect.objectContaining({ name: 'Aprobado' }),
      )
    })
  })

  it('shows no notice while the list reads again on return, and shows it if that read fails', async () => {
    const heldDelete = gate()
    const heldRead = gate()
    const { user, stages, router } = await renderGeneric({}, (client) =>
      client.setDefaultOptions({
        ...client.getDefaultOptions(),
        queries: { ...client.getDefaultOptions().queries, gcTime: 60_000 },
      }),
    )
    server.use(
      http.delete(`${base}/stages/:stageId`, async ({ params }) => {
        await heldDelete.opened
        stages.writes.push({
          call: `DELETE /stages/${String(params.stageId)}`,
          body: undefined,
        })
        stages.stages = stages.stages
          .filter((stage) => stage.id !== params.stageId)
          .map((stage, index) => ({ ...stage, position: index + 1 }))
        return new HttpResponse(null, { status: 204 })
      }),
    )
    await runRowAction(user, 'Aprobado', 'Eliminar')
    await user.click(await screen.findByRole('button', { name: 'Eliminar' }))
    await act(async () => {
      await router.navigate('/settings')
    })
    await screen.findByRole('heading', { level: 1, name: 'Ajustes' })
    const readsBefore = stages.reads
    heldDelete.open()
    await waitFor(() => expect(writesOf(stages, 'DELETE')).toHaveLength(1))
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 50))
    })
    expect(stages.reads).toBe(readsBefore)

    stages.holdNextRead = heldRead.opened
    await act(async () => {
      await router.navigate('/settings/stages')
    })
    await screen.findByText('Aprobado')
    await waitFor(() => expect(stages.reads).toBe(readsBefore + 1))
    expect(screen.queryByText(noticeTitle)).not.toBeInTheDocument()
    await expectOrderItemsDisabled(user, 'Presupuesto')

    stages.failReads = true
    heldRead.open()
    await screen.findByText(noticeTitle)
    stages.failReads = false
    await user.click(retryButton())
    await waitFor(() => expect(stageOrder()).not.toContain('Aprobado'))
    expect(screen.queryByText(noticeTitle)).not.toBeInTheDocument()
    await openActionsMenu(user, 'Presupuesto')
    for (const label of ['Bajar', 'Mover a otra posición…', 'Eliminar'])
      expect(itemNamed(label)).not.toHaveAttribute('aria-disabled')
  })

  it('treats a paused read (no network) as an unconfirmed list', async () => {
    const { user, queryClient } = await renderGeneric()
    onlineManager.setOnline(false)
    void queryClient.invalidateQueries({ queryKey: queryKeys.settings.stages })
    await screen.findByText(noticeTitle)
    expect(retryButton()).toBeInTheDocument()
    await expectOrderItemsDisabled(user, 'Aprobado')
  })

  it('shows the Operador the notice without a menu or an add button', async () => {
    const { stages, queryClient } = await renderGeneric({
      session: operatorSession(),
    })
    await invalidateWithFailedRead(queryClient, stages)
    const alert = alertOf(noticeTitle)
    expect(alert).toHaveTextContent('Puede que la lista no esté al día.')
    expect(alert).not.toHaveTextContent('no podés agregar')
    expect(retryButton()).toBeEnabled()
    expect(
      screen.queryAllByRole('button', { name: /^Acciones para / }),
    ).toHaveLength(0)
    expect(
      screen.queryByRole('button', { name: '+ Agregar etapa' }),
    ).not.toBeInTheDocument()
    expect(screen.getByText('Aprobado')).toBeVisible()
  })
})
