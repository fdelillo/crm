import { useCallback, type Ref, type RefObject } from 'react'
import { messageForError } from '@/api/errorMessages'
import { setRef } from '@/lib/setRef'
import type { ReadState } from '@/components/listState'

export interface ListQuery {
  isPending: boolean
  isError: boolean
  isSuccess: boolean
  isFetching: boolean
  isFetchNextPageError: boolean
  isRefetchError: boolean
  error: unknown
  refetch: () => unknown
}

// T-004-F203/F301 (004/ui.md §14.3, §14.5): what a project list says about its own reading, the same for
// every list of the record. Empty is decided only after a successful read.
export function listReadState<T>(
  query: ListQuery,
  rows: readonly T[],
): ReadState<readonly T[]> {
  const unavailable = {
    ...messageForError(query.error, 'project'),
    title: 'No pudimos cargar esta información.',
  }
  if (query.isPending) return { status: 'loading' }
  if (query.isError && rows.length === 0 && !query.isFetchNextPageError)
    return {
      status: 'error',
      message: unavailable,
      onRetry: () => void query.refetch(),
    }
  if (rows.length === 0 && !query.isFetchNextPageError)
    return { status: 'empty' }
  return {
    status: 'success',
    value: rows,
    refreshing: query.isFetching,
    ...(query.isRefetchError
      ? {
          refreshError: {
            title: 'No pudimos actualizar esta información.',
            retryable: true,
          },
        }
      : {}),
  }
}

// The heading is the focus target of the section choice and of the paging hand-off: one element, two refs.
export function useJoinedHeading(
  outer: RefObject<HTMLHeadingElement | null>,
  inner: Ref<HTMLHeadingElement>,
) {
  return useCallback(
    (node: HTMLHeadingElement | null) => {
      setRef(outer, node)
      setRef(inner, node)
    },
    [outer, inner],
  )
}

export const moreError = (failed: boolean) =>
  failed
    ? { title: 'No pudimos cargar más resultados.', retryable: true }
    : null
