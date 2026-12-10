import { useEffect } from 'react'
import { useBlocker } from 'react-router'
import { isSessionExitRedirect } from './sessionExpiredRedirect'
// DD-F32: client editing state only; no server data is retained here.
let activeGuards = 0
export function hasUnsavedChanges(): boolean {
  return activeGuards > 0
}
export function useUnsavedChangesGuard(when: boolean) {
  useEffect(() => {
    if (!when) return
    activeGuards++
    return () => {
      activeGuards--
    }
  }, [when])
  // T-004-F102: a replace that keeps the URL (a screen refreshing its own history state) is not leaving.
  return useBlocker(
    ({ currentLocation, nextLocation }) =>
      when &&
      !isSessionExitRedirect(nextLocation) &&
      !(
        currentLocation.pathname === nextLocation.pathname &&
        currentLocation.search === nextLocation.search
      ),
  )
}
