import { useEffect, useMemo, useRef, useState } from 'react'
import type { RefObject } from 'react'
import { LoaderCircle } from 'lucide-react'
import { Link, useLocation, useNavigate } from 'react-router'
import type { PartyListFilters, PartyRole, PartySummary } from '@/api/types'
import { useTerminology } from '@/api/labels'
import { isApiError } from '@/api/errors'
import { ErrorState } from '@/components/ErrorState'
import { EmptyState } from '@/components/EmptyState'
import { FormAlert } from '@/components/FormAlert'
import { ForbiddenState } from '@/components/ForbiddenState'
import { LiveRegion } from '@/components/LiveRegion'
import { PageHeader } from '@/components/PageHeader'
import { Skeleton } from '@/components/ui/skeleton'
import { Button } from '@/components/ui/button'
import { useCan, useSession } from '@/features/auth/session'
import { useDebouncedValue } from '@/lib/useDebouncedValue'
import { useHistoryStateValue } from '@/lib/useHistoryStateValue'
import { PartyListItem } from './components/PartyListItem'
import { PartySearchBar } from './components/PartySearchBar'
import { RoleFilter } from './components/RoleFilter'
import { flattenParties, useParties } from './api'
import { partyRoleLabels } from './labels'
import { PARTY_ROLES, usePartyAbilities } from './abilities'
import { partyNewPageLazy } from './routeLazy'

const phoneSearch = /^[0-9+().\- ]+$/u

function prefillFor(term: string): { name: string } | { phone: string } {
  return phoneSearch.test(term) && /\d/u.test(term)
    ? { phone: term }
    : { name: term }
}

function hrefForNewParty(role: PartyRole | null) {
  const selectedRole = role ?? 'customer'
  return `/parties/new?role=${selectedRole}`
}

// T-003-F202 (003/INV-F1, INV-F3, INV-F8, INV-F9, INV-F11): the visible agenda follows its settled filters and search term.
export function PartiesPage() {
  const location = useLocation()
  const navigate = useNavigate()
  const { data: session } = useSession()
  const terminology = useTerminology()
  const canRead = useCan('customers.manage')
  const abilities = usePartyAbilities()
  const [historySearch, setHistorySearch] = useHistoryStateValue(
    'partySearch',
    '',
  )
  const [searchText, setSearchText] = useState(historySearch)
  const { value: debouncedSearch } = useDebouncedValue(searchText, 300)
  const settledSearch = debouncedSearch.trim()
  useEffect(() => {
    if (debouncedSearch === searchText && debouncedSearch !== historySearch)
      setHistorySearch(debouncedSearch)
  }, [debouncedSearch, historySearch, searchText, setHistorySearch])
  const params = new URLSearchParams(location.search)
  const requestedRole = params.get('role') as PartyRole | null
  const requestedRoleIsVisible =
    requestedRole &&
    PARTY_ROLES.includes(requestedRole) &&
    abilities.canSee(requestedRole)
  const role = requestedRoleIsVisible ? requestedRole : null
  const includeArchived = params.get('include_archived') === '1'
  const filters = useMemo<PartyListFilters>(
    () => ({ q: settledSearch, role, includeArchived }),
    [settledSearch, role, includeArchived],
  )
  const query = useParties(filters)
  // T-003-F604 (003/NFR-F4): reuse flattened pages while status and announcement state change.
  const parties = useMemo(
    () => flattenParties(query.data?.pages),
    [query.data?.pages],
  )
  const resultsHeadingRef = useRef<HTMLHeadingElement>(null)
  const loadMoreRef = useRef<HTMLButtonElement>(null)
  const retryMoreRef = useRef<HTMLButtonElement>(null)
  const firstNewPartyLinkRef = useRef<HTMLAnchorElement>(null)
  const pageFocusHandoffPending = useRef(false)
  const pageRequestPending = useRef(false)
  const previousCount = useRef(0)
  const lastFilters = useRef({ search: settledSearch, role, includeArchived })
  const lastSearchText = useRef(searchText)
  const [announcement, setAnnouncement] = useState('')

  useEffect(() => {
    void partyNewPageLazy().catch(() => {})
  }, [])
  const countLabel = useMemo(() => partyRoleLabels(terminology), [terminology])
  const roleName = role ? countLabel[role].plural.toLowerCase() : null
  const addLabel = `+ Nuevo ${role ? countLabel[role].lower : countLabel.customer.lower}`
  const roleFilterOptions = [
    { value: null, label: 'Todos' },
    ...abilities.visibleRoleFilters.map((visibleRole) => ({
      value: visibleRole,
      label: countLabel[visibleRole].plural,
    })),
  ]
  const roleLabels = useMemo(
    () =>
      Object.fromEntries(
        PARTY_ROLES.map((partyRole) => [
          partyRole,
          countLabel[partyRole].singular,
        ]),
      ) as Record<PartyRole, string>,
    [countLabel],
  )
  const firstNewPartyId = pageFocusHandoffPending.current
    ? parties[previousCount.current]?.id
    : undefined

  useEffect(() => {
    if (lastSearchText.current !== searchText) {
      lastSearchText.current = searchText
      pageFocusHandoffPending.current = false
      pageRequestPending.current = false
      previousCount.current = 0
    }
  }, [searchText])

  useEffect(() => {
    if (query.isFetchNextPageError) retryMoreRef.current?.focus()
  }, [query.isFetchNextPageError])

  useEffect(() => {
    const previous = lastFilters.current
    if (
      previous.search !== settledSearch ||
      previous.role !== role ||
      previous.includeArchived !== includeArchived
    ) {
      pageFocusHandoffPending.current = false
      pageRequestPending.current = false
      previousCount.current = 0
      lastFilters.current = { search: settledSearch, role, includeArchived }
    }
  }, [settledSearch, role, includeArchived])

  useEffect(() => {
    if (session && (!requestedRole || !requestedRoleIsVisible)) {
      if (requestedRole) updateUrl(null, includeArchived)
    }
    // The route correction is intentional when a URL contains a role the current user cannot see.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [requestedRole, requestedRoleIsVisible, includeArchived])

  useEffect(() => {
    if (
      !query.isSuccess ||
      query.isPlaceholderData ||
      query.isFetchingNextPage ||
      query.isFetchNextPageError
    )
      return
    const items = parties
    if (query.isFetching) return
    if (pageFocusHandoffPending.current) {
      const newParties = items.slice(previousCount.current)
      const hasMore = query.hasNextPage
      const activeElement = document.activeElement
      if (
        activeElement === loadMoreRef.current ||
        activeElement === document.body
      ) {
        if (!hasMore && newParties.length === 0) {
          resultsHeadingRef.current?.focus()
          setAnnouncement(pageAnnouncement(0, false))
        } else if (newParties.length > 0 && !hasMore) {
          firstNewPartyLinkRef.current?.focus()
          setAnnouncement(pageAnnouncement(newParties.length, false))
        } else if (newParties.length > 0) {
          loadMoreRef.current?.focus()
          setAnnouncement(pageAnnouncement(newParties.length, true))
        } else {
          loadMoreRef.current?.focus()
          setAnnouncement(pageAnnouncement(0, true))
        }
      } else {
        setAnnouncement(
          resultsAnnouncement(items.length, hasMore, settledSearch),
        )
      }
      pageFocusHandoffPending.current = false
    } else {
      const n = items.length
      setAnnouncement(resultsAnnouncement(n, query.hasNextPage, settledSearch))
    }
  }, [
    query.data,
    query.hasNextPage,
    query.isFetching,
    query.isFetchingNextPage,
    query.isFetchNextPageError,
    query.isPlaceholderData,
    query.isSuccess,
    parties,
    settledSearch,
  ])

  function updateUrl(nextRole: PartyRole | null, archived = includeArchived) {
    const next = new URLSearchParams()
    if (nextRole) next.set('role', nextRole)
    if (archived) next.set('include_archived', '1')
    void navigate(
      { pathname: '/parties', search: next.size ? `?${next}` : '' },
      {
        replace: true,
        preventScrollReset: true,
        state: location.state,
      },
    )
  }

  const addHref = hrefForNewParty(role)
  const action = (
    <Button asChild>
      <Link to={addHref}>{addLabel}</Link>
    </Button>
  )

  if (
    !canRead &&
    query.isError &&
    isApiError(query.error) &&
    query.error.code === 'forbidden'
  )
    return <ForbiddenState />

  return (
    <>
      <PageHeader title="Agenda" actions={action} />
      <div className="space-y-6">
        <PartySearchBar
          value={searchText}
          onChange={setSearchText}
          onBlur={() => {
            if (searchText !== debouncedSearch)
              setHistorySearch(searchText, { flushSync: true })
          }}
          searching={
            searchText.trim() !== settledSearch ||
            (query.isFetching && query.isPlaceholderData)
          }
        />
        <RoleFilter
          value={role}
          onChange={(nextRole) => updateUrl(nextRole)}
          includeArchived={includeArchived}
          onIncludeArchivedChange={(include) => updateUrl(role, include)}
          options={roleFilterOptions}
        />
        <LiveRegion>{announcement}</LiveRegion>

        {query.isPending ? (
          <section
            aria-label="Cargando la agenda"
            aria-busy="true"
            className="space-y-3"
          >
            <Skeleton className="h-10 w-48" />
            {Array.from({ length: 5 }, (_, index) => (
              <Skeleton key={index} className="h-24" />
            ))}
            <span className="sr-only">Cargando la agenda</span>
          </section>
        ) : query.isError && !query.isFetchNextPageError ? (
          <ErrorState
            message={{
              title: settledSearch
                ? `No pudimos buscar «${settledSearch}».`
                : 'No pudimos cargar la agenda.',
              retryable: true,
            }}
            onRetry={() => void query.refetch()}
            retrying={query.isRefetching}
          />
        ) : query.isFetchNextPageError ? (
          <>
            <PartyList
              parties={parties}
              roleLabels={roleLabels}
              firstNewPartyLinkRef={firstNewPartyLinkRef}
            />
            <FormAlert
              variant="error"
              title="No pudimos cargar más resultados."
              action={{
                label: 'Reintentar',
                onClick: () => void query.fetchNextPage(),
              }}
              actionRef={retryMoreRef}
            />
          </>
        ) : parties.length === 0 ? (
          settledSearch ? (
            <section className="space-y-3 rounded-lg border bg-card p-6">
              <h2 className="text-lg font-semibold">
                No encontramos «{settledSearch}».
              </h2>
              <p className="text-muted-foreground">
                Probá con otra parte del nombre o con los últimos números del
                teléfono.
              </p>
              {!includeArchived && (
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => updateUrl(role, true)}
                >
                  Buscar también en archivados
                </Button>
              )}
              <Button asChild>
                <Link
                  to={addHref}
                  state={{ prefill: prefillFor(settledSearch) }}
                >
                  Cargar a «{settledSearch}»
                </Link>
              </Button>
            </section>
          ) : (
            <EmptyState
              title={
                roleName
                  ? `No hay ${roleName} en tu agenda.`
                  : 'Tu agenda está vacía.'
              }
              description={
                roleName
                  ? undefined
                  : `Cargá a tus ${countLabel.customer.plural.toLowerCase()} y proveedores para tenerlos a mano en la obra.`
              }
              action={{ label: addLabel, to: addHref }}
            />
          )
        ) : (
          <section
            aria-busy={
              query.isPlaceholderData ||
              (query.isFetching && !!query.data) ||
              undefined
            }
          >
            <h2
              ref={resultsHeadingRef}
              tabIndex={-1}
              className="mb-3 text-lg font-semibold"
            >
              Resultados
            </h2>
            <PartyList
              parties={parties}
              roleLabels={roleLabels}
              firstNewPartyId={firstNewPartyId}
              firstNewPartyLinkRef={firstNewPartyLinkRef}
              busy={
                query.isPlaceholderData || (query.isFetching && !!query.data)
              }
            />
            {query.hasNextPage && (
              <Button
                ref={loadMoreRef}
                type="button"
                aria-disabled={query.isFetchingNextPage || undefined}
                className="mt-4 min-h-11"
                onClick={() => {
                  if (query.isFetchingNextPage || pageRequestPending.current)
                    return
                  previousCount.current = parties.length
                  pageFocusHandoffPending.current = true
                  pageRequestPending.current = true
                  void query.fetchNextPage().finally(() => {
                    pageRequestPending.current = false
                  })
                }}
              >
                {query.isFetchingNextPage ? (
                  <>
                    <LoaderCircle
                      aria-hidden="true"
                      className="size-4 animate-spin"
                    />{' '}
                    Cargando más…
                  </>
                ) : (
                  'Ver más resultados'
                )}
              </Button>
            )}
          </section>
        )}
      </div>
    </>
  )
}

function resultsAnnouncement(count: number, hasMore: boolean, search: string) {
  return count === 0 && search
    ? `Sin resultados para «${search}».`
    : `${count} resultados.${hasMore ? ' Hay más.' : ''}`
}

function pageAnnouncement(count: number, hasMore: boolean) {
  if (count === 0) {
    return hasMore
      ? 'No se agregaron resultados nuevos.'
      : 'No hay más resultados.'
  }
  return `Se agregaron ${count} resultados.`
}

function PartyList({
  parties,
  roleLabels,
  firstNewPartyId,
  firstNewPartyLinkRef,
  busy = false,
}: {
  parties: PartySummary[]
  roleLabels: Record<PartyRole, string>
  firstNewPartyId?: string
  firstNewPartyLinkRef: RefObject<HTMLAnchorElement | null>
  busy?: boolean
}) {
  return (
    <ul
      aria-label="Resultados"
      aria-busy={busy || undefined}
      className="space-y-3"
    >
      {parties.map((party) => (
        <PartyListItem
          key={party.id}
          party={party}
          roleLabels={roleLabels}
          linkRef={
            party.id === firstNewPartyId ? firstNewPartyLinkRef : undefined
          }
        />
      ))}
    </ul>
  )
}
