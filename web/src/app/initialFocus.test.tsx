import { act, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useRef, useState } from 'react'
import { useLocation } from 'react-router'
import { http, HttpResponse } from 'msw'
import { beforeEach, describe, expect, it } from 'vitest'
import { useInitialFocus } from '@/lib/initialFocus'
import { renderApp } from '@/test/renderApp'
import { buildSessionInfo, buildTenant } from '@/test/fixtures'
import { server } from '@/test/msw/server'

const base = 'https://localhost:5173/api/v1'

beforeEach(() =>
  server.use(
    http.get(`${base}/me`, () => HttpResponse.json(buildSessionInfo())),
    http.get(`${base}/tenant`, () => HttpResponse.json(buildTenant())),
  ),
)

// T-003-F205 (003/DD-F21, 003/INV-F13; INV-F10): RootLayout applies a screen's
// declared arrival target once, and keeps the existing heading behavior otherwise.
function InitialFocusPage({
  declaration = true,
  targetAvailable = true,
  targetDisconnected = false,
}: {
  declaration?: boolean
  targetAvailable?: boolean
  targetDisconnected?: boolean
}) {
  const fieldRef = useRef<HTMLInputElement>(null)
  const disconnectedTarget = useRef(document.createElement('input'))
  const [replaced, setReplaced] = useState(false)
  useInitialFocus(
    declaration
      ? () =>
          targetDisconnected
            ? disconnectedTarget.current
            : targetAvailable
              ? fieldRef.current
              : null
      : null,
  )
  return (
    <>
      <h1 key={replaced ? 'replacement' : 'initial'}>
        {replaced ? 'Pantalla reemplazada' : 'Prueba de foco'}
      </h1>
      <label>
        Campo de prueba
        {targetAvailable && <input ref={fieldRef} />}
      </label>
      <button
        onClick={() => {
          if (document.activeElement instanceof HTMLElement) {
            document.activeElement.blur()
          }
          setReplaced(true)
        }}
      >
        Reemplazar pantalla
      </button>
    </>
  )
}

function PersistentFocusPage() {
  useInitialFocus(() => document.querySelector('main'))
  return <h1>Destino persistente de prueba</h1>
}

describe('screen declared initial focus', () => {
  it('uses the declared target on navigation and keeps it after the DOM observer runs', async () => {
    renderApp(['/'], { protectedPage: <InitialFocusPage /> })
    await userEvent.click(await screen.findByRole('link', { name: 'Ajustes' }))
    await userEvent.click(await screen.findByRole('link', { name: 'Usuarios' }))

    const field = await screen.findByRole('textbox', {
      name: 'Campo de prueba',
    })
    await waitFor(() => expect(field).toHaveFocus())
    expect(
      screen.getByRole('heading', { name: 'Prueba de foco' }),
    ).not.toHaveAttribute('tabindex')
    expect(document.title).toBe('Prueba de foco · Empresa de prueba')
  })

  it('uses the declared target under StrictMode', async () => {
    renderApp(['/'], {
      protectedPage: <InitialFocusPage />,
      strictMode: true,
    })
    await userEvent.click(await screen.findByRole('link', { name: 'Ajustes' }))
    await userEvent.click(await screen.findByRole('link', { name: 'Usuarios' }))

    await waitFor(() =>
      expect(
        screen.getByRole('textbox', { name: 'Campo de prueba' }),
      ).toHaveFocus(),
    )
  })

  it.each([
    ['no declaration', { declaration: false, targetAvailable: true }],
    ['a null target', { declaration: true, targetAvailable: false }],
    [
      'a disconnected target',
      { declaration: true, targetAvailable: false, targetDisconnected: true },
    ],
  ])('focuses the heading for %s', async (_case, options) => {
    renderApp(['/'], {
      protectedPage: <InitialFocusPage {...options} />,
    })
    await userEvent.click(await screen.findByRole('link', { name: 'Ajustes' }))
    await userEvent.click(await screen.findByRole('link', { name: 'Usuarios' }))

    const heading = await screen.findByRole('heading', {
      name: 'Prueba de foco',
    })
    await waitFor(() => expect(heading).toHaveFocus())
  })

  it('applies the declaration on a direct document load after the session arrives', async () => {
    renderApp(['/settings/users'], { protectedPage: <InitialFocusPage /> })

    await waitFor(() =>
      expect(
        screen.getByRole('textbox', { name: 'Campo de prueba' }),
      ).toHaveFocus(),
    )
  })

  it('uses the declaration when returning from a render error screen', async () => {
    function ConditionalPage() {
      const location = useLocation()
      if (location.search === '?broken') throw new Error('Test render failure')
      return <InitialFocusPage />
    }

    const { router } = renderApp(['/settings/users?broken'], {
      protectedPage: <ConditionalPage />,
    })
    await screen.findByRole('heading', {
      name: 'Algo salió mal al mostrar esta pantalla',
    })
    await act(() => router.navigate('/settings/users'))
    await waitFor(() =>
      expect(
        screen.getByRole('textbox', { name: 'Campo de prueba' }),
      ).toHaveFocus(),
    )
  })

  it('retires the declaration when navigating to a screen that uses its heading', async () => {
    const { router } = renderApp(['/settings/users'], {
      protectedPage: <InitialFocusPage />,
    })
    await waitFor(() =>
      expect(
        screen.getByRole('textbox', { name: 'Campo de prueba' }),
      ).toHaveFocus(),
    )
    await act(() => router.navigate('/settings'))
    await waitFor(() =>
      expect(screen.getByRole('heading', { name: 'Ajustes' })).toHaveFocus(),
    )
  })

  it('does not reuse a declaration after its screen unmounts', async () => {
    const { router } = renderApp(['/settings/users'], {
      protectedPage: <PersistentFocusPage />,
    })
    await screen.findByRole('heading', {
      name: 'Destino persistente de prueba',
    })
    await act(() => router.navigate('/settings'))
    await waitFor(() =>
      expect(screen.getByRole('heading', { name: 'Ajustes' })).toHaveFocus(),
    )
  })

  it('does not reapply a declaration after the screen is replaced in place', async () => {
    renderApp(['/settings/users'], {
      protectedPage: <InitialFocusPage />,
    })
    const field = await screen.findByRole('textbox', {
      name: 'Campo de prueba',
    })
    await waitFor(() => expect(field).toHaveFocus())
    await userEvent.click(
      screen.getByRole('button', { name: 'Reemplazar pantalla' }),
    )
    const replacement = await screen.findByRole('heading', {
      name: 'Pantalla reemplazada',
    })
    await waitFor(() => expect(replacement).toHaveFocus())
  })

  it('does not move focus for a later DOM change', async () => {
    renderApp(['/settings/users'], { protectedPage: <InitialFocusPage /> })
    const field = await screen.findByRole('textbox', {
      name: 'Campo de prueba',
    })
    await waitFor(() => expect(field).toHaveFocus())

    await act(async () => {
      const toast = document.createElement('div')
      toast.setAttribute('role', 'status')
      toast.textContent = 'Aviso nuevo'
      document.body.append(toast)
    })
    expect(field).toHaveFocus()
  })
})
