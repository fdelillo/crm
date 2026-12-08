import { useState } from 'react'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import {
  MemoryRouter,
  BrowserRouter,
  createMemoryRouter,
  Outlet,
  RouterProvider,
  ScrollRestoration,
  Route,
  Routes,
  useLocation,
  useNavigate,
} from 'react-router'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useHistoryStateValue } from './useHistoryStateValue'

let agendaMountCount = 0

function Agenda() {
  const location = useLocation()
  const [search, setSearch] = useHistoryStateValue('partySearch', '')
  const [mountCount] = useState(() => ++agendaMountCount)
  const navigate = useNavigate()
  return (
    <main>
      <output aria-label="search value">{search}</output>
      <output aria-label="location state">
        {JSON.stringify(location.state)}
      </output>
      <output aria-label="location url">
        {location.pathname + location.search}
      </output>
      <output aria-label="mount count">{mountCount}</output>
      <button onClick={() => setSearch('per')}>Escribir per</button>
      <button onClick={() => setSearch('pere')}>Escribir pere</button>
      <button onClick={() => navigate('/parties/x')}>Abrir ficha</button>
      <button onClick={() => navigate(-1)}>Volver</button>
    </main>
  )
}

function OtherPage() {
  const navigate = useNavigate()
  return <button onClick={() => navigate(-1)}>Volver atrás</button>
}

function Layout() {
  return (
    <>
      <Outlet />
      <ScrollRestoration />
    </>
  )
}

function renderRouter(
  initialEntries: Parameters<typeof MemoryRouter>[0]['initialEntries'],
) {
  const router = createMemoryRouter(
    [
      {
        element: <Layout />,
        children: [
          { path: '/before', element: <OtherPage /> },
          { path: '/parties', element: <Agenda /> },
          { path: '/parties/x', element: <OtherPage /> },
        ],
      },
    ],
    { initialEntries },
  )
  return render(<RouterProvider router={router} />)
}

describe('useHistoryStateValue', () => {
  beforeEach(() => {
    agendaMountCount = 0
  })

  // T-003-F102 (003/ADR-033, INV-F1): keep personal search text out of the SPA URL.
  it('sets the value in location state without changing the URL or remounting', async () => {
    renderRouter([
      {
        pathname: '/parties',
        search: '?role=supplier',
        state: { keep: 'yes' },
      },
    ])
    const user = userEvent.setup()

    expect(screen.getByLabelText('search value')).toHaveTextContent('')
    const scrollTo = vi.spyOn(window, 'scrollTo').mockClear()
    await user.click(screen.getByRole('button', { name: 'Escribir per' }))

    expect(screen.getByLabelText('location state')).toHaveTextContent(
      JSON.stringify({ keep: 'yes', partySearch: 'per' }),
    )
    expect(screen.getByLabelText('location url')).toHaveTextContent(
      '/parties?role=supplier',
    )
    expect(screen.getByLabelText('mount count')).toHaveTextContent('1')
    expect(scrollTo).not.toHaveBeenCalled()
  })

  // T-003-F102 (003/ADR-033, S-F2): back restores the search without putting it in the URL.
  it('restores the value after navigating to a detail and back', async () => {
    renderRouter([{ pathname: '/parties', search: '?role=supplier' }])
    const user = userEvent.setup()
    await user.click(screen.getByRole('button', { name: 'Escribir per' }))
    await user.click(screen.getByRole('button', { name: 'Abrir ficha' }))
    await user.click(screen.getByRole('button', { name: 'Volver atrás' }))

    expect(screen.getByLabelText('search value')).toHaveTextContent('per')
  })

  // T-003-F102 (003/ADR-033, INV-F1): replacing the entry keeps repeated input out of browser history.
  it('replaces the current entry so repeated writes do not grow the history', async () => {
    renderRouter([
      '/before',
      { pathname: '/parties', search: '?role=supplier' },
    ])
    const user = userEvent.setup()
    await user.click(screen.getByRole('button', { name: 'Escribir per' }))
    await user.click(screen.getByRole('button', { name: 'Escribir pere' }))
    await user.click(screen.getByRole('button', { name: 'Volver' }))

    expect(
      screen.getByRole('button', { name: 'Volver atrás' }),
    ).toBeInTheDocument()
  })

  // T-003-F102 (003/ADR-033, S-F2): browser history state survives a reload with the URL unchanged.
  it('restores the settled value from browser history state after the router remounts', async () => {
    window.history.replaceState(null, '', '/parties?role=supplier')
    const firstRender = render(
      <BrowserRouter>
        <Routes>
          <Route path="/parties" element={<Agenda />} />
        </Routes>
      </BrowserRouter>,
    )
    const user = userEvent.setup()
    await user.click(screen.getByRole('button', { name: 'Escribir per' }))
    expect(window.history.state.usr).toEqual({ partySearch: 'per' })

    firstRender.unmount()
    render(
      <BrowserRouter>
        <Routes>
          <Route path="/parties" element={<Agenda />} />
        </Routes>
      </BrowserRouter>,
    )
    expect(screen.getByLabelText('search value')).toHaveTextContent('per')
    expect(window.location.pathname + window.location.search).toBe(
      '/parties?role=supplier',
    )
  })
})
