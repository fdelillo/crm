import { useSyncExternalStore } from 'react'
import {
  useQueryClient,
  type QueryClient,
  type QueryKey,
} from '@tanstack/react-query'

/**
 * 002/DD-F15, DD-F16, DD-F17, INV-F12, INV-F13: a list is unconfirmed while its query (exact key) has data and
 * `state.isInvalidated` is true: invalidated, or its last read failed, without a read that ended well
 * since. The only definition of the condition: stages, categories and the catalog use it. Not `isStale` (true after
 * 30 s with nothing wrong) and not `isRefetchError` (it does not see an invalidation that did not read).
 */
export function isListUnconfirmed(
  client: QueryClient,
  queryKey: QueryKey,
): boolean {
  const state = client.getQueryState(queryKey)
  return state?.data !== undefined && state.isInvalidated
}

/** The same condition, reactive: it subscribes to the QueryCache, where the query state lives. */
export function useListUnconfirmed(queryKey: QueryKey): boolean {
  const client = useQueryClient()
  return useSyncExternalStore(
    (notify) => client.getQueryCache().subscribe(notify),
    () => isListUnconfirmed(client, queryKey),
  )
}
