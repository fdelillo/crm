import type { FieldError } from '@/api/types'
import { messageForError, type UserMessage } from '@/api/errorMessages'
import { isApiError } from '@/api/errors'
import type { CatalogItem } from '@/api/types'
import { catalogItemFields } from './schemas'

// T-002-F402 (002/§14.4, §13.1, DD-F7): pure rules of the catalog screens.
export interface CatalogSections {
  active: CatalogItem[]
  archived: CatalogItem[]
}

/** DD-F7: the one list with archived ones is split here. Each section keeps the server order. */
export function catalogSections(
  items: readonly CatalogItem[],
): CatalogSections {
  return {
    active: items.filter((item) => !item.archived),
    archived: items.filter((item) => item.archived),
  }
}

/** What to show for a failed write of an item (§13.1, §13.3). */
export type SaveFailure =
  // 401 and 403 are handled by the session layer (INV-F8): it refreshes /me and the screen follows.
  | { kind: 'ignore' }
  // 404: the item is gone.
  | { kind: 'gone' }
  | {
      kind: 'show'
      // The 422 that name a field of the form; the form shows them there.
      fieldErrors: FieldError[]
      // Everything else (a 422 on an unknown field included): the message above the button.
      general: UserMessage | null
    }

export function saveFailure(error: unknown): SaveFailure {
  if (isApiError(error)) {
    if (error.code === 'unauthenticated' || error.code === 'forbidden')
      return { kind: 'ignore' }
    if (error.code === 'not_found') return { kind: 'gone' }
    if (error.code === 'validation_failed' && error.fieldErrors.length > 0) {
      const known = error.fieldErrors.filter((item) =>
        (catalogItemFields as readonly string[]).includes(item.field),
      )
      return {
        kind: 'show',
        fieldErrors: known,
        general:
          known.length < error.fieldErrors.length
            ? messageForError(error, 'catalogItem')
            : null,
      }
    }
  }
  return {
    kind: 'show',
    fieldErrors: [],
    general: messageForError(error, 'catalogItem'),
  }
}
