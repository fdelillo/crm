import { useRef, useState } from 'react'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { ConfirmDialog } from './ConfirmDialog'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from './ui/dropdown-menu'

function RowMenuHarness() {
  const [open, setOpen] = useState(false)
  const menuButton = useRef<HTMLButtonElement>(null)
  return (
    <>
      <DropdownMenu>
        <DropdownMenuTrigger ref={menuButton}>
          Acciones de la fila
        </DropdownMenuTrigger>
        <DropdownMenuContent>
          <DropdownMenuItem onSelect={() => setOpen(true)}>
            Quitar rol
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
      <ConfirmDialog
        open={open}
        onOpenChange={setOpen}
        title="Quitar rol"
        description="Se quitará el rol."
        confirmLabel="Confirmar"
        pendingLabel="Confirmando…"
        pending={false}
        returnFocusRef={menuButton}
        onConfirm={() => setOpen(false)}
      />
    </>
  )
}

async function openFromMenu() {
  render(<RowMenuHarness />)
  const user = userEvent.setup()
  const menuButton = screen.getByRole('button', { name: 'Acciones de la fila' })
  menuButton.focus()
  await user.keyboard('{Enter}')
  await user.keyboard('{Enter}')
  await screen.findByRole('alertdialog')
  return { user, menuButton }
}

describe('ConfirmDialog', () => {
  // T-003-F102 (003/ui.md §16.1): return focus after keyboard activation of Cancelar.
  it('returns focus to the row menu trigger after keyboard cancellation', async () => {
    const { user, menuButton } = await openFromMenu()
    await screen.findByRole('button', { name: 'Cancelar' })
    await user.keyboard('{Enter}')
    expect(menuButton).toHaveFocus()
  })

  // T-003-F102 (003/ui.md §16.1): return focus to the row menu trigger after Escape.
  it('returns focus to the row menu trigger after Escape', async () => {
    const { user, menuButton } = await openFromMenu()
    await user.keyboard('{Escape}')
    expect(menuButton).toHaveFocus()
  })

  // T-003-F102 (003/ui.md §16.1): return focus to the row menu trigger after pointer dismissal.
  it('returns focus to the row menu trigger after pointer cancellation', async () => {
    const { user, menuButton } = await openFromMenu()
    await user.click(await screen.findByRole('button', { name: 'Cancelar' }))
    expect(menuButton).toHaveFocus()
  })
})
