import { useId, type Ref } from 'react'
import { LoaderCircle } from 'lucide-react'
import type { UserMessage } from '@/api/errorMessages'
import type { Attachment } from '@/api/types'
import { ErrorState } from '@/components/ErrorState'
import { FormAlert } from '@/components/FormAlert'
import { LiveRegion } from '@/components/LiveRegion'
import type { PageActions, ReadState } from '@/components/listState'
import { RefreshErrorAlert } from '@/components/RefreshErrorAlert'
import { Button, buttonVariants } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Skeleton } from '@/components/ui/skeleton'
import { formatDateTime } from '@/lib/format'
import { setRef } from '@/lib/setRef'
import { cn } from '@/lib/utils'
import {
  attachmentAccept,
  attachmentTypeLabel,
  formatAttachmentDimensions,
  formatAttachmentSize,
} from '../attachmentFile'

export const attachmentsHelp =
  'JPEG, PNG o PDF, hasta 15 MiB (15.728.640 bytes). Imágenes de hasta 12.000 px por lado y 40 millones de píxeles. Se guarda el original y puede conservar datos de cámara o ubicación. Lo ven ambos roles de la empresa. Los comprobantes financieros se cargan en su sección protegida.'

export type UploadStatus = 'idle' | 'sending' | 'uncertain'

export interface ActionNotice {
  variant: 'error' | 'warning' | 'info'
  message: UserMessage
}

export interface ProjectAttachmentsProps {
  state: ReadState<readonly Attachment[]>
  pages: PageActions
  headingRef: Ref<HTMLHeadingElement>
  timeZone: string
  // An archived project is only read: no picker, no invitation to add. Retiring stays possible.
  readOnly: boolean
  // The chosen file, only in this screen's memory: its original name is never sent anywhere else.
  selection: { name: string; size: number } | null
  // A problem of the chosen file (it blocks sending) or of the refused upload.
  fileError: string | null
  // The declared type is not one of the three: the server decides, so it only warns.
  typeWarning: string | null
  uploadStatus: UploadStatus
  // Why the last attempt is uncertain: the person cancelled it, or its answer never arrived.
  uncertainCause: 'cancelled' | 'unconfirmed'
  uploadError: UserMessage | null
  blockedReason: string | null
  onFileChange: (file: File | null) => void
  onUpload: () => void
  onCancelUpload: () => void
  onRetrySame: () => void
  onChooseAnother: () => void
  onRefresh: () => void
  fileInputRef: Ref<HTMLInputElement>
  retrySameRef: Ref<HTMLButtonElement>
  // Reading the content.
  openingId: string | null
  blocked: { attachmentId: string; url: string; downloadName: string } | null
  blockedLinkRef: Ref<HTMLAnchorElement>
  onOpen: (attachment: Attachment) => void
  // Retiring and the administrative view.
  canSeeRemoved: boolean
  includeRemoved: boolean
  onIncludeRemovedChange: (value: boolean) => void
  // Rows whose retirement was confirmed, until the list is read again: no action is offered on them.
  retiredLocallyIds: ReadonlySet<string>
  // Rows whose retirement the server refused: that action goes away (INV-F9 sends the focus to the notice).
  refusedRemovalIds: ReadonlySet<string>
  busyAttachmentId: string | null
  // Another write of the project is in flight: retiring waits.
  removeBlocked: boolean
  onRemove: (attachment: Attachment, trigger: HTMLButtonElement) => void
  onRetryCleanup: (attachment: Attachment) => void
  notice: ActionNotice | null
  noticeRef: Ref<HTMLDivElement>
  rowTitleRef: (id: string, element: HTMLElement | null) => void
  announcement: string
}

function retiredLabel(attachment: Attachment): string {
  return attachment.cleanup_pending
    ? 'Retirado; limpieza pendiente'
    : 'Retirado'
}

// T-004-F401/F402 (004/C-24, BR-F16, BR-F17, INV-F9, INV-F14, ui.md §14.6): the files of a project and
// the picker to add one. It renders what it receives: metadata only, no preview, and an explicit action
// to read each file.
export function ProjectAttachments(props: ProjectAttachmentsProps) {
  const {
    state,
    pages,
    headingRef,
    timeZone,
    readOnly,
    selection,
    fileError,
    typeWarning,
    uploadStatus,
    uncertainCause,
    uploadError,
    blockedReason,
    onFileChange,
    onUpload,
    onCancelUpload,
    onRetrySame,
    onChooseAnother,
    onRefresh,
    fileInputRef,
    retrySameRef,
    openingId,
    blocked,
    blockedLinkRef,
    onOpen,
    canSeeRemoved,
    includeRemoved,
    onIncludeRemovedChange,
    retiredLocallyIds,
    refusedRemovalIds,
    busyAttachmentId,
    removeBlocked,
    onRemove,
    onRetryCleanup,
    notice,
    noticeRef,
    rowTitleRef,
    announcement,
  } = props
  const id = useId()
  const headingId = `${id}-heading`
  const helpId = `${id}-help`
  const errorId = `${id}-error`
  const reasonId = `${id}-reason`
  const removedId = `${id}-removed`
  const uncertainId = `${id}-uncertain`
  const loading = state.status === 'loading'
  const sending = uploadStatus === 'sending'
  const uncertain = uploadStatus === 'uncertain'
  const {
    firstNewRef,
    firstNewId,
    buttonRef,
    retryRef,
    hasMore,
    pending: morePending,
    error: moreError,
    onMore,
    onRetry: onRetryMore,
  } = pages
  const shownError = fileError ?? typeWarning
  const describedBy = [helpId, shownError ? errorId : null]
    .filter(Boolean)
    .join(' ')
  return (
    <section
      {...(loading
        ? { 'aria-label': 'Cargando archivos', 'aria-busy': true }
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
        Archivos
      </h2>
      <LiveRegion>{announcement}</LiveRegion>
      {!readOnly && (
        <div className="min-w-0 space-y-3">
          <div className="flex flex-wrap items-center gap-3">
            <label
              className={cn(
                buttonVariants({ variant: 'outline' }),
                'min-h-11 cursor-pointer has-[:disabled]:pointer-events-none has-[:disabled]:opacity-50 has-[:focus-visible]:ring-[3px] has-[:focus-visible]:ring-ring/50',
              )}
            >
              Elegir archivo
              <input
                ref={fileInputRef}
                type="file"
                accept={attachmentAccept}
                className="sr-only"
                disabled={sending || uncertain}
                aria-describedby={describedBy}
                aria-invalid={fileError ? true : undefined}
                onChange={(event) => {
                  const file = event.currentTarget.files?.[0] ?? null
                  // Clearing lets the same file be chosen again.
                  event.currentTarget.value = ''
                  if (file) onFileChange(file)
                }}
              />
            </label>
            {selection && (
              <p className="min-w-0 [overflow-wrap:anywhere]">
                {selection.name} · {formatAttachmentSize(selection.size)}
              </p>
            )}
          </div>
          <p id={helpId} className="text-sm text-muted-foreground">
            {attachmentsHelp}
          </p>
          {shownError && (
            <p
              id={errorId}
              className={cn(
                'text-sm [overflow-wrap:anywhere]',
                fileError ? 'text-destructive' : 'text-warning',
              )}
            >
              {shownError}
            </p>
          )}
          {uncertain ? (
            <FormAlert
              id={uncertainId}
              variant="warning"
              title={
                uncertainCause === 'cancelled'
                  ? 'Dejamos de esperar la carga.'
                  : 'No pudimos confirmar si se guardó.'
              }
              description="Puede haberse guardado: actualizá los archivos o reintentá el mismo envío."
              action={{
                label: 'Reintentar el mismo envío',
                onClick: onRetrySame,
              }}
              actionRef={retrySameRef}
              secondaryAction={{
                label: 'Actualizar archivos',
                onClick: onRefresh,
              }}
            />
          ) : (
            <div className="flex flex-wrap items-center gap-3">
              <Button
                type="button"
                className="min-h-11"
                disabled={!selection || fileError !== null}
                aria-disabled={sending || blockedReason !== null || undefined}
                aria-describedby={blockedReason ? reasonId : undefined}
                onClick={onUpload}
              >
                Agregar archivo
              </Button>
              {sending && (
                <Button
                  type="button"
                  variant="outline"
                  className="min-h-11"
                  onClick={onCancelUpload}
                >
                  Cancelar carga
                </Button>
              )}
            </div>
          )}
          {uncertain && (
            <Button
              type="button"
              variant="outline"
              className="min-h-11"
              aria-describedby={uncertainId}
              onClick={onChooseAnother}
            >
              Elegir otro archivo
            </Button>
          )}
          <div role="status" className={sending ? 'text-sm' : 'sr-only'}>
            {sending && (
              <p className="flex items-center gap-2">
                <LoaderCircle
                  aria-hidden="true"
                  className="size-4 animate-spin motion-reduce:animate-none"
                />
                Subiendo archivo…
              </p>
            )}
          </div>
          {blockedReason && !sending && (
            <p id={reasonId} className="text-sm text-muted-foreground">
              {blockedReason}
            </p>
          )}
        </div>
      )}
      {uploadError && (
        <FormAlert
          variant="error"
          title={uploadError.title}
          description={uploadError.description}
          requestId={uploadError.requestId}
        />
      )}
      {canSeeRemoved && (
        <label
          htmlFor={removedId}
          className="flex min-h-11 cursor-pointer items-center gap-3"
        >
          <Checkbox
            id={removedId}
            checked={includeRemoved}
            onCheckedChange={(checked) =>
              onIncludeRemovedChange(checked === true)
            }
          />
          <span>Mostrar retirados</span>
        </label>
      )}
      {notice && (
        <div ref={noticeRef} tabIndex={-1} className="outline-none">
          <FormAlert
            variant={notice.variant}
            title={notice.message.title}
            description={notice.message.description}
            requestId={notice.message.requestId}
          />
        </div>
      )}
      {loading && (
        <div className="space-y-3">
          <Skeleton className="h-16" />
          <Skeleton className="h-16" />
          <Skeleton className="h-16" />
          <span className="sr-only">Cargando archivos</span>
        </div>
      )}
      {state.status === 'error' && (
        <ErrorState message={state.message} onRetry={state.onRetry} />
      )}
      {state.status === 'empty' && <p>Todavía no hay archivos.</p>}
      {state.status === 'success' && (
        <>
          {state.refreshError && (
            <RefreshErrorAlert
              title={state.refreshError.title}
              reading={state.refreshing}
              onRetry={onRefresh}
              headingId={headingId}
            />
          )}
          <ul className="space-y-3">
            {state.value.map((attachment) => {
              const retired = attachment.removed_at !== null
              const actionsHidden = retiredLocallyIds.has(attachment.id)
              const busy = busyAttachmentId === attachment.id || removeBlocked
              const opening = openingId === attachment.id
              const isPdf = attachment.content_type === 'application/pdf'
              const verb = isPdf ? 'Descargar' : 'Abrir'
              const dimensions = formatAttachmentDimensions(
                attachment.width,
                attachment.height,
              )
              return (
                <li
                  key={attachment.id}
                  className="min-w-0 space-y-2 rounded-lg border bg-card p-3 [overflow-wrap:anywhere]"
                >
                  <p
                    ref={(element) => {
                      rowTitleRef(attachment.id, element)
                      if (attachment.id === firstNewId)
                        setRef(firstNewRef, element)
                    }}
                    tabIndex={-1}
                    className="font-medium outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50"
                  >
                    {attachment.download_name}
                  </p>
                  <p className="text-sm">
                    {[
                      attachmentTypeLabel(attachment.content_type),
                      formatAttachmentSize(attachment.size_bytes),
                      dimensions,
                    ]
                      .filter(Boolean)
                      .join(' · ')}
                  </p>
                  <p className="text-sm text-muted-foreground">
                    {attachment.author.name} ·{' '}
                    {formatDateTime(attachment.created_at, timeZone)}
                  </p>
                  {retired && (
                    <p className="text-sm text-warning">
                      {retiredLabel(attachment)} ·{' '}
                      {formatDateTime(attachment.removed_at!, timeZone)}
                    </p>
                  )}
                  {!actionsHidden && (
                    <div className="flex flex-wrap gap-2">
                      {!retired && (
                        <Button
                          type="button"
                          variant="outline"
                          className="min-h-11"
                          aria-label={`${verb} ${attachment.download_name}`}
                          aria-disabled={opening || undefined}
                          onClick={() => {
                            if (!opening) onOpen(attachment)
                          }}
                        >
                          {opening ? (
                            <>
                              <LoaderCircle
                                aria-hidden="true"
                                className="size-4 animate-spin motion-reduce:animate-none"
                              />{' '}
                              {isPdf ? 'Descargando…' : 'Abriendo…'}
                            </>
                          ) : (
                            verb
                          )}
                        </Button>
                      )}
                      {!retired &&
                        attachment.can_remove &&
                        !refusedRemovalIds.has(attachment.id) && (
                          <Button
                            type="button"
                            variant="outline"
                            className="min-h-11"
                            aria-label={`Retirar ${attachment.download_name}`}
                            aria-disabled={busy || undefined}
                            onClick={(event) => {
                              if (!busy)
                                onRemove(attachment, event.currentTarget)
                            }}
                          >
                            Retirar
                          </Button>
                        )}
                      {retired && attachment.cleanup_pending && (
                        <Button
                          type="button"
                          variant="outline"
                          className="min-h-11"
                          aria-label={`Reintentar limpieza ${attachment.download_name}`}
                          aria-disabled={busy || undefined}
                          onClick={() => {
                            if (!busy) onRetryCleanup(attachment)
                          }}
                        >
                          Reintentar limpieza
                        </Button>
                      )}
                    </div>
                  )}
                  {!retired && blocked?.attachmentId === attachment.id && (
                    <div className="flex flex-wrap items-center gap-2">
                      <p id={`${id}-blocked`} className="w-full text-sm">
                        El navegador no abrió una pestaña nueva.
                      </p>
                      <a
                        ref={blockedLinkRef}
                        href={blocked.url}
                        target="_blank"
                        rel="noopener"
                        aria-describedby={`${id}-blocked`}
                        className="inline-flex min-h-11 items-center rounded-md border px-4 text-primary underline"
                      >
                        Abrir imagen
                      </a>
                      <a
                        href={blocked.url}
                        download={blocked.downloadName}
                        className="inline-flex min-h-11 items-center rounded-md border px-4 text-primary underline"
                      >
                        Descargar
                      </a>
                    </div>
                  )}
                </li>
              )
            })}
          </ul>
          {moreError && (
            <FormAlert
              variant="error"
              title={moreError.title}
              action={{ label: 'Reintentar', onClick: onRetryMore }}
              actionRef={retryRef}
            />
          )}
          {hasMore && !moreError && (
            <Button
              ref={buttonRef}
              type="button"
              aria-disabled={morePending || undefined}
              className="min-h-11"
              onClick={onMore}
            >
              {morePending ? (
                <>
                  <LoaderCircle
                    aria-hidden="true"
                    className="size-4 animate-spin motion-reduce:animate-none"
                  />{' '}
                  Cargando más…
                </>
              ) : (
                'Ver más resultados'
              )}
            </Button>
          )}
        </>
      )}
    </section>
  )
}
