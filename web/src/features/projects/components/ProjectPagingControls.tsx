import { LoaderCircle } from 'lucide-react'
import { FormAlert } from '@/components/FormAlert'
import type { PageActions } from '@/components/listState'
import { Button } from '@/components/ui/button'

// T-004-F203/F301 (004/INV-F9): the end of a paged list of the record: the failure of "Ver más" with its
// retry, or the button itself. The focus hand-off is the one of useListPaging; this only renders it.
export function ProjectPagingControls({ pages }: { pages: PageActions }) {
  const { buttonRef, retryRef, hasMore, pending, error, onMore, onRetry } =
    pages
  return (
    <>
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
  )
}
