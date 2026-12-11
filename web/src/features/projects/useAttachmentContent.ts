import { useCallback, useEffect, useRef, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { isApiError, isUnauthenticated } from '@/api/errors'
import { messageForError, type UserMessage } from '@/api/errorMessages'
import { readProjectAttachment } from '@/api/projectAttachments'
import { queryKeys } from '@/api/queryKeys'
import type { Attachment } from '@/api/types'
import { exitSession } from '@/lib/sessionExit'

export interface BlockedOpening {
  attachmentId: string
  url: string
  downloadName: string
}

export type OpenOutcome =
  | { kind: 'opened' }
  | { kind: 'blocked' }
  // `gone`: the file is no longer available to this person; its row leaves the list.
  | { kind: 'failed'; message: UserMessage; gone: boolean }
  // Abandoned (the record went away, the session ended, another read is on its way): nothing to say.
  | { kind: 'abandoned' }

// T-004-F402 (004/INV-F14, INV-F15, DD-F11, ui.md §14.6): the only owner of the local addresses (Object
// URLs) of the files of one record. A file is read only when the person asks, through the authenticated
// API; its bytes live in one Blob held by the browser while its address is alive, never in a cache or in
// storage. An address is released when another file replaces it, when its file is retired, and when the
// record goes away (leaving it, or the central exit of an expired session, which unmounts it). It is
// not released right after a download starts, so a download in progress is not broken.
export function useAttachmentContent(projectId: string) {
  const client = useQueryClient()
  const live = useRef<{ attachmentId: string; url: string } | null>(null)
  const reading = useRef<{
    attachmentId: string
    controller: AbortController
  } | null>(null)
  const [openingId, setOpeningId] = useState<string | null>(null)
  const [blocked, setBlocked] = useState<BlockedOpening | null>(null)

  const release = useCallback(() => {
    if (live.current) URL.revokeObjectURL(live.current.url)
    live.current = null
    setBlocked(null)
  }, [])

  useEffect(
    () => () => {
      // A read still on its way is abandoned: nothing it brings is published after the record is gone.
      reading.current?.controller.abort()
      reading.current = null
      if (live.current) URL.revokeObjectURL(live.current.url)
      live.current = null
    },
    [],
  )

  // A retirement confirmed in this screen also cancels the read of that file still on its way, so
  // nothing is opened afterwards (004/BR-F17, ui.md §14.6).
  const releaseFile = useCallback(
    (attachmentId: string) => {
      if (live.current?.attachmentId === attachmentId) release()
      if (reading.current?.attachmentId === attachmentId) {
        reading.current.controller.abort()
        reading.current = null
        setOpeningId(null)
      }
    },
    [release],
  )

  async function open(attachment: Attachment): Promise<OpenOutcome> {
    if (reading.current) return { kind: 'abandoned' }
    const controller = new AbortController()
    reading.current = { attachmentId: attachment.id, controller }
    setOpeningId(attachment.id)
    try {
      const content = await readProjectAttachment(
        projectId,
        attachment.id,
        controller.signal,
      )
      if (controller.signal.aborted) return { kind: 'abandoned' }
      release()
      const url = URL.createObjectURL(content.blob)
      live.current = { attachmentId: attachment.id, url }
      if (content.contentType === 'application/pdf') {
        // A PDF is downloaded with the generated name: no viewer inside the application.
        const link = document.createElement('a')
        link.href = url
        link.download = content.downloadName
        link.rel = 'noopener'
        document.body.append(link)
        link.click()
        link.remove()
        return { kind: 'opened' }
      }
      const tab = window.open(url, '_blank')
      if (tab) {
        tab.opener = null
        return { kind: 'opened' }
      }
      // The browser blocked the new tab: the person gets explicit links to the same local copy.
      setBlocked({
        attachmentId: attachment.id,
        url,
        downloadName: content.downloadName,
      })
      return { kind: 'blocked' }
    } catch (error) {
      if (controller.signal.aborted) return { kind: 'abandoned' }
      if (isUnauthenticated(error)) {
        exitSession(client, 'session_expired')
        return { kind: 'abandoned' }
      }
      if (isApiError(error) && error.code === 'forbidden')
        void client.invalidateQueries({
          queryKey: queryKeys.session,
          exact: true,
        })
      const gone = isApiError(error) && error.code === 'not_found'
      if (gone)
        void client.invalidateQueries({
          queryKey: queryKeys.projects.attachmentsAll(projectId),
        })
      return {
        kind: 'failed',
        message: messageForError(error, 'projectAttachment'),
        gone,
      }
    } finally {
      if (reading.current?.controller === controller) {
        reading.current = null
        setOpeningId(null)
      }
    }
  }

  return {
    open,
    openingId,
    blocked,
    releaseFile,
  }
}
