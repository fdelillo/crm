import { useLayoutEffect, useRef } from 'react'

// T-002-F202 (002/§14.2 N, §18 "Lista no confirmada", INV-F6): a notice with a button inside may
// disappear while the focus is on that button. After the commit that removes it the focus would be on
// <body>. This remembers, after each commit, whether the focus was inside the element, and when the
// element is gone calls `onGone` once (in the same commit, after the DOM changed) so the caller can
// give the focus to its destination.
export function useFocusHandoff(
  ref: React.RefObject<HTMLElement | null>,
  onGone: () => void,
) {
  const hadFocus = useRef(false)
  const latest = useRef(onGone)
  useLayoutEffect(() => {
    latest.current = onGone
    const element = ref.current
    if (!element && hadFocus.current) latest.current()
    hadFocus.current = Boolean(
      element && element.contains(document.activeElement),
    )
  })
}
