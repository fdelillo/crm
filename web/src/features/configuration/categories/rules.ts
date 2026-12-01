import type { Category, CategoryType } from '@/api/types'

export type CategoryAction = 'rename' | 'archive' | 'restore'

export function categorySections(_categories: readonly Category[]) {
  return { income: [] as Category[], expense: [] as Category[], archived: [] as Category[] }
}
export function isDuplicateActiveName(
  _categories: readonly Category[],
  _name: string,
  _type: CategoryType,
  _exceptId?: string,
): boolean {
  return false
}
export function categoryActions(_category: Category): CategoryAction[] {
  return []
}
