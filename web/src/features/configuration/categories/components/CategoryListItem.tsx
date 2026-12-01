import { useImperativeHandle, useRef } from 'react'
import { MoreHorizontal } from 'lucide-react'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import type { Category } from '@/api/types'
import { categoryTypeLabels } from '../labels'
import { categoryActions, type CategoryAction } from '../rules'

export interface CategoryListItemProps {
  category: Category
  canManage: boolean
  // The operation pending in THIS row (BR-F12).
  pending: CategoryAction | null
  onAction: (action: CategoryAction, trigger: HTMLButtonElement) => void
  // The parent keeps the trigger by id to give the focus back (INV-F6, INV-F13).
  triggerRef?: React.Ref<HTMLButtonElement>
}

const actionLabels: Record<CategoryAction, string> = {
  rename: 'Renombrar',
  archive: 'Archivar',
  restore: 'Restaurar',
}
const pendingText: Record<CategoryAction, string> = {
  rename: 'Guardando…',
  archive: 'Archivando…',
  restore: 'Restaurando…',
}

// T-002-F302 (002/§14.3, BR-F6, BR-F12, INV-F7): one category. Presentation only.
export function CategoryListItem({
  category,
  canManage,
  pending,
  onAction,
  triggerRef,
}: CategoryListItemProps) {
  const ownRef = useRef<HTMLButtonElement>(null)
  useImperativeHandle(triggerRef, () => ownRef.current as HTMLButtonElement)
  const details = [
    category.archived
      ? `${categoryTypeLabels[category.type].one} · Archivada`
      : category.system
        ? 'Del sistema'
        : null,
    pending ? pendingText[pending] : null,
  ]
    .filter(Boolean)
    .join(' · ')
  return (
    <li className="rounded-lg border bg-card p-4">
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0 space-y-1 [overflow-wrap:anywhere]">
          <p className="font-semibold">{category.name}</p>
          {details && (
            <p className="text-sm text-muted-foreground">{details}</p>
          )}
        </div>
        {canManage && (
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              {/* Never disabled: the focus waits here for the answer (INV-F13). */}
              <Button
                ref={ownRef}
                type="button"
                variant="ghost"
                size="icon"
                aria-label={`Acciones para ${category.name}`}
              >
                <MoreHorizontal aria-hidden="true" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              {categoryActions(category).map((action) => (
                <DropdownMenuItem
                  key={action}
                  disabled={pending !== null}
                  onSelect={() => {
                    if (ownRef.current) onAction(action, ownRef.current)
                  }}
                >
                  {actionLabels[action]}
                </DropdownMenuItem>
              ))}
            </DropdownMenuContent>
          </DropdownMenu>
        )}
      </div>
    </li>
  )
}
