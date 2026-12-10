import { useEffect, useRef, useState } from 'react'
import type { PageActions } from '@/components/listState'
import type { UserMessage } from '@/api/errorMessages'

// The part of an infinite query that decides focus and announcements.
export interface PagedQuery {
  isSuccess: boolean
  isFetching: boolean
  isFetchingNextPage: boolean
  isFetchNextPageError: boolean
  isPlaceholderData: boolean
  hasNextPage: boolean
  fetchNextPage: () => Promise<unknown>
  data: unknown
}

function say(label: string | undefined, text: string) {
  return label ? `${label}: ${text}` : text
}

function resultsAnnouncement(count: number, hasMore: boolean) {
  return `${count} cargados.${hasMore ? ' Hay más.' : ''}`
}

function pageAnnouncement(count: number, hasMore: boolean) {
  if (count === 0)
    return hasMore
      ? 'No se agregaron resultados nuevos.'
      : 'No hay más resultados.'
  return `Se agregaron ${count} resultados.`
}

// T-004-F102 (004/INV-F9, ui.md §14.1), moved to lib/ by T-004-F201 so a board column and the
// projects of a customer share it: "Ver más" keeps the focus while more remain; with nothing
// left it hands the focus to the first new row, or to the list heading when no row came in; and it
// never takes the focus from a person who already moved it elsewhere.
export function useListPaging(options: {
  query: PagedQuery
  items: readonly { id: string }[]
  // Identifies the settled combination: a change resets the paging state.
  settledKey: string
  moreError: UserMessage | null
  // Names the list in every announcement ("Presupuesto: 20 cargados."), for a screen with several lists.
  label?: string
}): PageActions {
  const { query, items, settledKey, moreError, label } = options
  const buttonRef = useRef<HTMLButtonElement>(null)
  const headingRef = useRef<HTMLHeadingElement>(null)
  const retryRef = useRef<HTMLButtonElement>(null)
  const firstNewRef = useRef<HTMLElement>(null)
  const handoffPending = useRef(false)
  const requestPending = useRef(false)
  const previousCount = useRef(0)
  const lastKey = useRef(settledKey)
  const [announcement, setAnnouncement] = useState('')
  // What the render needs (which row is the first new one) is state; the refs only coordinate effects.
  const [requested, setRequested] = useState<{
    key: string
    from: number
  } | null>(null)

  useEffect(() => {
    if (lastKey.current !== settledKey) {
      lastKey.current = settledKey
      handoffPending.current = false
      requestPending.current = false
      previousCount.current = 0
    }
  }, [settledKey])

  useEffect(() => {
    if (query.isFetchNextPageError) retryRef.current?.focus()
  }, [query.isFetchNextPageError])

  useEffect(() => {
    if (
      !query.isSuccess ||
      query.isPlaceholderData ||
      query.isFetchingNextPage ||
      query.isFetchNextPageError ||
      query.isFetching
    )
      return
    const hasMore = query.hasNextPage
    if (!handoffPending.current) {
      setAnnouncement(say(label, resultsAnnouncement(items.length, hasMore)))
      return
    }
    const added = items.length - previousCount.current
    const active = document.activeElement
    if (
      active === buttonRef.current ||
      active === retryRef.current ||
      active === document.body
    ) {
      if (!hasMore && added === 0) {
        headingRef.current?.focus()
        setAnnouncement(say(label, pageAnnouncement(0, false)))
      } else if (added > 0 && !hasMore) {
        firstNewRef.current?.focus()
        setAnnouncement(say(label, pageAnnouncement(added, false)))
      } else if (added > 0) {
        buttonRef.current?.focus()
        setAnnouncement(say(label, pageAnnouncement(added, true)))
      } else {
        buttonRef.current?.focus()
        setAnnouncement(say(label, pageAnnouncement(0, true)))
      }
    } else {
      setAnnouncement(say(label, resultsAnnouncement(items.length, hasMore)))
    }
    handoffPending.current = false
  }, [
    query.data,
    query.hasNextPage,
    query.isFetching,
    query.isFetchingNextPage,
    query.isFetchNextPageError,
    query.isPlaceholderData,
    query.isSuccess,
    items,
    label,
  ])

  const onMore = () => {
    if (query.isFetchingNextPage || requestPending.current) return
    previousCount.current = items.length
    setRequested({ key: settledKey, from: items.length })
    handoffPending.current = true
    requestPending.current = true
    void query.fetchNextPage().finally(() => {
      requestPending.current = false
    })
  }
  return {
    hasMore: query.hasNextPage,
    pending: query.isFetchingNextPage,
    error: moreError,
    onMore,
    // Retrying is asking for the same page again: it hands the focus over the same way.
    onRetry: onMore,
    buttonRef,
    headingRef,
    retryRef,
    firstNewId:
      requested && requested.key === settledKey
        ? (items[requested.from]?.id ?? null)
        : null,
    firstNewRef,
    announcement,
  }
}
