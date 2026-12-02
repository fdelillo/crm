import { QueryClientProvider } from '@tanstack/react-query'
import { act, renderHook, waitFor } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { queryKeys } from '@/api/queryKeys'
import type { CatalogItem } from '@/api/types'
import { catalogItemId, serveCatalog } from '@/test/configuration'
import { gate } from '@/test/gate'
import { createTestQueryClient } from '@/test/queryClient'
import {
  useArchiveCatalogItem,
  useCatalogItemWritePending,
  useUpdateCatalogItem,
} from './api'

// T-002-F402 (002/BR-F12, INV-F13, §11.3): the writes of one item go out one at a time, in order, even
// when they come from different screens or instances; the hooks do not know about each other.
describe('writes of one catalog item', () => {
  function setup() {
    const catalog = serveCatalog()
    const id = catalogItemId('Portón corredizo', catalog.items)
    const client = createTestQueryClient()
    const wrapper = ({ children }: { children: React.ReactNode }) => (
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    )
    const view = renderHook(
      () => ({
        archive: useArchiveCatalogItem(),
        update: useUpdateCatalogItem(),
        pending: useCatalogItemWritePending(id),
        otherPending: useCatalogItemWritePending('another-item'),
      }),
      { wrapper },
    )
    return { catalog, id, client, view }
  }

  it('sends a PATCH only after the response of an archive of the same item, and leaves the item archived in the cache', async () => {
    const { catalog, id, client, view } = setup()
    const held = gate()
    catalog.holdNextArchive = held.opened
    let archived!: Promise<CatalogItem>
    let updated!: Promise<CatalogItem>
    act(() => {
      archived = view.result.current.archive.mutateAsync({ id })
    })
    await waitFor(() =>
      expect(catalog.writes.map((write) => write.call)).toEqual([
        `POST /catalog-items/${id}/archive`,
      ]),
    )
    act(() => {
      updated = view.result.current.update.mutateAsync({
        id,
        changes: { name: 'Portón doble' },
      })
    })
    await new Promise((resolve) => setTimeout(resolve, 50))
    expect(catalog.writes).toHaveLength(1)
    expect(view.result.current.pending).toBe(true)
    expect(view.result.current.otherPending).toBe(false)
    held.open()
    await act(async () => {
      await Promise.all([archived, updated])
    })
    expect(catalog.writes.map((write) => write.call)).toEqual([
      `POST /catalog-items/${id}/archive`,
      `PATCH /catalog-items/${id}`,
    ])
    expect(
      client.getQueryData<CatalogItem>(queryKeys.settings.catalogItem(id))
        ?.archived,
    ).toBe(true)
    await waitFor(() => expect(view.result.current.pending).toBe(false))
  })
})
