import { screen, within } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { base } from '@/test/company'
import { buildRenamedLabels } from '@/test/fixtures'
import { server } from '@/test/msw/server'
import {
  adminProjectSession,
  operatorProjectSession,
  serveProjects,
} from '@/test/projects'
import { buildSessionInfo } from '@/test/fixtures'
import { renderApp } from '@/test/renderApp'

const links = () =>
  within(
    screen.getByRole('navigation', { name: 'Navegación principal' }),
  ).getAllByRole('link')

// T-004-F101 (004/§4 Shell, S-F7): a fourth destination named after the company's own word for projects.
describe('projects destination in the main navigation', () => {
  it.each([
    ['administrator', adminProjectSession],
    ['operator', operatorProjectSession],
  ])(
    'appears between Agenda and Ajustes for the %s',
    async (_role, session) => {
      serveProjects({ session: session() })
      renderApp(['/'])
      await screen.findByRole('heading', { level: 1 })
      expect(links().map((link) => link.textContent)).toEqual([
        'Inicio',
        'Agenda',
        'Proyectos',
        'Ajustes',
      ])
      expect(screen.getByRole('link', { name: 'Proyectos' })).toHaveAttribute(
        'href',
        '/projects',
      )
    },
  )

  it('uses the configured plural, so Obras replaces Proyectos', async () => {
    serveProjects()
    server.use(
      http.get(`${base}/settings/labels`, () =>
        HttpResponse.json(buildRenamedLabels()),
      ),
    )
    renderApp(['/'])
    expect(await screen.findByRole('link', { name: 'Obras' })).toHaveAttribute(
      'href',
      '/projects',
    )
    expect(screen.queryByRole('link', { name: 'Proyectos' })).toBeNull()
  })

  it('is hidden when the session cannot manage projects (UX only; the server decides)', async () => {
    serveProjects({
      session: buildSessionInfo({
        user: adminProjectSession().user,
        permissions: ['customers.manage'],
      }),
    })
    renderApp(['/'])
    await screen.findByRole('link', { name: 'Agenda' })
    expect(screen.queryByRole('link', { name: 'Proyectos' })).toBeNull()
  })
})
