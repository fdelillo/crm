import type { Ref } from 'react'

// T-004-F102 (004/ui.md §16.2): the read states and paging controls that presentation components
// receive. Structural on purpose: shared components never import api/ types.
export interface PresentedMessage {
  title: string
  description?: string
  retryable: boolean
  requestId?: string
}

export type ReadState<T> =
  | { status: 'idle' }
  | { status: 'loading' }
  | { status: 'empty' }
  | { status: 'error'; message: PresentedMessage; onRetry: () => void }
  | {
      status: 'success'
      value: T
      refreshing: boolean
      refreshError?: PresentedMessage
    }

export interface PageActions {
  hasMore: boolean
  pending: boolean
  error: PresentedMessage | null
  onMore: () => void
  onRetry: () => void
  buttonRef: Ref<HTMLButtonElement>
  headingRef: Ref<HTMLHeadingElement>
  retryRef: Ref<HTMLButtonElement>
  // The first row that this page added, so the focus can land on it (INV-F9).
  firstNewId: string | null
  firstNewRef: Ref<HTMLElement>
  announcement: string
}
