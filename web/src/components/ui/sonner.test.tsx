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
      'max-h-[calc(100dvh-var(--toast-bottom)-1rem)]',
      'overflow-y-auto',
      '[overflow-wrap:anywhere]',
    )
  })

  // 001/DD-F37: the geometry is checked in a real browser (e2e/shell-layout.spec.ts).
  it('rests on the bottom bar at the widths sonner calls mobile and above them', async () => {
    render(<Toaster theme="light" />)

    act(() => toast.success('Guardamos los cambios.'))

    const notification = await screen.findByText('Guardamos los cambios.')
    const list = notification.closest<HTMLElement>('[data-sonner-toaster]')!
    expect(list.style.getPropertyValue('--offset-bottom')).toBe(
      'var(--toast-bottom)',
    )
    expect(list.style.getPropertyValue('--mobile-offset-bottom')).toBe(
      'var(--toast-bottom)',
    )
  })
})
