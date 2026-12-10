import { useId, type ReactNode, type Ref } from 'react'
import { LoaderCircle } from 'lucide-react'
import { ErrorState } from '@/components/ErrorState'
import { FormAlert } from '@/components/FormAlert'
import { LiveRegion } from '@/components/LiveRegion'
import type { PageActions, ReadState } from '@/components/listState'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'

export interface HistoryRow {
  id: string
  summary: string
  detail: string | null
  meta: string
}

// T-004-F203 (004/C-22, DD-F15, INV-F9): one history, newest first, with its own states and paging.
// It renders what it receives; the snapshots (names, types) were already worded by the container.
export function ProjectHistoryList({
  title,
  loadingLabel,
  emptyText,
  headingRef,
  state,
  pages,
}: {
  title: string
  loadingLabel: string
  emptyText: string
  headingRef: Ref<HTMLHeadingElement>
  state: ReadState<readonly HistoryRow[]>
  pages: PageActions
}) {
  const headingId = useId()
  const loading = state.status === 'loading'
  const {
    buttonRef,
    retryRef,
    firstNewRef,
    firstNewId,
    hasMore,
    pending,
    error,
    announcement,
    onMore,
    onRetry,
  } = pages
  const heading: ReactNode = (
    <h2
      id={headingId}
      ref={headingRef}
      tabIndex={-1}
      className="text-lg font-semibold"
    >
      {title}
    </h2>
  )
  return (
    <section
      {...(loading
        ? { 'aria-label': loadingLabel, 'aria-busy': true }
        : {
            'aria-labelledby': headingId,
            'aria-busy':
              (state.status === 'success' && state.refreshing) || undefined,
          })}
      className="min-w-0 space-y-3"
    >
      {heading}
      <LiveRegion>{announcement}</LiveRegion>
      {loading && (
        <div className="space-y-3">
          <Skeleton className="h-16" />
          <Skeleton className="h-16" />
          <span className="sr-only">{loadingLabel}</span>
        </div>
      )}
      {state.status === 'error' && (
        <ErrorState message={state.message} onRetry={state.onRetry} />
      )}
      {state.status === 'empty' && <p>{emptyText}</p>}
      {state.status === 'success' && (
        <>
          {state.refreshError && (
            <FormAlert variant="warning" title={state.refreshError.title} />
          )}
          <ul className="space-y-3">
            {state.value.map((row) => (
              <li
                key={row.id}
                className="min-w-0 space-y-1 rounded-lg border bg-card p-3 [overflow-wrap:anywhere]"
              >
                <p
                  ref={
                    row.id === firstNewId
                      ? (firstNewRef as Ref<HTMLParagraphElement>)
                      : undefined
                  }
                  tabIndex={row.id === firstNewId ? -1 : undefined}
                  className="font-medium"
                >
                  {row.summary}
                </p>
                {row.detail && (
                  <p className="whitespace-pre-wrap">{row.detail}</p>
                )}
                <p className="text-sm text-muted-foreground">{row.meta}</p>
              </li>
            ))}
          </ul>
          {error && (
            <FormAlert
              variant="error"
              title={error.title}
              action={{ label: 'Reintentar', onClick: onRetry }}
              actionRef={retryRef}
            />
          )}
          {hasMore && !error && (
            <Button
              ref={buttonRef}
              type="button"
              aria-disabled={pending || undefined}
              className="min-h-11"
              onClick={onMore}
            >
              {pending ? (
                <>
                  <LoaderCircle
                    aria-hidden="true"
                    className="size-4 animate-spin"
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
