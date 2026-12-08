import { useEffect, useMemo, useRef, useState } from 'react'
import { LoaderCircle } from 'lucide-react'
import { Link, useLocation, useNavigate } from 'react-router'
import type { PartyListFilters, PartyRole, PartySummary } from '@/api/types'
import { useTerminology } from '@/api/labels'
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
import { PartyListItem } from './PartyListItem'
import { PartySearchBar } from './PartySearchBar'
import { RoleFilter } from './RoleFilter'
import { flattenParties, useParties } from './api'
import { partyRoleLabels } from './labels'

const validRoles: PartyRole[] = ['customer', 'supplier', 'employee', 'partner']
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
  const administrator = session?.user.role === 'admin'
  const canRead = useCan('customers.manage')
  const [searchText, setSearchText] = useHistoryStateValue('partySearch', '')
  const { value: debouncedSearch } = useDebouncedValue(searchText, 300)
  const settledSearch = debouncedSearch.trim()
  const params = new URLSearchParams(location.search)
  const requestedRole = params.get('role') as PartyRole | null
  const role =
    requestedRole &&
    validRoles.includes(requestedRole) &&
    (!session ||
      administrator ||
      ['customer', 'supplier'].includes(requestedRole))
      ? requestedRole
      : null
  const includeArchived = params.get('include_archived') === '1'
  const filters = useMemo<PartyListFilters>(
    () => ({ q: settledSearch, role, includeArchived }),
    [settledSearch, role, includeArchived],
  )
  const query = useParties(filters)
  const parties = flattenParties(query.data?.pages)
  const headingRef = useRef<HTMLHeadingElement>(null)
  const loadMoreRef = useRef<HTMLButtonElement>(null)
  const retryMoreRef = useRef<HTMLButtonElement>(null)
  const firstNewPartyRef = useRef<string | null>(null)
  const previousCount = useRef(0)
  const [announcement, setAnnouncement] = useState('')
  const countLabel = partyRoleLabels(terminology)
  const roleName = role ? countLabel[role].plural.toLowerCase() : null

  useEffect(() => {
    if (session) document.title = `Agenda · ${session.tenant.name}`
  }, [session])

  useEffect(() => {
    headingRef.current?.focus()
  }, [])

  useEffect(() => {
    if (query.isFetchNextPageError) retryMoreRef.current?.focus()
  }, [query.isFetchNextPageError])

  useEffect(() => {
    if (
      session &&
      (!requestedRole ||
        !validRoles.includes(requestedRole) ||
        (!administrator && !['customer', 'supplier'].includes(requestedRole)))
    ) {
      if (requestedRole) updateUrl(null, includeArchived)
    }
    // The route correction is intentional when a URL contains a role the current user cannot see.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [requestedRole, administrator])

  useEffect(() => {
    if (!query.isSuccess || query.isPlaceholderData || query.isFetchingNextPage)
      return
    const items = flattenParties(query.data.pages)
    if (query.isFetching) return
    if (firstNewPartyRef.current !== null) {
      const newParties = items.slice(previousCount.current)
      const hasMore = query.hasNextPage
      if (!hasMore && newParties.length === 0) {
        headingRef.current?.focus()
        setAnnouncement(pageAnnouncement(0, false))
      } else if (newParties.length > 0 && !hasMore) {
        document.getElementById(`party-${newParties[0]!.id}`)?.focus()
        setAnnouncement(pageAnnouncement(newParties.length, false))
      } else if (newParties.length > 0) {
        loadMoreRef.current?.focus()
        setAnnouncement(pageAnnouncement(newParties.length, true))
      } else {
        loadMoreRef.current?.focus()
        setAnnouncement(pageAnnouncement(0, true))
      }
      firstNewPartyRef.current = null
    } else {
      const n = items.length
      setAnnouncement(resultsAnnouncement(n, query.hasNextPage, settledSearch))
    }
  }, [
    query.data,
    query.hasNextPage,
    query.isFetching,
    query.isFetchingNextPage,
    query.isPlaceholderData,
    query.isSuccess,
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
  const addLabel = `+ Nuevo ${role ? countLabel[role].lower : countLabel.customer.lower}`
  const action = (
    <Button asChild>
      <Link to={addHref}>{addLabel}</Link>
    </Button>
  )

  if (!canRead && query.isError && query.error.status === 403)
    return <ForbiddenState />

  return (
    <>
      <PageHeader title="Agenda" titleRef={headingRef} actions={action} />
      <div className="space-y-6">
        <PartySearchBar
          value={searchText}
          onChange={setSearchText}
          searching={
            searchText.trim() !== settledSearch ||
            (query.isFetching && query.isPlaceholderData)
          }
        />
        <RoleFilter
          value={role}
          onChange={(nextRole) => updateUrl(nextRole)}
          terminology={terminology}
          administrator={administrator}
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
            <PartyList parties={parties} terminology={terminology} />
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
              <Button asChild>
                <Link
                  to={addHref}
                  state={{ prefill: prefillFor(settledSearch) }}
                  aria-describedby="party-search-help"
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
                  : 'Cargá tus contactos para tenerlos a mano en la obra.'
              }
              action={{
                label: `+ Nuevo ${role ? countLabel[role].lower : countLabel.customer.lower}`,
                to: addHref,
              }}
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
              ref={headingRef}
              tabIndex={-1}
              className="mb-3 text-lg font-semibold"
            >
              Resultados
            </h2>
            <PartyList
              parties={parties}
              terminology={terminology}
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
                  previousCount.current = parties.length
                  firstNewPartyRef.current = parties.at(-1)?.id ?? null
                  void query.fetchNextPage()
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
  terminology,
  busy = false,
}: {
  parties: PartySummary[]
  terminology: ReturnType<typeof useTerminology>
  busy?: boolean
}) {
  return (
    <ul
      aria-label="Resultados"
      aria-busy={busy || undefined}
      className="space-y-3"
    >
      {parties.map((party) => (
        <PartyListItem key={party.id} party={party} terminology={terminology} />
      ))}
    </ul>
  )
}
