import { useSyncExternalStore } from 'react'

// T-004-F201 (004/ui.md §14.1, §19, DD-F5): from `md` up the board shows every stage; below it, one
// stage at a time. It is presentation only: the URL and the filters do not depend on the width.
const wideQuery = '(min-width: 768px)'

function subscribe(notify: () => void): () => void {
  if (typeof window.matchMedia !== 'function') return () => undefined
  const media = window.matchMedia(wideQuery)
  media.addEventListener('change', notify)
  return () => media.removeEventListener('change', notify)
}

function snapshot(): boolean {
  // Without matchMedia (an old engine, a test) the wide layout is the one that shows everything.
  return typeof window.matchMedia !== 'function'
    ? true
    : window.matchMedia(wideQuery).matches
}

export function useWideLayout(): boolean {
  return useSyncExternalStore(subscribe, snapshot, () => true)
}
