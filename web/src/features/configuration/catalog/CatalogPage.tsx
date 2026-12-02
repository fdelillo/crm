import { useRef } from 'react'
import { Link } from 'react-router'
import { toast } from 'sonner'
import { messageForError } from '@/api/errorMessages'
import { useListUnconfirmed } from '@/api/listConfirmation'
import { queryKeys } from '@/api/queryKeys'
import type { CatalogItem } from '@/api/types'
import { ArchivedSection } from '@/components/ArchivedSection'
import { EmptyState } from '@/components/EmptyState'
import { ErrorState } from '@/components/ErrorState'
import { PageHeader } from '@/components/PageHeader'
import { ReadOnlyNotice } from '@/components/ReadOnlyNotice'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useCan, useSession } from '@/features/auth/session'
import { useDocumentTitle } from '@/lib/useDocumentTitle'
import { usePendingFocus } from '../usePendingFocus'
import { useRowPending } from '../useRowPending'
import { useCatalogItems, useRestoreCatalogItem } from './api'
import { CatalogListItem } from './components/CatalogListItem'
import { catalogSections } from './rules'
import { toastCatalogError } from './toastError'

const title = 'Catálogo'

// T-002-F402 (Historia 4, 002/§14.4, BR-F1, BR-F8, BR-F12, INV-F6, INV-F13, DD-F7, DD-F17, RF-12):
// S-15, the catalog of the company. Everyone reads; whoever has settings.manage also changes (BR-F1).
// The server decides; hiding the controls is only UX.
export function CatalogPage() {
  const { data: session } = useSession()
  const canManage = useCan('settings.manage')
  const query = useCatalogItems()
  const items = query.data
  // DD-F17: the one reading of the condition. With it the screen decides nothing from the list.
  const unconfirmed = useListUnconfirmed(queryKeys.settings.catalogItems)
  const restore = useRestoreCatalogItem()
  const { rowPending, withRowPending } = useRowPending<'restore'>()
  useDocumentTitle(session ? `${title} · ${session.tenant.name}` : title)

  const titleRef = useRef<HTMLHeadingElement | null>(null)
  const newItemLink = useRef<HTMLAnchorElement | null>(null)
  const emptyState = useRef<HTMLDivElement | null>(null)
  const restoreButtons = useRef(new Map<string, HTMLButtonElement>())

  const restoreRefFor = (id: string) => (element: HTMLButtonElement | null) => {
    if (element) restoreButtons.current.set(id, element)
    else restoreButtons.current.delete(id)
  }

  // §14.3 steps 2 to 5 (INV-F6, INV-F13): the destination waits for a list that a read confirmed.
  const withFocusAfter = usePendingFocus<CatalogItem[]>({
    queryKey: queryKeys.settings.catalogItems,
    list: items,
    unconfirmed,
    rowControl: (id) => restoreButtons.current.get(id),
  })

  const sections = items ? catalogSections(items) : null

  function fallbackFocus() {
    return (
      newItemLink.current ??
      emptyState.current?.querySelector<HTMLElement>('a') ??
      titleRef.current
    )
  }

  async function restoreItem(item: CatalogItem) {
    if (!sections || rowPending[item.id]) return
    // §14.4 step 1: Archivados, in the list that is on screen now.
    const order = sections.archived.map((archived) => archived.id)
    try {
      await withFocusAfter(
        {
          id: item.id,
          order,
          sameRow: false,
          sectionIds: (list) =>
            catalogSections(list).archived.map((archived) => archived.id),
          // §14.4: with no neighbour left, "+ Nuevo ítem" (or the one of the empty state); else the <h1>.
          fallback: fallbackFocus,
        },
        () =>
          withRowPending(item.id, 'restore', () =>
            restore.mutateAsync({ id: item.id }),
          ),
      )
      toast(`Restauraste «${item.name}».`)
    } catch (error) {
      toastCatalogError(error)
    }
  }

  const activeCards = (rows: CatalogItem[]) => (
    <ul className="space-y-3">
      {rows.map((item) => (
        <CatalogListItem key={item.id} item={item} canManage={canManage} />
      ))}
    </ul>
  )

  const archivedCards = (rows: CatalogItem[]) => (
    <ul className="space-y-3">
      {rows.map((item) => (
        <CatalogListItem
          key={item.id}
          item={item}
          canManage={canManage}
          restorePending={rowPending[item.id] === 'restore'}
          onRestore={() => void restoreItem(item)}
          restoreRef={restoreRefFor(item.id)}
        />
      ))}
    </ul>
  )

  return (
    <>
      <PageHeader
        title={title}
        back={{ to: '/settings', label: '← Ajustes' }}
        description="Productos y servicios que usás en tus cotizaciones. El precio es de referencia: cambiarlo no toca las cotizaciones ya hechas."
        titleRef={titleRef}
      />
      {!canManage && (
        <div className="mb-4">
          <ReadOnlyNotice text="Solo un administrador puede cambiar el catálogo." />
        </div>
      )}
      {sections === null ? (
        query.isError ? (
          <ErrorState
            message={{
              ...messageForError(query.error, 'catalogItem'),
              title: 'No pudimos cargar el catálogo.',
            }}
            onRetry={() => void query.refetch()}
            retrying={query.isFetching}
          />
        ) : (
          <section
            aria-label="Cargando el catálogo"
            aria-busy="true"
            className="space-y-3"
          >
            {[0, 1, 2].map((item) => (
              <Skeleton key={item} aria-hidden="true" className="h-20 w-full" />
            ))}
          </section>
        )
      ) : (
        <div className="space-y-6">
          {canManage && sections.active.length > 0 && (
            <Button asChild className="h-11">
              <Link ref={newItemLink} to="/settings/catalog/new">
                + Nuevo ítem
              </Link>
            </Button>
          )}
          {sections.active.length === 0 ? (
            <div ref={emptyState}>
              <EmptyState
                title="Todavía no hay ítems en el catálogo."
                description="Cargá los productos y servicios que más vendés para usarlos en tus cotizaciones."
                action={
                  canManage
                    ? { label: 'Nuevo ítem', to: '/settings/catalog/new' }
                    : undefined
                }
              />
            </div>
          ) : (
            activeCards(sections.active)
          )}
          <ArchivedSection
            label="Ver archivados"
            count={sections.archived.length}
          >
            {archivedCards(sections.archived)}
          </ArchivedSection>
        </div>
      )}
    </>
  )
}
