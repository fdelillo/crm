import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { Textarea } from './textarea'

// T-004-F602 (NFR-F7, DD-F23): keyboard focus exposes the whole field; pointing keeps native scrolling.
describe('textarea focus visibility', () => {
  it('scrolls the whole field into view on Tab and calls the supplied focus handler', async () => {
    const user = userEvent.setup()
    const onFocus = vi.fn()
    render(<Textarea aria-label="Notas" onFocus={onFocus} />)
    const field = screen.getByRole('textbox', { name: 'Notas' })
    const scroll = vi.spyOn(field, 'scrollIntoView')

    await user.tab()

    expect(field).toHaveFocus()
    expect(scroll).toHaveBeenCalledExactlyOnceWith({ block: 'nearest' })
    expect(onFocus).toHaveBeenCalledOnce()
  })

  it.each(['mouse', 'touch'] as const)(
    'keeps native scrolling after %s focus even when the previous input was a key',
    async (pointerType) => {
      const user = userEvent.setup()
      const onFocus = vi.fn()
      render(
        <>
          <button>Anterior</button>
          <Textarea aria-label="Notas" onFocus={onFocus} />
        </>,
      )
      const field = screen.getByRole('textbox', { name: 'Notas' })
      const scroll = vi.spyOn(field, 'scrollIntoView')
      await user.tab()
      expect(screen.getByRole('button', { name: 'Anterior' })).toHaveFocus()

      if (pointerType === 'mouse') await user.click(field)
      else
        await user.pointer([
          { keys: '[TouchA>]', target: field },
          { keys: '[/TouchA]' },
        ])

      expect(field).toHaveFocus()
      expect(scroll).not.toHaveBeenCalled()
      expect(onFocus).toHaveBeenCalledOnce()
    },
  )
})
