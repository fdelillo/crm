import { useLayoutEffect } from 'react'

let resolveInitialFocus: (() => HTMLElement | null) | null = null

// 003/DD-F21: screens declare arrival focus; RootLayout remains the only one that applies it.
export function useInitialFocus(
  resolveTarget: (() => HTMLElement | null) | null,
): void {
  useLayoutEffect(() => {
    resolveInitialFocus = resolveTarget
    return () => {
      resolveInitialFocus = null
    }
  }, [resolveTarget])
}

/** Only RootLayout reads the declaration, and only while presenting a screen. */
export function declaredInitialFocusTarget(): HTMLElement | null {
  const target = resolveInitialFocus?.() ?? null
  return target?.isConnected ? target : null
}
