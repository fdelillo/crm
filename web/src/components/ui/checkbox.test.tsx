import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { Checkbox } from './checkbox'

describe('Checkbox', () => {
  // T-003-F102 (003/ui.md §16.1): the whole card label names the keyboard-operable checkbox.
  it('has the card label as its accessible name and toggles with Space', async () => {
    render(
      <label htmlFor="archive-filter">
        <span>Incluir archivados</span>
        <Checkbox id="archive-filter" />
      </label>,
    )
    const checkbox = screen.getByRole('checkbox', {
      name: 'Incluir archivados',
    })
    const user = userEvent.setup()
    checkbox.focus()
    await user.keyboard(' ')
    expect(checkbox).toHaveAttribute('aria-checked', 'true')
    await user.keyboard(' ')
    expect(checkbox).toHaveAttribute('aria-checked', 'false')
  })
})
