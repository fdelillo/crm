import { useId, type Ref } from 'react'
import {
  Field,
  FieldDescription,
  FieldError,
  FieldLabel,
} from '@/components/ui/field'
import { Textarea } from '@/components/ui/textarea'
import type { UserMessage } from '@/api/errorMessages'
import type { Note } from '@/api/types'
import { ErrorState } from '@/components/ErrorState'
import { FormAlert } from '@/components/FormAlert'
import { LiveRegion } from '@/components/LiveRegion'
import type { PageActions, ReadState } from '@/components/listState'
import { SubmitButton } from '@/components/SubmitButton'
import { Skeleton } from '@/components/ui/skeleton'
import { formatDateTime } from '@/lib/format'
import { countCodePoints } from '@/lib/textLength'
import { ProjectPagingControls } from './ProjectPagingControls'

export interface ProjectNotesProps {
  state: ReadState<readonly Note[]>
  pages: PageActions
  headingRef: Ref<HTMLHeadingElement>
  help: string
  body: string
  onBodyChange: (value: string) => void
  // An archived project is only read: no compositor, no invitation to write. A draft written before the
  // server said so stays visible, read-only, so it is not lost (INV-F16).
  readOnly: boolean
  pending: boolean
  // Another write of the project is in flight: the button waits and says why.
  blockedReason: string | null
  uncertain: boolean
  fieldError: string | null
  generalError: UserMessage | null
  // What the live region says; the paging one, unless a note was just confirmed (the toast says so).
  announcement: string
  onSubmit: () => void
  onRetrySame: () => void
  onEditAttempt: () => void
  onRetryRefresh: () => void
  // "Revisar ficha": reads the record and the notes again; the attempt stays as it is.
  onReview: () => void
  composerRef: Ref<HTMLTextAreaElement>
  // "Reintentar el mismo envío": the focus lands there when the answer is uncertain.
  retrySameRef: Ref<HTMLButtonElement>
  timeZone: string
}

// T-004-F301 (004/C-23, BR-F15): the log of a project and the field to add to it. It renders what it
// receives; the note text is plain text, so React escapes it and the white space is kept as written.
export function ProjectNotes({
  state,
  pages,
  headingRef,
  help,
  body,
  onBodyChange,
  readOnly,
  pending,
  blockedReason,
  uncertain,
  fieldError,
  generalError,
  announcement,
  onSubmit,
  onRetrySame,
  onEditAttempt,
  onRetryRefresh,
  onReview,
  composerRef,
  retrySameRef,
  timeZone,
}: ProjectNotesProps) {
  const id = useId()
  const headingId = `${id}-heading`
  const helpId = `${id}-help`
  const countId = `${id}-count`
  const errorId = `${id}-error`
  const reasonId = `${id}-reason`
  const loading = state.status === 'loading'
  const { firstNewRef, firstNewId } = pages
  const reviewAction = { label: 'Revisar ficha', onClick: onReview }
  return (
    <section
      {...(loading
        ? { 'aria-label': 'Cargando notas', 'aria-busy': true }
        : {
            'aria-labelledby': headingId,
            'aria-busy':
              (state.status === 'success' && state.refreshing) || undefined,
          })}
      className="min-w-0 space-y-4"
    >
      <h2
        id={headingId}
        ref={headingRef}
        tabIndex={-1}
        className="text-lg font-semibold"
      >
        Notas
      </h2>
      <LiveRegion>{announcement}</LiveRegion>
      {(!readOnly || body !== '' || uncertain) && (
        <form
          aria-label="Nueva nota"
          noValidate
          className="space-y-3"
          onSubmit={(event) => {
            event.preventDefault()
            onSubmit()
          }}
        >
          <Field data-invalid={Boolean(fieldError)}>
            <FieldLabel htmlFor={`${id}-body`}>Nota</FieldLabel>
            <Textarea
              id={`${id}-body`}
              ref={composerRef}
              rows={4}
              value={body}
              readOnly={readOnly || pending || uncertain}
              aria-required="true"
              aria-invalid={Boolean(fieldError)}
              aria-describedby={[helpId, countId, fieldError ? errorId : null]
                .filter(Boolean)
                .join(' ')}
              onChange={(event) => onBodyChange(event.target.value)}
            />
            <FieldDescription id={helpId}>{help}</FieldDescription>
            <FieldDescription id={countId}>
              {countCodePoints(body)} de 2.000.
            </FieldDescription>
            {fieldError && <FieldError id={errorId}>{fieldError}</FieldError>}
          </Field>
          {generalError && (
            <FormAlert
              variant="error"
              title={generalError.title}
              description={generalError.description}
              requestId={generalError.requestId}
            />
          )}
          {uncertain ? (
            // The same request may still be answered after an archive: only a new note is refused then.
            <FormAlert
              variant="warning"
              title="No pudimos confirmar si se guardó."
              description="Revisá tu conexión. Si la editás y la guardás de nuevo, puede quedar duplicada."
              action={{
                label: 'Reintentar el mismo envío',
                onClick: onRetrySame,
              }}
              actionRef={retrySameRef}
              {...(readOnly
                ? { secondaryAction: reviewAction }
                : {
                    secondaryAction: {
                      label: 'Editar este envío',
                      onClick: onEditAttempt,
                    },
                    moreActions: [reviewAction],
                  })}
            />
          ) : readOnly ? null : (
            <>
              <SubmitButton
                pending={pending}
                pendingLabel="Agregando…"
                disabled={blockedReason !== null}
                describedBy={blockedReason ? reasonId : undefined}
                className="min-h-11 w-full sm:w-auto"
              >
                Agregar nota
              </SubmitButton>
              {blockedReason && (
                <p id={reasonId} className="text-sm text-muted-foreground">
                  {blockedReason}
                </p>
              )}
            </>
          )}
        </form>
      )}
      {loading && (
        <div className="space-y-3">
          <Skeleton className="h-16" />
          <Skeleton className="h-16" />
          <span className="sr-only">Cargando notas</span>
        </div>
      )}
      {state.status === 'error' && (
        <ErrorState message={state.message} onRetry={state.onRetry} />
      )}
      {state.status === 'empty' && (
        <>
          <p>Todavía no hay notas.</p>
          {!readOnly && <p>Agregá la primera nota.</p>}
        </>
      )}
      {state.status === 'success' && (
        <>
          {state.refreshError && (
            <FormAlert
              variant="warning"
              title={state.refreshError.title}
              action={{ label: 'Reintentar', onClick: onRetryRefresh }}
            />
          )}
          <ul className="space-y-3">
            {state.value.map((note) => (
              <li
                key={note.id}
                className="min-w-0 space-y-1 rounded-lg border bg-card p-3 [overflow-wrap:anywhere]"
              >
                <p
                  ref={
                    note.id === firstNewId
                      ? (firstNewRef as Ref<HTMLParagraphElement>)
                      : undefined
                  }
                  tabIndex={note.id === firstNewId ? -1 : undefined}
                  className="whitespace-pre-wrap"
                >
                  {note.body}
                </p>
                <p className="text-sm text-muted-foreground">
                  {note.author.name} ·{' '}
                  {formatDateTime(note.created_at, timeZone)}
                </p>
              </li>
            ))}
          </ul>
          <ProjectPagingControls pages={pages} />
        </>
      )}
    </section>
  )
}
