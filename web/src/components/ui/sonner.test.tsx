import { act, render, screen } from '@testing-library/react'
import { toast } from 'sonner'
import { afterEach, describe, expect, it } from 'vitest'
import { Toaster } from './sonner'

describe('Toaster', () => {
  afterEach(() => toast.dismiss())

  it('keeps long messages within the viewport and wraps unbroken text', async () => {
    const message = `Archivaste a «${'L'.repeat(120)}».`
    render(<Toaster theme="light" />)

    act(() => toast.success(message))

    const notification = await screen.findByText(message)
    const toastElement = notification.closest('[data-sonner-toast]')
    expect(toastElement).toHaveClass(
      'max-h-[calc(100dvh-2rem)]',
      'overflow-y-auto',
      '[overflow-wrap:anywhere]',
    )
  })
})
