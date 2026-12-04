import type { QueryClient } from '@tanstack/react-query'
import { act, screen, waitFor, within } from '@testing-library/react'
import userEvent, { type UserEvent } from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { beforeAll, describe, expect, it } from 'vitest'
import { queryKeys } from '@/api/queryKeys'
import type { Category } from '@/api/types'
import { base, problemResponse } from '@/test/company'
import {
  adminSession,
  buildCategory,
  categoryId,
  genericCategories,
  operatorSession,
  screenCategories,
  serveCategories,
  systemCategories,
  type CategoriesServer,
  type CategoriesServerOptions,
} from '@/test/configuration'
import { preloadCategoriesModules } from '@/test/categoryScreen'
import { gate } from '@/test/gate'
import { server } from '@/test/msw/server'
import { renderApp } from '@/test/renderApp'
import { openActionsMenu, runRowAction } from '@/test/stageScreen'

// The <h1> of the 001 guard's ForbiddenState: the operator must never get it on a read-only screen.
const forbiddenTitle = 'No tenés acceso a esta sección'

const title = 'Categorías de ingresos y egresos'

async function renderCategories(options?: CategoriesServerOptions) {
  const categories = serveCategories(options)
  const view = renderApp(['/settings/categories'])
  await screen.findByRole('heading', { level: 1, name: title })
  await screen.findByRole('heading', { level: 2, name: 'Egresos' })
  return { ...view, categories, user: userEvent.setup() }
}

const section = (name: 'Ingresos' | 'Egresos') =>
  screen.getByRole('heading', { level: 2, name }).closest('section')!
const rowNames = (name: 'Ingresos' | 'Egresos') =>
  within(section(name))
    .getAllByRole('button', { name: /^Acciones para / })
    .map((button) =>
      button.getAttribute('aria-label')?.replace('Acciones para ', ''),
    )
const row = (name: string) => {
  const item = screen.getByText(name, { selector: 'p' }).closest('li')
  if (!item) throw new Error(`No row for ${name}`)
  return item
}
const addButton = (type: 'ingreso' | 'egreso') =>
  screen.getByRole('button', { name: `Agregar categoría de ${type}` })
const trigger = (name: string) =>
  screen.getByRole('button', { name: `Acciones para ${name}`, hidden: true })
const archivedToggle = (count: number) =>
  screen.getByRole('button', { name: `Ver archivadas (${count})` })
const archivedToast = (name: string) =>
  `Archivaste «${name}». La encontrás en Archivadas.`
const duplicateError =
  'Ya hay otra categoría activa del mismo tipo con ese nombre.'
const writesOf = (state: CategoriesServer, prefix: string) =>
  state.writes.filter((write) => write.call.startsWith(prefix))

async function addCategory(
  user: UserEvent,
  type: 'ingreso' | 'egreso',
  name: string,
) {
  await user.click(addButton(type))
  const field = await screen.findByRole('textbox', { name: 'Nombre' })
  await user.type(field, name)
  await user.click(screen.getByRole('button', { name: 'Agregar categoría' }))
  return field
}

async function renameCategory(user: UserEvent, from: string, to: string) {
  await runRowAction(user, from, 'Renombrar')
  const field = await screen.findByRole('textbox', { name: 'Nombre' })
  await user.clear(field)
  await user.type(field, to)
  await user.click(screen.getByRole('button', { name: 'Guardar nombre' }))
}

/** The archive is applied on the server and the reload that follows answers 503. */
async function archiveWithFailedReload(
  user: UserEvent,
  categories: CategoriesServer,
  name: string,
) {
  categories.failReads = true
  await runRowAction(user, name, 'Archivar')
  await screen.findByText(archivedToast(name))
  await waitFor(() => expect(trigger(name)).toHaveFocus())
}

/** A read with no write behind it: the test invalidates the `QueryClient` it created (nothing is replaced). */
async function invalidateList(view: { queryClient: QueryClient }) {
  const client = view.queryClient
  await act(async () => {
    await client.invalidateQueries({ queryKey: queryKeys.settings.categories })
  })
}

// T-002-F302 (Historia 3, FR-003, FR-004, FR-008, BR-F1, BR-F6 a BR-F8, BR-F12, BR-F16, INV-F6,
// INV-F7, INV-F8, INV-F13, DD-F6, DD-F7, DD-F9, DD-F16)
describe('CategoriesPage', () => {
  beforeAll(preloadCategoriesModules)

  describe('reading', () => {
    it('shows a busy region while the categories load', async () => {
      serveCategories()
      // Held, then released (also when an assertion fails): aborting a mocked response still in flight
      // at cleanup lets the next test's request to the same origin skip MSW (MSW 3 intercepts at the socket).
      const held = gate()
      server.use(
        http.get(`${base}/categories`, async () => {
          await held.opened // falls through to the served list
        }),
      )
      renderApp(['/settings/categories'])
      const region = { name: 'Cargando las categorías' }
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

    it('offers to retry with the error code when the list cannot be read', async () => {
      serveCategories()
      server.use(
        http.get(`${base}/categories`, () =>
          problemResponse('internal', 500, { instance: 'req-123' }),
        ),
      )
      const user = userEvent.setup()
      renderApp(['/settings/categories'])
      expect(
        await screen.findByText('No pudimos cargar las categorías.'),
      ).toBeVisible()
      expect(screen.getAllByText(/req-123/).length).toBeGreaterThan(0)
      serveCategories()
      await user.click(screen.getByRole('button', { name: 'Reintentar' }))
      expect(
        await screen.findByRole('heading', { level: 2, name: 'Egresos' }),
      ).toBeVisible()
    })

    it('lists income and expense with their own heading, "Del sistema" on the five, archived closed (DD-F7)', async () => {
      const { categories } = await renderCategories({
        categories: genericCategories(),
      })
      expect(categories.reads).toHaveLength(1)
      expect(categories.reads[0]).toContain('include_archived=true')
      expect(rowNames('Ingresos')).toEqual([
        'Aportes de socios',
        'Cobros de clientes',
      ])
      expect(rowNames('Egresos')).toEqual([
        'Pagos a empleados',
        'Pagos a proveedores',
        'Retiros de socios',
      ])
      expect(screen.getAllByText('Del sistema')).toHaveLength(5)
      const toggle = archivedToggle(1)
      expect(toggle).toHaveAttribute('aria-expanded', 'false')
      expect(screen.queryByText('Alquiler')).not.toBeVisible()
    })

    it('says so when a section has no rows', async () => {
      serveCategories({
        categories: systemCategories().filter(
          (item) => item.type === 'expense',
        ),
      })
      renderApp(['/settings/categories'])
      expect(
        await screen.findByText('Todavía no hay categorías de ingreso.'),
      ).toBeVisible()
      expect(
        screen.queryByText('Todavía no hay categorías de egreso.'),
      ).toBeNull()
    })

    it('shows the operator a read-only list with a notice, the archived ones, and never the forbidden screen (BR-F1, INV-F8)', async () => {
      const user = userEvent.setup()
      serveCategories({ session: operatorSession() })
      renderApp(['/settings/categories'])
      expect(
        await screen.findByRole('heading', { level: 2, name: 'Egresos' }),
      ).toBeVisible()
      expect(
        screen.getByText('Solo un administrador puede cambiar las categorías.'),
      ).toBeVisible()
      expect(
        screen.queryByRole('button', { name: /^Agregar categoría/ }),
      ).toBeNull()
      expect(
        screen.queryByRole('button', { name: /^Acciones para / }),
      ).toBeNull()
      expect(screen.queryByText(forbiddenTitle)).toBeNull()
      await user.click(archivedToggle(1))
      expect(screen.getByText('Peajes')).toBeVisible()
      expect(screen.getByText('Egreso · Archivada')).toBeVisible()
    })
  })

  describe('the actions menu', () => {
    it('offers only "Renombrar" on a system category and "Renombrar" and "Archivar" on an own one (BR-F6)', async () => {
      const { user } = await renderCategories()
      await openActionsMenu(user, 'Cobros de clientes')
      expect(
        screen.getAllByRole('menuitem').map((item) => item.textContent),
      ).toEqual(['Renombrar'])
      await user.keyboard('{Escape}')
      await openActionsMenu(user, 'Otros ingresos')
      expect(
        screen.getAllByRole('menuitem').map((item) => item.textContent),
      ).toEqual(['Renombrar', 'Archivar'])
    })

    it('offers "Restaurar" and "Renombrar" on an archived one', async () => {
      const { user } = await renderCategories()
      await user.click(archivedToggle(1))
      await openActionsMenu(user, 'Peajes')
      expect(
        screen.getAllByRole('menuitem').map((item) => item.textContent),
      ).toEqual(['Restaurar', 'Renombrar'])
    })

    it('treats a system category with a key the client does not know as a system one (INV-F7)', async () => {
      const unknown = buildCategory({
        name: 'Impuestos',
        type: 'expense',
        system: true,
        system_key: 'tax_payments' as unknown as Category['system_key'],
      })
      const { user } = await renderCategories({
        categories: [...systemCategories(), unknown],
      })
      expect(row('Impuestos')).toHaveTextContent('Del sistema')
      await openActionsMenu(user, 'Impuestos')
      expect(
        screen.getAllByRole('menuitem').map((item) => item.textContent),
      ).toEqual(['Renombrar'])
      expect(screen.queryByText(/Las categorías del sistema/)).toBeNull()
    })
  })

  describe('adding', () => {
    it('opens "Nueva categoría de egreso" without a type selector, and says the type cannot change (BR-F7)', async () => {
      const { user } = await renderCategories()
      await user.click(addButton('egreso'))
      const dialog = await screen.findByRole('dialog', {
        name: 'Nueva categoría de egreso',
      })
      expect(
        within(dialog).getByText('El tipo no se puede cambiar después.'),
      ).toBeVisible()
      expect(within(dialog).queryByRole('radio')).toBeNull()
      expect(within(dialog).queryByRole('combobox')).toBeNull()
      expect(
        within(dialog).getByRole('textbox', { name: 'Nombre' }),
      ).toHaveFocus()
    })

    it('sends the type of the section, announces it, reads the list again and gives the focus back to "+ Agregar" (BR-F7)', async () => {
      const { user, categories } = await renderCategories({
        categories: screenCategories().filter((c) => c.name !== 'Combustible'),
      })
      const readsBefore = categories.reads.length
      await addCategory(user, 'egreso', 'Combustible')
      await screen.findByText('Agregaste la categoría «Combustible».')
      expect(categories.writes).toEqual([
        {
          call: 'POST /categories',
          body: { name: 'Combustible', type: 'expense' },
        },
      ])
      expect(categories.reads.length).toBeGreaterThan(readsBefore)
      expect(rowNames('Egresos')).toContain('Combustible')
      await waitFor(() => expect(addButton('egreso')).toHaveFocus())
    })

    it('sends the type of the income section when the income button was used', async () => {
      const { user, categories } = await renderCategories()
      await addCategory(user, 'ingreso', 'Intereses')
      await screen.findByText('Agregaste la categoría «Intereses».')
      expect(categories.writes[0]?.body).toEqual({
        name: 'Intereses',
        type: 'income',
      })
      await waitFor(() => expect(addButton('ingreso')).toHaveFocus())
    })

    it('blocks a name that an active one of the same type has, without a request, in any case (confirmed list)', async () => {
      const { user, categories } = await renderCategories({
        categories: [...screenCategories(), buildCategory({ name: 'Flete' })],
      })
      const field = await addCategory(user, 'egreso', 'flete')
      expect(await screen.findByText(duplicateError)).toBeVisible()
      expect(field).toHaveAttribute('aria-invalid', 'true')
      expect(categories.writes).toEqual([])
    })

    it('does not block a name that only an archived one or the other type has', async () => {
      const { user, categories } = await renderCategories()
      await addCategory(user, 'egreso', 'peajes')
      await screen.findByText('Agregaste la categoría «peajes».')
      await addCategory(user, 'ingreso', 'Alquiler')
      await screen.findByText('Agregaste la categoría «Alquiler».')
      expect(categories.writes).toHaveLength(2)
    })

    it('asks for a name and counts at most 60 characters, trimmed like the server', async () => {
      const { user, categories } = await renderCategories()
      await user.click(addButton('egreso'))
      await user.type(
        await screen.findByRole('textbox', { name: 'Nombre' }),
        '  ',
      )
      await user.click(
        screen.getByRole('button', { name: 'Agregar categoría' }),
      )
      expect(await screen.findByText('Escribí un nombre.')).toBeVisible()
      await user.clear(screen.getByRole('textbox', { name: 'Nombre' }))
      await user.type(
        screen.getByRole('textbox', { name: 'Nombre' }),
        'x'.repeat(61),
      )
      await user.click(
        screen.getByRole('button', { name: 'Agregar categoría' }),
      )
      expect(
        await screen.findByText('Es demasiado largo (máximo 60 caracteres).'),
      ).toBeVisible()
      expect(categories.writes).toEqual([])
    })

    it('shows the 409 name_taken in the field with the focus there, keeps the text and reads the list', async () => {
      const { user, categories } = await renderCategories()
      server.use(
        http.post(`${base}/categories`, () =>
          problemResponse('name_taken', 409),
        ),
      )
      const readsBefore = categories.reads.length
      const field = await addCategory(user, 'egreso', 'Gasoil')
      expect(await screen.findByText(duplicateError)).toBeVisible()
      expect(field).toHaveFocus()
      expect(field).toHaveValue('Gasoil')
      await waitFor(() =>
        expect(categories.reads.length).toBeGreaterThan(readsBefore),
      )
    })

    it('disables the submit with progress text, and a double click sends one request (BR-F12)', async () => {
      const held = gate()
      const { user } = await renderCategories()
      let posts = 0
      server.use(
        http.post(`${base}/categories`, async () => {
          posts += 1
          await held.opened
          return HttpResponse.json(
            buildCategory({ name: 'Gasoil', type: 'expense' }),
            { status: 201 },
          )
        }),
      )
      await user.click(addButton('egreso'))
      await user.type(
        await screen.findByRole('textbox', { name: 'Nombre' }),
        'Gasoil',
      )
      await user.dblClick(
        screen.getByRole('button', { name: 'Agregar categoría' }),
      )
      expect(
        await screen.findByRole('button', { name: 'Agregando…' }),
      ).toBeDisabled()
      held.open()
      await screen.findByText('Agregaste la categoría «Gasoil».')
      expect(posts).toBe(1)
    })
  })

  describe('renaming', () => {
    it('sends the new name, says so and gives the focus back to the [⋮] of that category by id', async () => {
      const { user, categories } = await renderCategories()
      const cobrosId = categoryId('Cobros de clientes', categories.categories)
      await runRowAction(user, 'Cobros de clientes', 'Renombrar')
      const dialog = await screen.findByRole('dialog', {
        name: 'Renombrar categoría',
      })
      expect(
        within(dialog).getByRole('textbox', { name: 'Nombre' }),
      ).toHaveValue('Cobros de clientes')
      await user.clear(within(dialog).getByRole('textbox', { name: 'Nombre' }))
      await user.type(
        within(dialog).getByRole('textbox', { name: 'Nombre' }),
        'Cobranzas',
      )
      await user.click(
        within(dialog).getByRole('button', { name: 'Guardar nombre' }),
      )
      await screen.findByText('Cambiaste el nombre a «Cobranzas».')
      expect(categories.writes).toEqual([
        {
          call: `PATCH /categories/${cobrosId}`,
          body: { name: 'Cobranzas' },
        },
      ])
      expect(rowNames('Ingresos')).toEqual([
        'Aportes de socios',
        'Cobranzas',
        'Otros ingresos',
      ])
      await waitFor(() => expect(trigger('Cobranzas')).toHaveFocus())
    })

    it('sends nothing when the name did not change, and closes', async () => {
      const { user, categories } = await renderCategories()
      await runRowAction(user, 'Materiales', 'Renombrar')
      await user.click(
        await screen.findByRole('button', { name: 'Guardar nombre' }),
      )
      await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
      expect(categories.writes).toEqual([])
      await waitFor(() => expect(trigger('Materiales')).toHaveFocus())
    })

    it('lets a category be renamed to its own name in another case', async () => {
      const { user, categories } = await renderCategories()
      await renameCategory(user, 'Materiales', 'MATERIALES')
      await screen.findByText('Cambiaste el nombre a «MATERIALES».')
      expect(categories.writes).toHaveLength(1)
    })

    it('shows the 409 name_taken in the field when another one has the name', async () => {
      const { user, categories } = await renderCategories()
      server.use(
        http.patch(`${base}/categories/:categoryId`, () =>
          problemResponse('name_taken', 409),
        ),
      )
      await renameCategory(user, 'Materiales', 'Combustible')
      const field = await screen.findByRole('textbox', { name: 'Nombre' })
      expect(await screen.findByText(duplicateError)).toBeVisible()
      expect(field).toHaveFocus()
      expect(categories.writes).toEqual([])
    })

    it('closes the dialog and explains when the category is gone (404)', async () => {
      const { user } = await renderCategories()
      server.use(
        http.patch(`${base}/categories/:categoryId`, () =>
          problemResponse('not_found', 404),
        ),
      )
      await renameCategory(user, 'Materiales', 'Aceites')
      expect(
        await screen.findByText(
          'Esa categoría ya no está. Actualizamos la lista.',
        ),
      ).toBeVisible()
      await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
    })
  })

  describe('archiving and restoring', () => {
    it('archives with no confirmation, says where it went and sends the focus to the next one of its type (DD-F9, INV-F6)', async () => {
      const { user, categories } = await renderCategories()
      await runRowAction(user, 'Alquiler', 'Archivar')
      await screen.findByText(archivedToast('Alquiler'))
      expect(screen.queryByRole('alertdialog')).toBeNull()
      expect(screen.queryByRole('dialog')).toBeNull()
      expect(categories.writes).toEqual([
        {
          call: `POST /categories/${categoryId('Alquiler', categories.categories)}/archive`,
          body: undefined,
        },
      ])
      expect(archivedToggle(2)).toBeVisible()
      await waitFor(() => expect(trigger('Combustible')).toHaveFocus())
    })

    it('sends the focus to the previous one when the archived is the last of its type', async () => {
      const { user } = await renderCategories()
      await runRowAction(user, 'Materiales', 'Archivar')
      await screen.findByText(archivedToast('Materiales'))
      expect(archivedToggle(2)).toBeVisible()
      await waitFor(() => expect(trigger('Combustible')).toHaveFocus())
    })

    it('sends the focus to "+ Agregar" of the section when the archived was the only row of it', async () => {
      const { user } = await renderCategories({
        categories: [
          buildCategory({ name: 'Cobros varios', type: 'income' }),
          ...systemCategories().filter((item) => item.type === 'expense'),
        ],
      })
      await runRowAction(user, 'Cobros varios', 'Archivar')
      await screen.findByText(archivedToast('Cobros varios'))
      expect(
        await screen.findByText('Todavía no hay categorías de ingreso.'),
      ).toBeVisible()
      await waitFor(() => expect(addButton('ingreso')).toHaveFocus())
    })

    it('disables the items of the row while it waits, with the text of the operation, and never the [⋮] (BR-F12, INV-F13)', async () => {
      const held = gate()
      const { user, categories } = await renderCategories({
        holdArchive: held.opened,
      })
      await runRowAction(user, 'Combustible', 'Archivar')
      await waitFor(() => expect(categories.writes).toHaveLength(1))
      expect(row('Combustible')).toHaveTextContent('Archivando…')
      expect(trigger('Combustible')).toBeEnabled()
      await waitFor(() => expect(trigger('Combustible')).toHaveFocus())
      await user.keyboard('{Enter}')
      for (const item of await screen.findAllByRole('menuitem'))
        expect(item).toHaveAttribute('aria-disabled', 'true')
      await user.keyboard('{Escape}')
      held.open()
      await screen.findByText(archivedToast('Combustible'))
    })

    it('restores from the archived list, says so and, with it empty, sends the focus to "+ Agregar" of the type', async () => {
      const { user, categories } = await renderCategories({
        categories: genericCategories(),
      })
      await user.click(archivedToggle(1))
      await runRowAction(user, 'Alquiler', 'Restaurar')
      await screen.findByText('Restauraste «Alquiler».')
      expect(categories.writes).toHaveLength(1)
      expect(rowNames('Egresos')).toContain('Alquiler')
      expect(
        screen.queryByRole('button', { name: /^Ver archivadas/ }),
      ).toBeNull()
      await waitFor(() => expect(addButton('egreso')).toHaveFocus())
    })

    it('sends the focus to the neighbour in Archivadas when more are left', async () => {
      const { user } = await renderCategories({
        categories: [
          ...screenCategories(),
          buildCategory({ name: 'Zapatos', type: 'expense', archived: true }),
        ],
      })
      await user.click(archivedToggle(2))
      await runRowAction(user, 'Peajes', 'Restaurar')
      await screen.findByText('Restauraste «Peajes».')
      await waitFor(() => expect(trigger('Zapatos')).toHaveFocus())
    })

    it('explains a 409 name_taken on restore in a toast and keeps it archived', async () => {
      const { user, categories } = await renderCategories({
        categories: [
          ...screenCategories(),
          buildCategory({ name: 'peajes', type: 'expense' }),
        ],
      })
      const readsBefore = categories.reads.length
      await user.click(archivedToggle(1))
      await runRowAction(user, 'Peajes', 'Restaurar')
      expect(
        await screen.findByText(
          /No pudimos restaurarla: ya hay otra categoría activa del mismo tipo con ese nombre\./,
        ),
      ).toBeVisible()
      expect(
        screen.getByText(/Renombrá una de las dos y probá de nuevo\./),
      ).toBeVisible()
      expect(archivedToggle(1)).toBeVisible()
      await waitFor(() =>
        expect(categories.reads.length).toBeGreaterThan(readsBefore),
      )
    })

    it('explains a 409 invalid_state on archive (an old list) and reads the list again', async () => {
      const { user, categories } = await renderCategories()
      server.use(
        http.post(`${base}/categories/:categoryId/archive`, () =>
          problemResponse('invalid_state', 409),
        ),
      )
      const readsBefore = categories.reads.length
      await runRowAction(user, 'Materiales', 'Archivar')
      expect(
        await screen.findByText(
          'Las categorías del sistema no se pueden archivar.',
        ),
      ).toBeVisible()
      await waitFor(() =>
        expect(categories.reads.length).toBeGreaterThan(readsBefore),
      )
    })

    it('says the category is gone on a 404 and reads the list again', async () => {
      const { user, categories } = await renderCategories()
      server.use(
        http.post(`${base}/categories/:categoryId/archive`, () =>
          problemResponse('not_found', 404),
        ),
      )
      const readsBefore = categories.reads.length
      await runRowAction(user, 'Materiales', 'Archivar')
      expect(
        await screen.findByText(
          'Esa categoría ya no está. Actualizamos la lista.',
        ),
      ).toBeVisible()
      await waitFor(() =>
        expect(categories.reads.length).toBeGreaterThan(readsBefore),
      )
    })

    it('drops to read-only when the server answers 403 and the session no longer has the permission (INV-F8)', async () => {
      const { user } = await renderCategories()
      let demoted = false
      server.use(
        http.get(`${base}/me`, () =>
          HttpResponse.json(demoted ? operatorSession() : adminSession()),
        ),
        http.post(`${base}/categories/:categoryId/archive`, () => {
          demoted = true
          return problemResponse('forbidden', 403)
        }),
      )
      await runRowAction(user, 'Materiales', 'Archivar')
      await waitFor(() =>
        expect(
          screen.queryByRole('button', { name: /^Acciones para / }),
        ).toBeNull(),
      )
      expect(
        screen.getByText('Solo un administrador puede cambiar las categorías.'),
      ).toBeVisible()
      expect(screen.queryByText(forbiddenTitle)).toBeNull()
    })
  })

  // 002/DD-F16, BR-F16, INV-F13, §15.5: with the reload after a write failed the screen keeps the old
  // list and decides nothing with it.
  describe('with the list not confirmed', () => {
    it('keeps the old list with no notice and the focus on the [⋮] when the reload after an archive fails', async () => {
      const held = gate()
      const { user, categories } = await renderCategories({
        holdArchive: held.opened,
      })
      await runRowAction(user, 'Combustible', 'Archivar')
      await waitFor(() => expect(categories.writes).toHaveLength(1))
      expect(trigger('Combustible')).toBeEnabled()
      await waitFor(() => expect(trigger('Combustible')).toHaveFocus())
      categories.failReads = true
      const readsBefore = categories.reads.length
      held.open()
      await screen.findByText(archivedToast('Combustible'))
      expect(categories.reads.length).toBeGreaterThan(readsBefore)
      expect(rowNames('Egresos')).toContain('Combustible')
      expect(archivedToggle(1)).toBeVisible()
      const main = screen.getByRole('main')
      expect(within(main).queryByRole('alert')).toBeNull()
      expect(trigger('Combustible')).toHaveFocus()
    })

    it('scenario A: an add with a name the old list still has sends the POST, and the server accepts it', async () => {
      const { user, categories } = await renderCategories()
      await archiveWithFailedReload(user, categories, 'Combustible')
      categories.failReads = false
      const field = await addCategory(user, 'egreso', 'Combustible')
      await screen.findByText('Agregaste la categoría «Combustible».')
      expect(screen.queryByText(duplicateError)).toBeNull()
      expect(field).not.toBeInTheDocument()
      expect(writesOf(categories, 'POST /categories').at(-1)?.body).toEqual({
        name: 'Combustible',
        type: 'expense',
      })
      expect(
        rowNames('Egresos').filter((name) => name === 'Combustible'),
      ).toHaveLength(1)
      expect(archivedToggle(2)).toBeVisible()
      await waitFor(() => expect(addButton('egreso')).toHaveFocus())
    })

    it('scenario A: the server 409 name_taken lands in the field with the focus, the text and a new read', async () => {
      const { user, categories } = await renderCategories()
      await archiveWithFailedReload(user, categories, 'Combustible')
      categories.failReads = false
      server.use(
        http.post(`${base}/categories`, () =>
          problemResponse('name_taken', 409),
        ),
      )
      const readsBefore = categories.reads.length
      const field = await addCategory(user, 'egreso', 'Combustible')
      expect(await screen.findByText(duplicateError)).toBeVisible()
      expect(field).toHaveFocus()
      expect(field).toHaveValue('Combustible')
      await waitFor(() =>
        expect(categories.reads.length).toBeGreaterThan(readsBefore),
      )
    })

    it('scenario A, renaming: the old name is not checked either', async () => {
      const { user, categories } = await renderCategories()
      categories.failReads = true
      await renameCategory(user, 'Combustible', 'Gasoil')
      await screen.findByText('Cambiaste el nombre a «Gasoil».')
      expect(rowNames('Egresos')).toContain('Combustible')
      categories.failReads = false
      await addCategory(user, 'egreso', 'combustible')
      await screen.findByText('Agregaste la categoría «combustible».')
      expect(writesOf(categories, 'POST /categories')[0]?.body).toEqual({
        name: 'combustible',
        type: 'expense',
      })
    })

    it('still blocks a repeated name without a request when the list is confirmed', async () => {
      const { user, categories } = await renderCategories()
      await addCategory(user, 'egreso', 'combustible')
      expect(await screen.findByText(duplicateError)).toBeVisible()
      expect(categories.writes).toEqual([])
    })

    it('scenario B: the focus goes to the next one that is still there, not to one that is gone', async () => {
      const { user, categories } = await renderCategories()
      await archiveWithFailedReload(user, categories, 'Combustible')
      categories.failReads = false
      await runRowAction(user, 'Alquiler', 'Archivar')
      await screen.findByText(archivedToast('Alquiler'))
      await waitFor(() => expect(trigger('Materiales')).toHaveFocus())
      expect(rowNames('Egresos')).not.toContain('Combustible')
      expect(document.body).not.toHaveFocus()
    })

    it('scenario B: with none after it, the focus goes to the previous one that is still there', async () => {
      const { user, categories } = await renderCategories()
      await archiveWithFailedReload(user, categories, 'Combustible')
      categories.failReads = false
      await runRowAction(user, 'Materiales', 'Archivar')
      await screen.findByText(archivedToast('Materiales'))
      await waitFor(() => expect(trigger('Alquiler')).toHaveFocus())
    })

    it('after a failed reload, the next good read chooses the focus with the order saved when archiving', async () => {
      const view = await renderCategories()
      const { user, categories } = view
      await archiveWithFailedReload(user, categories, 'Combustible')
      categories.failReads = false
      await invalidateList(view)
      await waitFor(() => expect(trigger('Materiales')).toHaveFocus())
      expect(rowNames('Egresos')).not.toContain('Combustible')
    })

    it('lets the last action choose the focus: an older destination does not take the list that the newer read brings', async () => {
      const { user, categories } = await renderCategories({
        categories: [
          ...screenCategories(),
          buildCategory({ name: 'Neumáticos', type: 'expense' }),
          buildCategory({ name: 'Seguros', type: 'expense' }),
        ],
      })
      await archiveWithFailedReload(user, categories, 'Combustible')
      categories.failReads = false
      await runRowAction(user, 'Neumáticos', 'Archivar')
      await screen.findByText(archivedToast('Neumáticos'))
      // Combustible's next one would be Materiales; the last action says Seguros.
      await waitFor(() => expect(trigger('Seguros')).toHaveFocus())
    })

    it('keeps an archive or a restore pending until the reload that follows ends (INV-F13)', async () => {
      const held = gate()
      const { user, categories } = await renderCategories({
        holdReadAfterWrite: held.opened,
      })
      await runRowAction(user, 'Combustible', 'Archivar')
      await waitFor(() => expect(categories.writes).toHaveLength(1))
      await waitFor(() => expect(categories.reads.length).toBeGreaterThan(1))
      expect(row('Combustible')).toHaveTextContent('Archivando…')
      expect(screen.queryByText(archivedToast('Combustible'))).toBeNull()
      held.open()
      await screen.findByText(archivedToast('Combustible'))
      expect(screen.queryByText('Archivando…')).toBeNull()
    })

    it('keeps a restore pending until the reload that follows ends (INV-F13)', async () => {
      const held = gate()
      const { user, categories } = await renderCategories({
        holdReadAfterWrite: held.opened,
      })
      await user.click(archivedToggle(1))
      await runRowAction(user, 'Peajes', 'Restaurar')
      await waitFor(() => expect(categories.writes).toHaveLength(1))
      await waitFor(() => expect(categories.reads.length).toBeGreaterThan(1))
      expect(row('Peajes')).toHaveTextContent('Restaurando…')
      expect(screen.queryByText('Restauraste «Peajes».')).toBeNull()
      held.open()
      await screen.findByText('Restauraste «Peajes».')
    })

    it('keeps a rename pending until the reload that follows ends (INV-F13)', async () => {
      const held = gate()
      const { user, categories } = await renderCategories({
        holdReadAfterWrite: held.opened,
      })
      await renameCategory(user, 'Materiales', 'Aceites')
      await waitFor(() => expect(categories.writes).toHaveLength(1))
      await waitFor(() => expect(categories.reads.length).toBeGreaterThan(1))
      expect(screen.getByRole('button', { name: 'Guardando…' })).toBeDisabled()
      expect(screen.queryByText('Cambiaste el nombre a «Aceites».')).toBeNull()
      held.open()
      await screen.findByText('Cambiaste el nombre a «Aceites».')
    })

    it('does not take the focus from the control the person chose while the list was not confirmed', async () => {
      const view = await renderCategories()
      const { user, categories } = view
      await archiveWithFailedReload(user, categories, 'Combustible')
      addButton('ingreso').focus()
      categories.failReads = false
      await invalidateList(view)
      await waitFor(() =>
        expect(rowNames('Egresos')).not.toContain('Combustible'),
      )
      expect(addButton('ingreso')).toHaveFocus()
      await user.keyboard('{Tab}')
      expect(document.activeElement).not.toBe(trigger('Materiales'))
    })

    it('keeps the focus on the [⋮] when the next read fails too', async () => {
      const view = await renderCategories()
      const { user, categories } = view
      await archiveWithFailedReload(user, categories, 'Combustible')
      await invalidateList(view)
      expect(rowNames('Egresos')).toContain('Combustible')
      expect(trigger('Combustible')).toHaveFocus()
      expect(document.body).not.toHaveFocus()
    })

    it('restore: waits for a confirmed list and then sends the focus to "+ Agregar" of the type', async () => {
      const view = await renderCategories()
      const { user, categories } = view
      await user.click(archivedToggle(1))
      categories.failReads = true
      await runRowAction(user, 'Peajes', 'Restaurar')
      await screen.findByText('Restauraste «Peajes».')
      expect(archivedToggle(1)).toBeVisible()
      await waitFor(() => expect(trigger('Peajes')).toHaveFocus())
      categories.failReads = false
      await invalidateList(view)
      await waitFor(() => expect(addButton('egreso')).toHaveFocus())
      expect(
        screen.queryByRole('button', { name: /^Ver archivadas/ }),
      ).toBeNull()
      expect(rowNames('Egresos')).toContain('Peajes')
    })

    it('rename: the row keeps its old name and place, and with a good read the focus follows the same category by id', async () => {
      const view = await renderCategories()
      const { user, categories } = view
      categories.failReads = true
      await renameCategory(user, 'Materiales', 'Aceites')
      await screen.findByText('Cambiaste el nombre a «Aceites».')
      expect(row('Materiales')).toBeVisible()
      await waitFor(() => expect(trigger('Materiales')).toHaveFocus())
      categories.failReads = false
      await invalidateList(view)
      await waitFor(() => expect(trigger('Aceites')).toHaveFocus())
      const names = rowNames('Egresos')
      expect(names.indexOf('Aceites')).toBeLessThan(names.indexOf('Alquiler'))
    })

    it('waits for the reload before the add finishes: the submit says "Agregando…" until the GET answers (INV-F13)', async () => {
      const held = gate()
      const { user, categories } = await renderCategories({
        holdReadAfterWrite: held.opened,
      })
      await user.click(addButton('egreso'))
      await user.type(
        await screen.findByRole('textbox', { name: 'Nombre' }),
        'Fletes',
      )
      await user.click(
        screen.getByRole('button', { name: 'Agregar categoría' }),
      )
      await waitFor(() => expect(categories.writes).toHaveLength(1))
      await waitFor(() => expect(categories.reads.length).toBeGreaterThan(1))
      expect(screen.getByRole('button', { name: 'Agregando…' })).toBeDisabled()
      expect(screen.getByRole('dialog')).toBeVisible()
      expect(screen.queryByText('Agregaste la categoría «Fletes».')).toBeNull()
      held.open()
      await screen.findByText('Agregaste la categoría «Fletes».')
      await waitFor(() => expect(addButton('egreso')).toHaveFocus())
    })
  })
})
