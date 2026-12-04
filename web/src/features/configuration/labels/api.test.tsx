import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { useLabels } from '@/api/labels'
import { queryKeys } from '@/api/queryKeys'
import { base } from '@/test/company'
import { buildLabels, buildRenamedLabels } from '@/test/fixtures'
import { gate } from '@/test/gate'
import { server } from '@/test/msw/server'
import { renderApp } from '@/test/renderApp'
import { useReplaceLabels } from './api'

function Probe() {
  const labels = useLabels()
  const replace = useReplaceLabels()
  return (
    <>
      <p>Proyecto se llama: {labels.data?.project.singular}</p>
      <button
        type="button"
        onClick={() => replace.mutate(buildRenamedLabels())}
      >
        Guardar
      </button>
    </>
  )
}

// T-002-F502 (002/ADR-030, DD-F2, §15.3): the PUT writes its answer into the shared names query, over any
// read that left before it.
describe('useReplaceLabels', () => {
  it('writes the answer into the cache and keeps it over a read that was already on its way', async () => {
    const held = gate()
    let reads = 0
    server.use(
      http.get(`${base}/settings/labels`, async () => {
        reads += 1
        if (reads === 1) return HttpResponse.json(buildLabels())
        // The second read took its snapshot before the PUT: it answers the old names, late.
        await held.opened
        return HttpResponse.json(buildLabels())
      }),
      http.put(`${base}/settings/labels`, () =>
        HttpResponse.json(buildRenamedLabels()),
      ),
    )
    const { queryClient } = renderApp(['/probe'], {
      routes: [{ path: '/probe', Component: Probe }],
    })
    const user = userEvent.setup()
    await screen.findByText('Proyecto se llama: Proyecto')
    void queryClient.invalidateQueries({ queryKey: queryKeys.settings.labels })
    try {
      await waitFor(() => expect(reads).toBe(2))
      await user.click(screen.getByRole('button', { name: 'Guardar' }))
      expect(await screen.findByText('Proyecto se llama: Obra')).toBeVisible()
    } finally {
      held.open()
    }
    await waitFor(() => expect(queryClient.isFetching()).toBe(0))
    expect(queryClient.getQueryData(queryKeys.settings.labels)).toEqual(
      buildRenamedLabels(),
    )
    expect(screen.getByText('Proyecto se llama: Obra')).toBeVisible()
  })
})
