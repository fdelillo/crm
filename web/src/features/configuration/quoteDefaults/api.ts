import {
  queryOptions,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query'
import { api } from '@/api/client'
import { unwrap, type ApiError } from '@/api/errors'
import { queryKeys } from '@/api/queryKeys'
import type { QuoteDefaults } from '@/api/types'

// T-002-F502 (002/FR-007, ui.md §11, §16.4): validity and terms proposed when a quote is created.
const quoteDefaultsQuery = queryOptions<QuoteDefaults, ApiError>({
  queryKey: queryKeys.settings.quoteDefaults,
  queryFn: async ({ signal }) =>
    unwrap(await api.GET('/settings/quote-defaults', { signal })),
})

export function useQuoteDefaults() {
  return useQuery(quoteDefaultsQuery)
}

// A read that left before the PUT and answers after it would bring the old values back.
export function useReplaceQuoteDefaults() {
  const client = useQueryClient()
  return useMutation<QuoteDefaults, ApiError, QuoteDefaults>({
    mutationFn: async (body) =>
      unwrap(await api.PUT('/settings/quote-defaults', { body })),
    onSuccess: async (saved) => {
      await client.cancelQueries({
        queryKey: queryKeys.settings.quoteDefaults,
        exact: true,
      })
      client.setQueryData(queryKeys.settings.quoteDefaults, saved)
    },
  })
}
