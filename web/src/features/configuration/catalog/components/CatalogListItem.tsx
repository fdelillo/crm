import { Link } from 'react-router'
import type { CatalogItem } from '@/api/types'
import { Button } from '@/components/ui/button'
import { describeCatalogPrice } from '../labels'

export interface CatalogListItemProps {
  item: CatalogItem
  // The name is a link to /settings/catalog/{id} and the description is not shown (BR-F1).
  canManage: boolean
  // "Restaurando…" and aria-disabled, never `disabled`: the button keeps the focus (INV-F13, DD-F17).
  // An activation meanwhile does not call onRestore.
  restorePending?: boolean
  // Only on archived items.
  onRestore?: (trigger: HTMLButtonElement) => void
  // The parent keeps the button by id to move the focus after restoring (INV-F6, INV-F13).
  restoreRef?: React.Ref<HTMLButtonElement>
}

// T-002-F402 (002/§14.4, §16.3, BR-F1, BR-F12, INV-F13, DD-F17): one catalog item. Presentation only.
export function CatalogListItem({
  item,
  canManage,
  restorePending = false,
  onRestore,
  restoreRef,
}: CatalogListItemProps) {
  const restoreText = restorePending ? 'Restaurando…' : 'Restaurar'
  return (
    <li className="rounded-lg border bg-card p-4">
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0 space-y-1 [overflow-wrap:anywhere]">
          {canManage ? (
            <Link
              className="inline-flex min-h-11 items-center font-semibold text-primary underline"
              to={`/settings/catalog/${item.id}`}
            >
              {item.name}
            </Link>
          ) : (
            <p className="font-semibold">{item.name}</p>
          )}
          <p className="text-sm text-muted-foreground">
            {describeCatalogPrice(item)}
          </p>
          {!canManage && item.description && (
            <p className="text-sm whitespace-pre-line">{item.description}</p>
          )}
        </div>
        {canManage && onRestore && (
          <Button
            ref={restoreRef}
            type="button"
            variant="outline"
            className="h-11"
            aria-label={`${restoreText} ${item.name}`}
            aria-disabled={restorePending || undefined}
            onClick={(event) => {
              if (!restorePending) onRestore(event.currentTarget)
            }}
          >
            {restoreText}
          </Button>
        )}
      </div>
    </li>
  )
}
