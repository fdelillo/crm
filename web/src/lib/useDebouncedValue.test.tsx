import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useDebouncedValue } from './useDebouncedValue'

describe('useDebouncedValue', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  it('settles only the latest value after the full quiet period', () => {
    const { result, rerender } = renderHook(
      ({ value }) => useDebouncedValue(value, 300),
      { initialProps: { value: 'initial' } },
    )

    act(() => vi.advanceTimersByTime(0))
    rerender({ value: 'first' })
    act(() => vi.advanceTimersByTime(100))
    rerender({ value: 'second' })
    act(() => vi.advanceTimersByTime(150))
    rerender({ value: 'last' })
    act(() => vi.advanceTimersByTime(299))
    expect(result.current.value).toBe('initial')
    act(() => vi.advanceTimersByTime(1))
    expect(result.current.value).toBe('last')
  })

  it('flushes the pending value immediately', () => {
    const { result, rerender } = renderHook(
      ({ value }) => useDebouncedValue(value, 300),
      { initialProps: { value: 'initial' } },
    )
    rerender({ value: 'last' })
    act(() => result.current.flush())
    expect(result.current.value).toBe('last')
  })
})
// T-003-F102 (003/ui.md §16.4): settle the latest value only after the quiet period.
