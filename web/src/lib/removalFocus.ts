// T-002-F101 (002/INV-F6), T-002-F302 (INV-F13): the row that receives focus when `removedId`
// disappears: the next one, else the previous one, else null. With `remainingIds` only the rows that
// are still there count (a row of an old list may be gone from the new one).
export function focusTargetAfterRemoval(
  orderedIds: readonly string[],
  removedId: string,
  remainingIds?: readonly string[],
): string | null {
  const index = orderedIds.indexOf(removedId)
  if (index === -1) return null
  const present = (id: string) => !remainingIds || remainingIds.includes(id)
  return (
    orderedIds.slice(index + 1).find(present) ??
    orderedIds.slice(0, index).reverse().find(present) ??
    null
  )
}
