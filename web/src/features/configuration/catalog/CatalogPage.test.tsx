import { act, screen, waitFor, within } from '@testing-library/react'
import userEvent, { type UserEvent } from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { afterEach, beforeAll, describe, expect, it, vi } from 'vitest'
import { base, problemResponse } from '@/test/company'
import {
  adminSession,
  operatorSession,
  serveCatalog,
  screenCatalogOneArchived,
  type CatalogServer,
  type CatalogServerOptions,
  buildCatalogItem,
} from '@/test/configuration'
import {
  invalidateCatalogList,
  preloadCatalogModules,
  renderCatalogApp,
} from '@/test/catalogScreen'
import { gate } from '@/test/gate'
import { server } from '@/test/msw/server'
import { renderApp } from '@/test/renderApp'
import { describeCatalogPrice } from './labels'

const title = 'Catálogo'
const forbiddenTitle = 'No tenés acceso a esta sección'

async function renderCatalog(options?: CatalogServerOptions) {
  const view = renderCatalogApp('/settings/catalog', options)
  await screen.findByRole('heading', { level: 1, name: title })
  await screen.findByRole('list')
  return view
}

const newItemLink = () => screen.getByRole('link', { name: '+ Nuevo ítem' })
const archivedToggle = (count: number) =>
  screen.getByRole('button', { name: `Ver archivados (${count})` })
const restoreButton = (name: string) =>
  screen.getByRole('button', { name: `Restaurar ${name}` })
const restoringButton = (name: string) =>
  screen.getByRole('button', { name: `Restaurando… ${name}` })
const restoredToast = (name: string) => `Restauraste «${name}».`
const unavailable = /El servicio no está disponible en este momento\./
const writesOf = (state: CatalogServer, suffix: string) =>
  state.writes.filter((write) => write.call.endsWith(suffix))
// The active list is the first <ul> of the page: archived cards also have a link on their name.
const activeList = () =>
  within(screen.getByRole('main')).getAllByRole('list')[0]!
const activeNames = () =>
  within(activeList())
    .getAllByRole('link')
    .map((link) => link.textContent)

/** Opens Archivados and returns the user, so the next click is on a "Restaurar". */
async function openArchived(user: UserEvent, count: number) {
  await user.click(archivedToggle(count))
}

// T-002-F402 (Historia 4, FR-005, FR-008, BR-F1, BR-F8, BR-F12, INV-F6, INV-F8, INV-F13, DD-F7, DD-F17).
describe('CatalogPage', () => {
  beforeAll(preloadCatalogModules)
  afterEach(() => {
    vi.restoreAllMocks()
  })

  describe('reading', () => {
    it('shows a busy region while the catalog loads', async () => {
      serveCatalog()
      // Held, then released (also when an assertion fails): aborting a mocked response still in flight
      // at cleanup lets the next test's request to the same origin skip MSW (MSW 3 intercepts at the socket).
      const held = gate()
      server.use(
        http.get(`${base}/catalog-items`, async () => {
          await held.opened // falls through to the served list
        }),
      )
      renderApp(['/settings/catalog'])
      const region = { name: 'Cargando el catálogo' }
      try {
        expect(await screen.findByRole('region', region)).toHaveAttribute(
          'aria-busy',
          'true',
        )
      } finally {
        held.open()
      }
      await waitFor(() =>
        expect(screen.queryByRole('region', region)).not.toBeInTheDocument(),
      )
    })

    // T-002-F604 (DD-F18 step 1, INV-F14): a long list does not build one formatter per row.
    it('shows 200 cards with their price described and builds at most one formatter per currency', async () => {
      const items = Array.from({ length: 200 }, (_, index) =>
        buildCatalogItem({
          name: `Ítem de la lista larga ${String(index).padStart(3, '0')}`,
          reference_price:
            index % 5 === 4
              ? null
              : {
                  amount_cents: 100000 + index * 100,
                  currency: index % 2 ? 'USD' : 'ARS',
                },
        }),
      )
      serveCatalog({ items })
      const constructed = vi.spyOn(Intl, 'NumberFormat')
      renderApp(['/settings/catalog'])
      await screen.findByRole('heading', { level: 1, name: title })
      await screen.findByText(items[0]!.name)

      const cards = within(activeList()).getAllByRole('listitem')
      expect(cards).toHaveLength(200)
      // Counted before the oracle below, which formats prices too.
      const created = constructed.mock.calls.filter(
        ([, options]) => options?.style === 'currency',
      )
      for (const [index, card] of cards.entries()) {
        const item = items.find((candidate) =>
          card.textContent?.startsWith(candidate.name),
        )!
        expect(item, `card ${index}`).toBeDefined()
        expect(card.textContent).toContain(describeCatalogPrice(item))
      }
      expect(created.length).toBeLessThanOrEqual(2)
    })

    it('offers to retry with the error code when the list cannot be read', async () => {
      serveCatalog()
      server.use(
        http.get(`${base}/catalog-items`, () =>
          problemResponse('internal', 500, { instance: 'req-123' }),
        ),
      )
      const user = userEvent.setup()
      renderApp(['/settings/catalog'])
      expect(
        await screen.findByText('No pudimos cargar el catálogo.'),
      ).toBeVisible()
      expect(screen.getAllByText(/req-123/).length).toBeGreaterThan(0)
      serveCatalog()
      await user.click(screen.getByRole('button', { name: 'Reintentar' }))
      expect(await screen.findByText('Portón corredizo')).toBeVisible()
    })

    it('says so with a way to add the first item when the administrator has no active item', async () => {
      serveCatalog({ items: [] })
      renderApp(['/settings/catalog'])
      expect(
        await screen.findByText('Todavía no hay ítems en el catálogo.'),
      ).toBeVisible()
      expect(
        screen.getByText(
          'Cargá los productos y servicios que más vendés para usarlos en tus cotizaciones.',
        ),
      ).toBeVisible()
      expect(screen.getByRole('link', { name: 'Nuevo ítem' })).toHaveAttribute(
        'href',
        '/settings/catalog/new',
      )
    })

    it('shows the operator the empty message with no button and the read-only notice', async () => {
      serveCatalog({ items: [], session: operatorSession() })
      renderApp(['/settings/catalog'])
      expect(
        await screen.findByText('Todavía no hay ítems en el catálogo.'),
      ).toBeVisible()
      expect(screen.queryByRole('link', { name: /Nuevo ítem/ })).toBeNull()
      expect(
        screen.getByText('Solo un administrador puede cambiar el catálogo.'),
      ).toBeVisible()
    })

    it('lists each item with its name and described price, archived ones closed, in the order of the server (DD-F7)', async () => {
      const { catalog } = await renderCatalog({
        items: screenCatalogOneArchived(),
      })
      expect(catalog.reads).toHaveLength(1)
      expect(catalog.reads[0]).toContain('include_archived=true')
      expect(
        screen.getAllByRole('listitem').map((item) => item.textContent),
      ).toEqual(
        expect.arrayContaining([
          expect.stringContaining('Portón corredizo'),
          expect.stringContaining('Soldadura'),
          expect.stringContaining('Ventana corrediza'),
        ]),
      )
      expect(screen.getByText('USD 4.500,00 por unidad')).toBeVisible()
      expect(screen.getByText('ARS 25.000,00 por jornada')).toBeVisible()
      expect(
        screen.getByText('Por m² · Sin precio de referencia'),
      ).toBeVisible()
      expect(
        screen.getByRole('link', { name: 'Portón corredizo' }),
      ).toHaveAttribute('href', expect.stringMatching(/^\/settings\/catalog\//))
      expect(newItemLink()).toHaveAttribute('href', '/settings/catalog/new')
      expect(archivedToggle(1)).toHaveAttribute('aria-expanded', 'false')
      expect(screen.queryByText('Pintura')).not.toBeVisible()
      expect(
        screen.queryByText('Solo un administrador puede cambiar el catálogo.'),
      ).toBeNull()
      expect(activeNames()).toEqual([
        'Portón corredizo',
        'Soldadura',
        'Ventana corrediza',
      ])
    })

    it('shows the operator the full description, no links, no "Restaurar" and the notice, never "Sin permiso" (BR-F1, INV-F8)', async () => {
      const user = userEvent.setup()
      serveCatalog({
        items: screenCatalogOneArchived(),
        session: operatorSession(),
      })
      renderApp(['/settings/catalog'])
      expect(await screen.findByText('Portón corredizo')).toBeVisible()
      expect(
        screen.getByText('Solo un administrador puede cambiar el catálogo.'),
      ).toBeVisible()
      expect(screen.getByText('Portón de hierro con motor.')).toBeVisible()
      expect(
        screen.queryByRole('link', { name: 'Portón corredizo' }),
      ).toBeNull()
      expect(screen.queryByRole('link', { name: /Nuevo ítem/ })).toBeNull()
      await user.click(archivedToggle(1))
      expect(screen.getByText('Pintura')).toBeVisible()
      expect(screen.queryByRole('button', { name: /Restaurar/ })).toBeNull()
      expect(screen.queryByText(forbiddenTitle)).toBeNull()
    })

    it('offers "Restaurar {name}" on every archived card to the administrator', async () => {
      const { user } = await renderCatalog()
      await openArchived(user, 5)
      expect(
        ['Andamio', 'Escalera', 'Pintura', 'Rodillo', 'Zócalo'].map(
          (name) => restoreButton(name).textContent,
        ),
      ).toEqual(Array(5).fill('Restaurar'))
    })
  })

  describe('restoring', () => {
    it('restores, announces it, moves the item to the active list and gives the focus to the next "Restaurar" (INV-F6)', async () => {
      const { user, catalog } = await renderCatalog()
      await openArchived(user, 5)
      await user.click(restoreButton('Escalera'))
      await screen.findByText(restoredToast('Escalera'))
      expect(writesOf(catalog, '/restore')).toHaveLength(1)
      expect(archivedToggle(4)).toBeVisible()
      expect(
        within(activeList()).getByRole('link', { name: 'Escalera' }),
      ).toBeVisible()
      await waitFor(() => expect(restoreButton('Pintura')).toHaveFocus())
    })

    it('goes to the previous one when the restored item was the last of Archivados', async () => {
      const { user } = await renderCatalog()
      await openArchived(user, 5)
      await user.click(restoreButton('Zócalo'))
      await screen.findByText(restoredToast('Zócalo'))
      await waitFor(() => expect(restoreButton('Rodillo')).toHaveFocus())
    })

    it('goes to "+ Nuevo ítem" when Archivados is left empty, and the disclosure disappears', async () => {
      const { user } = await renderCatalog({
        items: screenCatalogOneArchived(),
      })
      await openArchived(user, 1)
      await user.click(restoreButton('Pintura'))
      await screen.findByText(restoredToast('Pintura'))
      expect(
        screen.queryByRole('button', { name: /Ver archivados/ }),
      ).toBeNull()
      await waitFor(() => expect(newItemLink()).toHaveFocus())
    })

    it('shows the 503 of a restore as a toast and leaves the focus on the same "Restaurar", enabled again (§13.1)', async () => {
      const { user, catalog } = await renderCatalog()
      await openArchived(user, 5)
      catalog.failWrites = true
      await user.click(restoreButton('Pintura'))
      expect(await screen.findByText(unavailable)).toBeVisible()
      const button = restoreButton('Pintura')
      expect(button).toHaveFocus()
      expect(button).not.toHaveAttribute('aria-disabled', 'true')
      expect(archivedToggle(5)).toBeVisible()
    })

    it('says the item is gone on a 404 and reads the list again', async () => {
      const { user, catalog } = await renderCatalog()
      await openArchived(user, 5)
      server.use(
        http.post(`${base}/catalog-items/:catalogItemId/restore`, () =>
          problemResponse('not_found', 404),
        ),
      )
      const readsBefore = catalog.reads.length
      await user.click(restoreButton('Pintura'))
      expect(
        await screen.findByText('Ese ítem ya no está en el catálogo.'),
      ).toBeVisible()
      await waitFor(() =>
        expect(catalog.reads.length).toBeGreaterThan(readsBefore),
      )
    })

    it('drops to read-only when the server answers 403 and the session no longer has the permission (INV-F8)', async () => {
      const { user } = await renderCatalog()
      await openArchived(user, 5)
      let demoted = false
      server.use(
        http.get(`${base}/me`, () =>
          HttpResponse.json(demoted ? operatorSession() : adminSession()),
        ),
        http.post(`${base}/catalog-items/:catalogItemId/restore`, () => {
          demoted = true
          return problemResponse('forbidden', 403)
        }),
      )
      await user.click(restoreButton('Pintura'))
      await waitFor(() =>
        expect(
          screen.queryByRole('button', { name: /^Restaurar / }),
        ).toBeNull(),
      )
      expect(
        screen.getByText('Solo un administrador puede cambiar el catálogo.'),
      ).toBeVisible()
      expect(screen.queryByText(forbiddenTitle)).toBeNull()
    })

    // 002/BR-F12, INV-F13, DD-F17: the button that has the focus while it waits is never `disabled`.
    it('waits on the same button: "Restaurando…", aria-disabled and not disabled, with the focus, and a second activation sends nothing', async () => {
      const held = gate()
      const { user, catalog } = await renderCatalog()
      await openArchived(user, 5)
      catalog.holdNextRestore = held.opened
      await user.click(restoreButton('Pintura'))
      await waitFor(() => expect(writesOf(catalog, '/restore')).toHaveLength(1))
      const button = restoringButton('Pintura')
      expect(button).toHaveTextContent('Restaurando…')
      expect(button).toHaveAttribute('aria-disabled', 'true')
      expect(button).not.toHaveAttribute('disabled')
      expect(button).toHaveFocus()
      await user.keyboard('{Enter}')
      await user.click(button)
      expect(writesOf(catalog, '/restore')).toHaveLength(1)
      held.open()
      await screen.findByText(restoredToast('Pintura'))
      expect(writesOf(catalog, '/restore')).toHaveLength(1)
    })

    it('keeps "Restaurando…" and the focus until the reload that follows the POST answers (the mutation waits for its read)', async () => {
      const heldPost = gate()
      const heldRead = gate()
      const { user, catalog } = await renderCatalog()
      await openArchived(user, 5)
      catalog.holdNextRestore = heldPost.opened
      catalog.holdNextRead = heldRead.opened
      const readsBefore = catalog.reads.length
      await user.click(restoreButton('Pintura'))
      await waitFor(() => expect(writesOf(catalog, '/restore')).toHaveLength(1))
      heldPost.open()
      await waitFor(() =>
        expect(catalog.reads.length).toBeGreaterThan(readsBefore),
      )
      const waiting = restoringButton('Pintura')
      expect(waiting).toHaveAttribute('aria-disabled', 'true')
      expect(waiting).not.toHaveAttribute('disabled')
      expect(waiting).toHaveFocus()
      expect(screen.queryByText(restoredToast('Pintura'))).toBeNull()
      heldRead.open()
      await screen.findByText(restoredToast('Pintura'))
      expect(archivedToggle(4)).toBeVisible()
      expect(
        within(activeList()).getByRole('link', { name: 'Pintura' }),
      ).toBeVisible()
      await waitFor(() => expect(restoreButton('Rodillo')).toHaveFocus())
    })
  })

  // 002/DD-F17, INV-F6, INV-F13, §14.4, §15.6: with the reload after a write failed the screen keeps
  // the old list, says nothing new, and decides nothing with it.
  describe('with the list not confirmed', () => {
    /** The restore is applied on the server and the reload that follows answers 503. */
    async function restoreWithFailedReload(
      user: UserEvent,
      catalog: CatalogServer,
      name: string,
    ) {
      catalog.failReads = true
      const readsBefore = catalog.reads.length
      await user.click(restoreButton(name))
      await screen.findByText(restoredToast(name))
      expect(catalog.reads.length).toBeGreaterThan(readsBefore)
      await waitFor(() => expect(restoreButton(name)).toHaveFocus())
    }

    it('keeps the old list, with no notice and no new text, the focus on the same "Restaurar" and the card in Archivados', async () => {
      const { user, catalog } = await renderCatalog()
      await openArchived(user, 5)
      const main = screen.getByRole('main')
      const before = main.textContent
      await restoreWithFailedReload(user, catalog, 'Pintura')
      expect(archivedToggle(5)).toBeVisible()
      expect(
        within(activeList()).queryByRole('link', { name: 'Pintura' }),
      ).toBeNull()
      expect(within(main).queryByRole('alert')).toBeNull()
      expect(main.textContent).toBe(before)
      expect(restoreButton('Pintura')).not.toHaveAttribute(
        'aria-disabled',
        'true',
      )
    })

    it('goes to the next one that is still there after two restores in a row, never to the one that is gone (DD-F17)', async () => {
      const { user, catalog } = await renderCatalog()
      await openArchived(user, 5)
      await restoreWithFailedReload(user, catalog, 'Pintura')
      catalog.failReads = false
      await user.click(restoreButton('Escalera'))
      await screen.findByText(restoredToast('Escalera'))
      await waitFor(() => expect(restoreButton('Rodillo')).toHaveFocus())
      expect(document.body).not.toHaveFocus()
      expect(
        screen.queryByRole('button', { name: 'Restaurar Pintura' }),
      ).toBeNull()
      expect(archivedToggle(3)).toBeVisible()
    })

    it('replaces the destination when the next action is sent, not when it answers', async () => {
      const { user, catalog } = await renderCatalog()
      await openArchived(user, 5)
      await restoreWithFailedReload(user, catalog, 'Escalera')
      catalog.failReads = false
      await user.click(restoreButton('Rodillo'))
      await screen.findByText(restoredToast('Rodillo'))
      await waitFor(() => expect(restoreButton('Zócalo')).toHaveFocus())
      expect(
        screen.getByRole('button', { name: 'Restaurar Pintura' }),
      ).not.toHaveFocus()
    })

    async function twoFailedRestores(user: UserEvent, catalog: CatalogServer) {
      await openArchived(user, 5)
      await restoreWithFailedReload(user, catalog, 'Pintura')
      await restoreWithFailedReload(user, catalog, 'Escalera')
      expect(restoreButton('Pintura')).toBeVisible()
      expect(restoreButton('Escalera')).toHaveFocus()
    }

    it('after two failed reloads, a good read takes the focus from the card that left to the next one that remains', async () => {
      const view = await renderCatalog()
      await twoFailedRestores(view.user, view.catalog)
      view.catalog.failReads = false
      await invalidateCatalogList(view.queryClient)
      await waitFor(() => expect(restoreButton('Rodillo')).toHaveFocus())
      expect(archivedToggle(3)).toBeVisible()
    })

    it('does not take the focus from a control the person chose while the list was not confirmed', async () => {
      const view = await renderCatalog()
      await twoFailedRestores(view.user, view.catalog)
      act(() => newItemLink().focus())
      view.catalog.failReads = false
      await invalidateCatalogList(view.queryClient)
      await waitFor(() => expect(archivedToggle(3)).toBeVisible())
      expect(newItemLink()).toHaveFocus()
    })

    it('keeps both cards and the focus when the next read fails again', async () => {
      const view = await renderCatalog()
      await twoFailedRestores(view.user, view.catalog)
      const readsBefore = view.catalog.reads.length
      await invalidateCatalogList(view.queryClient)
      expect(view.catalog.reads.length).toBeGreaterThan(readsBefore)
      expect(restoreButton('Pintura')).toBeVisible()
      expect(restoreButton('Escalera')).toHaveFocus()
      expect(archivedToggle(5)).toBeVisible()
    })

    it('drops the destination of an action that fails: the one before it was already replaced', async () => {
      const view = await renderCatalog()
      const { user, catalog } = view
      await openArchived(user, 5)
      await restoreWithFailedReload(user, catalog, 'Pintura')
      catalog.failWrites = true
      await user.click(restoreButton('Escalera'))
      expect(await screen.findByText(unavailable)).toBeVisible()
      expect(restoreButton('Escalera')).toHaveFocus()
      expect(restoreButton('Escalera')).not.toHaveAttribute(
        'aria-disabled',
        'true',
      )
      catalog.failWrites = false
      catalog.failReads = false
      await invalidateCatalogList(view.queryClient)
      await waitFor(() => expect(archivedToggle(4)).toBeVisible())
      expect(
        screen.queryByRole('button', { name: 'Restaurar Pintura' }),
      ).toBeNull()
      expect(restoreButton('Escalera')).toHaveFocus()
    })

    it('goes to "+ Nuevo ítem" once a good read leaves Archivados empty', async () => {
      const view = await renderCatalog({ items: screenCatalogOneArchived() })
      await openArchived(view.user, 1)
      await restoreWithFailedReload(view.user, view.catalog, 'Pintura')
      expect(archivedToggle(1)).toBeVisible()
      view.catalog.failReads = false
      await invalidateCatalogList(view.queryClient)
      await waitFor(() =>
        expect(
          screen.queryByRole('button', { name: /Ver archivados/ }),
        ).toBeNull(),
      )
      expect(newItemLink()).toHaveFocus()
    })

    it('sends the POST again on a card that is still shown and repeats the toast (RF-12)', async () => {
      const { user, catalog } = await renderCatalog()
      await openArchived(user, 5)
      await restoreWithFailedReload(user, catalog, 'Pintura')
      await user.click(restoreButton('Pintura'))
      await waitFor(() => expect(writesOf(catalog, '/restore')).toHaveLength(2))
      await waitFor(() =>
        expect(screen.getAllByText(restoredToast('Pintura'))).toHaveLength(2),
      )
    })
  })
})
