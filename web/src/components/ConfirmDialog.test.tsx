import { useRef, useState } from 'react'
import { act, fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { createMemoryRouter } from 'react-router'
import { RouterProvider } from 'react-router/dom'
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

function RoutedConfirmDialogHarness() {
  const [open, setOpen] = useState(false)
  return (
    <>
      <button onClick={() => setOpen(true)}>Abrir confirmación</button>
      <ConfirmDialog
        open={open}
        onOpenChange={setOpen}
        title="Confirmar acción"
        description="Se realizará una acción."
        confirmLabel="Confirmar"
        pendingLabel="Confirmando…"
        pending={false}
        onConfirm={() => setOpen(false)}
      />
    </>
  )
}

function DestinationPage() {
  return <h1>Destino</h1>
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
  // T-003-F102 (003/ui.md §16.1): a same-path history-state replacement preserves the opener.
  it('returns focus to the opener after replacing the current location state', async () => {
    const router = createMemoryRouter(
      [{ path: '/parties', element: <RoutedConfirmDialogHarness /> }],
      { initialEntries: ['/parties?role=supplier'] },
    )
    render(<RouterProvider router={router} />)
    const user = userEvent.setup()
    const opener = screen.getByRole('button', { name: 'Abrir confirmación' })

    await user.click(opener)
    await screen.findByRole('alertdialog')
    const location = router.state.location
    await act(async () => {
      await router.navigate(location, {
        replace: true,
        state: { partySearch: 'per' },
      })
    })
    await user.click(await screen.findByRole('button', { name: 'Cancelar' }))

    expect(opener).toHaveFocus()
  })

  // T-003-F102 (003/ui.md §16.1): a pending lazy destination owns focus after navigation starts.
  it('does not return focus to the opener while a lazy destination is still loading', async () => {
    let resolveLazy!: (routeModule: {
      Component: typeof DestinationPage
    }) => void
    const lazyRoute = new Promise<{ Component: typeof DestinationPage }>(
      (resolve) => {
        resolveLazy = resolve
      },
    )
    const router = createMemoryRouter(
      [
        { path: '/parties', element: <RoutedConfirmDialogHarness /> },
        { path: '/destination', lazy: () => lazyRoute },
      ],
      { initialEntries: ['/parties'] },
    )
    render(<RouterProvider router={router} />)
    const user = userEvent.setup()
    const opener = screen.getByRole('button', { name: 'Abrir confirmación' })

    await user.click(opener)
    await screen.findByRole('alertdialog')
    let pendingNavigation: Promise<void> | undefined
    act(() => {
      pendingNavigation = router.navigate('/destination')
    })
    expect(router.state.location.pathname).toBe('/parties')
    expect(router.state.navigation.location?.pathname).toBe('/destination')

    await user.click(await screen.findByRole('button', { name: 'Cancelar' }))
    expect(opener).not.toHaveFocus()

    await act(async () => {
      resolveLazy({ Component: DestinationPage })
      await pendingNavigation
    })
    expect(
      await screen.findByRole('heading', { name: 'Destino' }),
    ).toBeInTheDocument()
  })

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

  // T-004-F602 (004/ui.md §18, "diálogo alto"): on a screen as short as a phone at 400 % zoom the
  // confirmation stays inside the viewport and its content scrolls, so "Cancelar" is never cut off.
  it('fits a short viewport and scrolls its content instead of overflowing the screen', async () => {
    render(
      <ConfirmDialog
        open
        onOpenChange={() => undefined}
        title="¿Archivar este proyecto?"
        description="Deja de aparecer en las listas habituales."
        confirmLabel="Archivar"
        pendingLabel="Archivando…"
        pending={false}
        onConfirm={() => undefined}
      />,
    )
    expect(await screen.findByRole('alertdialog')).toHaveClass(
      'max-h-[calc(100dvh-2rem)]',
      'overflow-y-auto',
    )
  })
})

// WebKit does not focus a button that is clicked or tapped: the <main> around it has the focus when the
// dialog opens. fireEvent.click reproduces that, because it does not move the focus either.
describe('ConfirmDialog opened by a click that does not focus its button', () => {
  function RemovalHarness({ handsFocusOver }: { handsFocusOver: boolean }) {
    const [open, setOpen] = useState(false)
    const [removed, setRemoved] = useState(false)
    const removeButton = useRef<HTMLButtonElement>(null)
    const addButton = useRef<HTMLButtonElement>(null)
    const returnFocus = useRef<HTMLElement | null>(null)
    return (
      <main tabIndex={-1}>
        {!removed && (
          <button
            ref={removeButton}
            onClick={() => {
              returnFocus.current = removeButton.current
              setOpen(true)
            }}
          >
            Quitar rol de Proveedor
          </button>
        )}
        <button ref={addButton}>Agregar rol</button>
        <ConfirmDialog
          open={open}
          onOpenChange={setOpen}
          title="¿Quitar el rol?"
          description="Se quitará el rol."
          confirmLabel="Quitar rol"
          pendingLabel="Quitando…"
          pending={false}
          returnFocusRef={returnFocus}
          onConfirm={() => {
            setRemoved(true)
            setOpen(false)
            if (handsFocusOver) queueMicrotask(() => addButton.current?.focus())
          }}
        />
      </main>
    )
  }
  const open = async () => {
    screen.getByRole('main').focus()
    fireEvent.click(
      screen.getByRole('button', { name: 'Quitar rol de Proveedor' }),
    )
    await screen.findByRole('alertdialog')
  }
  const settle = () =>
    act(() => new Promise((resolve) => setTimeout(resolve, 50)))

  it('leaves the focus where the screen put it when the button is gone', async () => {
    render(<RemovalHarness handsFocusOver />)
    await open()
    fireEvent.click(screen.getByRole('button', { name: 'Quitar rol' }))
    await settle()
    expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Agregar rol' })).toHaveFocus()
  })

  it('returns the focus to what had it when nobody else took it', async () => {
    render(<RemovalHarness handsFocusOver={false} />)
    await open()
    fireEvent.click(screen.getByRole('button', { name: 'Quitar rol' }))
    await settle()
    expect(screen.getByRole('main')).toHaveFocus()
  })

  it('returns the focus to the button when it is still there', async () => {
    render(<RemovalHarness handsFocusOver={false} />)
    await open()
    fireEvent.click(screen.getByRole('button', { name: 'Cancelar' }))
    await settle()
    expect(
      screen.getByRole('button', { name: 'Quitar rol de Proveedor' }),
    ).toHaveFocus()
  })
})
