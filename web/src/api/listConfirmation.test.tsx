import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act, renderHook } from '@testing-library/react'
import type { ReactNode } from 'react'
import { describe, expect, it } from 'vitest'
import { isListUnconfirmed, useListUnconfirmed } from './listConfirmation'

// T-002-F302 (002/DD-F15, DD-F16, INV-F12, INV-F13, S-F8): when a list counts as confirmed.
const categories = ['settings', 'categories'] as const
const stages = ['settings', 'stages'] as const

function setup() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false, gcTime: Infinity } },
  })
  let fail = false
  const queryFn = () =>
    fail ? Promise.reject(new Error('503')) : Promise.resolve(['a'])
  return {
    client,
    queryFn,
    failReads: (value: boolean) => {
      fail = value
    },
  }
}

describe('isListUnconfirmed', () => {
  it('is false without data and after a first read that ends well', async () => {
    const { client, queryFn } = setup()
    expect(isListUnconfirmed(client, categories)).toBe(false)
    await client.fetchQuery({ queryKey: categories, queryFn })
    expect(isListUnconfirmed(client, categories)).toBe(false)
  })

  it('is true after invalidating an inactive query: nothing reads', async () => {
    const { client, queryFn } = setup()
    await client.fetchQuery({ queryKey: categories, queryFn })
    await client.invalidateQueries({ queryKey: categories })
    expect(isListUnconfirmed(client, categories)).toBe(true)
  })

  it('is true when a read fails while the query has data, with no invalidation before', async () => {
    const { client, queryFn, failReads } = setup()
    await client.fetchQuery({ queryKey: categories, queryFn })
    failReads(true)
    await client.refetchQueries({ queryKey: categories })
    expect(client.getQueryState(categories)?.data).toEqual(['a'])
    expect(isListUnconfirmed(client, categories)).toBe(true)
  })

  it('is false again after a read that ends well', async () => {
    const { client, queryFn, failReads } = setup()
    await client.fetchQuery({ queryKey: categories, queryFn })
    await client.invalidateQueries({ queryKey: categories })
    failReads(false)
    await client.refetchQueries({ queryKey: categories })
    expect(isListUnconfirmed(client, categories)).toBe(false)
  })

  it('is false again after setQueryData over an invalidated list', async () => {
    const { client, queryFn } = setup()
    await client.fetchQuery({ queryKey: categories, queryFn })
    await client.invalidateQueries({ queryKey: categories })
    client.setQueryData(categories, ['b'])
    expect(isListUnconfirmed(client, categories)).toBe(false)
  })

  it('looks at the exact key: invalidating stages does not touch categories', async () => {
    const { client, queryFn } = setup()
    await client.fetchQuery({ queryKey: categories, queryFn })
    await client.fetchQuery({ queryKey: stages, queryFn })
    await client.invalidateQueries({ queryKey: stages })
    expect(isListUnconfirmed(client, stages)).toBe(true)
    expect(isListUnconfirmed(client, categories)).toBe(false)
  })
})

describe('useListUnconfirmed', () => {
  it('follows the condition: true after the invalidation, false after a good read', async () => {
    const { client, queryFn } = setup()
    await client.fetchQuery({ queryKey: categories, queryFn })
    const wrapper = ({ children }: { children: ReactNode }) => (
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    )
    let renders = 0
    const { result } = renderHook(
      () => {
        renders += 1
        return useListUnconfirmed(categories)
      },
      { wrapper },
    )
    expect(result.current).toBe(false)
    await act(() => client.invalidateQueries({ queryKey: categories }))
    expect(result.current).toBe(true)
    const rendersBefore = renders
    await act(() => client.refetchQueries({ queryKey: categories }))
    expect(result.current).toBe(false)
    expect(renders).toBeGreaterThan(rendersBefore)
  })
})
