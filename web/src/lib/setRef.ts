import type { Ref } from 'react'

/** Assigns a ref of either kind; kept outside components so lint sees no mutation during render. */
export function setRef<T>(ref: Ref<T> | undefined, value: T | null) {
  if (typeof ref === 'function') ref(value)
  else if (ref) (ref as { current: T | null }).current = value
}
