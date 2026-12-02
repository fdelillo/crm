import { useLayoutEffect, useRef, useState } from 'react'
import { useQueryClient, type QueryKey } from '@tanstack/react-query'
import { focusTargetAfterRemoval } from '@/lib/removalFocus'

// T-002-F402 (002/§14.3 steps 2 to 5, §14.4, §16.4, INV-F6, INV-F13, DD-F16, DD-F17): where the focus
// goes once a list that a read confirmed is on screen. Extracted from CategoriesPage; S-14 and S-15 use it.
export interface PendingFocusRequest<T> {
  /** The row of the action. */
  id: string
  /** Step 1: the ids of its section in the list on screen when the action was sent ([] when renaming). */
  order: readonly string[]
  /** Renaming (S-14): the destination is the same row, by id. */
  sameRow: boolean
  /** The ids of that section in a new list (step 5). */
  sectionIds: (list: T) => readonly string[]
  /** With no neighbour left: "+ Agregar" of its type (S-14), "+ Nuevo ítem" (S-15); else the <h1>. */
  fallback: () => HTMLElement | null
}

interface Registered<T> {
  request: PendingFocusRequest<T>
  // Set when the write answered well. Until then it is only the intention of the last action, so that
  // an older destination cannot take the list that this one's read brings.
  armed: boolean
}

export function usePendingFocus<T>({
  queryKey,
  list,
  unconfirmed,
  rowControl,
}: {
  /** Only to compare the list that was painted with the one in the cache. */
  queryKey: QueryKey
  list: T | undefined
  /** `useListUnconfirmed(queryKey)`, read once by the screen. */
  unconfirmed: boolean
  /** The [⋮] in S-14, "Restaurar" in S-15. */
  rowControl: (id: string) => HTMLElement | undefined
}) {
  const client = useQueryClient()
  // One only: the last action replaces the previous one (§14.3 step 2).
  const pending = useRef<Registered<T> | null>(null)
  // Bumped when a destination is armed: the effect looks at it with the list on screen.
  const [armedCount, setArmedCount] = useState(0)
  const control = useRef(rowControl)
  // Layout effects run in order: this one is up to date when the next one looks for the control.
  useLayoutEffect(() => {
    control.current = rowControl
  })

  // Steps 3 to 5, after painting: the first list that a read confirmed since the destination was
  // registered. The list that was painted must be the one in the cache, so a render that still shows
  // the previous one (the observer notifies a moment after the cache changes) waits for the next.
  useLayoutEffect(() => {
    const current = pending.current
    if (!current?.armed || list === undefined || unconfirmed) return
    if (client.getQueryData(queryKey) !== list) return
    pending.current = null
    const { request } = current
    const own = control.current(request.id)
    const active = document.activeElement
    // The person chose another control: it is not taken from them.
    if (active && active !== document.body && active !== own) return
    const stillThere = request.sectionIds(list).includes(request.id)
    const targetId =
      request.sameRow || stillThere
        ? request.id
        : focusTargetAfterRemoval(
            request.order,
            request.id,
            request.sectionIds(list),
          )
    const target = targetId ? control.current(targetId) : request.fallback()
    target?.focus()
  }, [list, unconfirmed, armedCount, client, queryKey])

  // Step 2: the last action replaces the previous destination as soon as it is sent; it counts when
  // the write answers well, and a write that fails leaves none (the focus stays on the row's control).
  return async function withFocusAfter<R>(
    request: PendingFocusRequest<T>,
    run: () => Promise<R>,
  ): Promise<R> {
    const mine: Registered<T> = { request, armed: false }
    pending.current = mine
    try {
      const result = await run()
      mine.armed = true
      setArmedCount((count) => count + 1)
      return result
    } catch (error) {
      if (pending.current === mine) pending.current = null
      throw error
    }
  }
}
