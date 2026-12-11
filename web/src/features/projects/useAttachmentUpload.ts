import { useEffect, useRef, useState } from 'react'
import { toast } from 'sonner'
import {
  attachmentRefusals,
  messageForError,
  type UserMessage,
} from '@/api/errorMessages'
import { isApiError, isUnauthenticated, type ApiError } from '@/api/errors'
import {
  useProjectWritePending,
  useUploadProjectAttachment,
  type AttachmentUploadAttempt,
} from './api'
import { attachmentSizeProblem, isDeclaredTypeAccepted } from './attachmentFile'
import type { UploadStatus } from './components/ProjectAttachments'

type Frozen = Omit<AttachmentUploadAttempt, 'signal'>

// A lost answer or a failure of the server or the store may have happened after the commit
// (004/INV-F6): not a rejection.
function isUncertain(error: ApiError): boolean {
  return (
    error.kind === 'network' || (error.status !== null && error.status >= 500)
  )
}

// The refusals that are about the file itself are said next to the picker.
const fileRefusalCodes: readonly string[] = [
  'payload_too_large',
  'unsupported_media_type',
  'validation_failed',
]

// T-004-F401 (004/US-6.2, US-6.3, US-6.5, FR-013, INV-F6, BR-F16, BR-F22, ui.md §14.6, §15.6): one upload
// attempt of one record. The chosen File stays only in this memory. Sending freezes the attempt with its
// request_id and File; an uncertain answer (lost, cancelled, 5xx) keeps that attempt to send it again as
// it is, and is never resolved by a new command unless the person decides to leave it. A confirmed or
// rejected attempt drops its File.
export function useAttachmentUpload({
  projectId,
  conflictDescription,
  onConfirmed,
  onFocus,
}: {
  projectId: string
  // The second sentence of a refused new file; it names the project with its configured name.
  conflictDescription: string
  // The revision the server reports after the file.
  onConfirmed: (revision: number) => void
  onFocus: (target: 'picker' | 'retry') => void
}) {
  const upload = useUploadProjectAttachment(projectId)
  const writeBusy = useProjectWritePending(projectId)
  const [selected, setSelected] = useState<File | null>(null)
  const [fileError, setFileError] = useState<string | null>(null)
  const [status, setStatus] = useState<UploadStatus>('idle')
  const [uncertainCause, setUncertainCause] = useState<
    'cancelled' | 'unconfirmed'
  >('unconfirmed')
  const [uploadError, setUploadError] = useState<UserMessage | null>(null)
  // The attempt that left (or is leaving): its id and File are reused as they are, never rebuilt.
  const attempt = useRef<Frozen | null>(null)
  const controller = useRef<AbortController | null>(null)
  const sending = useRef(false)
  const alive = useRef(true)

  useEffect(() => {
    alive.current = true
    return () => {
      alive.current = false
      attempt.current = null
    }
  }, [])

  function forget() {
    attempt.current = null
    setSelected(null)
    setFileError(null)
  }

  async function send(frozen: Frozen) {
    sending.current = true
    const abort = new AbortController()
    controller.current = abort
    setStatus('sending')
    setUploadError(null)
    try {
      const result = await upload.mutateAsync({
        ...frozen,
        signal: abort.signal,
      })
      // A late answer after the record went away (or the session ended) publishes nothing.
      if (!alive.current) return
      forget()
      setStatus('idle')
      onConfirmed(result.project_revision)
      toast('Agregaste el archivo.')
      onFocus('picker')
    } catch (error) {
      if (!alive.current || isUnauthenticated(error)) return
      if (abort.signal.aborted || (isApiError(error) && isUncertain(error))) {
        setUncertainCause(abort.signal.aborted ? 'cancelled' : 'unconfirmed')
        setStatus('uncertain')
        onFocus('retry')
        return
      }
      // A rejection is final: the next attempt is a new command with its own id.
      attempt.current = null
      setStatus('idle')
      const message = messageForError(error, 'projectAttachment')
      if (
        isApiError(error) &&
        error.code !== null &&
        fileRefusalCodes.includes(error.code)
      )
        setFileError(message.title)
      else
        setUploadError(
          isApiError(error) && error.code === 'invalid_state'
            ? { ...message, description: conflictDescription }
            : message,
        )
      onFocus('picker')
    } finally {
      sending.current = false
      if (controller.current === abort) controller.current = null
    }
  }

  return {
    selected,
    fileError,
    // The declared type is not one of the three: only a warning, the server reads the content.
    typeWarning:
      selected && !isDeclaredTypeAccepted(selected.type)
        ? attachmentRefusals.typeWarning.title
        : null,
    status,
    uncertainCause,
    uploadError,
    blocked: writeBusy && !upload.isPending,
    choose(file: File) {
      if (status !== 'idle') return
      setSelected(file)
      setUploadError(null)
      const problem = attachmentSizeProblem(file.size)
      setFileError(
        problem === 'too_large'
          ? attachmentRefusals.size.title
          : problem === 'empty'
            ? attachmentRefusals.empty.title
            : null,
      )
    },
    submit() {
      if (
        sending.current ||
        upload.isPending ||
        writeBusy ||
        status !== 'idle' ||
        !selected ||
        fileError
      )
        return
      const frozen: Frozen = { request_id: crypto.randomUUID(), file: selected }
      attempt.current = frozen
      void send(frozen)
    },
    // Stops waiting: the request may still have been saved, so the attempt is kept (uncertain).
    cancel() {
      controller.current?.abort()
    },
    retrySame() {
      if (attempt.current && status === 'uncertain' && !sending.current)
        void send(attempt.current)
    },
    // The person leaves the uncertain attempt; the next file is a new command.
    chooseAnother() {
      forget()
      setStatus('idle')
      onFocus('picker')
    },
  }
}
