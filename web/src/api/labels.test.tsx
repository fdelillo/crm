import { useState } from 'react'
import { describe, expect, it, vi } from 'vitest'
import type { QueryClient } from '@tanstack/react-query'
import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { DEFAULT_LABELS, terminologyFrom } from '@/lib/terminology'
import { base } from '@/test/company'
import { buildRenamedLabels, problem } from '@/test/fixtures'
import { server } from '@/test/msw/server'
import { renderApp } from '@/test/renderApp'
import { queryKeys } from './queryKeys'
import { useTerminology } from './labels'

function Probe() {
  const t = useTerminology()
  return <p>{JSON.stringify(t)}</p>
}
const renderProbe = (configure?: (client: QueryClient) => void) =>
  renderApp(['/probe'], {
    routes: [{ path: '/probe', Component: Probe }],
    configureQueryClient: configure,
  })
const terminologyShown = async () =>
  JSON.parse((await screen.findByText(/"project"/)).textContent ?? '')

// T-002-F501 (002/ADR-030, DD-F2): useTerminology reads the shared labels query.
describe('useTerminology', () => {
  it('gives the terminology of the labels the server answers', async () => {
    server.use(
      http.get(`${base}/settings/labels`, () =>
        HttpResponse.json(buildRenamedLabels()),
      ),
    )
    renderProbe()
    await vi.waitFor(async () =>
      expect(await terminologyShown()).toEqual(
        terminologyFrom(buildRenamedLabels()),
      ),
    )
  })

  it('gives the default terminology when the read fails', async () => {
    server.use(
      http.get(`${base}/settings/labels`, () =>
        HttpResponse.json(problem('internal', 500), {
          status: 500,
          headers: { 'Content-Type': 'application/problem+json' },
        }),
      ),
    )
    const { queryClient } = renderProbe()
    await vi.waitFor(() =>
      expect(queryClient.getQueryState(queryKeys.settings.labels)?.status).toBe(
        'error',
      ),
    )
    expect(await terminologyShown()).toEqual(terminologyFrom(DEFAULT_LABELS))
  })

  it('does not request the names again when they are already in the cache', async () => {
    let reads = 0
    server.use(
      http.get(`${base}/settings/labels`, () => {
        reads += 1
        return HttpResponse.json(buildRenamedLabels())
      }),
    )
    renderProbe((client) =>
      client.setQueryData(queryKeys.settings.labels, buildRenamedLabels()),
    )
    expect(await terminologyShown()).toEqual(
      terminologyFrom(buildRenamedLabels()),
    )
    expect(reads).toBe(0)
  })
})

// T-002-F501 (refactor): the terminology is rebuilt only when the Labels object changes.
describe('useTerminology memoization', () => {
  it('keeps the same object across renders while the cached labels are the same', async () => {
    const seen: unknown[] = []
    function Counter() {
      const [, setTicks] = useState(0)
      seen.push(useTerminology())
      return <button onClick={() => setTicks((n) => n + 1)}>again</button>
    }
    renderApp(['/probe'], {
      routes: [{ path: '/probe', Component: Counter }],
      configureQueryClient: (client) =>
        client.setQueryData(queryKeys.settings.labels, buildRenamedLabels()),
    })
    await userEvent.click(await screen.findByRole('button', { name: 'again' }))
    await userEvent.click(screen.getByRole('button', { name: 'again' }))
    expect(seen.length).toBeGreaterThan(2)
    expect(new Set(seen).size).toBe(1)
  })
})
