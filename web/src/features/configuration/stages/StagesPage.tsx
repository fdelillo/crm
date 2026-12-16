import { useLayoutEffect, useMemo, useRef, useState } from 'react'
import { toast } from 'sonner'
import { useTerminology } from '@/api/labels'
import { messageForError } from '@/api/errorMessages'
import { isApiError } from '@/api/errors'
import type { Stage, StageCreate, StageUpdate } from '@/api/types'
import { BlockedActionDialog } from '@/components/BlockedActionDialog'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { EmptyState } from '@/components/EmptyState'
import { FormAlert } from '@/components/FormAlert'
import { ErrorState } from '@/components/ErrorState'
import { LiveRegion } from '@/components/LiveRegion'
import { PageHeader } from '@/components/PageHeader'
import { ReadOnlyNotice } from '@/components/ReadOnlyNotice'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useCan, useSession } from '@/features/auth/session'
import { focusTargetAfterRemoval } from '@/lib/removalFocus'
import { useDocumentTitle } from '@/lib/useDocumentTitle'
import {
  useCreateStage,
  useDeleteStage,
  useMoveStage,
  StageListUnconfirmedError,
  useReloadStages,
  useStageListUnconfirmed,
  useStages,
  useStageWritePending,
  useUpdateStage,
} from './api'
import { stageTypeLabels } from './labels'
import {
  afterDelete,
  afterMove,
  pipelineViolation,
  type PipelineViolation,
} from './pipeline'
import { stageTexts } from './texts'
import { useFocusHandoff } from './useFocusHandoff'
import { sameOrder, useListSettled } from './useListSettled'
import { StageFormDialog } from './components/StageFormDialog'
import { StageListItem, type StageAction } from './components/StageListItem'
import type { StageListOutdated } from './components/StageListOutdated'
import { StageMoveDialog } from './components/StageMoveDialog'

type RowOperation = 'update' | 'move' | 'delete'

// One state for the dialog on screen, whatever its kind (the row it came from is `stageId`).
type DialogState =
  | { kind: 'create' }
  | { kind: 'edit'; stageId: string }
  | { kind: 'move'; stageId: string }
  | { kind: 'delete'; stageId: string }
  | { kind: 'blocked'; title: string; description: string }

// 002/§13.1: a failed row action is a toast with the title and, if there is one, the description.
// `notSent` is what a write that did not leave the queue (BR-F15) says it did not do.
function toastError(
  error: unknown,
  reloadStages: () => Promise<void>,
  notSent?: { verb: 'eliminamos' | 'movimos'; name: string },
) {
  if (error instanceof StageListUnconfirmedError) {
    if (notSent)
      toast(
        `No ${notSent.verb} «${notSent.name}»: la lista de etapas no está al día. Actualizala con «Reintentar» y probá de nuevo.`,
      )
    return
  }
  if (isApiError(error)) {
    // 401 and 403 are handled by the session layer (INV-F8): it refreshes /me and the screen follows.
    if (error.code === 'unauthenticated' || error.code === 'forbidden') return
    if (error.code === 'validation_failed') {
      void reloadStages()
      return void toast(
        'No pudimos guardar el cambio. Actualizamos la lista: probá de nuevo.',
      )
    }
  }
  const message = messageForError(error, 'stage')
  toast(
    message.description
      ? `${message.title} ${message.description}`
      : message.title,
  )
}

function blockedText(
  violation: PipelineViolation,
  action: 'delete' | 'move',
  stage: Stage,
  stages: Stage[],
  firstNotOpenText: string,
) {
  if (action === 'move')
    return {
      title: `No se puede mover «${stage.name}» ahí`,
      description: firstNotOpenText,
    }
  const title = `No se puede eliminar «${stage.name}»`
  if (violation === 'no_won')
    return {
      title,
      description:
        'Tiene que quedar al menos una etapa de cierre ganado. Antes, marcá otra etapa como «Cierre ganado».',
    }
  const next = afterDelete(stages, stage.id)[0]
  return {
    title,
    description: `Después de eliminarla, la primera etapa sería «${next?.name ?? ''}», que es de cierre. La primera tiene que ser abierta: antes, mové una etapa abierta al principio.`,
  }
}

// T-002-F202 (Historia 1, 002/§14.2): S-13, the stages of the company. Everyone reads; whoever has
// settings.manage also changes (BR-F1). The server decides; hiding the controls is only UX.
export function StagesPage() {
  const terms = useTerminology()
  const texts = useMemo(() => stageTexts(terms), [terms])
  const { data: session } = useSession()
  const canManage = useCan('settings.manage')
  const query = useStages()
  const stages = query.data
  const writePending = useStageWritePending()
  // BR-F15: no read confirmed the list we show. Everything that depends on its order waits.
  const unconfirmed = useStageListUnconfirmed()
  const create = useCreateStage()
  const update = useUpdateStage()
  const move = useMoveStage()
  const remove = useDeleteStage()
  const reloadStages = useReloadStages()
  useDocumentTitle(
    session ? `${texts.title} · ${session.tenant.name}` : texts.title,
  )

  const [dialog, setDialog] = useState<DialogState | null>(null)
  const [rowPending, setRowPending] = useState<Record<string, RowOperation>>({})
  const [announcement, setAnnouncement] = useState('')
  // Where the focus goes when a dialog closes (the [⋮] of the row, or "+ Agregar etapa").
  const returnFocusRef = useRef<HTMLElement | null>(null)
  const addButtonRef = useRef<HTMLButtonElement | null>(null)
  const titleRef = useRef<HTMLHeadingElement | null>(null)
  const triggers = useRef(new Map<string, HTMLButtonElement>())
  const whenListSettled = useListSettled(stages)
  const noticeRef = useRef<HTMLDivElement | null>(null)
  // Where the focus waits while the list that a DELETE changes is not on screen (INV-F6).
  // Deletes waiting in the queue or on the wire: a move that fails meanwhile leaves the focus to them.
  const deletesInFlight = useRef(0)
  const pendingRemoval = useRef<{ target: string | null } | null>(null)
  // N (002/§14.2): not while a write waits for its read (BR-F14), nor during the first read of an
  // invalidated list that has not failed yet (when the user comes back to the screen).
  const noticeVisible =
    unconfirmed &&
    !writePending &&
    (query.isError || query.fetchStatus !== 'fetching')
  const retry = () => void query.refetch()
  const listOutdated: StageListOutdated | null = unconfirmed
    ? {
        failed: query.isError || query.fetchStatus !== 'fetching',
        retrying: query.isFetching,
        onRetry: retry,
      }
    : null
  const movesBlocked = writePending || unconfirmed

  // The announcement when the list is confirmed again: only if the notice was shown (a list that was
  // unconfirmed only while its own write read again is not news).
  const [noticeShown, setNoticeShown] = useState(false)
  if (noticeVisible && !noticeShown) setNoticeShown(true)
  if (noticeShown && !unconfirmed) {
    setNoticeShown(false)
    setAnnouncement('Actualizamos las etapas.')
  }

  const triggerRefFor = (id: string) => (element: HTMLButtonElement | null) => {
    if (element) triggers.current.set(id, element)
    else triggers.current.delete(id)
  }
  // The focus goes back by id, but never takes it from a control the user already chose (INV-F6).
  const refocus = (id: string | null) => {
    const active = document.activeElement
    if (active && active !== document.body) return
    const target = id
      ? triggers.current.get(id)
      : (addButtonRef.current ?? titleRef.current)
    target?.focus()
  }

  // If N goes away with the focus on its "Reintentar", the focus goes where a delete was waiting for
  // it (INV-F6) or, if nothing was, to "+ Agregar etapa" (§14.2 N). Declared after useListSettled so
  // that an answer that settles the list in the same commit chooses first.
  useFocusHandoff(noticeRef, () =>
    refocus(pendingRemoval.current?.target ?? null),
  )
  // With no owner (the confirmation of a delete just closed over a list that did not change), the
  // focus goes to "Reintentar", never to <body> (INV-F6).
  useLayoutEffect(() => {
    if (!noticeVisible || dialog) return
    const active = document.activeElement
    if (active && active !== document.body) return
    noticeRef.current?.querySelector('button')?.focus()
  }, [noticeVisible, dialog])

  const withRowPending = async <T,>(
    id: string,
    operation: RowOperation,
    run: () => Promise<T>,
  ) => {
    setRowPending((current) => ({ ...current, [id]: operation }))
    try {
      return await run()
    } finally {
      setRowPending((current) =>
        Object.fromEntries(
          Object.entries(current).filter(([key]) => key !== id),
        ),
      )
    }
  }

  const closeDialog = (focusRow?: string) => {
    setDialog(null)
    if (focusRow)
      whenListSettled(
        () => true,
        () => refocus(focusRow),
      )
  }

  async function runMove(stage: Stage, position: number) {
    setAnnouncement(`Moviendo «${stage.name}»…`)
    try {
      const items = await withRowPending(stage.id, 'move', () =>
        move.mutateAsync({ stageId: stage.id, position }),
      )
      const placed = items.findIndex((item) => item.id === stage.id) + 1
      whenListSettled(sameOrder(items), () => {
        setAnnouncement(
          `«${stage.name}» quedó en la posición ${placed} de ${items.length}.`,
        )
        refocus(stage.id)
      })
    } catch (error) {
      setAnnouncement('')
      toastError(error, reloadStages, { verb: 'movimos', name: stage.name })
      // A delete that was waiting behind this move fails in the same tick and puts the focus on its
      // own row (its confirmation was open): the last action of the user chooses.
      if (deletesInFlight.current === 0)
        whenListSettled(
          () => true,
          () => refocus(stage.id),
        )
    }
  }

  async function runDelete(stage: Stage) {
    // INV-F6: chosen when the DELETE leaves the queue, over the order the previous writes left.
    const focus: { target: string | null } = { target: null }
    const onSend = (orderedIds: readonly string[]) => {
      focus.target = focusTargetAfterRemoval(orderedIds, stage.id)
    }
    deletesInFlight.current += 1
    try {
      await withRowPending(stage.id, 'delete', () =>
        remove.mutateAsync({ stageId: stage.id, onSend }),
      )
      toast(`Eliminaste la etapa «${stage.name}».`)
      setDialog(null)
      // If the read that follows failed, the list on screen still has the stage and this waits for
      // a list that does not (or for the notice to go away: see useFocusHandoff below).
      pendingRemoval.current = focus
      whenListSettled(
        (ids) => !ids.includes(stage.id),
        () => {
          pendingRemoval.current = null
          refocus(focus.target)
        },
      )
    } catch (error) {
      toastError(error, reloadStages, { verb: 'eliminamos', name: stage.name })
      closeDialog(stage.id)
    } finally {
      deletesInFlight.current -= 1
    }
  }

  async function createStage(body: StageCreate) {
    setAnnouncement('')
    const created = await create.mutateAsync(body)
    toast(`Agregaste la etapa «${created.name}».`)
    setDialog(null)
  }

  async function updateStage(stage: Stage, changes: StageUpdate) {
    setAnnouncement('')
    const updated = await withRowPending(stage.id, 'update', () =>
      update.mutateAsync({ stageId: stage.id, changes }),
    )
    toast(`Guardamos la etapa «${updated.name}».`)
    setDialog(null)
  }

  function blockMove(stage: Stage, list: Stage[], position: number) {
    const violation = pipelineViolation(afterMove(list, stage.id, position))
    if (!violation) return false
    setDialog({
      kind: 'blocked',
      ...blockedText(violation, 'move', stage, list, texts.firstNotOpen),
    })
    return true
  }

  function onAction(
    stage: Stage,
    action: StageAction,
    trigger: HTMLButtonElement,
  ) {
    if (!stages) return
    returnFocusRef.current = trigger
    const index = stages.findIndex((item) => item.id === stage.id)
    if (action === 'edit') return setDialog({ kind: 'edit', stageId: stage.id })
    if (action === 'delete') {
      if (unconfirmed) return
      const violation = pipelineViolation(afterDelete(stages, stage.id))
      return setDialog(
        violation
          ? {
              kind: 'blocked',
              ...blockedText(
                violation,
                'delete',
                stage,
                stages,
                texts.firstNotOpen,
              ),
            }
          : { kind: 'delete', stageId: stage.id },
      )
    }
    // BR-F14, BR-F15: no position is calculated over a list that a pending write is about to change
    // or that no read confirmed.
    if (movesBlocked) return
    if (action === 'moveTo')
      return setDialog({ kind: 'move', stageId: stage.id })
    const position = index + 1 + (action === 'moveUp' ? -1 : 1)
    if (position < 1 || position > stages.length) return
    if (!blockMove(stage, stages, position)) void runMove(stage, position)
  }

  const target =
    dialog && 'stageId' in dialog
      ? stages?.find((stage) => stage.id === dialog.stageId)
      : undefined
  const open = canManage ? dialog : null

  return (
    <>
      <PageHeader
        title={texts.title}
        back={{ to: '/settings', label: '← Ajustes' }}
        description={texts.description}
        titleRef={titleRef}
      />
      {!canManage && (
        <div className="mb-4">
          <ReadOnlyNotice text="Solo un administrador puede cambiar las etapas." />
        </div>
      )}
      {canManage && stages && stages.length > 0 && (
        <div className="mb-4">
          <Button
            ref={addButtonRef}
            type="button"
            className="h-11"
            onClick={() => {
              returnFocusRef.current = addButtonRef.current
              setDialog({ kind: 'create' })
            }}
          >
            + Agregar etapa
          </Button>
        </div>
      )}
      {stages && noticeVisible && (
        <div ref={noticeRef} className="mb-4">
          <FormAlert
            variant="error"
            title="No pudimos actualizar las etapas."
            description={
              canManage
                ? 'Puede que la lista no esté al día. Hasta que se actualice, no podés agregar, mover ni eliminar etapas.'
                : 'Puede que la lista no esté al día.'
            }
            requestId={query.error?.requestId}
            action={{
              label: query.isFetching ? 'Reintentando…' : 'Reintentar',
              onClick: retry,
              disabled: query.isFetching,
            }}
          />
        </div>
      )}
      {stages === undefined ? (
        query.isError ? (
          <ErrorState
            message={{
              ...messageForError(query.error, 'stage'),
              title: 'No pudimos cargar las etapas.',
            }}
            onRetry={() => void query.refetch()}
            retrying={query.isFetching}
          />
        ) : (
          <section
            aria-label="Cargando las etapas"
            aria-busy="true"
            className="space-y-3"
          >
            {[0, 1, 2, 3].map((item) => (
              <Skeleton key={item} aria-hidden="true" className="h-20 w-full" />
            ))}
          </section>
        )
      ) : stages.length === 0 ? (
        <EmptyState
          title="Todavía no hay etapas."
          action={
            canManage
              ? {
                  label: '+ Agregar etapa',
                  onClick: (trigger) => {
                    returnFocusRef.current = trigger
                    setDialog({ kind: 'create' })
                  },
                }
              : undefined
          }
        />
      ) : (
        <ol className="list-decimal space-y-3 pl-8">
          {stages.map((stage, index) => (
            <StageListItem
              key={stage.id}
              stage={stage}
              isInitial={index === 0}
              typeLabel={stageTypeLabels[stage.type]}
              canManage={canManage}
              isFirst={index === 0}
              isLast={index === stages.length - 1}
              pending={rowPending[stage.id] ?? null}
              movesBlocked={movesBlocked}
              deleteBlocked={unconfirmed}
              onAction={(action, trigger) => onAction(stage, action, trigger)}
              triggerRef={triggerRefFor(stage.id)}
            />
          ))}
        </ol>
      )}
      <LiveRegion>{announcement || null}</LiveRegion>

      {stages && open?.kind === 'create' && (
        <StageFormDialog
          mode="create"
          stages={stages}
          writePending={writePending}
          listOutdated={listOutdated}
          returnFocusRef={returnFocusRef}
          onClose={() => setDialog(null)}
          onCreate={createStage}
          onUpdate={updateStage}
          onStageGone={() => undefined}
          onListWasOld={() => void reloadStages()}
        />
      )}
      {stages && target && open?.kind === 'edit' && (
        <StageFormDialog
          mode="edit"
          stages={stages}
          stage={target}
          writePending={writePending}
          listOutdated={listOutdated}
          returnFocusRef={returnFocusRef}
          onClose={() => setDialog(null)}
          onCreate={createStage}
          onUpdate={updateStage}
          onStageGone={(error) => {
            toastError(error, reloadStages)
            setDialog(null)
          }}
          onListWasOld={() => void reloadStages()}
        />
      )}
      {stages && target && open?.kind === 'move' && (
        <StageMoveDialog
          stage={target}
          stages={stages}
          firstNotOpenText={texts.firstNotOpen}
          listOutdated={listOutdated}
          returnFocusRef={returnFocusRef}
          onClose={() => setDialog(null)}
          onMove={(position) => {
            setDialog(null)
            void runMove(target, position)
          }}
        />
      )}
      {open?.kind === 'blocked' && (
        <BlockedActionDialog
          open
          onOpenChange={() => setDialog(null)}
          title={open.title}
          description={open.description}
          returnFocusRef={returnFocusRef}
        />
      )}
      {stages && target && open?.kind === 'delete' && (
        <ConfirmDialog
          open
          onOpenChange={(next) => {
            if (!next && rowPending[target.id] !== 'delete')
              closeDialog(target.id)
          }}
          title={`¿Eliminar la etapa «${target.name}»?`}
          description="Sale de la lista y no se puede recuperar. Si después la necesitás, creá una nueva."
          confirmLabel="Eliminar"
          pendingLabel="Eliminando…"
          destructive
          pending={rowPending[target.id] === 'delete'}
          onConfirm={() => void runDelete(target)}
        />
      )}
    </>
  )
}
