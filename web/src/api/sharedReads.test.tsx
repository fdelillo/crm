import { QueryClientProvider } from '@tanstack/react-query'
import { render, renderHook, screen, waitFor } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import type { ReactNode } from 'react'
import { describe, expect, it } from 'vitest'
import { base } from '@/test/company'
import { buildStage } from '@/test/configuration'
import { createTestQueryClient } from '@/test/queryClient'
import { server } from '@/test/msw/server'
import { buildParty, buildPartySummary } from '@/test/parties'
import { buildProject } from '@/test/projects'
import * as featureParties from '@/features/parties/api'
import * as featureStages from '@/features/configuration/stages/api'
import { useParties, useParty, flattenParties } from './parties'
import { useProject, useProjects, flattenProjects } from './projects'
import { useStages } from './stages'
import { queryKeys } from './queryKeys'
import type { ProjectFilters } from './types'

const noFilters: ProjectFilters = {
  q: '',
  customer_id: null,
  stage_id: null,
  status: 'all',
  archived: 'exclude',
  overdue: false,
}

function wrapperFor(client = createTestQueryClient()) {
  return {
    client,
    wrapper: ({ children }: { children: ReactNode }) => (
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    ),
  }
}

// T-004-F101 (004/ui.md §10.1, tasks F101): the lectures that 004 shares live in api/ and the
// features that already used them keep their import path, with the very same functions.
describe('shared reads of parties and stages', () => {
  it('re-exports the same functions for the 002 and 003 features', () => {
    expect(featureParties.useParties).toBe(useParties)
    expect(featureParties.useParty).toBe(useParty)
    expect(featureParties.flattenParties).toBe(flattenParties)
    expect(featureStages.useStages).toBe(useStages)
  })

  it('asks the server once when two readers want the same customers', async () => {
    const urls: URL[] = []
    server.use(
      http.get(`${base}/parties`, ({ request }) => {
        urls.push(new URL(request.url))
        return HttpResponse.json({
          items: [buildPartySummary()],
          has_more: false,
        })
      }),
    )
    const { wrapper } = wrapperFor()
    const filters = { q: '', role: 'customer', includeArchived: false } as const
    const { result } = renderHook(
      () => ({ picker: useParties(filters), agenda: useParties(filters) }),
      { wrapper },
    )
    await waitFor(() => expect(result.current.picker.isSuccess).toBe(true))
    expect(result.current.agenda.data).toBe(result.current.picker.data)
    expect(urls).toHaveLength(1)
    expect(urls[0]?.searchParams.get('role')).toBe('customer')
    expect(urls[0]?.searchParams.get('limit')).toBe('20')
  })

  it('keeps stages under the settings key that the configuration screens use', async () => {
    server.use(
      http.get(`${base}/stages`, () =>
        HttpResponse.json({ items: [buildStage({ name: 'Presupuesto' })] }),
      ),
    )
    const { wrapper, client } = wrapperFor()
    const { result } = renderHook(() => useStages(), { wrapper })
    await waitFor(() => expect(result.current.isSuccess).toBe(true))
    expect(client.getQueryData(queryKeys.settings.stages)).toEqual([
      expect.objectContaining({ name: 'Presupuesto' }),
    ])
  })

  it('reads one party for a preselected customer', async () => {
    const party = buildParty()
    server.use(
      http.get(`${base}/parties/${party.id}`, () => HttpResponse.json(party)),
    )
    const { wrapper } = wrapperFor()
    const { result } = renderHook(() => useParty(party.id), { wrapper })
    await waitFor(() => expect(result.current.data?.name).toBe(party.name))
  })
})

// T-004-F101 (004/FR-007): the list sends exactly the intersection of the settled filters.
describe('project reads', () => {
  const customer = '0199bada-0000-7000-8000-00000000c001'
  const stage = '0199bada-0000-7000-8000-00000000d001'

  async function listUrl(filters: ProjectFilters) {
    const urls: URL[] = []
    server.use(
      http.get(`${base}/projects`, ({ request }) => {
        urls.push(new URL(request.url))
        return HttpResponse.json({ items: [], has_more: false })
      }),
    )
    const { wrapper } = wrapperFor()
    const { result } = renderHook(() => useProjects(filters), { wrapper })
    await waitFor(() => expect(result.current.isSuccess).toBe(true))
    return urls[0]!.searchParams
  }

  it('omits every default so the plain list has only the page', async () => {
    const params = await listUrl(noFilters)
    expect([...params.keys()].sort()).toEqual(['limit', 'offset'])
    expect(params.get('limit')).toBe('20')
    expect(params.get('offset')).toBe('0')
  })

  it('sends the combined filters exactly', async () => {
    const params = await listUrl({
      q: 'cocina',
      customer_id: customer,
      stage_id: stage,
      status: 'open',
      archived: 'include',
      overdue: true,
    })
    expect(Object.fromEntries(params)).toEqual({
      q: 'cocina',
      customer_id: customer,
      stage_id: stage,
      status: 'open',
      archived: 'include',
      overdue: 'true',
      limit: '20',
      offset: '0',
    })
  })

  it('asks the next page by pages received, not by rows kept', async () => {
    const offsets: string[] = []
    const first = Array.from({ length: 20 }, (_, index) =>
      buildProject({ id: `p-${index}`, number: `P-${index}` }),
    )
    server.use(
      http.get(`${base}/projects`, ({ request }) => {
        const offset = new URL(request.url).searchParams.get('offset') ?? ''
        offsets.push(offset)
        return HttpResponse.json(
          offset === '0'
            ? { items: first, has_more: true }
            : {
                items: [first[19], buildProject({ id: 'p-20' })],
                has_more: false,
              },
        )
      }),
    )
    const { wrapper } = wrapperFor()
    const { result } = renderHook(() => useProjects(noFilters), { wrapper })
    await waitFor(() => expect(result.current.hasNextPage).toBe(true))
    await result.current.fetchNextPage()
    await waitFor(() => expect(result.current.data?.pages).toHaveLength(2))
    expect(offsets).toEqual(['0', '20'])
    // Deduplicated by id, first appearance wins.
    expect(flattenProjects(result.current.data?.pages)).toHaveLength(21)
  })

  it('reads one project with its warnings', async () => {
    const project = buildProject()
    server.use(
      http.get(`${base}/projects/${project.id}`, () =>
        HttpResponse.json({ project, warnings: [] }),
      ),
    )
    const { wrapper } = wrapperFor()
    function Probe() {
      const query = useProject(project.id)
      return <p>{query.data?.project.name ?? 'cargando'}</p>
    }
    render(<Probe />, { wrapper })
    expect(await screen.findByText(project.name)).toBeVisible()
  })
})
