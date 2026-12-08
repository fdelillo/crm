import { useRef, useState } from 'react'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { ConfirmDialog } from './ConfirmDialog'

function Harness() {
  const [open, setOpen] = useState(false)
  const menuOpener = useRef<HTMLButtonElement>(null)
  return (
    <>
      <button ref={menuOpener} onClick={() => setOpen(true)}>
        Acciones
      </button>
      <ConfirmDialog
        open={open}
        onOpenChange={setOpen}
        title="Quitar rol"
        description="Se quitará el rol."
        confirmLabel="Confirmar"
        pendingLabel="Confirmando…"
        pending={false}
        returnFocusRef={menuOpener}
        onConfirm={() => setOpen(false)}
      />
    </>
  )
}

describe('ConfirmDialog', () => {
  // T-003-F102 (003/ui.md §16.1): menu-opened confirmations return focus to their opener.
  it('returns focus to the supplied opener reference after cancel', async () => {
    render(<Harness />)
    const user = userEvent.setup()
    await user.click(screen.getByRole('button', { name: 'Acciones' }))
    await user.click(await screen.findByRole('button', { name: 'Cancelar' }))
    expect(screen.getByRole('button', { name: 'Acciones' })).toHaveFocus()
  })

  it('returns focus to the supplied opener reference after Escape', async () => {
    render(<Harness />)
    const user = userEvent.setup()
    await user.click(screen.getByRole('button', { name: 'Acciones' }))
    await screen.findByRole('alertdialog')
    await user.keyboard('{Escape}')
    expect(screen.getByRole('button', { name: 'Acciones' })).toHaveFocus()
  })
})
