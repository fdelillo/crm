import { useCallback, useEffect, useRef, useState } from 'react'

// T-003-F102: expose the latest value only after it has stayed unchanged for ms.
// Values compare by reference; memoize objects before passing them. Calling flush() in the same
// event handler that changes value settles the value from that render; the new value settles after ms.
export function useDebouncedValue<T>(
  value: T,
  ms: number,
): { value: T; flush: () => void } {
  const [debouncedValue, setDebouncedValue] = useState(value)
  const timeout = useRef<ReturnType<typeof setTimeout> | null>(null)

  useEffect(() => {
    timeout.current = setTimeout(() => {
      timeout.current = null
      setDebouncedValue(value)
    }, ms)
    return () => {
      if (timeout.current !== null) clearTimeout(timeout.current)
      timeout.current = null
    }
  }, [ms, value])

  const flush = useCallback(() => {
    if (timeout.current !== null) clearTimeout(timeout.current)
    timeout.current = null
    setDebouncedValue(value)
  }, [value])

  return { value: debouncedValue, flush }
}
