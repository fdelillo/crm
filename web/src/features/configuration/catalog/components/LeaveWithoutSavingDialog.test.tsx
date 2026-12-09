import { useLayoutEffect } from 'react'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import {
  createMemoryRouter,
  Link,
  Outlet,
  RouterProvider,
  useLocation,
} from 'react-router'
import { describe, expect, it } from 'vitest'
import { useUnsavedChangesGuard } from '@/lib/unsavedChanges'
import { LeaveWithoutSavingDialog } from '@/components/LeaveWithoutSavingDialog'

function PersistentLayout() {
  const location = useLocation()

  useLayoutEffect(() => {
    document.querySelector('h1')?.focus()
  }, [location.pathname])

  return (
    <>
      <nav>
        <Link to="/destination">Destino</Link>
      </nav>
      <Outlet />
    </>
  )
}

function EditPage() {
  const blocker = useUnsavedChangesGuard(true)
  return (
    <main>
      <h1 tabIndex={-1}>Edición</h1>
      <LeaveWithoutSavingDialog blocker={blocker} />
    </main>
  )
}

function DestinationPage() {
  return (
    <main>
      <h1 tabIndex={-1}>Destino</h1>
    </main>
  )
}

function renderBlockedNavigation() {
  const router = createMemoryRouter(
    [
      {
        element: <PersistentLayout />,
        children: [
          { path: '/edit', element: <EditPage /> },
          { path: '/destination', element: <DestinationPage /> },
        ],
      },
    ],
    { initialEntries: ['/edit'] },
  )
  return render(<RouterProvider router={router} />)
}

describe('LeaveWithoutSavingDialog', () => {
  // T-003-F102 (003/ui.md §16.1): navigation focuses the destination heading after confirming exit.
  it('keeps focus on the destination heading after confirming Salir', async () => {
    renderBlockedNavigation()
    const user = userEvent.setup()

    await user.click(screen.getByRole('link', { name: 'Destino' }))
    await user.click(await screen.findByRole('button', { name: 'Salir' }))

    expect(
      await screen.findByRole('heading', { name: 'Destino' }),
    ).toHaveFocus()
  })

  // T-003-F102 (003/ui.md §16.1): canceling a blocked navigation restores focus to its link.
  it('returns focus to the persistent link after choosing Quedarme', async () => {
    renderBlockedNavigation()
    const user = userEvent.setup()
    const link = screen.getByRole('link', { name: 'Destino' })

    await user.click(link)
    await user.click(await screen.findByRole('button', { name: 'Quedarme' }))

    expect(link).toHaveFocus()
    expect(screen.getByRole('heading', { name: 'Edición' })).toBeInTheDocument()
  })
})
