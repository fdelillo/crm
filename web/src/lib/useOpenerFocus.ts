import {
  useCallback,
  useContext,
  useEffect,
  useLayoutEffect,
  useRef,
} from 'react'
import {
  UNSAFE_DataRouterContext,
  useInRouterContext,
  useLocation,
} from 'react-router'

// T-002-F103 (002/§16.1, INV-F10 de 001): the dialogs of this app are controlled from outside, with
// no Radix trigger, so Radix has nothing to give the focus back to. This remembers the element that
// had the focus when the dialog opened and returns it when the dialog closes. If that element is
// gone by then (a menu item, a row that was removed), it does nothing: whoever removed it decides
// where the focus goes. A screen that opens the dialog from such an element passes returnFocusRef
// (the row's [⋮]): it wins over the opener when it is given and connected.
export function useOpenerFocus(
  open: boolean,
  returnFocusRef?: React.RefObject<HTMLElement | null>,
) {
  const inRouter = useInRouterContext()
  // The router context is stable for this hook's lifetime; outside a router, no location key exists.
  // eslint-disable-next-line react-hooks/rules-of-hooks
  const locationKey = inRouter ? useLocation().key : null
  const dataRouter = useContext(UNSAFE_DataRouterContext)
  const currentLocationKey = useRef(locationKey)
  const opener = useRef<HTMLElement | null>(null)
  const openerLocationKey = useRef<string | null>(null)
  const wasOpen = useRef(false)
  useEffect(() => {
    if (!dataRouter) return
    return dataRouter.router.subscribe((state) => {
      currentLocationKey.current = state.location.key
    })
  }, [dataRouter])
  useLayoutEffect(() => {
    currentLocationKey.current = locationKey
    if (open && !wasOpen.current) {
      if (document.activeElement instanceof HTMLElement) {
        opener.current = document.activeElement
      }
      openerLocationKey.current = locationKey
    }
    wasOpen.current = open
  }, [open, locationKey])
  return useCallback(
    (event: Event) => {
      const remembered = opener.current
      const locationWhenOpened = openerLocationKey.current
      opener.current = null
      openerLocationKey.current = null
      event.preventDefault()
      if (
        locationWhenOpened !== null &&
        currentLocationKey.current !== locationWhenOpened
      ) {
        return
      }
      const preferred = returnFocusRef?.current
      const element = preferred?.isConnected ? preferred : remembered
      if (element?.isConnected) element.focus()
    },
    [returnFocusRef],
  )
}
