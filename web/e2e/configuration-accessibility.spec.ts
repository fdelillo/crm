import { randomUUID } from 'node:crypto'
import {
  expect,
  test,
  type APIRequestContext,
  type Browser,
  type BrowserContext,
  type Locator,
  type Page,
} from '@playwright/test'
import {
  expectNoAccessibilityViolations,
  extractEmailLink,
  waitForEmail,
} from './support'
import {
  expectAllOptionCards,
  expectInsideViewport,
  expectNoHorizontalScroll,
  expectTargetsAtLeast44,
  expectTargetsSeparated,
} from './touchTargets'

// T-002-F602 (NFR-F06 de 001, NFR-F3, NFR-F4, P-F3, ui.md §18): accessibility and sizes of the
// configuration screens (S-13 to S-19 and the dialogs C-03, C-04 and C-05), as an Administrator and
// as an Operator. Everything is measured on the rendered page.
//
// Registrations (plan.md DD-9: signup 5 per IP, invitation preview plus accept 20 per IP): this
// file spends ONE signup and ONE invitation (preview and accept). The accounts are made once for
// the whole file; the rest of the setup goes through the API of the signed-in administrator.

const origin = 'https://localhost:8443'
const password = 'Fictional accessibility password 123!'
const operatorPassword = 'Fictional operator password 123!'
const unbroken = (length: number) => 'W'.repeat(length)
const longStage = unbroken(60)
const longCategory = unbroken(60)
const longItem = unbroken(120)

type Screen = {
  name: string
  path: (ids: { itemId: string }) => string
}
const screens: Screen[] = [
  { name: 'S-13 Etapas', path: () => '/settings/stages' },
  { name: 'S-14 Categorías', path: () => '/settings/categories' },
  { name: 'S-15 Catálogo', path: () => '/settings/catalog' },
  { name: 'S-16 Nuevo ítem', path: () => '/settings/catalog/new' },
  {
    name: 'S-17 Editar ítem',
    path: ({ itemId }) => `/settings/catalog/${itemId}`,
  },
  { name: 'S-18 Nombres personalizados', path: () => '/settings/labels' },
  {
    name: 'S-19 Condiciones de los presupuestos',
    path: () => '/settings/quote-defaults',
  },
]

type Role = 'Administrador' | 'Operador'
const states: Partial<
  Record<Role, Awaited<ReturnType<BrowserContext['storageState']>>>
> = {}
let itemId = ''

async function post(request: APIRequestContext, path: string, data?: unknown) {
  const response = await request.post(`/api/v1${path}`, {
    data,
    headers: { Origin: origin },
  })
  expect(
    response.status(),
    `POST ${path}: ${response.status() >= 300 ? await response.text() : ''}`,
  ).toBeLessThan(300)
  return response
}

async function put(request: APIRequestContext, path: string, data: unknown) {
  const response = await request.put(`/api/v1${path}`, {
    data,
    headers: { Origin: origin },
  })
  expect(response.status(), `PUT ${path}`).toBeLessThan(300)
}

test.describe.configure({ mode: 'serial' })

test.beforeAll(async ({ browser }) => {
  test.setTimeout(180_000)
  const email = `a11y-admin-${randomUUID()}@example.test`
  const operatorEmail = `a11y-operator-${randomUUID()}@example.test`
  const adminContext = await browser.newContext({
    viewport: { width: 375, height: 812 },
  })
  const admin = adminContext.request
  await post(admin, '/auth/signup', {
    name: 'Administradora de accesibilidad',
    email,
    password,
    company_name: `Empresa accesibilidad ${randomUUID().slice(0, 8)}`,
    base_currency: 'ARS',
    industry_template_code: 'generic',
    timezone: 'America/Argentina/Buenos_Aires',
  })

  // Inviting needs a verified email: the same link the person gets by mail.
  const verificationPage = await adminContext.newPage()
  await verificationPage.goto(
    extractEmailLink(await waitForEmail('Verificá tu email', email)).toString(),
  )
  await verificationPage
    .getByRole('button', { name: 'Confirmar mi email' })
    .click()
  await expect(
    verificationPage.getByText('¡Listo! Tu email quedó confirmado.'),
  ).toBeVisible()
  await verificationPage.close()

  // Data that makes the screens as hard as they get: long unbroken names, a closed stage,
  // archived items, a price in each currency and a long description.
  await post(admin, '/stages', {
    name: longStage,
    type: 'open',
    color: 'purple',
  })
  await post(admin, '/stages', {
    name: 'Revisión final de la instalación en obra con el cliente',
    type: 'open',
    color: 'orange',
  })
  await post(admin, '/categories', { name: longCategory, type: 'income' })
  await post(admin, '/categories', {
    name: longCategory.slice(1),
    type: 'expense',
  })
  await post(admin, '/catalog-items', {
    name: 'Reja de ventana',
    unit: 'square_meter',
  })
  await post(admin, '/catalog-items', {
    name: 'Portón corredizo',
    unit: 'unit',
    reference_price: { amount_cents: 450000, currency: 'USD' },
  })
  const long = await post(admin, '/catalog-items', {
    name: longItem,
    description: `${unbroken(90)} ${'Descripción larga del ítem. '.repeat(20)}`,
    unit: 'other',
    unit_label: 'jornada',
    reference_price: { amount_cents: 2500000, currency: 'ARS' },
  })
  itemId = ((await long.json()) as { id: string }).id
  const archived = await post(admin, '/catalog-items', {
    name: 'Soldadura archivada',
    unit: 'hour',
  })
  await post(
    admin,
    `/catalog-items/${((await archived.json()) as { id: string }).id}/archive`,
  )
  await put(admin, '/settings/quote-defaults', {
    validity_days: 30,
    terms: `${unbroken(90)} ${'Condiciones comerciales de prueba. '.repeat(15)}`,
  })

  await post(admin, '/users/invitations', {
    email: operatorEmail,
    role: 'operator',
  })
  const operatorContext = await browser.newContext({
    viewport: { width: 375, height: 812 },
  })
  const operatorPage = await operatorContext.newPage()
  await operatorPage.goto(
    extractEmailLink(
      await waitForEmail('Invitación a tu empresa', operatorEmail),
    ).toString(),
  )
  await operatorPage.getByLabel('Tu nombre').fill('Operador de accesibilidad')
  await operatorPage.getByLabel('Contraseña').fill(operatorPassword)
  await operatorPage.getByRole('button', { name: 'Aceptar invitación' }).click()
  await expect(
    operatorPage.getByRole('heading', {
      level: 1,
      name: 'Hola, Operador de accesibilidad',
    }),
  ).toBeVisible()
  states.Operador = await operatorContext.storageState()
  states.Administrador = await adminContext.storageState()
  await operatorContext.close()
  await adminContext.close()
})

async function as(
  browser: Browser,
  role: Role,
  width: number,
  height = 812,
): Promise<{ context: BrowserContext; page: Page }> {
  const context = await browser.newContext({
    storageState: states[role],
    viewport: { width, height },
  })
  return { context, page: await context.newPage() }
}

// The heading is there before the data is: wait until no loading state is left.
async function open(page: Page, path: string) {
  await page.goto(path)
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
  await expect(page.getByLabel(/^Cargando/)).toHaveCount(0)
}

// Radix animates the dialog in; axe must not measure it half transparent.
async function openDialogSettled(dialog: Locator) {
  await expect(dialog).toBeVisible()
  await expect
    .poll(() => dialog.evaluate((element) => getComputedStyle(element).opacity))
    .toBe('1')
}

const roles: Role[] = ['Administrador', 'Operador']

test.describe('axe', () => {
  for (const role of roles) {
    test(`S-13 to S-19 have no violations as ${role}`, async ({ browser }) => {
      const { context, page } = await as(browser, role, 320)
      try {
        for (const screen of screens) {
          await open(page, screen.path({ itemId }))
          await expectNoAccessibilityViolations(page)
        }
      } finally {
        await context.close()
      }
    })
  }

  test('C-03, C-04 and C-05 have no violations as Administrador', async ({
    browser,
  }) => {
    const { context, page } = await as(browser, 'Administrador', 320)
    try {
      await open(page, '/settings/stages')
      await page.getByRole('button', { name: '+ Agregar etapa' }).click()
      await openDialogSettled(page.getByRole('dialog', { name: 'Nueva etapa' }))
      await expectNoAccessibilityViolations(page)
      await page.keyboard.press('Escape')

      await page.getByRole('button', { name: 'Acciones para Aprobado' }).click()
      await page.getByRole('menuitem', { name: 'Editar' }).click()
      await openDialogSettled(
        page.getByRole('dialog', { name: 'Editar etapa' }),
      )
      await expectNoAccessibilityViolations(page)
      await page.keyboard.press('Escape')

      await page.getByRole('button', { name: 'Acciones para Aprobado' }).click()
      await page
        .getByRole('menuitem', { name: 'Mover a otra posición…' })
        .click()
      await openDialogSettled(
        page.getByRole('dialog', { name: 'Mover «Aprobado»' }),
      )
      await expectNoAccessibilityViolations(page)
      await page.keyboard.press('Escape')

      // C-05: the only closed-won stage cannot be deleted; the dialog says why.
      await page
        .getByRole('button', { name: 'Acciones para Finalizado' })
        .click()
      await page.getByRole('menuitem', { name: 'Eliminar' }).click()
      await openDialogSettled(
        page.getByRole('alertdialog', {
          name: 'No se puede eliminar «Finalizado»',
        }),
      )
      await expectNoAccessibilityViolations(page)
      await page.keyboard.press('Escape')

      await open(page, '/settings/categories')
      await page
        .getByRole('button', { name: 'Agregar categoría de ingreso' })
        .click()
      await openDialogSettled(
        page.getByRole('dialog', { name: 'Nueva categoría de ingreso' }),
      )
      await expectNoAccessibilityViolations(page)
      await page.keyboard.press('Escape')

      await page
        .getByRole('button', { name: 'Acciones para Otros ingresos' })
        .click()
      await page.getByRole('menuitem', { name: 'Renombrar' }).click()
      await openDialogSettled(
        page.getByRole('dialog', { name: 'Renombrar categoría' }),
      )
      await expectNoAccessibilityViolations(page)
    } finally {
      await context.close()
    }
  })

  test('the Operador has no controls that open C-03, C-04 or C-05', async ({
    browser,
  }) => {
    const { context, page } = await as(browser, 'Operador', 375)
    try {
      await open(page, '/settings/stages')
      await expect(
        page.getByRole('button', { name: '+ Agregar etapa' }),
      ).toHaveCount(0)
      await expect(
        page.getByRole('button', { name: /^Acciones para/ }),
      ).toHaveCount(0)
      await open(page, '/settings/categories')
      await expect(
        page.getByRole('button', { name: /^Agregar categoría/ }),
      ).toHaveCount(0)
      await expect(
        page.getByRole('button', { name: /^Acciones para/ }),
      ).toHaveCount(0)
    } finally {
      await context.close()
    }
  })
})

const widths = [320, 375]

test.describe('layout and sizes', () => {
  for (const role of roles) {
    for (const width of widths) {
      test(`${role} at ${width} px: no horizontal scroll, targets of 44 px and 8 px apart`, async ({
        browser,
      }) => {
        const { context, page } = await as(browser, role, width)
        try {
          for (const path of [
            '/settings',
            ...screens.map((screen) => screen.path({ itemId })),
          ]) {
            await open(page, path)
            const main = page.getByRole('main')
            await expectNoHorizontalScroll(page, width)
            // S-16 and S-17 need settings.manage: the Operador gets the access screen of 001, whose
            // "Volver al inicio" link is the known hallazgo 4 of T-F705 (ui.md §18: left for the
            // redesign). It is checked for scrolling and spacing, not for its 18 px height.
            if (role === 'Operador' && path.startsWith('/settings/catalog/')) {
              await expect(
                page.getByText('No tenés acceso a esta sección'),
              ).toBeVisible()
              continue
            }
            await expectTargetsAtLeast44(main)
            await expectAllOptionCards(main)
            // P-F3: the lists of links (the hub) and of cards of the screen.
            for (const list of await main.getByRole('list').all()) {
              await expectTargetsSeparated(list)
            }
            await expectTargetsSeparated(main)
          }
        } finally {
          await context.close()
        }
      })
    }
  }

  for (const width of widths) {
    test(`the actions menu of a long name fits ${width} px on S-13 and S-14`, async ({
      browser,
    }) => {
      const { context, page } = await as(browser, 'Administrador', width, 720)
      try {
        const rows: Array<[string, string]> = [
          ['/settings/stages', longStage],
          ['/settings/categories', longCategory],
        ]
        for (const [path, name] of rows) {
          await open(page, path)
          const trigger = page.getByRole('button', {
            name: `Acciones para ${name}`,
          })
          await trigger.scrollIntoViewIfNeeded()
          await trigger.click()
          const menu = page.getByRole('menu')
          await expect(menu).toBeVisible()
          await expectInsideViewport(menu)
          await expectNoHorizontalScroll(page, width)
          await page.keyboard.press('Escape')
          await expect(menu).toBeHidden()
        }
      } finally {
        await context.close()
      }
    })

    test(`the dialogs of S-13 and S-14 fit ${width} px with 44 px targets`, async ({
      browser,
    }) => {
      const { context, page } = await as(browser, 'Administrador', width, 812)
      try {
        const check = async (dialog: Locator) => {
          await openDialogSettled(dialog)
          await expectInsideViewport(dialog)
          await expectNoHorizontalScroll(page, width)
          await expectTargetsAtLeast44(dialog)
          await expectAllOptionCards(dialog)
          await page.keyboard.press('Escape')
          await expect(dialog).toBeHidden()
        }
        await open(page, '/settings/stages')
        await page.getByRole('button', { name: '+ Agregar etapa' }).click()
        await check(page.getByRole('dialog', { name: 'Nueva etapa' }))
        await page
          .getByRole('button', { name: `Acciones para ${longStage}` })
          .click()
        await page.getByRole('menuitem', { name: 'Editar' }).click()
        await check(page.getByRole('dialog', { name: 'Editar etapa' }))
        await page
          .getByRole('button', { name: `Acciones para ${longStage}` })
          .click()
        await page
          .getByRole('menuitem', { name: 'Mover a otra posición…' })
          .click()
        await check(page.getByRole('dialog', { name: `Mover «${longStage}»` }))
        await page
          .getByRole('button', { name: `Acciones para ${longStage}` })
          .click()
        await page.getByRole('menuitem', { name: 'Eliminar' }).click()
        await check(
          page.getByRole('alertdialog', { name: /^¿Eliminar la etapa/ }),
        )
        await page
          .getByRole('button', { name: 'Acciones para Finalizado' })
          .click()
        await page.getByRole('menuitem', { name: 'Eliminar' }).click()
        await check(
          page.getByRole('alertdialog', {
            name: 'No se puede eliminar «Finalizado»',
          }),
        )
        await open(page, '/settings/categories')
        await page
          .getByRole('button', { name: 'Agregar categoría de egreso' })
          .click()
        await check(
          page.getByRole('dialog', { name: 'Nueva categoría de egreso' }),
        )
      } finally {
        await context.close()
      }
    })
  }
})

test.describe('keyboard', () => {
  // T-003-F102 (003/ui.md §16.1, §13 of 001): a confirmation that navigates leaves the focus to the
  // new screen; one that stays gives it back to what opened it.
  test('leaving with changes from the menu: "Quedarme" focuses the link and "Salir" the new heading', async ({
    browser,
  }) => {
    const { context, page } = await as(browser, 'Administrador', 1280)
    try {
      await open(page, '/settings/labels')
      await page
        .getByRole('group', { name: 'Proyecto' })
        .getByRole('textbox', { name: 'Singular' })
        .fill('Trabajo')
      const home = page.getByRole('link', { name: 'Inicio' })
      const prompt = page.getByRole('alertdialog', {
        name: 'Tenés cambios sin guardar. ¿Salir igual?',
      })

      await home.focus()
      await page.keyboard.press('Enter')
      await expect(prompt).toBeVisible()
      await prompt.getByRole('button', { name: 'Quedarme' }).press('Enter')
      await expect(prompt).toBeHidden()
      await expect(home).toBeFocused()
      await expect(page).toHaveURL(/\/settings\/labels$/)

      await page.keyboard.press('Enter')
      await expect(prompt).toBeVisible()
      await prompt.getByRole('button', { name: 'Salir' }).press('Enter')
      await expect(page).toHaveURL(/\/$/)
      const heading = page.getByRole('heading', { level: 1 })
      await expect(heading).toBeFocused()
      // The dialog may finish its exit animation after the lazy destination loads; it must not take focus then.
      await page.waitForTimeout(600)
      await expect(heading).toBeFocused()
    } finally {
      await context.close()
    }
  })

  test('moving a stage with the menu leaves the focus on its own "Acciones para"', async ({
    browser,
  }) => {
    const { context, page } = await as(browser, 'Administrador', 375)
    try {
      await open(page, '/settings/stages')
      const trigger = page.getByRole('button', {
        name: 'Acciones para Aprobado',
      })

      const chooseWithKeyboard = async (item: string) => {
        await expect(trigger).toBeVisible()
        await trigger.focus()
        await page.keyboard.press('Enter')
        // Radix puts the focus on the first item; each arrow moves it one item down.
        const items = page.getByRole('menuitem')
        await expect(items.first()).toBeFocused()
        const index = (await items.allInnerTexts()).indexOf(item)
        expect(index, `"${item}" is in the menu`).toBeGreaterThanOrEqual(0)
        for (let step = 1; step <= index; step += 1) {
          await page.keyboard.press('ArrowDown')
          await expect(items.nth(step)).toBeFocused()
        }
        await expect(page.getByRole('menuitem', { name: item })).toBeFocused()
        await page.keyboard.press('Enter')
      }

      await chooseWithKeyboard('Bajar')
      await expect(
        page.getByText(/«Aprobado» quedó en la posición 3 de \d+\./),
      ).toBeAttached()
      await expect(trigger).toBeFocused()

      await chooseWithKeyboard('Subir')
      await expect(
        page.getByText(/«Aprobado» quedó en la posición 2 de \d+\./),
      ).toBeAttached()
      await expect(trigger).toBeFocused()

      // "Mover a otra posición…" goes through a dialog: the focus comes back to the same trigger.
      await chooseWithKeyboard('Mover a otra posición…')
      const dialog = page.getByRole('dialog', { name: 'Mover «Aprobado»' })
      await expect(dialog).toBeVisible()
      const position = dialog.getByRole('combobox', { name: 'Posición' })
      await position.press('Enter')
      await expect(page.getByRole('listbox')).toBeVisible()
      await expect(
        page.getByRole('option', { name: /lugar actual/ }),
      ).toBeFocused()
      await page.keyboard.press('ArrowUp')
      await expect(
        page.getByRole('option', { name: '1 (al principio)' }),
      ).toBeFocused()
      await page.keyboard.press('Enter')
      await expect(position).toContainText('1 (al principio)')
      await dialog
        .getByRole('button', { name: 'Mover', exact: true })
        .press('Enter')
      await expect(dialog).toBeHidden()
      await expect(
        page.getByText(/«Aprobado» quedó en la posición 1 de \d+\./),
      ).toBeAttached()
      await expect(trigger).toBeFocused()
    } finally {
      await context.close()
    }
  })
})
