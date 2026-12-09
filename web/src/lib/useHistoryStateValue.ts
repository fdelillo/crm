import { useCallback, useMemo } from 'react'
import { useLocation, useNavigate } from 'react-router'

// T-003-F102 (003/ADR-033, INV-F1): keep personal search text in history state.
export function useHistoryStateValue(
  key: string,
  initial: string,
): [
  value: string,
  setValue: (value: string, options?: { flushSync?: boolean }) => void,
] {
  const location = useLocation()
  const navigate = useNavigate()
  const state = useMemo(
    () =>
      location.state !== null && typeof location.state === 'object'
        ? (location.state as Record<string, unknown>)
        : {},
    [location.state],
  )
  const value = typeof state[key] === 'string' ? state[key] : initial

  const setValue = useCallback(
    (nextValue: string, options?: { flushSync?: boolean }) => {
      navigate(location, {
        replace: true,
        state: { ...state, [key]: nextValue },
        preventScrollReset: true,
        ...(options?.flushSync ? { flushSync: true } : {}),
      })
    },
    [key, location, navigate, state],
  )

  return [value, setValue]
}
