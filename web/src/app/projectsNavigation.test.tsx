import { readFileSync } from 'node:fs'
import { screen, within } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { describe, expect, it, vi } from 'vitest'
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

// T-004-F602 (004/ui.md §18/§19, WCAG 2.4.11): the bar that names the four destinations may wrap into
// several lines; the page keeps the focused control out from under it, so the real height is published
// where the scrolling of the page can read it, not only where the content padding does.
describe('height of the bottom bar', () => {
  it('is published on the document and used as the scroll margin of the page', async () => {
    const height = vi
      .spyOn(HTMLElement.prototype, 'offsetHeight', 'get')
      .mockReturnValue(121)
    try {
      serveProjects()
      renderApp(['/'])
      await screen.findByRole('heading', { level: 1 })
      expect(
        document.documentElement.style.getPropertyValue('--bottom-nav-height'),
      ).toBe('121px')
    } finally {
      height.mockRestore()
    }
    expect(readFileSync('src/styles/globals.css', 'utf8')).toMatch(
      /scroll-padding-bottom:\s*calc\(\s*var\(--bottom-nav-height[^;]*\+ 1rem\s*\);/u,
    )
  })
})
