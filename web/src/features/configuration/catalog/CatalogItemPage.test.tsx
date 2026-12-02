import { act, screen, waitFor, within } from '@testing-library/react'
import { type UserEvent } from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { beforeAll, describe, expect, it } from 'vitest'
import { queryKeys } from '@/api/queryKeys'
import { base, problemResponse } from '@/test/company'
import {
  buildCatalogItem,
  catalogItemId,
  operatorSession,
  screenCatalog,
  type CatalogServer,
} from '@/test/configuration'
import {
  invalidateCatalogList,
  preloadCatalogModules,
  renderCatalogApp,
} from '@/test/catalogScreen'
import { gate } from '@/test/gate'
import { server } from '@/test/msw/server'

const field = (name: string) => screen.getByRole('textbox', { name })
const radio = (name: string) => screen.getByRole('radio', { name })
const save = () => screen.getByRole('button', { name: 'Guardar ítem' })
const archiveButton = () =>
  screen.getByRole('button', { name: 'Archivar ítem' })
const archivedNotice = () => screen.queryByText(/Este ítem está archivado/)
const forbiddenTitle = 'No tenés acceso a esta sección'
const unavailable = /El servicio no está disponible en este momento\./

async function replaceText(user: UserEvent, name: string, text: string) {
  const input = field(name)
  await user.clear(input)
  if (text) await user.type(input, text)
}

async function openNewItem(path = '/settings/catalog/new') {
  const view = renderCatalogApp(path)
  await screen.findByRole('heading', { level: 1, name: 'Nuevo ítem' })
  return view
}

/** From the list: click the name of the item. S-17 opens seeded from the list when it is confirmed. */
async function openFromList(name: string) {
  const view = renderCatalogApp('/settings/catalog')
  await screen.findByText(name)
  await view.user.click(screen.getByRole('link', { name }))
  await screen.findByRole('heading', { level: 1, name: 'Editar ítem' })
  return view
}

/** Entering the URL directly: the list is not in the cache. */
function renderDirect(
  name: string,
  options: Parameters<typeof renderCatalogApp>[1] = {},
) {
  const items = options.items ?? screenCatalog()
  const id = catalogItemId(name, items)
  const view = renderCatalogApp(`/settings/catalog/${id}`, {
    ...options,
    items,
  })
  return { ...view, id }
}

const portonId = (catalog: CatalogServer) =>
  catalogItemId('Portón corredizo', catalog.items)
const writesOf = (catalog: CatalogServer, prefix: string) =>
  catalog.writes.filter((write) => write.call.startsWith(prefix))

/** Another person changed the price of «Portón corredizo» on the server: USD 5.000,00. */
function repriceOnServer(catalog: CatalogServer) {
  catalog.items = catalog.items.map((item) =>
    item.name === 'Portón corredizo'
      ? { ...item, reference_price: { amount_cents: 500000, currency: 'USD' } }
      : item,
  )
}

/** Holds the answer of `GET /catalog-items/{id}`. Counts it in `catalog.itemReads`. */
function holdItemReads(catalog: CatalogServer, opened: Promise<void>) {
  server.use(
    http.get(`${base}/catalog-items/:catalogItemId`, async ({ params }) => {
      catalog.itemReads.push(String(params.catalogItemId))
      await opened
      const found = catalog.items.find(
        (item) => item.id === params.catalogItemId,
      )
      return found
        ? HttpResponse.json(found)
        : problemResponse('not_found', 404)
    }),
  )
}

async function unsavedPrompt() {
  return screen.findByRole('alertdialog', {
    name: 'Tenés cambios sin guardar. ¿Salir igual?',
  })
}

// T-002-F402 (Historia 4.1 y 4.3, FR-005, FR-008, BR-F8 a BR-F10, BR-F12, BR-F13, INV-F6, INV-F8,
// INV-F9, INV-F13, DD-F1, DD-F6, DD-F9, DD-F17, RF-12).
describe('Catalog item screens', () => {
  beforeAll(preloadCatalogModules)

  describe('S-16 Nuevo ítem', () => {
    it('opens an empty form with "Unidad" and the base currency proposed, and an optional price', async () => {
      await openNewItem()
      expect(field('Nombre')).toHaveValue('')
      expect(field('Descripción')).toHaveValue('')
      expect(radio('Unidad')).toBeChecked()
      expect(radio('Pesos (ARS)')).toBeChecked()
      expect(field('Importe')).toHaveValue('')
      expect(screen.getByText(/Usá coma para los centavos/)).toBeVisible()
      expect(save()).toBeEnabled()
      expect(screen.queryByRole('button', { name: 'Archivar ítem' })).toBeNull()
      expect(screen.getByRole('link', { name: '← Catálogo' })).toHaveAttribute(
        'href',
        '/settings/catalog',
      )
    })

    it('shows "Nombre de la unidad" with its help only for "Otra" (BR-F10)', async () => {
      const { user } = await openNewItem()
      expect(
        screen.queryByRole('textbox', { name: 'Nombre de la unidad' }),
      ).toBeNull()
      await user.click(radio('Otra'))
      expect(field('Nombre de la unidad')).toBeVisible()
      expect(
        screen.getByText('Por ejemplo «jornada». Hasta 20 caracteres.'),
      ).toBeVisible()
      await user.click(radio('Unidad'))
      expect(
        screen.queryByRole('textbox', { name: 'Nombre de la unidad' }),
      ).toBeNull()
    })

    it('sends the body of toCatalogItemCreate, goes back to the list with a replace and announces it', async () => {
      const { user, catalog, router } = renderCatalogApp('/settings/catalog')
      await screen.findByText('Portón corredizo')
      await user.click(screen.getByRole('link', { name: '+ Nuevo ítem' }))
      await screen.findByRole('heading', { level: 1, name: 'Nuevo ítem' })
      await user.type(field('Nombre'), '  Portón levadizo ')
      await user.type(field('Descripción'), 'Con control remoto')
      await user.click(radio('Otra'))
      await user.type(field('Nombre de la unidad'), 'jornada')
      await user.type(field('Importe'), '4500,50')
      await user.click(radio('Dólares (USD)'))
      await user.click(save())
      await screen.findByText('Agregaste «Portón levadizo» al catálogo.')
      expect(catalog.writes).toEqual([
        {
          call: 'POST /catalog-items',
          body: {
            name: 'Portón levadizo',
            description: 'Con control remoto',
            unit: 'other',
            unit_label: 'jornada',
            reference_price: { amount_cents: 450050, currency: 'USD' },
          },
        },
      ])
      expect(
        await screen.findByRole('heading', { level: 1, name: 'Catálogo' }),
      ).toBeVisible()
      expect(await screen.findByText('Portón levadizo')).toBeVisible()
      // The form was replaced, not pushed: going back does not return to it.
      await act(() => router.navigate(-1))
      expect(router.state.location.pathname).toBe('/settings/catalog')
      expect(
        screen.queryByRole('heading', { level: 1, name: 'Nuevo ítem' }),
      ).toBeNull()
    })

    it('sends no price and no currency when the amount is empty (BR-F9), and no unit_label with another unit', async () => {
      const { user, catalog } = await openNewItem()
      await user.type(field('Nombre'), 'Reja')
      await user.click(save())
      await screen.findByText('Agregaste «Reja» al catálogo.')
      expect(catalog.writes[0]?.body).toEqual({
        name: 'Reja',
        description: null,
        unit: 'unit',
        reference_price: null,
      })
    })

    it('saves the amount "4500.50" as 450050 cents', async () => {
      const { user, catalog } = await openNewItem()
      await user.type(field('Nombre'), 'Reja')
      await user.type(field('Importe'), '4500.50')
      await user.click(save())
      await screen.findByText('Agregaste «Reja» al catálogo.')
      expect(catalog.writes[0]?.body).toMatchObject({
        reference_price: { amount_cents: 450050, currency: 'ARS' },
      })
    })

    it('blocks an empty name, a missing unit name and a badly written amount without a request', async () => {
      const { user, catalog } = await openNewItem()
      await user.click(radio('Otra'))
      await user.type(field('Importe'), '1.50.000')
      await user.click(save())
      expect(await screen.findByText('Escribí un nombre.')).toBeVisible()
      expect(
        screen.getByText(
          'Escribí el nombre de la unidad, por ejemplo «jornada».',
        ),
      ).toBeVisible()
      expect(
        screen.getByText(
          'Escribí el importe con coma para los centavos, por ejemplo 4.500,50.',
        ),
      ).toBeVisible()
      expect(field('Nombre')).toHaveAttribute('aria-invalid', 'true')
      expect(catalog.writes).toEqual([])
    })

    it('puts the 422 of the amount in "Importe" with the focus there and keeps what was typed', async () => {
      const { user } = await openNewItem()
      server.use(
        http.post(`${base}/catalog-items`, () =>
          problemResponse('validation_failed', 422, {
            errors: [
              {
                field: 'reference_price.amount_cents',
                code: 'invalid_value',
              },
            ],
          }),
        ),
      )
      await user.type(field('Nombre'), 'Reja')
      await user.type(field('Importe'), '100')
      await user.click(save())
      expect(
        await screen.findByText('El importe es demasiado grande.'),
      ).toBeVisible()
      expect(field('Importe')).toHaveFocus()
      expect(field('Nombre')).toHaveValue('Reja')
      expect(field('Importe')).toHaveValue('100')
    })

    it('shows the network error with "Reintentar", keeps what was typed and sends again', async () => {
      const { user, catalog } = await openNewItem()
      let attempts = 0
      server.use(
        http.post(`${base}/catalog-items`, async ({ request }) => {
          attempts += 1
          if (attempts === 1) return HttpResponse.error()
          catalog.writes.push({
            call: 'POST /catalog-items',
            body: await request.json(),
          })
          return HttpResponse.json(buildCatalogItem({ name: 'Reja' }), {
            status: 201,
          })
        }),
      )
      await user.type(field('Nombre'), 'Reja')
      await user.click(save())
      expect(await screen.findByText('No hay conexión.')).toBeVisible()
      expect(field('Nombre')).toHaveValue('Reja')
      await user.click(screen.getByRole('button', { name: 'Reintentar' }))
      await screen.findByText('Agregaste «Reja» al catálogo.')
      expect(catalog.writes).toHaveLength(1)
    })

    it('asks before leaving with changes, with the focus on "Quedarme", and leaves on "Salir" (BR-F13)', async () => {
      const { user, router } = await openNewItem()
      await user.type(field('Nombre'), 'Reja')
      await user.click(screen.getByRole('link', { name: '← Catálogo' }))
      const prompt = await unsavedPrompt()
      expect(
        within(prompt).getByRole('button', { name: 'Quedarme' }),
      ).toHaveFocus()
      await user.click(within(prompt).getByRole('button', { name: 'Quedarme' }))
      expect(router.state.location.pathname).toBe('/settings/catalog/new')
      expect(field('Nombre')).toHaveValue('Reja')
      await user.click(screen.getByRole('link', { name: '← Catálogo' }))
      await user.click(
        within(await unsavedPrompt()).getByRole('button', { name: 'Salir' }),
      )
      await screen.findByRole('heading', { level: 1, name: 'Catálogo' })
    })

    it('does not ask when nothing was typed', async () => {
      const { user, router } = await openNewItem()
      await user.click(screen.getByRole('link', { name: '← Catálogo' }))
      await screen.findByRole('heading', { level: 1, name: 'Catálogo' })
      expect(router.state.location.pathname).toBe('/settings/catalog')
    })

    it('shows the "no access" screen of the guard of 001 to the operator', async () => {
      renderCatalogApp('/settings/catalog/new', { session: operatorSession() })
      expect(await screen.findByText(forbiddenTitle)).toBeVisible()
      expect(screen.queryByRole('textbox', { name: 'Nombre' })).toBeNull()
    })

    it('keeps the list it had, with no new item and no notice, when the read of S-15 fails after the POST (RF-12)', async () => {
      const { user, catalog } = renderCatalogApp('/settings/catalog')
      await screen.findByText('Portón corredizo')
      await user.click(screen.getByRole('link', { name: '+ Nuevo ítem' }))
      await screen.findByRole('heading', { level: 1, name: 'Nuevo ítem' })
      await user.type(field('Nombre'), 'Reja')
      catalog.failReads = true
      await user.click(save())
      await screen.findByText('Agregaste «Reja» al catálogo.')
      await screen.findByRole('heading', { level: 1, name: 'Catálogo' })
      await waitFor(() => expect(catalog.reads.length).toBe(2))
      expect(screen.getByText('Portón corredizo')).toBeVisible()
      expect(screen.queryByRole('link', { name: 'Reja' })).toBeNull()
      expect(within(screen.getByRole('main')).queryByRole('alert')).toBeNull()
    })
  })

  describe('S-17 Editar ítem', () => {
    it('opens seeded from the confirmed list: no skeleton, the values of the item and no read of the item', async () => {
      const held = gate()
      const { user, catalog } = renderCatalogApp('/settings/catalog')
      await screen.findByText('Portón corredizo')
      holdItemReads(catalog, held.opened)
      await user.click(screen.getByRole('link', { name: 'Portón corredizo' }))
      expect(
        await screen.findByRole('heading', { level: 1, name: 'Editar ítem' }),
      ).toBeVisible()
      expect(
        screen.queryByRole('region', { name: 'Cargando el ítem' }),
      ).toBeNull()
      expect(field('Nombre')).toHaveValue('Portón corredizo')
      expect(field('Descripción')).toHaveValue('Portón de hierro con motor.')
      expect(field('Importe')).toHaveValue('4.500,00')
      expect(radio('Unidad')).toBeChecked()
      expect(radio('Dólares (USD)')).toBeChecked()
      expect(catalog.itemReads).toEqual([])
      held.open()
    })

    it('shows the skeleton "Cargando el ítem" and then the form when the URL is entered directly', async () => {
      const held = gate()
      const items = screenCatalog()
      const id = catalogItemId('Soldadura', items)
      const { catalog } = renderCatalogApp(`/settings/catalog/${id}`, { items })
      holdItemReads(catalog, held.opened)
      expect(
        await screen.findByRole('region', { name: 'Cargando el ítem' }),
      ).toHaveAttribute('aria-busy', 'true')
      held.open()
      expect(await screen.findByDisplayValue('Soldadura')).toBeVisible()
      expect(field('Nombre de la unidad')).toHaveValue('jornada')
      expect(field('Importe')).toHaveValue('25.000,00')
      expect(radio('Pesos (ARS)')).toBeChecked()
      expect(catalog.itemReads).toEqual([id])
    })

    it('says the item was not found with a way back to the catalog on a 404', async () => {
      renderCatalogApp('/settings/catalog/00000000-0000-4000-9000-999999999999')
      expect(
        await screen.findByRole('heading', {
          level: 1,
          name: 'No encontramos ese ítem',
        }),
      ).toBeVisible()
      expect(
        screen.getByText(
          'Puede que lo hayan borrado de la lista o que el enlace esté mal.',
        ),
      ).toBeVisible()
      expect(
        screen.getByRole('link', { name: 'Volver al catálogo' }),
      ).toHaveAttribute('href', '/settings/catalog')
    })

    it('offers to retry when the item cannot be read', async () => {
      const items = screenCatalog()
      const id = catalogItemId('Soldadura', items)
      const { user, catalog } = renderCatalogApp(`/settings/catalog/${id}`, {
        items,
      })
      let attempts = 0
      server.use(
        http.get(`${base}/catalog-items/:catalogItemId`, () => {
          attempts += 1
          return attempts === 1
            ? problemResponse('internal', 500)
            : HttpResponse.json(catalog.items.find((item) => item.id === id))
        }),
      )
      expect(
        await screen.findByText('No pudimos cargar el ítem.'),
      ).toBeVisible()
      await user.click(screen.getByRole('button', { name: 'Reintentar' }))
      expect(await screen.findByDisplayValue('Soldadura')).toBeVisible()
    })

    it('shows the "no access" screen of the guard of 001 to the operator', async () => {
      renderCatalogApp(
        '/settings/catalog/00000000-0000-4000-9000-000000000001',
        {
          session: operatorSession(),
        },
      )
      expect(await screen.findByText(forbiddenTitle)).toBeVisible()
    })

    describe('saving', () => {
      it('sends only the price when only the price changed, announces it and stays with the values of the response', async () => {
        const { user, catalog } = await openFromList('Portón corredizo')
        await replaceText(user, 'Importe', '5000')
        await user.click(save())
        await screen.findByText('Guardamos «Portón corredizo».')
        expect(catalog.writes).toEqual([
          {
            call: `PATCH /catalog-items/${portonId(catalog)}`,
            body: {
              reference_price: { amount_cents: 500000, currency: 'USD' },
            },
          },
        ])
        expect(field('Importe')).toHaveValue('5.000,00')
        expect(
          screen.getByRole('heading', { level: 1, name: 'Editar ítem' }),
        ).toBeVisible()
      })

      it('sends no request and says so when nothing changed', async () => {
        const { user, catalog } = await openFromList('Portón corredizo')
        await user.click(save())
        expect(
          await screen.findByText('No hay cambios para guardar.'),
        ).toBeVisible()
        expect(catalog.writes).toEqual([])
      })

      it('sends null for an emptied price and an emptied description, and only the unit when leaving "Otra" (INV-F9)', async () => {
        const first = await openFromList('Portón corredizo')
        await replaceText(first.user, 'Importe', '')
        await replaceText(first.user, 'Descripción', '')
        await first.user.click(save())
        await screen.findByText('Guardamos «Portón corredizo».')
        expect(first.catalog.writes[0]?.body).toEqual({
          description: null,
          reference_price: null,
        })
        first.unmount()
        const second = await openFromList('Soldadura')
        await second.user.click(radio('Hora'))
        await second.user.click(save())
        await screen.findByText('Guardamos «Soldadura».')
        expect(second.catalog.writes[0]?.body).toEqual({ unit: 'hour' })
      })

      it('puts the 422 of the amount in "Importe" with the focus there', async () => {
        const { user } = await openFromList('Portón corredizo')
        server.use(
          http.patch(`${base}/catalog-items/:catalogItemId`, () =>
            problemResponse('validation_failed', 422, {
              errors: [
                {
                  field: 'reference_price.amount_cents',
                  code: 'invalid_value',
                },
              ],
            }),
          ),
        )
        await replaceText(user, 'Importe', '1')
        await user.click(save())
        expect(
          await screen.findByText('El importe es demasiado grande.'),
        ).toBeVisible()
        expect(field('Importe')).toHaveFocus()
      })

      it('shows "No encontramos ese ítem" when the save answers 404', async () => {
        const { user } = await openFromList('Portón corredizo')
        server.use(
          http.patch(`${base}/catalog-items/:catalogItemId`, () =>
            problemResponse('not_found', 404),
          ),
        )
        await replaceText(user, 'Nombre', 'Portón doble')
        await user.click(save())
        expect(
          await screen.findByRole('heading', {
            level: 1,
            name: 'No encontramos ese ítem',
          }),
        ).toBeVisible()
      })

      it('asks before leaving with changes and does not ask after saving (BR-F13)', async () => {
        const { user, router } = await openFromList('Portón corredizo')
        await replaceText(user, 'Nombre', 'Portón doble')
        await user.click(screen.getByRole('link', { name: '← Catálogo' }))
        const prompt = await unsavedPrompt()
        expect(
          within(prompt).getByRole('button', { name: 'Quedarme' }),
        ).toHaveFocus()
        await user.click(
          within(prompt).getByRole('button', { name: 'Quedarme' }),
        )
        expect(field('Nombre')).toHaveValue('Portón doble')
        await user.click(save())
        await screen.findByText('Guardamos «Portón doble».')
        await user.click(screen.getByRole('link', { name: '← Catálogo' }))
        await screen.findByRole('heading', { level: 1, name: 'Catálogo' })
        expect(router.state.location.pathname).toBe('/settings/catalog')
      })
    })

    describe('archiving and restoring', () => {
      it('archives with no confirmation, announces where it went, shows the notice with the focus on "Restaurar" and keeps what was typed (BR-F8)', async () => {
        const { user, catalog } = await openFromList('Portón corredizo')
        expect(archivedNotice()).toBeNull()
        await replaceText(user, 'Nombre', 'Portón doble')
        await user.click(archiveButton())
        await screen.findByText(
          'Archivaste «Portón corredizo». Lo encontrás en Archivados.',
        )
        expect(writesOf(catalog, 'POST')).toEqual([
          {
            call: `POST /catalog-items/${portonId(catalog)}/archive`,
            body: undefined,
          },
        ])
        expect(archivedNotice()).toBeVisible()
        await waitFor(() =>
          expect(
            screen.getByRole('button', { name: 'Restaurar' }),
          ).toHaveFocus(),
        )
        expect(field('Nombre')).toHaveValue('Portón doble')
      })

      it('restores from the notice, announces it, removes the notice and gives the focus to "Archivar ítem"', async () => {
        const { user, catalog } = await openFromList('Portón corredizo')
        await user.click(archiveButton())
        await screen.findByText(/Archivaste «Portón corredizo»/)
        await user.click(
          await screen.findByRole('button', { name: 'Restaurar' }),
        )
        await screen.findByText('Restauraste «Portón corredizo».')
        expect(writesOf(catalog, 'POST').map((write) => write.call)).toEqual([
          `POST /catalog-items/${portonId(catalog)}/archive`,
          `POST /catalog-items/${portonId(catalog)}/restore`,
        ])
        expect(archivedNotice()).toBeNull()
        await waitFor(() => expect(archiveButton()).toHaveFocus())
      })

      it('waits on "Archivar ítem": "Archivando…", aria-disabled, not disabled, with the focus, and a second activation sends nothing', async () => {
        const held = gate()
        const { user, catalog } = await openFromList('Portón corredizo')
        catalog.holdNextArchive = held.opened
        await user.click(archiveButton())
        const waiting = await screen.findByRole('button', {
          name: 'Archivando…',
        })
        expect(waiting).toHaveAttribute('aria-disabled', 'true')
        expect(waiting).not.toHaveAttribute('disabled')
        expect(waiting).toHaveFocus()
        await user.keyboard('{Enter}')
        await user.click(waiting)
        expect(writesOf(catalog, 'POST')).toHaveLength(1)
        held.open()
        await screen.findByText(/Archivaste «Portón corredizo»/)
        expect(writesOf(catalog, 'POST')).toHaveLength(1)
      })

      it('keeps the focus on "Archivar ítem", enabled again, when the POST that was held answers 503 (§13.1)', async () => {
        const held = gate()
        const { user, catalog } = await openFromList('Portón corredizo')
        catalog.holdNextArchive = held.opened
        catalog.failWrites = true
        await user.click(archiveButton())
        expect(
          await screen.findByRole('button', { name: 'Archivando…' }),
        ).toHaveFocus()
        held.open()
        expect(await screen.findByText(unavailable)).toBeVisible()
        const again = archiveButton()
        expect(again).toHaveFocus()
        expect(again).not.toHaveAttribute('aria-disabled', 'true')
        expect(archivedNotice()).toBeNull()
      })

      it('waits on "Restaurar" of the notice the same way: "Restaurando…", aria-disabled, with the focus', async () => {
        const held = gate()
        const { user, catalog } = renderDirect('Pintura')
        const restore = await screen.findByRole('button', { name: 'Restaurar' })
        catalog.holdNextRestore = held.opened
        await user.click(restore)
        const waiting = await screen.findByRole('button', {
          name: 'Restaurando…',
        })
        expect(waiting).toHaveAttribute('aria-disabled', 'true')
        expect(waiting).not.toHaveAttribute('disabled')
        expect(waiting).toHaveFocus()
        await user.keyboard('{Enter}')
        expect(writesOf(catalog, 'POST')).toHaveLength(1)
        held.open()
        await screen.findByText('Restauraste «Pintura».')
        await waitFor(() => expect(archiveButton()).toHaveFocus())
      })

      it('keeps the focus on "Restaurar" of the notice, enabled again, on a 503', async () => {
        const held = gate()
        const { user, catalog } = renderDirect('Pintura')
        const restore = await screen.findByRole('button', { name: 'Restaurar' })
        catalog.holdNextRestore = held.opened
        catalog.failWrites = true
        await user.click(restore)
        expect(
          await screen.findByRole('button', { name: 'Restaurando…' }),
        ).toHaveFocus()
        held.open()
        expect(await screen.findByText(unavailable)).toBeVisible()
        const again = screen.getByRole('button', { name: 'Restaurar' })
        expect(again).toHaveFocus()
        expect(again).not.toHaveAttribute('aria-disabled', 'true')
        expect(archivedNotice()).toBeVisible()
      })

      // BR-F12: one write of the item at a time; a response written over another one could leave the
      // cache with `archived: false` for an item the server archived.
      it('does not archive while a save is pending: "Archivar ítem" is aria-disabled, keeps the focus and sends nothing', async () => {
        const held = gate()
        const { user, catalog } = await openFromList('Portón corredizo')
        server.use(
          http.patch(
            `${base}/catalog-items/:catalogItemId`,
            async ({ request }) => {
              catalog.writes.push({
                call: 'PATCH /catalog-items',
                body: await request.json(),
              })
              await held.opened
              return HttpResponse.json(catalog.items[0])
            },
          ),
        )
        await replaceText(user, 'Nombre', 'Portón doble')
        await user.click(save())
        await waitFor(() => expect(writesOf(catalog, 'PATCH')).toHaveLength(1))
        const button = archiveButton()
        expect(button).toHaveAttribute('aria-disabled', 'true')
        expect(button).not.toHaveAttribute('disabled')
        expect(button).toHaveTextContent('Archivar ítem')
        button.focus()
        await user.keyboard('{Enter}')
        await user.click(button)
        expect(writesOf(catalog, 'POST')).toEqual([])
        held.open()
        await screen.findByText(/Guardamos/)
        expect(archiveButton()).not.toHaveAttribute('aria-disabled', 'true')
      })

      it('does not save while archiving is pending, and the other button keeps its own text', async () => {
        const held = gate()
        const { user, catalog } = await openFromList('Portón corredizo')
        catalog.holdNextArchive = held.opened
        await replaceText(user, 'Nombre', 'Portón doble')
        await user.click(archiveButton())
        await screen.findByRole('button', { name: 'Archivando…' })
        await user.click(save())
        expect(writesOf(catalog, 'PATCH')).toEqual([])
        held.open()
        await screen.findByText(/Archivaste «Portón corredizo»/)
        const restore = screen.getByRole('button', { name: 'Restaurar' })
        expect(restore).not.toHaveAttribute('aria-disabled', 'true')
        expect(writesOf(catalog, 'PATCH')).toEqual([])
      })

      it('does not restore from the notice while a save is pending', async () => {
        const held = gate()
        const { user, catalog } = renderDirect('Pintura')
        const restore = await screen.findByRole('button', { name: 'Restaurar' })
        server.use(
          http.patch(`${base}/catalog-items/:catalogItemId`, async () => {
            await held.opened
            return HttpResponse.json(
              catalog.items.find((i) => i.name === 'Pintura'),
            )
          }),
        )
        await replaceText(user, 'Nombre', 'Pintura al látex')
        await user.click(save())
        await waitFor(() =>
          expect(restore).toHaveAttribute('aria-disabled', 'true'),
        )
        expect(restore).toHaveTextContent('Restaurar')
        await user.click(restore)
        expect(writesOf(catalog, 'POST')).toEqual([])
        held.open()
      })

      // BR-F12: the submit button is disabled while another write of the item is pending, with its own text.
      it('disables "Guardar ítem" while archiving, keeps its text, sends nothing on click or Enter, and enables it again', async () => {
        const held = gate()
        const { user, catalog } = await openFromList('Portón corredizo')
        catalog.holdNextArchive = held.opened
        await replaceText(user, 'Nombre', 'Portón doble')
        await user.click(archiveButton())
        await screen.findByRole('button', { name: 'Archivando…' })
        expect(save()).toBeDisabled()
        expect(save()).toHaveTextContent('Guardar ítem')
        await user.click(save())
        await user.type(field('Nombre'), '{Enter}')
        expect(writesOf(catalog, 'PATCH')).toEqual([])
        held.open()
        await screen.findByText(/Archivaste «Portón corredizo»/)
        await waitFor(() => expect(save()).toBeEnabled())
      })

      it('disables "Guardar ítem" while restoring from the notice, and enables it again', async () => {
        const held = gate()
        const { user, catalog } = renderDirect('Pintura')
        const restore = await screen.findByRole('button', { name: 'Restaurar' })
        catalog.holdNextRestore = held.opened
        await replaceText(user, 'Nombre', 'Pintura al látex')
        await user.click(restore)
        await screen.findByRole('button', { name: 'Restaurando…' })
        expect(save()).toBeDisabled()
        expect(save()).toHaveTextContent('Guardar ítem')
        await user.click(save())
        await user.type(field('Nombre'), '{Enter}')
        expect(writesOf(catalog, 'PATCH')).toEqual([])
        held.open()
        await screen.findByText('Restauraste «Pintura».')
        await waitFor(() => expect(save()).toBeEnabled())
      })

      // The pending write lives in the mutation cache, not in the screen: leaving and coming back sees it.
      it('keeps the item blocked when S-17 is reopened while its archive is still pending, and ends archived', async () => {
        const held = gate()
        const { user, catalog, queryClient } =
          await openFromList('Portón corredizo')
        catalog.holdNextArchive = held.opened
        await user.click(archiveButton())
        await screen.findByRole('button', { name: 'Archivando…' })
        // Nothing was typed: leaving is allowed.
        await user.click(screen.getByRole('link', { name: '← Catálogo' }))
        await screen.findByRole('heading', { level: 1, name: 'Catálogo' })
        await user.click(screen.getByRole('link', { name: 'Portón corredizo' }))
        await screen.findByRole('heading', { level: 1, name: 'Editar ítem' })
        await replaceText(user, 'Nombre', 'Portón doble')
        const waiting = screen.getByRole('button', { name: 'Archivando…' })
        expect(waiting).toHaveAttribute('aria-disabled', 'true')
        expect(waiting).not.toHaveAttribute('disabled')
        expect(save()).toBeDisabled()
        await user.click(save())
        await user.type(field('Nombre'), '{Enter}')
        expect(writesOf(catalog, 'PATCH')).toEqual([])
        held.open()
        await waitFor(() => expect(archivedNotice()).toBeVisible())
        expect(
          queryClient.getQueryData<{ archived: boolean }>(
            queryKeys.settings.catalogItem(portonId(catalog)),
          )?.archived,
        ).toBe(true)
        await waitFor(() => expect(save()).toBeEnabled())
        expect(writesOf(catalog, 'PATCH')).toEqual([])
      })

      it('shows "Restaurando…" on the notice when S-17 is reopened while the restore is pending, and does not move the focus', async () => {
        const held = gate()
        const { user, catalog } = renderCatalogApp('/settings/catalog')
        await screen.findByText('Portón corredizo')
        await user.click(
          screen.getByRole('button', { name: 'Ver archivados (5)' }),
        )
        catalog.holdNextRestore = held.opened
        await user.click(
          screen.getByRole('button', { name: 'Restaurar Pintura' }),
        )
        await waitFor(() => expect(writesOf(catalog, 'POST')).toHaveLength(1))
        await user.click(screen.getByRole('link', { name: 'Pintura' }))
        await screen.findByRole('heading', { level: 1, name: 'Editar ítem' })
        const waiting = await screen.findByRole('button', {
          name: 'Restaurando…',
        })
        expect(waiting).toHaveAttribute('aria-disabled', 'true')
        expect(save()).toBeDisabled()
        held.open()
        await waitFor(() => expect(archivedNotice()).toBeNull())
        // This instance did not send the action: the focus is not taken for it.
        expect(archiveButton()).not.toHaveFocus()
      })

      it('shows "Guardando…" on "Guardar ítem" when the save was sent from another instance', async () => {
        const held = gate()
        const { user, catalog } = await openFromList('Portón corredizo')
        server.use(
          http.patch(`${base}/catalog-items/:catalogItemId`, async () => {
            await held.opened
            return HttpResponse.json(catalog.items[0])
          }),
        )
        await replaceText(user, 'Nombre', 'Portón doble')
        await user.click(save())
        await screen.findByRole('button', { name: 'Guardando…' })
        await user.click(screen.getByRole('link', { name: '← Catálogo' }))
        const leave = await screen.findByRole('alertdialog')
        await user.click(within(leave).getByRole('button', { name: 'Salir' }))
        await screen.findByRole('heading', { level: 1, name: 'Catálogo' })
        await user.click(screen.getByRole('link', { name: /^Portón/ }))
        await screen.findByRole('heading', { level: 1, name: 'Editar ítem' })
        expect(
          await screen.findByRole('button', { name: 'Guardando…' }),
        ).toBeDisabled()
        held.open()
      })

      it('lets an archived item be edited (the contract allows it) and keeps the notice', async () => {
        const { user, catalog } = renderDirect('Pintura')
        await screen.findByDisplayValue('Pintura')
        expect(archivedNotice()).toBeVisible()
        expect(
          screen.queryByRole('button', { name: 'Archivar ítem' }),
        ).toBeNull()
        await replaceText(user, 'Nombre', 'Pintura al látex')
        await user.click(save())
        await screen.findByText('Guardamos «Pintura al látex».')
        expect(catalog.writes[0]?.body).toEqual({ name: 'Pintura al látex' })
        expect(archivedNotice()).toBeVisible()
      })
    })

    // 002/INV-F13, INV-F9, DD-F17: S-17 does not trust a list that is not confirmed, and measures its
    // changes against the base the form started from.
    describe('with the list not confirmed or a newer read of the item', () => {
      it('is not seeded with a list that is not confirmed: skeleton, a read of the item, and never the old price', async () => {
        const held = gate()
        const view = renderCatalogApp('/settings/catalog')
        await screen.findByText('Portón corredizo')
        view.catalog.failReads = true
        await invalidateCatalogList(view.queryClient)
        repriceOnServer(view.catalog)
        holdItemReads(view.catalog, held.opened)
        await view.user.click(
          screen.getByRole('link', { name: 'Portón corredizo' }),
        )
        expect(
          await screen.findByRole('region', { name: 'Cargando el ítem' }),
        ).toBeVisible()
        expect(screen.queryByDisplayValue('4.500,00')).toBeNull()
        // The skeleton paints before the read reaches the handler: under load the request may still be on its way.
        await waitFor(() =>
          expect(view.catalog.itemReads).toEqual([portonId(view.catalog)]),
        )
        held.open()
        expect(await screen.findByDisplayValue('5.000,00')).toBeVisible()
        expect(screen.queryByDisplayValue('4.500,00')).toBeNull()
      })

      it('measures the PATCH against the base of the form, not against a later read of the item', async () => {
        const { user, catalog, queryClient } =
          await openFromList('Portón corredizo')
        await replaceText(user, 'Nombre', 'Portón doble')
        repriceOnServer(catalog)
        await act(async () => {
          await queryClient.invalidateQueries({
            queryKey: queryKeys.settings.catalogItem(portonId(catalog)),
          })
        })
        await waitFor(() => expect(catalog.itemReads).toHaveLength(1))
        expect(field('Importe')).toHaveValue('4.500,00')
        await user.click(save())
        await screen.findByText('Guardamos «Portón doble».')
        expect(catalog.writes[0]?.body).toEqual({ name: 'Portón doble' })
        expect(field('Importe')).toHaveValue('5.000,00')
      })

      it('measures the PATCH against the base of the form after archiving too, and keeps what was typed', async () => {
        const { user, catalog } = await openFromList('Portón corredizo')
        await replaceText(user, 'Nombre', 'Portón doble')
        repriceOnServer(catalog)
        await user.click(archiveButton())
        await screen.findByText(/Archivaste «Portón corredizo»/)
        expect(field('Nombre')).toHaveValue('Portón doble')
        expect(field('Importe')).toHaveValue('4.500,00')
        await user.click(save())
        await screen.findByText('Guardamos «Portón doble».')
        expect(writesOf(catalog, 'PATCH')[0]?.body).toEqual({
          name: 'Portón doble',
        })
      })

      it('writes the response of the item and leaves the list only invalidated: no read of the item or the list while S-17 is open, a read of the list on the way back', async () => {
        const { user, catalog } = await openFromList('Portón corredizo')
        expect(catalog.reads).toHaveLength(1)
        await replaceText(user, 'Importe', '5000')
        await user.click(save())
        await screen.findByText('Guardamos «Portón corredizo».')
        await new Promise((resolve) => setTimeout(resolve, 50))
        expect(catalog.itemReads).toEqual([])
        expect(catalog.reads).toHaveLength(1)
        await user.click(screen.getByRole('link', { name: '← Catálogo' }))
        await screen.findByRole('heading', { level: 1, name: 'Catálogo' })
        await waitFor(() => expect(catalog.reads).toHaveLength(2))
        expect(await screen.findByText('USD 5.000,00 por unidad')).toBeVisible()
      })
    })
  })
})
