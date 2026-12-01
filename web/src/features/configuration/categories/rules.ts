import type { Category, CategoryType } from '@/api/types'
import { trimSpace } from '@/lib/trimSpace'

// T-002-F301 (002/BR-F6, BR-F7, INV-F7, DD-F7): pure rules of the categories screen.
export type CategoryAction = 'rename' | 'archive' | 'restore'

export interface CategorySections {
  income: Category[]
  expense: Category[]
  archived: Category[]
}

/** DD-F7: the one list with archived ones is split here. Each section keeps the server order. */
export function categorySections(
  categories: readonly Category[],
): CategorySections {
  const sections: CategorySections = { income: [], expense: [], archived: [] }
  for (const category of categories) {
    if (category.archived) sections.archived.push(category)
    else sections[category.type].push(category)
  }
  return sections
}

// The server's uniqueness is the index categories_active_name_key: (tenant, type, lower(name))
// where not archived, with the name already trimmed by Go's strings.TrimSpace. PostgreSQL's lower()
// maps each character on its own (simple case mapping, no context, no accent folding). The nearest
// in JS is toLowerCase per code point: alone, Σ gives σ (never the final ς), and İ (U+0130), whose
// full mapping is two code points, is cut to its first, i. Not reproducible without the database's
// locale tables: characters whose lowercase the locale defines differently from Unicode. If the
// client lets a duplicate through, the server answers 409 name_taken and the screen shows it.
function serverLower(text: string): string {
  let result = ''
  for (const char of text) result += [...char.toLowerCase()][0]
  return result
}

/** BR-F7 / ui.md C-04: another active category of the same type has that name. `exceptId` is the one being renamed. */
export function isDuplicateActiveName(
  categories: readonly Category[],
  name: string,
  type: CategoryType,
  exceptId?: string,
): boolean {
  const wanted = serverLower(trimSpace(name))
  return categories.some(
    (category) =>
      !category.archived &&
      category.type === type &&
      category.id !== exceptId &&
      serverLower(category.name) === wanted,
  )
}

/** BR-F6, INV-F7: decides by `system`, never by the value of `system_key`. In menu order. */
export function categoryActions(category: Category): CategoryAction[] {
  if (category.archived) return ['restore', 'rename']
  return category.system ? ['rename'] : ['rename', 'archive']
}
