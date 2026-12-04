import { screen, within } from '@testing-library/react'
import { beforeAll, describe, expect, it } from 'vitest'
import {
  adminSession,
  operatorSession,
  serveLabels,
  serveSession,
} from '@/test/configuration'
import { buildRenamedLabels } from '@/test/fixtures'
import { renderApp } from '@/test/renderApp'
import { preloadCategoriesModules } from '@/test/categoryScreen'
import { preloadStagesModules } from '@/test/stageScreen'

async function renderSettings() {
  renderApp(['/settings'])
  await screen.findByRole('heading', { level: 1, name: 'Ajustes' })
}

// T-002-F202 (002/ui.md §14.1, FR-008, DD-F12): the "Configuración" section is for every role.
describe('Settings page: Configuración section', () => {
  beforeAll(async () => {
    await preloadStagesModules()
    await preloadCategoriesModules()
  })

  it('links the administrator to the stages screen', async () => {
    serveSession(adminSession())
    await renderSettings()
    const section = screen
      .getByRole('heading', { level: 2, name: 'Configuración' })
      .closest('section')
    expect(section).not.toBeNull()
    expect(
      within(section!).getByRole('link', { name: /Etapas de los proyectos/ }),
    ).toHaveAttribute('href', '/settings/stages')
    expect(
      screen.queryByText('Podés consultarla; solo un administrador la cambia.'),
    ).toBeNull()
    expect(
      screen.getByRole('heading', { level: 2, name: 'Tu empresa' }),
    ).toBeVisible()
  })

  it('shows the operator the same link with a note that only an administrator changes it', async () => {
    serveSession(operatorSession())
    await renderSettings()
    expect(
      screen.getByRole('link', { name: /Etapas de los proyectos/ }),
    ).toBeVisible()
    expect(
      screen.getByText('Podés consultarla; solo un administrador la cambia.'),
    ).toBeVisible()
    expect(screen.queryByRole('heading', { name: 'Tu empresa' })).toBeNull()
  })

  // T-002-F302
  it('links every role to the categories screen from the "Configuración" section', async () => {
    serveSession(adminSession())
    await renderSettings()
    const section = screen
      .getByRole('heading', { level: 2, name: 'Configuración' })
      .closest('section')!
    expect(
      within(section).getByRole('link', {
        name: /Categorías de ingresos y egresos/,
      }),
    ).toHaveAttribute('href', '/settings/categories')
  })

  it('shows the operator the categories link too', async () => {
    serveSession(operatorSession())
    await renderSettings()
    expect(
      screen.getByRole('link', { name: /Categorías de ingresos y egresos/ }),
    ).toHaveAttribute('href', '/settings/categories')
  })

  // T-002-F402
  it('links every role to the catalog from the "Configuración" section', async () => {
    serveSession(adminSession())
    await renderSettings()
    const section = screen
      .getByRole('heading', { level: 2, name: 'Configuración' })
      .closest('section')!
    expect(
      within(section).getByRole('link', { name: 'Catálogo' }),
    ).toHaveAttribute('href', '/settings/catalog')
  })

  it('shows the operator the catalog link too', async () => {
    serveSession(operatorSession())
    await renderSettings()
    expect(screen.getByRole('link', { name: 'Catálogo' })).toHaveAttribute(
      'href',
      '/settings/catalog',
    )
  })

  // T-002-F502
  it('links every role to the names and to the quote conditions', async () => {
    for (const session of [adminSession(), operatorSession()]) {
      serveSession(session)
      const { unmount } = renderApp(['/settings'])
      await screen.findByRole('heading', { level: 1, name: 'Ajustes' })
      expect(
        screen.getByRole('link', { name: 'Nombres personalizados' }),
      ).toHaveAttribute('href', '/settings/labels')
      expect(
        screen.getByRole('link', { name: 'Condiciones de los presupuestos' }),
      ).toHaveAttribute('href', '/settings/quote-defaults')
      unmount()
    }
  })

  it('names the conditions link with the quote of the company', async () => {
    serveLabels({ labels: buildRenamedLabels() })
    await renderSettings()
    expect(
      screen.getByRole('link', { name: 'Condiciones de las cotizaciones' }),
    ).toHaveAttribute('href', '/settings/quote-defaults')
  })
})
