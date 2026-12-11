import { useLayoutEffect, useRef, useState } from 'react'
import { toast } from 'sonner'
import { messageForError, type UserMessage } from '@/api/errorMessages'
import { isApiError, isUnauthenticated } from '@/api/errors'
import type { Project } from '@/api/types'
import { useArchiveProject, useRestoreProject } from './api'
import {
  archiveAlreadyReached,
  isUncertainWrite,
  type ArchiveOperation,
} from './archive'
import type { ProjectLabels } from './labels'

type Handoff = 'notice' | 'failure' | 'archive' | 'control'

export interface ArchiveFailure {
  operation: ArchiveOperation
  message: UserMessage
  // A refused action takes the focus (INV-F9); the others leave it where the command started.
  denied: boolean
}

// T-004-F501 (004/C-25, INV-F4, INV-F8, INV-F9, §11.4): archive and restore of one project. It owns the
// confirmation, the failure notice and the focus handoffs; the screen only places the pieces. Nothing is
// sent when the state asked for is already the known one, and a command is never repeated by itself.
export function useProjectArchive({
  projectId,
  project,
  labels,
  reread,
}: {
  projectId: string
  // Not there until the screen has read it; nothing can be asked before.
  project: Project | undefined
  labels: ProjectLabels
  reread: () => Promise<unknown>
}) {
  const archive = useArchiveProject(projectId)
  const restore = useRestoreProject(projectId)
  const [confirming, setConfirming] = useState(false)
  const [failure, setFailure] = useState<ArchiveFailure | null>(null)
  const [rereading, setRereading] = useState(false)
  const archiveButton = useRef<HTMLButtonElement>(null)
  const restoreButton = useRef<HTMLButtonElement>(null)
  const notice = useRef<HTMLDivElement>(null)
  const failureNotice = useRef<HTMLDivElement>(null)
  // Where the dialog gives the focus back: the button that opened it unless something else took its place.
  const returnFocus = useRef<HTMLElement | null>(null)
  const [handoff, setHandoff] = useState<Handoff | null>(null)

  // Focus moves only after the render that shows its destination (INV-F9). A destination that is not
  // there yet waits for the render that brings it. The dialog gives the focus back to the same place when
  // it finishes closing, so it cannot take it away afterwards.
  useLayoutEffect(() => {
    if (!handoff) return
    const target = {
      notice: notice.current,
      failure: failureNotice.current,
      archive: archiveButton.current,
      control: archiveButton.current ?? restoreButton.current,
    }[handoff]
    if (!target) return
    returnFocus.current = target
    setHandoff(null)
    if (!confirming) target.focus()
  }, [handoff, confirming, failure, project?.archived])

  // The record turned read-only while the question was open (another tab, a reread): there is nothing to ask.
  if (confirming && project?.archived) setConfirming(false)

  const pending = archive.isPending
    ? 'archive'
    : restore.isPending
      ? 'restore'
      : null

  function ask() {
    setFailure(null)
    returnFocus.current = archiveButton.current
    setConfirming(true)
  }

  async function run(operation: ArchiveOperation) {
    const command = operation === 'archive' ? archive : restore
    if (!project || command.isPending || pending) return
    // The state is already the one asked for: the server would answer a no-op, so nothing is sent.
    if (archiveAlreadyReached(project, operation)) {
      setConfirming(false)
      return
    }
    setFailure(null)
    try {
      await command.mutateAsync({ expected_revision: project.revision })
      // T-004-F501 (004/ui.md §14.7): only a 200 that changed the state says so; a no-op never gets here.
      toast(
        operation === 'archive' ? labels.archivedToast : labels.restoredToast,
      )
      // Archive: the notice takes the focus the dialog gives back. Restore: the control that replaces
      // the one just used.
      setHandoff(operation === 'archive' ? 'notice' : 'archive')
      setConfirming(false)
    } catch (error) {
      if (isUnauthenticated(error)) {
        setConfirming(false)
        return
      }
      const denied = isApiError(error) && error.code === 'forbidden'
      const base = isUncertainWrite(error)
        ? {
            title: 'No pudimos confirmar si se guardó.',
            description: 'Revisá el estado actual antes de volver a intentar.',
            retryable: false,
          }
        : messageForError(error, 'projectArchive')
      const message =
        isApiError(error) && error.code === 'invalid_state'
          ? { ...base, description: labels.archiveConflict }
          : base
      if (denied) setHandoff('failure')
      setFailure({ operation, message, denied })
      setConfirming(false)
    }
  }

  // "Actualizar datos": read the record again and, with the answer in, hand the focus to a control that
  // is still there (the notice leaves with its button).
  async function refresh() {
    if (rereading) return
    setRereading(true)
    try {
      await reread()
    } finally {
      setRereading(false)
      setFailure(null)
      setHandoff('control')
    }
  }

  return {
    confirming,
    setConfirming: (open: boolean) => {
      if (!pending) setConfirming(open)
    },
    ask,
    confirmArchive: () => void run('archive'),
    restore: () => void run('restore'),
    pending,
    failure,
    refresh,
    rereading,
    refs: { archiveButton, restoreButton, notice, failureNotice, returnFocus },
  }
}
