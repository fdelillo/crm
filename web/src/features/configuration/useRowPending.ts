import { useState } from 'react'

// T-002-F402 (002/BR-F12): the operation pending in each row, by id. The row's control reads it to say
// "Restaurando…" and to ignore a second activation; the control itself is never `disabled` (INV-F13).
export function useRowPending<Action extends string>() {
  const [rowPending, setRowPending] = useState<Record<string, Action>>({})

  async function withRowPending<T>(
    id: string,
    action: Action,
    run: () => Promise<T>,
  ) {
    setRowPending((current) => ({ ...current, [id]: action }))
    try {
      return await run()
    } finally {
      setRowPending((current) =>
        Object.fromEntries(
          Object.entries(current).filter(([key]) => key !== id),
        ),
      )
    }
  }

  return { rowPending, withRowPending }
}
