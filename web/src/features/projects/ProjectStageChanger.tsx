import { useMemo, useRef, useState } from 'react'
import { toast } from 'sonner'
import { messageForError, type UserMessage } from '@/api/errorMessages'
import { isApiError } from '@/api/errors'
import { useTerminology } from '@/api/labels'
import { useProject, useProjectFinance } from '@/api/projects'
import { queryKeys } from '@/api/queryKeys'
import { useStages } from '@/api/stages'
import type { Project, Stage } from '@/api/types'
import { useListUnconfirmed } from '@/api/listConfirmation'
import { useCan } from '@/features/auth/session'
import { useMoveProjectStage } from './api'
import { ProjectStageDialog } from './components/ProjectStageDialog'
import { projectLabels } from './labels'
import {
  closingNotice,
  reopeningBlockedBy,
  stageOptionLabel,
  type BalanceKnowledge,
} from './stageChange'

// T-004-F203 (004/C-21, INV-F4, INV-F8, INV-F12, INV-F9): choose the stage of one project. The dialog
// gets the stage list only when it opens, never sends a move from a list that could not be confirmed,
// and never repeats a move by itself.
export function ProjectStageChanger({
  project,
  open,
  onOpenChange,
  returnFocusRef,
  onMoved,
}: {
  project: Project
  open: boolean
  onOpenChange: (open: boolean) => void
  returnFocusRef?: React.RefObject<HTMLElement | null>
  // Called with the confirmed destination before the dialog closes, so the screen can place the focus.
  onMoved?: (project: Project, target: Stage) => void
}) {
  const labels = projectLabels(useTerminology())
  const canViewBalances = useCan('balances.view')
  const stages = useStages({ enabled: open })
  const unconfirmed = useListUnconfirmed(queryKeys.settings.stages)
  const detail = useProject(project.id, { enabled: false })
  const move = useMoveProjectStage(project.id)
  // The newest confirmed copy of the project, if the screen has read one since it was handed over.
  const current =
    detail.data && detail.data.project.revision >= project.revision
      ? detail.data.project
      : project
  const [chosen, setChosen] = useState<string | null>(null)
  const [error, setError] = useState<UserMessage | null>(null)
  const radioGroup = useRef<HTMLDivElement>(null)
  const focusChoiceAfterReload = useRef(false)

  const ordered = useMemo(
    () => [...(stages.data ?? [])].sort((a, b) => a.position - b.position),
    [stages.data],
  )
  const selectedId = chosen ?? current.stage.id
  const target = ordered.find((stage) => stage.id === selectedId)
  const closing = target !== undefined && target.type !== 'open'
  const canKnowBalance =
    current.capabilities.financial_summary && canViewBalances
  const finance = useProjectFinance(current.id, {
    enabled: open && closing && canKnowBalance,
  })
  const knowledge: BalanceKnowledge =
    canKnowBalance && finance.isPending && finance.fetchStatus !== 'idle'
      ? { status: 'loading' }
      : canKnowBalance && finance.data
        ? { status: 'known', balance: finance.data.balance }
        : { status: 'unknown' }

  const blockedBy = target ? reopeningBlockedBy(current, target.type) : null
  const loading = stages.isPending && stages.fetchStatus !== 'idle'
  const loadError = stages.isError && !stages.data
  const blockedReason = loading
    ? 'Esperá a que carguen las etapas.'
    : loadError
      ? 'Reintentá para elegir una etapa.'
      : unconfirmed
        ? 'La lista de etapas puede estar desactualizada. Actualizala para elegir.'
        : blockedBy
          ? `No se puede reabrir mientras ${labels.customerThe} ${labels.customerLower} ${
              blockedBy === 'archived'
                ? labels.customerArchivedWord
                : 'tenga el rol retirado'
            }.`
          : undefined

  function close() {
    setChosen(null)
    setError(null)
    onOpenChange(false)
  }

  async function reread() {
    await Promise.all([detail.refetch(), stages.refetch()])
  }

  async function submit() {
    if (!target || blockedReason) return
    // The stage that is already the current one: nothing to send and nothing to celebrate.
    if (target.id === current.stage.id) {
      close()
      return
    }
    setError(null)
    try {
      await move.mutateAsync({
        expected_revision: current.revision,
        stage_id: target.id,
      })
      onMoved?.(current, target)
      toast(`Cambiaste la etapa a «${target.name}».`)
      close()
    } catch (failure) {
      const uncertain =
        isApiError(failure) &&
        (failure.kind === 'network' ||
          (failure.status !== null && failure.status >= 500))
      setError(
        uncertain
          ? {
              title: 'No pudimos confirmar si se guardó.',
              description:
                'Revisá el estado actual antes de volver a intentar.',
              retryable: false,
            }
          : messageForError(failure, 'projectStage'),
      )
      // Whatever happened, the next decision starts from what the server has now.
      void reread()
    }
  }

  const retry = () => {
    focusChoiceAfterReload.current = unconfirmed
    void stages.refetch().then(() => {
      if (focusChoiceAfterReload.current) {
        focusChoiceAfterReload.current = false
        radioGroup.current
          ?.querySelector<HTMLElement>('[role="radio"][aria-checked="true"]')
          ?.focus()
      }
    })
  }

  return (
    <ProjectStageDialog
      open={open}
      title={`Cambiar etapa de ${current.number}`}
      options={ordered.map((stage) => ({
        id: stage.id,
        label: stageOptionLabel(stage, stage.id === current.stage.id),
        current: stage.id === current.stage.id,
      }))}
      selectedId={selectedId}
      loading={loading}
      loadError={loadError}
      blockedReason={blockedReason}
      retryLabel={unconfirmed && !loadError ? 'Reintentar' : null}
      onRetry={retry}
      reopenNotice={
        current.closed && target?.type === 'open'
          ? 'Vuelve a quedar abierto.'
          : null
      }
      reopenLink={
        blockedBy
          ? { to: `/parties/${current.customer.id}`, label: 'Ver en Agenda' }
          : null
      }
      closingNotice={target ? closingNotice(target.type, knowledge) : null}
      generalError={error}
      pending={move.isPending}
      onSelect={(id) => {
        setChosen(id)
        setError(null)
      }}
      onSubmit={() => void submit()}
      onClose={close}
      {...(returnFocusRef ? { returnFocusRef } : {})}
      radioGroupRef={radioGroup}
    />
  )
}
