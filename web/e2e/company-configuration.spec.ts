import { randomUUID } from 'node:crypto'
import { expect, test, type Locator, type Page } from '@playwright/test'
import { extractEmailLink, waitForEmail } from './support'

const origin = 'https://localhost:8443'
const adminPassword = 'Example test password 123!'
const operatorPassword = 'Operator test password 123!'

// A toast is announced once and goes away by itself, so each step waits for its text.
const expectToast = (page: Page, text: string) =>
  expect(page.getByText(text, { exact: true })).toBeVisible()

const openMenu = async (page: Page, name: string) => {
  await page.getByRole('button', { name: `Acciones para ${name}` }).click()
}

const pickMenuItem = async (page: Page, name: string) => {
  await page.getByRole('menuitem', { name, exact: true }).click()
}

// getByLabel('Nombre', { exact: true }) also reads the decorative asterisk of "Nombre *"; the
// accessible name does not include it (the asterisk is aria-hidden), so the role query is exact.
const catalogNameField = (page: Page) =>
  page.getByRole('textbox', { name: 'Nombre', exact: true })

const stageList = (page: Page) =>
  page.getByRole('list').filter({ has: page.getByText('Perdido') })

// The sections of the categories screen are lists, found by a row that only they have.
const categoryList = (page: Page, row: string) =>
  page.getByRole('list').filter({ hasText: row })

// Items of a list, each one reduced to its first line (the name) so the order is what is compared.
const expectNames = (list: Locator, names: string[]) =>
  expect(list.getByRole('listitem')).toHaveText(
    names.map((name) => new RegExp(`^${name}`)),
  )

// T-002-F601 (SC-001, FR-001 a FR-008): a workshop configured from the interface, end to end.
test('a company is configured from the interface and an operator sees it read-only', async ({
  page,
  browser,
}) => {
  test.setTimeout(240_000)
  const adminEmail = `f601-admin-${randomUUID()}@example.test`
  const operatorEmail = `f601-operator-${randomUUID()}@example.test`
  const adminName = 'Herrera de prueba'
  const operatorName = 'Operario de prueba'
  const companyName = `Herrería E2E ${randomUUID().slice(0, 8)}`

  // 1. Registration with the "Genérico" template lands on the dashboard.
  await page.goto('/signup')
  await page.getByLabel('Tu nombre').fill(adminName)
  await page.getByLabel('Email').fill(adminEmail)
  await page.getByLabel('Contraseña').fill(adminPassword)
  await page.getByLabel('Nombre de la empresa').fill(companyName)
  await page.getByRole('radio', { name: 'Genérico' }).check()
  await page.getByRole('button', { name: 'Crear cuenta' }).click()
  await expect(
    page.getByRole('heading', { level: 1, name: `Hola, ${adminName}` }),
  ).toBeVisible()

  // 2. Names: Proyecto becomes "Trabajo" / "Trabajos", masculine.
  await page.goto('/settings')
  await expect(
    page.getByRole('link', { name: 'Etapas de las obras' }),
  ).toHaveCount(0)
  await page.getByRole('link', { name: 'Nombres personalizados' }).click()
  await expect(
    page.getByRole('heading', { level: 1, name: 'Nombres personalizados' }),
  ).toBeVisible()
  const project = page.getByRole('group', { name: 'Proyecto' })
  await project.getByLabel('Singular').fill('Trabajo')
  await project.getByLabel('Plural').fill('Trabajos')
  await project.getByRole('radio', { name: /^Masculino/ }).check()
  await page.getByRole('button', { name: 'Guardar nombres' }).click()
  await expectToast(page, 'Guardamos los nombres.')
  await page.getByRole('link', { name: 'Ajustes', exact: true }).first().click()
  await expect(
    page.getByRole('heading', { level: 1, name: 'Ajustes' }),
  ).toBeVisible()
  const stagesLink = page.getByRole('link', { name: 'Etapas de los trabajos' })
  await expect(stagesLink).toBeVisible()

  // 3. Stages: rename, add before "Finalizado", move up once, try to delete "Finalizado".
  await stagesLink.click()
  await expect(
    page.getByRole('heading', { level: 1, name: 'Etapas de los trabajos' }),
  ).toBeVisible()
  await expectNames(stageList(page), [
    'Presupuesto',
    'Aprobado',
    'En curso',
    'Finalizado',
    'Perdido',
  ])

  await openMenu(page, 'En curso')
  await pickMenuItem(page, 'Editar')
  await page.getByLabel('Nombre', { exact: true }).fill('En taller')
  await page.getByRole('button', { name: 'Guardar etapa' }).click()
  await expectToast(page, 'Guardamos la etapa «En taller».')

  await page.getByRole('button', { name: '+ Agregar etapa' }).click()
  const stageDialog = page.getByRole('dialog', { name: 'Nueva etapa' })
  await stageDialog.getByLabel('Nombre', { exact: true }).fill('Colocación')
  await expect(
    stageDialog.getByRole('radio', { name: /^Abierta/ }),
  ).toBeChecked()
  await expect(
    stageDialog.getByRole('combobox', { name: 'Ubicación' }),
  ).toHaveText('Antes de «Finalizado»')
  await stageDialog.getByRole('button', { name: 'Agregar etapa' }).click()
  await expectToast(page, 'Agregaste la etapa «Colocación».')
  await expectNames(stageList(page), [
    'Presupuesto',
    'Aprobado',
    'En taller',
    'Colocación',
    'Finalizado',
    'Perdido',
  ])

  await openMenu(page, 'Colocación')
  await pickMenuItem(page, 'Subir')
  await expect(
    page.getByText('«Colocación» quedó en la posición 3 de 6.'),
  ).toBeVisible()
  await expectNames(stageList(page), [
    'Presupuesto',
    'Aprobado',
    'Colocación',
    'En taller',
    'Finalizado',
    'Perdido',
  ])

  // "Finalizado" is the only won stage: the screen explains instead of asking to confirm.
  await openMenu(page, 'Finalizado')
  await pickMenuItem(page, 'Eliminar')
  const blocked = page.getByRole('alertdialog', {
    name: 'No se puede eliminar «Finalizado»',
  })
  await expect(
    blocked.getByText(
      'Tiene que quedar al menos una etapa de cierre ganado. Antes, marcá otra etapa como «Cierre ganado».',
      { exact: true },
    ),
  ).toBeVisible()
  await blocked.getByRole('button', { name: 'Entendido' }).click()
  await expect(blocked).toHaveCount(0)
  await expect(
    page.getByRole('button', { name: 'Acciones para Finalizado' }),
  ).toBeFocused()
  await expectNames(stageList(page), [
    'Presupuesto',
    'Aprobado',
    'Colocación',
    'En taller',
    'Finalizado',
    'Perdido',
  ])

  // 4. Categories: three new expenses, "Alquiler" archived.
  await page.goto('/settings/categories')
  await expect(
    page.getByRole('heading', {
      level: 1,
      name: 'Categorías de ingresos y egresos',
    }),
  ).toBeVisible()
  for (const name of ['Hierros', 'Pintura', 'Electrodos']) {
    await page
      .getByRole('button', { name: 'Agregar categoría de egreso' })
      .click()
    const dialog = page.getByRole('dialog', {
      name: 'Nueva categoría de egreso',
    })
    await dialog.getByLabel('Nombre', { exact: true }).fill(name)
    await dialog.getByRole('button', { name: 'Agregar categoría' }).click()
    await expectToast(page, `Agregaste la categoría «${name}».`)
  }
  await openMenu(page, 'Alquiler')
  await pickMenuItem(page, 'Archivar')
  await expectToast(page, 'Archivaste «Alquiler». La encontrás en Archivadas.')

  const expenses = categoryList(page, 'Pagos a proveedores')
  await expectNames(expenses, [
    'Pagos a empleados',
    'Pagos a proveedores',
    'Retiros de socios',
    'Electrodos',
    'Flete',
    'Hierros',
    'Impuestos',
    'Mano de obra',
    'Materiales',
    'Otros gastos',
    'Pintura',
    'Servicios',
  ])
  const income = categoryList(page, 'Cobros de clientes')
  await expectNames(income, [
    'Aportes de socios',
    'Cobros de clientes',
    'Otros ingresos',
  ])
  await page.getByRole('button', { name: 'Ver archivadas (1)' }).click()
  const archived = categoryList(page, 'Alquiler')
  await expectNames(archived, ['Alquiler'])
  await expect(archived.getByText('Egreso · Archivada')).toBeVisible()

  // 5. Catalog: three items, each card describing its reference price.
  await page.goto('/settings/catalog')
  await expect(
    page.getByRole('heading', { level: 1, name: 'Catálogo' }),
  ).toBeVisible()
  await expect(
    page.getByText('Todavía no hay ítems en el catálogo.'),
  ).toBeVisible()

  const newItem = async () => {
    await page.getByRole('link', { name: 'Nuevo ítem' }).first().click()
    await expect(
      page.getByRole('heading', { level: 1, name: 'Nuevo ítem' }),
    ).toBeVisible()
  }
  const saveItem = async (name: string) => {
    await page.getByRole('button', { name: 'Guardar ítem' }).click()
    await expectToast(page, `Agregaste «${name}» al catálogo.`)
    await expect(
      page.getByRole('heading', { level: 1, name: 'Catálogo' }),
    ).toBeVisible()
  }

  await newItem()
  await catalogNameField(page).fill('Reja de ventana')
  await page.getByRole('radio', { name: 'm²' }).check()
  await saveItem('Reja de ventana')

  await newItem()
  await catalogNameField(page).fill('Portón corredizo')
  await page.getByRole('radio', { name: 'Unidad', exact: true }).check()
  await page.getByLabel('Importe').fill('4.500,00')
  await page.getByRole('radio', { name: 'Dólares (USD)' }).check()
  await saveItem('Portón corredizo')

  await newItem()
  await catalogNameField(page).fill('Soldadura')
  await page.getByRole('radio', { name: 'Otra' }).check()
  await page.getByLabel('Nombre de la unidad').fill('jornada')
  await page.getByLabel('Importe').fill('25.000')
  await expect(page.getByRole('radio', { name: 'Pesos (ARS)' })).toBeChecked()
  await saveItem('Soldadura')

  const catalog = page.getByRole('list').filter({ hasText: 'Soldadura' })
  await expect(catalog.getByRole('listitem')).toHaveText([
    'Portón corredizoUSD 4.500,00 por unidad',
    'Reja de ventanaPor m² · Sin precio de referencia',
    'SoldaduraARS 25.000,00 por jornada',
  ])

  // 6. Quote conditions: 30 days and a text, kept after reloading.
  const terms = 'Anticipo del 50% al aprobar. Saldo contra entrega.'
  await page.goto('/settings/quote-defaults')
  await expect(
    page.getByRole('heading', {
      level: 1,
      name: 'Condiciones de los presupuestos',
    }),
  ).toBeVisible()
  await page.getByLabel('Validez').fill('30')
  await page.getByLabel('Condiciones comerciales').fill(terms)
  await page.getByRole('button', { name: 'Guardar condiciones' }).click()
  await expectToast(page, 'Guardamos las condiciones.')
  await page.reload()
  await expect(page.getByLabel('Validez')).toHaveValue('30')
  await expect(page.getByLabel('Condiciones comerciales')).toHaveValue(terms)

  // 7. An operator invited with the flow of 001 sees the five screens read-only.
  const verification = await waitForEmail('Verificá tu email', adminEmail)
  const verificationURL = extractEmailLink(verification)
  expect(verificationURL.origin).toBe(origin)
  const verificationPage = await page.context().newPage()
  await verificationPage.goto(verificationURL.toString())
  await verificationPage
    .getByRole('button', { name: 'Confirmar mi email' })
    .click()
  await expect(
    verificationPage.getByText('¡Listo! Tu email quedó confirmado.'),
  ).toBeVisible()
  await verificationPage.close()

  // The session reads the verified flag again when the page loads.
  await page.goto('/settings/users')
  await page.getByRole('link', { name: '+ Invitar' }).click()
  await page.getByLabel('Email').fill(operatorEmail)
  await page.getByRole('radio', { name: 'Operador' }).check()
  await page.getByRole('button', { name: 'Enviar invitación' }).click()
  await expect(page).toHaveURL(/\/settings\/users$/)

  const invitation = await waitForEmail(
    'Invitación a tu empresa',
    operatorEmail,
  )
  const operatorContext = await browser.newContext()
  try {
    const operator = await operatorContext.newPage()
    await operator.goto(extractEmailLink(invitation).toString())
    await operator.getByLabel('Tu nombre').fill(operatorName)
    await operator.getByLabel('Contraseña').fill(operatorPassword)
    await operator.getByRole('button', { name: 'Aceptar invitación' }).click()
    await expect(
      operator.getByRole('heading', {
        level: 1,
        name: `Hola, ${operatorName}`,
      }),
    ).toBeVisible()

    const noAccess = operator.getByText(/Sin permiso|No tenés acceso/)
    const screen = async (path: string, heading: string, notice: string) => {
      await operator.goto(path)
      await expect(
        operator.getByRole('heading', { level: 1, name: heading }),
      ).toBeVisible()
      await expect(operator.getByText(notice, { exact: true })).toBeVisible()
      await expect(noAccess).toHaveCount(0)
    }

    await operator.goto('/settings')
    await expect(
      operator.getByText('Podés consultarla; solo un administrador la cambia.'),
    ).toBeVisible()
    await expect(
      operator.getByRole('link', { name: 'Etapas de los trabajos' }),
    ).toBeVisible()

    await screen(
      '/settings/stages',
      'Etapas de los trabajos',
      'Solo un administrador puede cambiar las etapas.',
    )
    await expectNames(stageList(operator), [
      'Presupuesto',
      'Aprobado',
      'Colocación',
      'En taller',
      'Finalizado',
      'Perdido',
    ])
    await expect(
      operator.getByRole('button', { name: '+ Agregar etapa' }),
    ).toHaveCount(0)
    await expect(
      operator.getByRole('button', { name: /^Acciones para / }),
    ).toHaveCount(0)

    await screen(
      '/settings/categories',
      'Categorías de ingresos y egresos',
      'Solo un administrador puede cambiar las categorías.',
    )
    await expect(
      operator.getByRole('button', { name: /^Agregar categoría/ }),
    ).toHaveCount(0)
    await expect(
      operator.getByRole('button', { name: /^Acciones para / }),
    ).toHaveCount(0)
    await expect(
      categoryList(operator, 'Pagos a proveedores').getByRole('listitem'),
    ).toHaveCount(12)

    await screen(
      '/settings/catalog',
      'Catálogo',
      'Solo un administrador puede cambiar el catálogo.',
    )
    await expect(
      operator.getByRole('link', { name: 'Nuevo ítem' }),
    ).toHaveCount(0)
    await expect(
      operator.getByRole('link', { name: 'Portón corredizo' }),
    ).toHaveCount(0)
    await expect(operator.getByText('USD 4.500,00 por unidad')).toBeVisible()
    await expect(operator.getByText('ARS 25.000,00 por jornada')).toBeVisible()

    await operator.goto('/settings/labels')
    await expect(
      operator.getByRole('heading', {
        level: 1,
        name: 'Nombres personalizados',
      }),
    ).toBeVisible()
    await expect(
      operator.getByText(/^Solo un administrador puede/),
    ).toBeVisible()
    await expect(
      operator.getByText('Trabajo / Trabajos, masculino'),
    ).toBeVisible()
    await expect(
      operator.getByRole('button', { name: 'Guardar nombres' }),
    ).toHaveCount(0)
    await expect(noAccess).toHaveCount(0)

    await operator.goto('/settings/quote-defaults')
    await expect(
      operator.getByRole('heading', {
        level: 1,
        name: 'Condiciones de los presupuestos',
      }),
    ).toBeVisible()
    await expect(operator.getByText('Validez: 30 días')).toBeVisible()
    await expect(operator.getByText(terms)).toBeVisible()
    await expect(
      operator.getByRole('button', { name: 'Guardar condiciones' }),
    ).toHaveCount(0)
    await expect(noAccess).toHaveCount(0)
  } finally {
    await operatorContext.close()
  }
})
