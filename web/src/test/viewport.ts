// A controllable `matchMedia` for the tests that need a narrow or a wide screen. Only the
// `(min-width: Npx)` queries the app asks for are understood.
type Listener = () => void
interface Installed {
  width: number
  listeners: Set<Listener>
}
let installed: Installed | null = null

function matches(query: string, width: number): boolean {
  const match = /\(min-width:\s*(\d+)px\)/u.exec(query)
  return match ? width >= Number(match[1]) : false
}

export function mockViewport(width: number): { set: (width: number) => void } {
  const state: Installed = { width, listeners: new Set() }
  installed = state
  Object.defineProperty(window, 'matchMedia', {
    configurable: true,
    writable: true,
    value: (query: string) => ({
      media: query,
      get matches() {
        return matches(query, state.width)
      },
      addEventListener: (_type: string, listener: Listener) =>
        state.listeners.add(listener),
      removeEventListener: (_type: string, listener: Listener) =>
        state.listeners.delete(listener),
    }),
  })
  return {
    set: (next) => {
      state.width = next
      for (const listener of state.listeners) listener()
    },
  }
}

export function restoreViewport(): void {
  if (!installed) return
  installed = null
  delete (window as { matchMedia?: unknown }).matchMedia
}
