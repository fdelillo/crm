import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
  type RefObject,
} from 'react'
import { toast } from 'sonner'
import { messageForError } from '@/api/errorMessages'
import { isApiError, isUnauthenticated } from '@/api/errors'
import { useTerminology } from '@/api/labels'
import {
  flattenAttachments,
  useProjectAttachments,
} from '@/api/projectAttachments'
import type { Attachment, Project } from '@/api/types'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { LeaveWithoutSavingDialog } from '@/components/LeaveWithoutSavingDialog'
import type { ReadState } from '@/components/listState'
import { useCan } from '@/features/auth/session'
import { focusTargetAfterRemoval } from '@/lib/removalFocus'
import { setRef } from '@/lib/setRef'
import { useListPaging } from '@/lib/useListPaging'
import { useUnsavedChangesGuard } from '@/lib/unsavedChanges'
import { useProjectWritePending, useRemoveProjectAttachment } from './api'
import { isReadOnly } from './archive'
import {
  ProjectAttachments as ProjectAttachmentsView,
  type ActionNotice,
} from './components/ProjectAttachments'
import { projectLabels } from './labels'
import { useAttachmentContent } from './useAttachmentContent'
import { useAttachmentUpload } from './useAttachmentUpload'

type FocusTarget = 'picker' | 'retry' | 'notice' | 'blocked'

function readState(
  query: ReturnType<typeof useProjectAttachments>,
  rows: readonly Attachment[],
): ReadState<readonly Attachment[]> {
  if (query.isPending) return { status: 'loading' }
  if (query.isError && rows.length === 0 && !query.isFetchNextPageError)
    return {
      status: 'error',
      message: {
        ...messageForError(query.error, 'project'),
        title: 'No pudimos cargar esta información.',
      },
      onRetry: () => void query.refetch(),
    }
  if (rows.length === 0 && !query.isFetchNextPageError)
    return { status: 'empty' }
  return {
    status: 'success',
    value: rows,
    refreshing: query.isFetching,
    ...(query.isRefetchError
      ? {
          refreshError: {
            title: 'No pudimos actualizar esta información.',
            retryable: true,
          },
        }
      : {}),
  }
}

// T-004-F401/F402 (004/C-24, US-6.2 to US-6.6, US-7.2, FR-006, FR-013, ADR-036, INV-F4, INV-F5, INV-F6,
// INV-F9, INV-F14, INV-F15): the files of a project. One upload attempt is frozen with its request_id and
// its File; an uncertain answer is only resolved by sending that same attempt again, or by an explicit
// decision to leave it. The page reads the record again after a confirmed file.
export function ProjectAttachments({
  project,
  timeZone,
  headingRef,
  onRevisionConfirmed,
}: {
  project: Project
  timeZone: string
  headingRef: RefObject<HTMLHeadingElement | null>
  // The revision the server says the project has after the file: the page waits to read it.
  onRevisionConfirmed: (revision: number) => void
}) {
  const terminology = useTerminology()
  const labels = projectLabels(terminology)
  const canSeeRemoved = useCan('settings.manage')
  const [showRemoved, setShowRemoved] = useState(false)
  const includeRemoved = canSeeRemoved && showRemoved
  const query = useProjectAttachments(project.id, includeRemoved)
  const remove = useRemoveProjectAttachment(project.id)
  const writeBusy = useProjectWritePending(project.id)
  const content = useAttachmentContent(project.id)
  const upload = useAttachmentUpload({
    projectId: project.id,
    conflictDescription: labels.attachmentConflict,
    onConfirmed: onRevisionConfirmed,
    onFocus: (target) => requestFocus(target),
  })

  const [notice, setNotice] = useState<ActionNotice | null>(null)
  const [confirming, setConfirming] = useState<Attachment | null>(null)
  const [busyId, setBusyId] = useState<string | null>(null)
  const [retiredLocally, setRetiredLocally] = useState<Record<string, number>>(
    {},
  )
  const [refused, setRefused] = useState<ReadonlySet<string>>(new Set())
  const [focusRequest, setFocusRequest] = useState<{
    target: FocusTarget
    sequence: number
  } | null>(null)

  const fileInput = useRef<HTMLInputElement>(null)
  const retrySame = useRef<HTMLButtonElement>(null)
  const blockedLink = useRef<HTMLAnchorElement>(null)
  const noticeElement = useRef<HTMLDivElement>(null)
  const headingElement = useRef<HTMLHeadingElement | null>(null)
  const rowTitles = useRef(new Map<string, HTMLElement>())
  // Where the focus goes when the confirmation closes; null keeps the trigger (cancel).
  const removalFocus = useRef<HTMLElement | null>(null)
  const noticeOnClose = useRef(false)

  const alive = useRef(true)
  const blocker = useUnsavedChangesGuard(upload.status !== 'idle')

  useEffect(() => {
    alive.current = true
    return () => {
      alive.current = false
    }
  }, [])

  const items = useMemo(
    () => flattenAttachments(query.data?.pages),
    [query.data],
  )
  const paging = useListPaging({
    query,
    items,
    settledKey: `files:${project.id}:${includeRemoved}`,
    moreError: query.isFetchNextPageError
      ? { title: 'No pudimos cargar más resultados.', retryable: true }
      : null,
  })
  const pagingHeading = paging.headingRef
  const joinedHeading = useCallback(
    (node: HTMLHeadingElement | null) => {
      headingElement.current = node
      setRef(headingRef, node)
      setRef(pagingHeading, node)
    },
    [headingRef, pagingHeading],
  )
  const rowTitleRef = useCallback((id: string, node: HTMLElement | null) => {
    if (node) rowTitles.current.set(id, node)
    else rowTitles.current.delete(id)
  }, [])

  // Focus moves only after the render that shows (or enables) its target.
  useEffect(() => {
    if (!focusRequest) return
    const targets = {
      picker: fileInput,
      retry: retrySame,
      notice: noticeElement,
      blocked: blockedLink,
    }
    targets[focusRequest.target].current?.focus()
  }, [focusRequest])
  const requestFocus = (target: FocusTarget) =>
    setFocusRequest((previous) => ({
      target,
      sequence: (previous?.sequence ?? 0) + 1,
    }))
  // A notice that replaces a closing confirmation receives the focus the dialog gives back.
  useLayoutEffect(() => {
    if (noticeOnClose.current && notice && noticeElement.current) {
      removalFocus.current = noticeElement.current
      noticeOnClose.current = false
    }
  }, [notice])

  async function openFile(attachment: Attachment) {
    setNotice(null)
    const outcome = await content.open(attachment)
    if (!alive.current) return
    if (outcome.kind === 'blocked') requestFocus('blocked')
    else if (outcome.kind === 'failed') {
      setNotice({ variant: 'error', message: outcome.message })
      // A file that is gone takes its button with it: the notice keeps the focus (INV-F9).
      if (outcome.gone) requestFocus('notice')
    }
  }

  function askRemoval(attachment: Attachment) {
    if (writeBusy) return
    setNotice(null)
    removalFocus.current = null
    setConfirming(attachment)
  }

  // Next file, else previous, else the heading of the section (§14.6).
  function neighbourOf(order: readonly string[], attachmentId: string) {
    const next = focusTargetAfterRemoval(order, attachmentId)
    return (next && rowTitles.current.get(next)) || headingElement.current
  }

  async function confirmRemoval() {
    const target = confirming
    if (!target || remove.isPending) return
    const order = items.map((item) => item.id)
    setBusyId(target.id)
    try {
      await remove.mutateAsync({ attachmentId: target.id })
      if (!alive.current) return
      content.releaseFile(target.id)
      setRetiredLocally((all) => ({
        ...all,
        [target.id]: query.dataUpdatedAt,
      }))
      // With the retired files shown, the row stays (as retired) and keeps the focus.
      removalFocus.current = includeRemoved
        ? (rowTitles.current.get(target.id) ?? headingElement.current)
        : neighbourOf(order, target.id)
      setConfirming(null)
      toast('Retiraste el archivo.')
    } catch (error) {
      if (!alive.current || isUnauthenticated(error)) return
      const message = messageForError(error, 'projectAttachment')
      setNotice({ variant: 'error', message })
      if (isApiError(error) && error.code === 'not_found') {
        content.releaseFile(target.id)
        removalFocus.current = neighbourOf(order, target.id)
      } else {
        if (isApiError(error) && error.code === 'forbidden')
          setRefused((all) => new Set(all).add(target.id))
        noticeOnClose.current = true
      }
      setConfirming(null)
    } finally {
      if (alive.current) setBusyId(null)
    }
  }

  async function retryCleanup(attachment: Attachment) {
    if (remove.isPending || writeBusy) return
    setNotice(null)
    setBusyId(attachment.id)
    try {
      await remove.mutateAsync({ attachmentId: attachment.id })
      if (!alive.current) return
      // A 204 does not prove the object was erased: the list is read again and says what is left.
      setNotice({
        variant: 'info',
        message: {
          title:
            'La solicitud de limpieza terminó; actualizá para comprobar su estado.',
          retryable: false,
        },
      })
    } catch (error) {
      if (!alive.current || isUnauthenticated(error)) return
      setNotice({
        variant: 'error',
        message: messageForError(error, 'projectAttachment'),
      })
    } finally {
      if (alive.current) {
        setBusyId(null)
        requestFocus('notice')
      }
    }
  }

  // A local copy of a file the list no longer shows as active (retired elsewhere) is released and its
  // links go away (004/INV-F14, BR-F17). Only a settled read decides: a read in progress shows no list.
  const { blocked: blockedOpening, releaseFile } = content
  const blockedId = blockedOpening?.attachmentId
  useEffect(() => {
    if (!blockedId || !query.isSuccess || query.isFetching) return
    if (
      !items.some((item) => item.id === blockedId && item.removed_at === null)
    )
      releaseFile(blockedId)
  }, [blockedId, items, query.isSuccess, query.isFetching, releaseFile])

  const retiredLocallyIds = useMemo(
    () =>
      new Set(
        Object.entries(retiredLocally)
          .filter(([, readAt]) => query.dataUpdatedAt <= readAt)
          .map(([id]) => id),
      ),
    [retiredLocally, query.dataUpdatedAt],
  )
  const { article, lower } = terminology.project

  return (
    <>
      <ProjectAttachmentsView
        state={readState(query, items)}
        pages={paging}
        headingRef={joinedHeading}
        timeZone={timeZone}
        readOnly={isReadOnly(project)}
        selection={
          upload.selected
            ? { name: upload.selected.name, size: upload.selected.size }
            : null
        }
        fileError={upload.fileError}
        typeWarning={upload.typeWarning}
        uploadStatus={upload.status}
        uncertainCause={upload.uncertainCause}
        uploadError={upload.uploadError}
        blockedReason={upload.blocked ? labels.writeInProgress : null}
        onFileChange={(file) => {
          if (file) upload.choose(file)
        }}
        onUpload={upload.submit}
        onCancelUpload={upload.cancel}
        onRetrySame={upload.retrySame}
        onChooseAnother={upload.chooseAnother}
        onRefresh={() => void query.refetch()}
        fileInputRef={fileInput}
        retrySameRef={retrySame}
        openingId={content.openingId}
        blocked={content.blocked}
        blockedLinkRef={blockedLink}
        onOpen={(attachment) => void openFile(attachment)}
        canSeeRemoved={canSeeRemoved}
        includeRemoved={includeRemoved}
        onIncludeRemovedChange={setShowRemoved}
        retiredLocallyIds={retiredLocallyIds}
        refusedRemovalIds={refused}
        busyAttachmentId={busyId}
        removeBlocked={writeBusy && busyId === null}
        onRemove={askRemoval}
        onRetryCleanup={(attachment) => void retryCleanup(attachment)}
        notice={notice}
        noticeRef={noticeElement}
        rowTitleRef={rowTitleRef}
        announcement={paging.announcement}
      />
      <ConfirmDialog
        open={confirming !== null}
        onOpenChange={(open) => {
          if (!open && !remove.isPending) setConfirming(null)
        }}
        title="¿Retirar este archivo?"
        description={`Deja de estar disponible en ${article.the} ${lower.singular}. Se conserva la referencia de su retiro.`}
        confirmLabel="Retirar"
        pendingLabel="Retirando…"
        destructive
        pending={remove.isPending}
        returnFocusRef={removalFocus}
        onConfirm={() => void confirmRemoval()}
      />
      <LeaveWithoutSavingDialog
        blocker={blocker}
        title="El archivo todavía no está confirmado. ¿Salir igual?"
        description="Puede guardarse o haberse guardado. Si salís, no vas a poder reintentar el mismo envío: al volver, revisá los archivos antes de agregarlo de nuevo."
      />
    </>
  )
}
