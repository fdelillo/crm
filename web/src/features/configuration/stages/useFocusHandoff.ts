import { useEffect, useLayoutEffect, useRef } from 'react'

const interactive =
  'a[href], button, input, select, textarea, summary, [contenteditable], [role="button"], [role="menuitem"]'

// The focus is "lost" when nobody has it: <body>, null, or a container that exists only to keep the
// focus inside a layer (tabIndex=-1 and not a control, like the content of a Radix dialog).
function isLost(active: Element | null) {
  if (!active || active === document.body) return true
  return (
    active.getAttribute('tabindex') === '-1' && !active.matches(interactive)
  )
}

// T-002-F202 (002/§14.2 N, §18 "Lista no confirmada", INV-F6): a notice with a button inside may
// change while the focus is on that button. The button is disabled while it reads, and a browser takes
// the focus away from a disabled button (to <body>, or to the container of a dialog), so a photo of
// `document.activeElement` after each commit is not enough. This follows who OWNS the focus with events:
//  - the element owns it when the focus (or a pointer) enters it;
//  - it stops owning it only when the person chooses a control outside it (a focus on a control or a
//    press outside). Losing the focus to <body>, null or a fallback container keeps the ownership.
// With the ownership and the focus lost:
//  - when the element is gone, `onGone` is called once, in the same commit, after the DOM changed;
//  - while the element stays, the focus goes back to its first enabled button as soon as there is one
//    (the read failed again and "Reintentar" is enabled).
// A control the person chose is never taken (INV-F6).
export function useFocusHandoff(
  ref: React.RefObject<HTMLElement | null>,
  onGone: () => void,
) {
  const owns = useRef(false)
  const latest = useRef(onGone)

  useEffect(() => {
    const inside = (target: EventTarget | null) =>
      target instanceof Node && Boolean(ref.current?.contains(target))
    const onFocusIn = (event: FocusEvent) => {
      if (inside(event.target)) owns.current = true
      else if (event.target instanceof Element && !isLost(event.target))
        owns.current = false
    }
    // Safari does not focus a button when it is pressed: the press is the choice.
    const onPointerDown = (event: Event) => {
      owns.current = inside(event.target)
    }
    document.addEventListener('focusin', onFocusIn)
    document.addEventListener('pointerdown', onPointerDown, true)
    return () => {
      document.removeEventListener('focusin', onFocusIn)
      document.removeEventListener('pointerdown', onPointerDown, true)
    }
  }, [ref])

  useLayoutEffect(() => {
    latest.current = onGone
    const element = ref.current
    const active = document.activeElement
    if (element?.contains(active)) owns.current = true
    if (!owns.current) return
    if (!element) {
      owns.current = false
      if (isLost(active)) latest.current()
      return
    }
    if (isLost(active))
      element.querySelector<HTMLElement>('button:not(:disabled)')?.focus()
  })
}
