import { useEffect, useMemo, useRef, useState, type RefObject } from 'react'
import { toast } from 'sonner'
import {
  fieldErrorMessage,
  messageForError,
  type UserMessage,
} from '@/api/errorMessages'
import { isApiError, type ApiError } from '@/api/errors'
import { useTerminology } from '@/api/labels'
import { flattenNotes, useProject, useProjectNotes } from '@/api/projects'
import type { NoteCreate, Project } from '@/api/types'
import { LeaveWithoutSavingDialog } from '@/components/LeaveWithoutSavingDialog'
import { useListPaging } from '@/lib/useListPaging'
import { trimSpace } from '@/lib/trimSpace'
import { useUnsavedChangesGuard } from '@/lib/unsavedChanges'
import { useCreateProjectNote, useProjectWritePending } from './api'
import { isReadOnly } from './archive'
import { ProjectNotes as ProjectNotesView } from './components/ProjectNotes'
import { projectLabels } from './labels'
import { listReadState, moreError, useJoinedHeading } from './listReading'
import { noteBodyProblem, toNoteCreate } from './noteBody'

// A lost answer or a server failure may have happened after the commit (004/INV-F6): not a rejection.
function isUncertain(error: ApiError): boolean {
  return (
    error.kind === 'network' || (error.status !== null && error.status >= 500)
  )
}

// T-004-F301 (004/C-23, US-6.1, FR-013, INV-F4, INV-F5, INV-F6, INV-F9): the log of a project and its
// compositor. One attempt is frozen with its request_id; an uncertain answer is only resolved by
// sending that same attempt again. The record is read again by the page after a confirmed note.
export function ProjectNotes({
  project,
  timeZone,
  headingRef,
  onRevisionConfirmed,
}: {
  project: Project
  timeZone: string
  headingRef: RefObject<HTMLHeadingElement | null>
  // The revision the server says the project has after the note: the page waits to read it.
  onRevisionConfirmed: (revision: number) => void
}) {
  const labels = projectLabels(useTerminology())
  const query = useProjectNotes(project.id)
  const record = useProject(project.id)
  const create = useCreateProjectNote(project.id)
  const writeBusy = useProjectWritePending(project.id)
  const [body, setBody] = useState('')
  const [submitted, setSubmitted] = useState(false)
  const [serverError, setServerError] = useState<string | null>(null)
  const [generalError, setGeneralError] = useState<UserMessage | null>(null)
  const [uncertain, setUncertain] = useState(false)
  const [justAdded, setJustAdded] = useState(false)
  // The attempt that left (or is leaving): its id and text are reused as they are, never rebuilt.
  const frozen = useRef<NoteCreate | null>(null)
  const sending = useRef(false)
  const composer = useRef<HTMLTextAreaElement>(null)
  const retrySame = useRef<HTMLButtonElement>(null)
  const blocker = useUnsavedChangesGuard(trimSpace(body) !== '' || uncertain)

  const notes = useMemo(() => flattenNotes(query.data?.pages), [query.data])
  const paging = useListPaging({
    query,
    items: notes,
    settledKey: `notes:${project.id}`,
    moreError: moreError(query.isFetchNextPageError),
  })
  const heading = useJoinedHeading(headingRef, paging.headingRef)

  // The send button gives way to the uncertain notice: its first action takes the focus, unless the
  // person already moved it out of the compositor (INV-F9).
  useEffect(() => {
    const active = document.activeElement
    const form = composer.current?.form
    if (
      uncertain &&
      (active === document.body || (form && form.contains(active)))
    )
      retrySame.current?.focus()
  }, [uncertain])

  const clientProblem = submitted ? noteBodyProblem(body) : null
  const fieldError =
    serverError ??
    (clientProblem
      ? fieldErrorMessage('body', clientProblem, 'projectNote')
      : null)

  async function send(request: NoteCreate) {
    sending.current = true
    setUncertain(false)
    setGeneralError(null)
    setServerError(null)
    try {
      const result = await create.mutateAsync(request)
      frozen.current = null
      setBody('')
      setSubmitted(false)
      setJustAdded(true)
      onRevisionConfirmed(result.project_revision)
      toast('Agregaste la nota.')
      composer.current?.focus()
    } catch (error) {
      if (!isApiError(error)) {
        frozen.current = null
        setGeneralError(messageForError(error, 'projectNote'))
        return
      }
      if (isUncertain(error)) {
        setUncertain(true)
        return
      }
      // A rejection is final: the next attempt is a new command with its own id.
      frozen.current = null
      const bodyError = error.fieldErrors.find(({ field }) => field === 'body')
      if (error.code === 'validation_failed' && bodyError) {
        setServerError(fieldErrorMessage('body', bodyError.code, 'projectNote'))
        if (error.fieldErrors.length > 1)
          setGeneralError(messageForError(error, 'projectNote'))
        composer.current?.focus()
        return
      }
      const refused = messageForError(error, 'projectNote')
      setGeneralError(
        error.code === 'invalid_state'
          ? { ...refused, description: labels.noteConflict }
          : refused,
      )
    } finally {
      sending.current = false
    }
  }

  function submit() {
    if (sending.current || create.isPending || writeBusy || uncertain) return
    setSubmitted(true)
    if (noteBodyProblem(body)) {
      composer.current?.focus()
      return
    }
    const request = toNoteCreate(body, crypto.randomUUID())
    frozen.current = request
    void send(request)
  }

  return (
    <>
      <ProjectNotesView
        state={listReadState(query, notes)}
        pages={paging}
        headingRef={heading}
        help={labels.notesHelp}
        body={body}
        onBodyChange={(value) => {
          setBody(value)
          setServerError(null)
          setJustAdded(false)
        }}
        readOnly={isReadOnly(project)}
        pending={create.isPending}
        blockedReason={
          writeBusy && !create.isPending ? labels.writeInProgress : null
        }
        uncertain={uncertain}
        fieldError={fieldError}
        generalError={generalError}
        announcement={justAdded ? '' : paging.announcement}
        onSubmit={submit}
        onRetrySame={() => {
          if (!frozen.current || sending.current) return
          // The notice leaves while the same request travels: the focus waits on the frozen text.
          composer.current?.focus()
          void send(frozen.current)
        }}
        onEditAttempt={() => {
          frozen.current = null
          setUncertain(false)
          composer.current?.focus()
        }}
        onRetryRefresh={() => void query.refetch()}
        // Only reads: the notice, the frozen text and the request_id stay, and a note that looks like
        // the attempt in the list is not taken as its confirmation (004/ui.md §11.4).
        onReview={() => void Promise.all([record.refetch(), query.refetch()])}
        composerRef={composer}
        retrySameRef={retrySame}
        timeZone={timeZone}
      />
      <LeaveWithoutSavingDialog blocker={blocker} />
    </>
  )
}
