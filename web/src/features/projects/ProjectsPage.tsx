import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { LoaderCircle } from 'lucide-react'
import { Link, useLocation, useNavigate } from 'react-router'
import { isApiError } from '@/api/errors'
import { useTerminology } from '@/api/labels'
import { useParty } from '@/api/parties'
import { flattenProjects, useProjects } from '@/api/projects'
import { queryKeys } from '@/api/queryKeys'
import { useStages } from '@/api/stages'
import type { Project, ProjectFilters, Stage } from '@/api/types'
import { CustomerPicker } from '@/components/CustomerPicker'
import { EmptyState } from '@/components/EmptyState'
import { ErrorState } from '@/components/ErrorState'
import { FormAlert } from '@/components/FormAlert'
import { ForbiddenState } from '@/components/ForbiddenState'
import { LiveRegion } from '@/components/LiveRegion'
import { PageHeader } from '@/components/PageHeader'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useCan } from '@/features/auth/session'
import { useDebouncedValue } from '@/lib/useDebouncedValue'
import { useHistoryStateValue } from '@/lib/useHistoryStateValue'
import { ProjectBoard } from './ProjectBoard'
import { ProjectStageChanger } from './ProjectStageChanger'
import { ProjectCard } from './components/ProjectCard'
import { ProjectFilterBar } from './components/ProjectFilterBar'
import { ProjectSearchBar } from './components/ProjectSearchBar'
import { ProjectViewSwitch } from './components/ProjectViewSwitch'
import {
  activeFilterCount,
  parseProjectFilters,
  parseProjectView,
  projectSearchParams,
  type ProjectUrlFilters,
} from './filters'
import { customerPickerTexts, projectLabels } from './labels'
import { projectNewPageLazy } from './routeLazy'
import { useCustomerPicker } from './useCustomerPicker'
import { setRef } from '@/lib/setRef'
import { useListPaging } from '@/lib/useListPaging'

// T-004-F102 (004/S-24, INV-F1, INV-F3, INV-F9, INV-F11): the projects list follows its settled
// search term and URL filters; the term lives in history state and never in the URL.
export function ProjectsPage() {
  const location = useLocation()
  const navigate = useNavigate()
  const terminology = useTerminology()
  const labels = useMemo(() => projectLabels(terminology), [terminology])
  const canRead = useCan('projects.manage')
  const [historySearch, setHistorySearch] = useHistoryStateValue(
    'projectSearch',
    '',
  )
  const [searchText, setSearchText] = useState(historySearch)
  const { value: debouncedSearch, flush } = useDebouncedValue(searchText, 300)
  const settledSearch = debouncedSearch.trim()
  useEffect(() => {
    if (debouncedSearch === searchText && debouncedSearch !== historySearch)
      setHistorySearch(debouncedSearch)
  }, [debouncedSearch, historySearch, searchText, setHistorySearch])
  // Emptying the box shows the full list at once instead of after the debounce.
  useEffect(() => {
    if (searchText === '' && debouncedSearch !== '') flush()
  }, [debouncedSearch, flush, searchText])

  const params = useMemo(
    () => new URLSearchParams(location.search),
    [location.search],
  )
  const urlFilters = useMemo(() => parseProjectFilters(params), [params])
  const view = parseProjectView(params)
  // T-004-F201 (P-F1 A): the board is the presentation unless the person chose the list.
  const presentation = view === 'list' ? 'list' : 'board'
  const canonicalSearch = projectSearchParams(urlFilters, view).toString()
  useEffect(() => {
    if (location.search.replace(/^\?/u, '') !== canonicalSearch)
      void navigate(
        {
          pathname: location.pathname,
          search: canonicalSearch ? `?${canonicalSearch}` : '',
        },
        { replace: true, preventScrollReset: true, state: location.state },
      )
  }, [
    canonicalSearch,
    location.pathname,
    location.search,
    location.state,
    navigate,
  ])

  const filters = useMemo<ProjectFilters>(
    () => ({ q: settledSearch, ...urlFilters }),
    [settledSearch, urlFilters],
  )
  const query = useProjects(filters, { enabled: presentation === 'list' })
  const client = useQueryClient()
  const boardHeading = useRef<HTMLHeadingElement>(null)
  const resultsHeading = useRef<HTMLHeadingElement | null>(null)
  const resultsSection = useRef<HTMLElement>(null)
  // The heading of the list when a filter leaves it without rows: it replaces the one of the results.
  const emptyHeading = useRef<HTMLHeadingElement>(null)
  const focusListHeading = useRef<'empty' | 'retry' | null>(null)
  const refetchRetry = useRef<HTMLButtonElement>(null)
  // The heading of each column survives its cards: it is where the focus goes when a card leaves.
  const columnHeadings = useRef(new Map<string, HTMLHeadingElement>())
  const registerHeading = useCallback(
    (stageId: string, element: HTMLHeadingElement | null) => {
      if (element) columnHeadings.current.set(stageId, element)
      else columnHeadings.current.delete(stageId)
    },
    [],
  )
  // T-004-F203 (004/INV-F9, §14.3): the project whose stage is being changed and where the focus goes
  // when the dialog closes. The changer stays mounted after closing so the focus can be returned.
  const [changing, setChanging] = useState<{
    project: Project
    open: boolean
  } | null>(null)
  const focusReturn = useRef<HTMLElement | null>(null)
  const closingFocusOrigin = useRef<HTMLElement | null>(null)
  const startChange = useCallback(
    (project: Project, trigger: HTMLButtonElement) => {
      closingFocusOrigin.current = null
      focusReturn.current = trigger
      setChanging({ project, open: true })
    },
    [],
  )
  const projects = useMemo(
    () => flattenProjects(query.data?.pages),
    [query.data?.pages],
  )
  const stages = useStages()
  const picker = useCustomerPicker()
  const customerParty = useParty(urlFilters.customer_id ?? '', {
    enabled: urlFilters.customer_id !== null,
  })
  const [chosen, setChosen] = useState<{ id: string; name: string } | null>(
    null,
  )

  const settledKey = JSON.stringify(filters)
  const paging = useListPaging({
    query,
    items: projects,
    settledKey,
    moreError: query.isFetchNextPageError
      ? { title: 'No pudimos cargar más resultados.', retryable: true }
      : null,
  })

  // What the record needs to bring the person back to this same list (term in history state only).
  const returnState = useMemo(
    () => ({
      returnTo: { search: location.search, projectSearch: historySearch },
    }),
    [location.search, historySearch],
  )
  const { buttonRef, headingRef, retryRef, firstNewRef, firstNewId } = paging

  // A confirmed move that takes the card out of its column or out of the filtered list hands the
  // focus to a heading that stays: the card's own button is about to disappear.
  const afterMove = (project: Project, target: Stage) => {
    if (presentation === 'board') {
      focusReturn.current =
        columnHeadings.current.get(project.stage.id) ?? boardHeading.current
      return
    }
    const leaves =
      (filters.stage_id !== null && filters.stage_id !== target.id) ||
      (filters.status === 'open' && target.type !== 'open') ||
      (filters.status === 'closed' && target.type === 'open') ||
      (filters.overdue && target.type !== 'open')
    if (leaves) {
      focusReturn.current = resultsHeading.current
      focusListHeading.current = 'empty'
    }
  }
  // T-004-F602 (INV-F9, DD-F22): keep one handoff through failed reads; a recovered retry goes
  // to the results heading if rows remain, otherwise to the heading of the empty list.
  useEffect(() => {
    if (
      focusListHeading.current === 'retry' &&
      !query.isFetching &&
      query.isRefetchError &&
      document.activeElement !== refetchRetry.current
    )
      focusListHeading.current = 'empty'
    if (!focusListHeading.current || query.isFetching || !query.isSuccess)
      return
    if (projects.length > 0 && focusListHeading.current !== 'retry') {
      focusListHeading.current = null
      return
    }
    const target =
      projects.length > 0 ? resultsHeading.current : emptyHeading.current
    if (!target) return
    focusListHeading.current = null
    // The dialog of a confirmed move may still hold the focus and give it back to the heading this
    // list just replaced: it gives it to the one that stays instead. Another dialog cancels the handoff
    // through focusin below, and startChange resets both return refs before opening a stage dialog.
    const closingDialog = document.activeElement?.closest('[role="dialog"]')
    if (
      focusReturn.current &&
      !focusReturn.current.isConnected &&
      closingDialog instanceof HTMLElement
    ) {
      focusReturn.current = target
      closingFocusOrigin.current = closingDialog
    }
    if (
      document.activeElement === document.body ||
      !document.activeElement?.isConnected
    )
      target.focus()
  }, [query.isFetching, query.isRefetchError, query.isSuccess, projects.length])

  // T-004-F602 (INV-F9, DD-F22): another control cancels/degrades the retry handoff;
  // a direct blur to body keeps it while pending. Controls inside results retain only an empty-list handoff.
  useEffect(() => {
    const cancelHandoff = (event: FocusEvent) => {
      if (!(event.target instanceof Node)) return
      // The closing dialog can return to the replacement heading only until focus leaves it.
      if (
        closingFocusOrigin.current &&
        !closingFocusOrigin.current.contains(event.target)
      ) {
        focusReturn.current = null
        closingFocusOrigin.current = null
      }
      if (!focusListHeading.current || event.target === refetchRetry.current)
        return
      focusListHeading.current = resultsSection.current?.contains(event.target)
        ? 'empty'
        : null
    }
    const leaveFailedRetry = (event: FocusEvent) => {
      // T-004-F602 (INV-F9, DD-F22): system focus loss keeps activeElement on the retry.
      // Only a real blur to body drops its results handoff, preserving the empty-list destination.
      if (
        focusListHeading.current === 'retry' &&
        event.target === refetchRetry.current &&
        event.relatedTarget === null &&
        document.activeElement !== refetchRetry.current &&
        !query.isFetching &&
        query.isRefetchError
      )
        focusListHeading.current = 'empty'
    }
    document.addEventListener('focusin', cancelHandoff)
    document.addEventListener('focusout', leaveFailedRetry)
    return () => {
      document.removeEventListener('focusin', cancelHandoff)
      document.removeEventListener('focusout', leaveFailedRetry)
    }
  }, [query.isFetching, query.isRefetchError])

  useEffect(() => {
    void projectNewPageLazy().catch(() => {})
  }, [])

  function updateFilters(patch: Partial<ProjectUrlFilters>) {
    const next = projectSearchParams({ ...urlFilters, ...patch }, view)
    void navigate(
      { pathname: '/projects', search: next.size ? `?${next}` : '' },
      { replace: true, preventScrollReset: true, state: location.state },
    )
  }
  function changeView(next: 'board' | 'list') {
    const search = projectSearchParams(
      urlFilters,
      next === 'list' ? 'list' : null,
    )
    void navigate(
      { pathname: '/projects', search: search.size ? `?${search}` : '' },
      { replace: true, preventScrollReset: true, state: location.state },
    )
  }
  function clearFilters() {
    setSearchText('')
    setHistorySearch('')
    void navigate(
      { pathname: '/projects', search: view ? `?view=${view}` : '' },
      { replace: true, preventScrollReset: true, state: location.state },
    )
  }

  const activeCount = activeFilterCount(urlFilters)
  const filtered = settledSearch !== '' || activeCount > 0
  const updating =
    searchText.trim() !== settledSearch ||
    (query.isFetching && query.isPlaceholderData)
  const customerSelected = urlFilters.customer_id
    ? {
        id: urlFilters.customer_id,
        name:
          (chosen?.id === urlFilters.customer_id ? chosen.name : null) ??
          customerParty.data?.name ??
          labels.customer,
      }
    : null

  if (
    !canRead &&
    query.isError &&
    isApiError(query.error) &&
    query.error.code === 'forbidden'
  )
    return <ForbiddenState />

  const stageList = stages.data ?? []
  return (
    <>
      <PageHeader
        title={labels.plural}
        actions={
          <Button asChild>
            <Link to="/projects/new" state={returnState}>
              + {labels.newLabel}
            </Link>
          </Button>
        }
      />
      <div className="space-y-6">
        <ProjectSearchBar
          value={searchText}
          help={labels.searchHelp}
          searching={updating}
          onChange={setSearchText}
          onSettle={() => {
            flush()
            if (searchText !== historySearch)
              setHistorySearch(searchText, { flushSync: true })
          }}
        />
        <ProjectViewSwitch view={presentation} onChange={changeView} />
        <ProjectFilterBar
          filters={urlFilters}
          stages={stageList}
          labels={labels}
          activeCount={activeCount}
          onChange={updateFilters}
          onClear={clearFilters}
          showClear={
            filtered && (presentation === 'board' || projects.length > 0)
          }
          customerPicker={
            <CustomerPicker
              texts={customerPickerTexts(labels)}
              search={picker.search}
              onSearchChange={picker.onSearchChange}
              onSearchBlur={picker.onSearchBlur}
              selected={customerSelected}
              state={picker.state}
              pages={picker.pages}
              disabled={false}
              error={null}
              onSelect={(id) => {
                const option =
                  picker.state.status === 'success'
                    ? picker.state.value.find((item) => item.id === id)
                    : undefined
                if (option) setChosen({ id, name: option.name })
                updateFilters({ customer_id: id })
              }}
              onClear={() => updateFilters({ customer_id: null })}
              onRefresh={picker.onRefresh}
              addCustomerHref="/parties/new?role=customer"
            />
          }
        />
        <LiveRegion>{paging.announcement}</LiveRegion>

        {presentation === 'board' ? (
          <section className="space-y-4">
            <h2
              ref={boardHeading}
              tabIndex={-1}
              className="text-lg font-semibold"
            >
              Resultados
            </h2>
            <Button
              type="button"
              variant="outline"
              className="min-h-11"
              onClick={() =>
                void client.invalidateQueries({
                  queryKey: queryKeys.projects.lists,
                })
              }
            >
              Actualizar resultados
            </Button>
            <ProjectBoard
              filters={filters}
              stages={{
                status: stages.isPending
                  ? 'pending'
                  : stages.isError && !stages.data
                    ? 'error'
                    : 'success',
                items: stageList,
              }}
              onRetryStages={() => void stages.refetch()}
              labels={labels}
              filtered={filtered}
              onClearFilters={clearFilters}
              registerHeading={registerHeading}
              linkState={returnState}
              onChangeStage={startChange}
            />
          </section>
        ) : query.isPending ? (
          <section
            aria-label={`Cargando ${labels.lowerPlural}`}
            aria-busy="true"
            className="space-y-3"
          >
            {Array.from({ length: 5 }, (_, index) => (
              <Skeleton key={index} className="h-24" />
            ))}
            <span className="sr-only">Cargando {labels.lowerPlural}</span>
          </section>
        ) : query.isError && !query.data ? (
          <ErrorState
            message={{
              title: 'No pudimos cargar esta información.',
              retryable: true,
            }}
            onRetry={() => void query.refetch()}
            retrying={query.isRefetching}
          />
        ) : projects.length === 0 && !query.isFetchNextPageError ? (
          filtered ? (
            <section
              key="empty-filtered"
              className="space-y-3 rounded-lg border bg-card p-6"
            >
              <h2
                ref={emptyHeading}
                tabIndex={-1}
                className="text-lg font-semibold"
              >
                No encontramos resultados con estos filtros.
              </h2>
              <div className="flex flex-wrap gap-3">
                <Button type="button" onClick={clearFilters}>
                  Limpiar filtros
                </Button>
                {urlFilters.archived === 'exclude' && (
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() => updateFilters({ archived: 'include' })}
                  >
                    {labels.searchAlsoArchived}
                  </Button>
                )}
              </div>
            </section>
          ) : (
            <EmptyState
              title={labels.emptyList}
              headingRef={emptyHeading}
              headingTabIndex={-1}
              action={{ label: labels.newLabel, to: '/projects/new' }}
            />
          )
        ) : (
          <section
            key="results"
            ref={resultsSection}
            aria-busy={
              updating || (query.isFetching && !!query.data) || undefined
            }
            className="space-y-4"
          >
            <h2
              ref={(element) => {
                resultsHeading.current = element
                setRef(headingRef, element)
              }}
              tabIndex={-1}
              className="text-lg font-semibold"
            >
              Resultados
            </h2>
            <div className="flex flex-wrap items-center gap-3">
              <p>
                {projects.length} cargados
                {query.hasNextPage ? ' · Hay más' : ''}
              </p>
              <Button
                type="button"
                variant="outline"
                className="min-h-11"
                onClick={() => {
                  // T-004-F602 (INV-F9): refresh may remove its trigger along with the last row.
                  focusListHeading.current = 'empty'
                  void query.refetch()
                }}
              >
                Actualizar resultados
              </Button>
            </div>
            {updating && (
              <p className="text-sm text-muted-foreground">
                Actualizando resultados…
              </p>
            )}
            {query.isRefetchError && (
              <FormAlert
                variant="error"
                title="No pudimos actualizar esta información."
                actionRef={refetchRetry}
                action={{
                  label: 'Reintentar',
                  onClick: () => {
                    if (document.activeElement === refetchRetry.current)
                      focusListHeading.current = 'retry'
                    void query.refetch()
                  },
                }}
              />
            )}
            <ul
              aria-label="Resultados"
              aria-busy={updating || undefined}
              className="space-y-3"
            >
              {projects.map((project) => (
                <ProjectCard
                  key={project.id}
                  project={project}
                  labels={labels}
                  linkState={returnState}
                  busy={updating}
                  onChangeStage={startChange}
                  linkRef={
                    project.id === firstNewId
                      ? (firstNewRef as React.Ref<HTMLAnchorElement>)
                      : undefined
                  }
                />
              ))}
            </ul>
            {paging.error && (
              <FormAlert
                variant="error"
                title={paging.error.title}
                action={{ label: 'Reintentar', onClick: paging.onRetry }}
                actionRef={retryRef}
              />
            )}
            {query.hasNextPage && !paging.error && (
              <Button
                ref={buttonRef}
                type="button"
                aria-disabled={paging.pending || undefined}
                className="min-h-11"
                onClick={paging.onMore}
              >
                {paging.pending ? (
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
      {changing && (
        <ProjectStageChanger
          project={changing.project}
          open={changing.open}
          onOpenChange={(open) =>
            setChanging((current) => (current ? { ...current, open } : null))
          }
          returnFocusRef={focusReturn}
          onMoved={afterMove}
        />
      )}
    </>
  )
}
