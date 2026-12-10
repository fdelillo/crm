import { useId, type Ref } from 'react'
import { LoaderCircle } from 'lucide-react'
import { Link } from 'react-router'
import { ErrorState } from '@/components/ErrorState'
import { FormAlert } from '@/components/FormAlert'
import { LiveRegion } from '@/components/LiveRegion'
import type { PageActions, ReadState } from '@/components/listState'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'

// Structural row: what the section shows, already worded. No money, no costs (DD-F16).
export interface ProjectSummaryRow {
  id: string
  href: string
  title: string
  stageText: string
  deliveryText: string
  overdue: boolean
  archivedText: string | null
}

// T-004-F203 (004/S-22, DD-F16, INV-F9): the reduced list of the projects of one customer. It
// receives everything by props and never imports a feature.
export function ProjectSummaryList({
  title,
  loadingLabel,
  emptyText,
  state,
  pages,
  viewAll,
  create,
}: {
  title: string
  loadingLabel: string
  emptyText: string
  state: ReadState<readonly ProjectSummaryRow[]>
  pages: PageActions
  viewAll: { to: string; label: string }
  create: { to: string; label: string } | null
}) {
  const headingId = useId()
  const loading = state.status === 'loading'
  const {
    buttonRef,
    headingRef,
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
  return (
    <section
      {...(loading
        ? { 'aria-label': loadingLabel, 'aria-busy': true }
        : {
            'aria-labelledby': headingId,
            'aria-busy':
              (state.status === 'success' && state.refreshing) || undefined,
          })}
      className="mt-8 min-w-0 space-y-3"
    >
      <h2
        id={headingId}
        ref={headingRef}
        tabIndex={-1}
        className="text-lg font-semibold"
      >
        {title}
      </h2>
      <LiveRegion>{announcement}</LiveRegion>
      <div className="flex flex-wrap gap-3">
        <Link
          to={viewAll.to}
          className="inline-flex min-h-11 items-center text-primary underline"
        >
          {viewAll.label}
        </Link>
        {create && (
          <Link
            to={create.to}
            className="inline-flex min-h-11 items-center text-primary underline"
          >
            {create.label}
          </Link>
        )}
      </div>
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
                <Link
                  to={row.href}
                  ref={
                    row.id === firstNewId
                      ? (firstNewRef as Ref<HTMLAnchorElement>)
                      : undefined
                  }
                  className="inline-flex min-h-11 items-center font-semibold text-primary underline"
                >
                  {row.title}
                </Link>
                <p className="text-sm">
                  {row.stageText}
                  {row.overdue && (
                    <span className="ml-2 font-medium text-destructive">
                      Entrega atrasada
                    </span>
                  )}
                  {row.archivedText && (
                    <span className="ml-2 font-medium text-warning">
                      {row.archivedText}
                    </span>
                  )}
                </p>
                <p className="text-sm text-muted-foreground">
                  {row.deliveryText}
                </p>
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
