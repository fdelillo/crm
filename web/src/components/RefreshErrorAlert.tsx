import { useEffect, useLayoutEffect, useRef } from 'react'
import { FormAlert } from './FormAlert'

export interface RefreshErrorAlertProps {
  title: string
  // A read is on its way: the one of the retry or another one of the same data.
  reading: boolean
  onRetry: () => void
  // The heading that stays when the notice goes; it needs tabIndex -1.
  headingId: string
}

// 004/INV-F9, DD-F22: the refresh of data that is already on screen failed. When a later read recovers,
// the notice goes and takes its button away: a focus that was on it, or that left the button for nothing
// during the read, goes to the heading. A focus that the person took elsewhere stays there.
export function RefreshErrorAlert({
  title,
  reading,
  onRetry,
  headingId,
}: RefreshErrorAlertProps) {
  const notice = useRef<HTMLDivElement>(null)
  const retry = useRef<HTMLButtonElement>(null)
  const leftForNothing = useRef(false)

  useEffect(() => {
    // The read ended and the notice is still here: it failed again, and nobody waits for it.
    if (!reading) {
      leftForNothing.current = false
      return
    }
    const onFocusOut = (event: FocusEvent) => {
      // When the window loses the focus, the button is still the active element: that is not leaving it.
      if (
        event.target === retry.current &&
        event.relatedTarget === null &&
        document.activeElement !== retry.current
      )
        leftForNothing.current = true
    }
    const onFocusIn = () => {
      leftForNothing.current = false
    }
    document.addEventListener('focusout', onFocusOut)
    document.addEventListener('focusin', onFocusIn)
    return () => {
      document.removeEventListener('focusout', onFocusOut)
      document.removeEventListener('focusin', onFocusIn)
    }
  }, [reading])

  // React runs this cleanup before it takes the notice out of the document, while it still has the focus.
  useLayoutEffect(() => {
    const element = notice.current
    return () => {
      const active = document.activeElement
      if (
        element?.contains(active) ||
        (leftForNothing.current && active === document.body)
      )
        document.getElementById(headingId)?.focus()
    }
  }, [headingId])

  return (
    <div ref={notice}>
      <FormAlert
        variant="warning"
        title={title}
        action={{ label: 'Reintentar', onClick: onRetry }}
        actionRef={retry}
      />
    </div>
  )
}
