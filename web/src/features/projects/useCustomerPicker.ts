import { useEffect, useMemo, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { flattenParties, useParties } from '@/api/parties'
import { messageForError } from '@/api/errorMessages'
import type { PartyListFilters, PartySummary } from '@/api/types'
import type { CustomerOption } from '@/components/CustomerPicker'
import type { PageActions, ReadState } from '@/components/listState'
import { useDebouncedValue } from '@/lib/useDebouncedValue'
import { useHistoryStateValue } from '@/lib/useHistoryStateValue'
import { useListPaging } from '@/lib/useListPaging'
import { queryKeys } from '@/api/queryKeys'

function contactHint(party: PartySummary): string | undefined {
  return party.primary_phone?.number ?? party.email ?? undefined
}

export interface CustomerPickerController {
  search: string
  onSearchChange: (value: string) => void
  onSearchBlur: () => void
  state: ReadState<readonly CustomerOption[]>
  pages: PageActions
  onRefresh: () => void
}

// The third-party search contract accepts at most 100 code points (003 `q`, ui.md §14.2).
const MAX_SEARCH = 100

// T-004-F102 (004/C-17, §6.1, DD-F6): the picker reads active customers through the shared party
// query; its settled term lives in history state, never in the URL.
export function useCustomerPicker(): CustomerPickerController {
  const client = useQueryClient()
  const [historySearch, setHistorySearch] = useHistoryStateValue(
    'customerPickerSearch',
    '',
  )
  const [search, setSearch] = useState(historySearch)
  const { value: debounced, flush } = useDebouncedValue(search, 300)
  const settled = debounced.trim()
  useEffect(() => {
    if (debounced === search && debounced !== historySearch)
      setHistorySearch(debounced)
  }, [debounced, historySearch, search, setHistorySearch])
  const filters = useMemo<PartyListFilters>(
    () => ({ q: settled, role: 'customer', includeArchived: false }),
    [settled],
  )
  const query = useParties(filters)
  const parties = useMemo(
    () => flattenParties(query.data?.pages),
    [query.data?.pages],
  )
  const options = useMemo<CustomerOption[]>(
    () =>
      parties.map((party) => {
        const hint = contactHint(party)
        return {
          id: party.id,
          name: party.name,
          ...(hint ? { contactHint: hint } : {}),
        }
      }),
    [parties],
  )
  const pages = useListPaging({
    query,
    items: parties,
    settledKey: settled,
    moreError: query.isFetchNextPageError
      ? { title: 'No pudimos cargar más resultados.', retryable: true }
      : null,
  })
  // A previous term's answer is still shown while the new one is pending: it must not be chosen.
  const stale =
    search.trim() !== settled || (query.isFetching && query.isPlaceholderData)
  let state: ReadState<readonly CustomerOption[]>
  if (query.isPending) state = { status: 'loading' }
  else if (query.isError && !query.data)
    state = {
      status: 'error',
      message: messageForError(query.error, 'generic'),
      onRetry: () => void query.refetch(),
    }
  else if (options.length === 0 && !stale && query.isSuccess)
    state = { status: 'empty' }
  else
    state = {
      status: 'success',
      value: options,
      refreshing: stale,
      ...(query.isRefetchError
        ? {
            refreshError: {
              title: 'No pudimos actualizar esta información.',
              retryable: true,
            },
          }
        : {}),
    }
  return {
    search,
    onSearchChange: (value: string) =>
      setSearch(Array.from(value).slice(0, MAX_SEARCH).join('')),
    onSearchBlur: () => {
      flush()
      if (search !== historySearch)
        setHistorySearch(search, { flushSync: true })
    },
    state,
    pages,
    onRefresh: () =>
      void client.invalidateQueries({
        queryKey: queryKeys.parties.list(filters),
        exact: true,
      }),
  }
}
