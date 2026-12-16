import { useCallback, useContext, useLayoutEffect, useRef } from 'react'
import {
  UNSAFE_DataRouterContext,
  useInRouterContext,
  useLocation,
} from 'react-router'

// T-002-F103 (002/§16.1, INV-F10 de 001), T-003-F102 (003/ui.md §16.1): the dialogs of this app are
// controlled from outside, with
// no Radix trigger, so Radix has nothing to give the focus back to. This remembers the element that
// had the focus when the dialog opened and returns it when the dialog closes. If that element is
// gone by then (a menu item, a row that was removed), it does nothing: whoever removed it decides
// where the focus goes. A screen that opens the dialog from such an element passes returnFocusRef
// (the row's [⋮]): it wins over the opener when it is given and connected.
// WebKit does not focus a button that is clicked or tapped: what had the focus is then the <main> around
// it, still connected when the button is gone. So the remembered element gets the focus back only if the
// screen has not given it to another one while the dialog was closing (INV-F9).
export function useOpenerFocus(
  open: boolean,
  returnFocusRef?: React.RefObject<HTMLElement | null>,
) {
  const inRouter = useInRouterContext()
  // The router context is stable for this hook's lifetime; outside a router, no pathname exists.
  // eslint-disable-next-line react-hooks/rules-of-hooks
  const pathname = inRouter ? useLocation().pathname : null
  // React Router 8.5.3 has no public hook for the current router.state. Its UNSAFE context exposes
  // that state synchronously, so close checks the pending destination before the committed
  // pathname while a lazy route loads.
  const dataRouter = useContext(UNSAFE_DataRouterContext)
  const renderedPathname = useRef(pathname)
  const opener = useRef<HTMLElement | null>(null)
  const openerPathname = useRef<string | null>(null)
  useLayoutEffect(() => {
    renderedPathname.current = pathname
    if (open && opener.current === null) {
      if (document.activeElement instanceof HTMLElement) {
        opener.current = document.activeElement
      }
      openerPathname.current = pathname
    }
  }, [open, pathname])
  return useCallback(
    (event: Event) => {
      const remembered = opener.current
      const pathnameWhenOpened = openerPathname.current
      opener.current = null
      openerPathname.current = null
      event.preventDefault()
      if (
        pathnameWhenOpened !== null &&
        (dataRouter?.router.state.navigation.location?.pathname ??
          dataRouter?.router.state.location.pathname ??
          renderedPathname.current) !== pathnameWhenOpened
      ) {
        return
      }
      const preferred = returnFocusRef?.current
      if (preferred?.isConnected) {
        preferred.focus()
        return
      }
      const focused = document.activeElement
      if (focused !== null && focused !== document.body) return
      if (remembered?.isConnected) remembered.focus()
    },
    [dataRouter, returnFocusRef],
  )
}
