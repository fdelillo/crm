import { randomUUID } from 'node:crypto'
import {
  expect,
  test,
  type APIRequestContext,
  type Locator,
} from '@playwright/test'
import {
  expectNoAccessibilityViolations,
  extractEmailLink,
  waitForEmail,
} from './support'
import { expectNoHorizontalScroll } from './touchTargets'

const origin = process.env.E2E_BASE_URL ?? 'https://localhost:8443'
const password = 'Fictional party accessibility password 123!'
const unbroken = (length: number) => 'L'.repeat(length)

// T-003-F602 (003/NFR-F5, NFR-F6, ui.md §18): verify rendered access, touch geometry, reflow, and keyboard focus.
test('party screens meet accessibility, touch, reflow, and keyboard requirements', async ({
  browser,
}) => {
  test.setTimeout(360_000)
  const adminEmail = `party-a11y-admin-${randomUUID()}@example.test`
  const operatorEmail = `party-a11y-operator-${randomUUID()}@example.test`
  const adminName = 'Administradora de agenda'
  const adminContext = await browser.newContext({
    viewport: { width: 375, height: 812 },
  })
  const adminPage = await adminContext.newPage()
  await adminPage.goto('/signup')
  await adminPage.getByLabel('Tu nombre').fill(adminName)
  await adminPage.getByLabel('Email').fill(adminEmail)
  await adminPage.getByLabel('Contraseña').fill(password)
  await adminPage
    .getByLabel('Nombre de la empresa')
    .fill(`Empresa accesible ${randomUUID()}`)
  await adminPage.getByRole('radio', { name: 'Genérico' }).check()
  await adminPage.getByRole('button', { name: 'Crear cuenta' }).click()
  await expect(
    adminPage.getByRole('heading', { level: 1, name: `Hola, ${adminName}` }),
  ).toBeVisible()
  const verification = await adminContext.newPage()
  await verification.goto(
    extractEmailLink(
      await waitForEmail('Verificá tu email', adminEmail),
    ).toString(),
  )
  await verification.getByRole('button', { name: 'Confirmar mi email' }).click()
  await expect(
    verification.getByText('¡Listo! Tu email quedó confirmado.', {
      exact: true,
    }),
  ).toBeVisible()
  await verification.close()

  const adminRequest = adminContext.request
  const invite = await post(adminRequest, '/users/invitations', {
    email: operatorEmail,
    role: 'operator',
  })
  expect(invite.status()).toBe(201)
  const operatorContext = await browser.newContext({
    viewport: { width: 375, height: 812 },
  })
  const operatorPage = await operatorContext.newPage()
  await operatorPage.goto(
    extractEmailLink(
      await waitForEmail('Invitación a tu empresa', operatorEmail),
    ).toString(),
  )
  await operatorPage.getByLabel('Tu nombre').fill('Operador de agenda')
  await operatorPage.getByLabel('Contraseña').fill(password)
  await operatorPage.getByRole('button', { name: 'Aceptar invitación' }).click()
  await expect(
    operatorPage.getByRole('heading', {
      level: 1,
      name: 'Hola, Operador de agenda',
    }),
  ).toBeVisible()

  // S-20 empty state is checked before any parties are seeded, for both permission sets.
  for (const context of [adminContext, operatorContext]) {
    const emptyPage = await context.newPage()
    await emptyPage.goto('/parties')
    await expect(
      emptyPage.getByRole('heading', { level: 1, name: 'Agenda' }),
    ).toBeVisible()
    await expect(
      emptyPage.getByText('Tu agenda está vacía.', { exact: true }),
    ).toBeVisible()
    await expectNoAccessibilityViolations(emptyPage)
    await emptyPage.close()
  }

  const adminState = await adminContext.storageState()
  const operatorState = await operatorContext.storageState()

  const longId = await createParty(adminRequest, {
    name: unbroken(120),
    kind: 'person',
    tax_id: null,
    phones: [{ number: '11 5551-0001', label: 'Celular' }],
    email: `${unbroken(241)}@example.test`,
    address: unbroken(100),
    notes: unbroken(2000),
    roles: ['customer'],
  })
  const employeeId = await createParty(adminRequest, {
    name: 'Empleado de referencia',
    kind: 'person',
    tax_id: null,
    phones: [{ number: '11 5551-0002', label: 'Celular' }],
    email: 'empleado@example.test',
    address: null,
    notes: null,
    roles: ['employee'],
    employee_reference_pay: {
      amount: { amount_cents: 2500000, currency: 'ARS' },
      period: 'day',
    },
  })
  const rolePartyId = await createParty(adminRequest, {
    name: 'Cliente y proveedor',
    kind: 'company',
    tax_id: null,
    phones: [{ number: '11 5551-0003', label: 'Oficina' }],
    email: 'roles@example.test',
    address: null,
    notes: null,
    roles: ['customer', 'supplier'],
  })
  const archivedId = await createParty(adminRequest, {
    name: 'Cliente archivado',
    kind: 'person',
    tax_id: null,
    phones: [{ number: '11 5551-0004', label: 'Celular' }],
    email: 'archived@example.test',
    address: null,
    notes: null,
    roles: ['customer'],
  })
  const archived = await post(adminRequest, `/parties/${archivedId}/archive`)
  expect(archived.status()).toBe(200)
  const pageSeeds: string[] = []
  for (let index = 0; index < 21; index += 1) {
    pageSeeds.push(
      await createParty(adminRequest, {
        name: `Paginación ${String(index).padStart(2, '0')}`,
        kind: 'person',
        tax_id: null,
        phones: [
          {
            number: `11 5552-${String(index).padStart(4, '0')}`,
            label: 'Celular',
          },
        ],
        email: `pagination-${index}@example.test`,
        address: null,
        notes: null,
        roles: ['customer'],
      }),
    )
  }
  await adminContext.close()
  await operatorContext.close()

  const admin = await browser.newContext({
    storageState: adminState,
    viewport: { width: 375, height: 812 },
  })
  const operator = await browser.newContext({
    storageState: operatorState,
    viewport: { width: 375, height: 812 },
  })
  const adminScreen = await admin.newPage()
  const operatorScreen = await operator.newPage()

  // S-20 results and no-results states are scanned in both permission contexts.
  for (const page of [adminScreen, operatorScreen]) {
    await page.goto('/parties')
    await expect(
      page.getByRole('heading', { level: 1, name: 'Agenda' }),
    ).toBeVisible()
    await expectNoAccessibilityViolations(page)
    const search = page.getByRole('searchbox', { name: 'Buscar' })
    await search.fill('no-existe-este-tercero')
    await expect(
      page.getByText('No encontramos «no-existe-este-tercero».', {
        exact: true,
      }),
    ).toBeVisible()
    await expectNoAccessibilityViolations(page)
    await search.fill('')
  }

  // Restore the long record and make its three most constrained text fields exercise 320/375 px reflow.
  await post(admin.request, `/parties/${longId}/restore`)
  for (const width of [320, 375]) {
    await adminScreen.setViewportSize({ width, height: 812 })
    await adminScreen.goto('/parties')
    await expect(
      adminScreen.getByText(unbroken(120), { exact: true }),
    ).toBeVisible()
    await expectNoHorizontalScroll(adminScreen, width)
    const row = adminScreen.getByRole('link', {
      name: unbroken(120),
      exact: true,
    })
    await expect(row).toBeVisible()
    await expectNoHorizontalScroll(adminScreen, width)
    await row.click()
    await expect(
      adminScreen.getByRole('heading', { level: 1, name: unbroken(120) }),
    ).toBeVisible()
    await expect(
      adminScreen.getByText(unbroken(2000), { exact: true }),
    ).toBeVisible()
    await expectNoHorizontalScroll(adminScreen, width)
    await adminScreen.goto('/parties/new?role=customer')
    await adminScreen
      .getByLabel('Nombre o razón social')
      .fill('Alta con email largo')
    await adminScreen.getByLabel('Email').fill(`${unbroken(241)}@example.test`)
    await expect(
      adminScreen.getByRole('heading', { name: 'Posibles duplicados' }),
    ).toBeVisible()
    await expectNoHorizontalScroll(adminScreen, width)
    await adminScreen.getByRole('button', { name: 'Más datos' }).click()
    await adminScreen.getByLabel('Notas').fill(unbroken(2000))
    await expectNoHorizontalScroll(adminScreen, width)
    const confirm = adminScreen.getByRole('button', {
      name: 'Volver a la agenda',
    })
    if (await confirm.count()) await confirm.click()
  }

  // NFR-F6: C-13 and the C-12 title reflow at 320 px with a maximum-length party name.
  const assignSupplier = await admin.request.put(
    `/api/v1/parties/${longId}/roles/supplier`,
    { data: {}, headers: { Origin: origin } },
  )
  expect(assignSupplier.status()).toBe(200)
  const archiveLongParty = await post(
    admin.request,
    `/parties/${longId}/archive`,
  )
  expect(archiveLongParty.status()).toBe(200)
  await adminScreen.setViewportSize({ width: 320, height: 812 })
  await adminScreen.goto(`/parties/${longId}`)
  await expect(
    adminScreen.getByRole('heading', { level: 1, name: unbroken(120) }),
  ).toBeVisible()
  await expect(
    adminScreen.getByText(
      /No aparece en la agenda ni se ofrece para operaciones nuevas/,
    ),
  ).toBeVisible()
  await expectNoHorizontalScroll(adminScreen, 320)
  await adminScreen
    .getByRole('button', { name: 'Quitar rol de Proveedor' })
    .click()
  await expect(
    adminScreen.getByRole('heading', {
      name: `¿Quitarle el rol de proveedor a «${unbroken(120)}»?`,
    }),
  ).toBeVisible()
  await expectNoHorizontalScroll(adminScreen, 320)
  await adminScreen.keyboard.press('Escape')
  const restoreLongParty = await post(
    admin.request,
    `/parties/${longId}/restore`,
  )
  expect(restoreLongParty.status()).toBe(200)

  // S-21 form and C-06; the duplicate alert must remain accessible and reflow at narrow widths.
  await adminScreen.setViewportSize({ width: 375, height: 812 })
  await adminScreen.goto('/parties/new?role=customer')
  await expect(
    adminScreen.getByRole('heading', { level: 1, name: 'Nuevo cliente' }),
  ).toBeVisible()
  await adminScreen
    .getByLabel('Nombre o razón social')
    .fill('Coincidencia larga')
  await adminScreen.getByLabel('Email').fill(`${unbroken(241)}@example.test`)
  await expect(
    adminScreen.getByRole('heading', { name: 'Posibles duplicados' }),
  ).toBeVisible()
  await adminScreen.getByRole('button', { name: 'Más datos' }).click()
  await expectNoAccessibilityViolations(adminScreen)
  await expectNoHorizontalScroll(adminScreen, 375)

  // S-22 active/archived, C-11 and C-12; then S-23.
  // C-11 requires party_finances.manage, so this dialog is checked as Administrator only.
  await adminScreen.goto(`/parties/${employeeId}`)
  await expect(
    adminScreen.getByRole('heading', {
      level: 1,
      name: 'Empleado de referencia',
    }),
  ).toBeVisible()
  await adminScreen
    .getByRole('button', { name: 'Cambiar dato de referencia' })
    .click()
  await expect(adminScreen.getByRole('dialog')).toBeVisible()
  await expectNoAccessibilityViolations(adminScreen)
  await adminScreen.keyboard.press('Escape')
  await adminScreen.goto(`/parties/${rolePartyId}`)
  await expect(
    adminScreen.getByRole('heading', { level: 1, name: 'Cliente y proveedor' }),
  ).toBeVisible()
  await adminScreen
    .getByRole('button', { name: 'Quitar rol de Proveedor' })
    .click()
  await expect(adminScreen.getByRole('alertdialog')).toBeVisible()
  await expectNoAccessibilityViolations(adminScreen)
  await expectNoHorizontalScroll(adminScreen, 375)
  await adminScreen.keyboard.press('Escape')
  await adminScreen.goto(`/parties/${archivedId}`)
  await expect(
    adminScreen.getByRole('button', { name: 'Restaurar' }),
  ).toBeVisible()
  await expectNoAccessibilityViolations(adminScreen)
  await adminScreen.getByRole('link', { name: 'Editar' }).click()
  await expect(
    adminScreen.getByRole('heading', { level: 1, name: 'Editar datos' }),
  ).toBeVisible()
  await expectNoAccessibilityViolations(adminScreen)

  // NFR-F5: touch geometry on phone actions, pagination, role filters, checkboxes, and role controls.
  await adminScreen.goto('/parties')
  await adminScreen
    .getByRole('searchbox', { name: 'Buscar' })
    .fill('Paginación')
  await expect(
    adminScreen.getByRole('button', { name: 'Ver más resultados' }),
  ).toBeVisible()
  await adminScreen.goto(`/parties/${longId}`)
  await expect(
    adminScreen.getByRole('heading', { level: 1, name: unbroken(120) }),
  ).toBeVisible()
  for (const name of ['Llamar', 'WhatsApp']) {
    const action = adminScreen
      .getByRole('link', { name: new RegExp(name) })
      .first()
    if (await action.count())
      expect(await targetSize(action)).toEqual({ min: 44 })
  }
  await adminScreen.goto('/parties/new?role=customer')
  const customerCheckbox = adminScreen.getByRole('checkbox', {
    name: 'Cliente',
  })
  const checkboxBox = await customerCheckbox.boundingBox()
  expect(checkboxBox).not.toBeNull()
  expect(checkboxBox!.width).toBeLessThanOrEqual(24)
  expect(checkboxBox!.height).toBeLessThanOrEqual(24)
  const checkboxLabel = adminScreen
    .locator('label')
    .filter({ has: customerCheckbox })
    .first()
  expect(await targetSize(checkboxLabel)).toEqual({ min: 44 })
  for (const width of [320, 375]) {
    await adminScreen.setViewportSize({ width, height: 812 })
    await expectNoHorizontalScroll(adminScreen, width)
  }

  // Keyboard journey: result row -> card -> browser back restores search and focus.
  await adminScreen.setViewportSize({ width: 375, height: 812 })
  await adminScreen.goto('/parties')
  const keyboardSearch = adminScreen.getByRole('searchbox', {
    name: 'Buscar',
  })
  await keyboardSearch.fill('cliente y proveedor')
  await expect(
    adminScreen.getByRole('link', {
      name: 'Cliente y proveedor',
      exact: true,
    }),
  ).toBeVisible()
  const firstResult = adminScreen.getByRole('link', {
    name: 'Cliente y proveedor',
    exact: true,
  })
  await keyboardSearch.focus()
  // T-003-F602: Tab through the role filters to the first agenda row.
  for (let tab = 0; tab < 10; tab += 1) {
    if (
      await firstResult.evaluate(
        (element) => element === document.activeElement,
      )
    )
      break
    await adminScreen.keyboard.press('Tab')
  }
  await expect(firstResult).toBeFocused()
  await adminScreen.keyboard.press('Enter')
  await expect(
    adminScreen.getByRole('heading', { level: 1, name: 'Cliente y proveedor' }),
  ).toBeFocused()
  // tasks.md dice Alt+←: es el atajo de historial del navegador; headless no lo procesa, por eso page.goBack() (ui.md: historial del navegador)
  await adminScreen.goBack()
  await expect(
    adminScreen.getByRole('searchbox', { name: 'Buscar' }),
  ).toHaveValue('cliente y proveedor')

  // INV-F9: removal moves focus to the remaining role action; a stale next page focuses Results, never body.
  await adminScreen.goto(`/parties/${rolePartyId}`)
  await adminScreen
    .getByRole('button', { name: 'Quitar rol de Proveedor' })
    .click()
  await adminScreen.getByRole('button', { name: 'Quitar rol' }).click()
  await expect(
    adminScreen.getByRole('button', { name: 'Agregar rol' }),
  ).toBeFocused()

  const firstPage = await admin.newPage()
  await firstPage.goto('/parties')
  await expect(
    firstPage.getByRole('heading', { level: 1, name: 'Agenda' }),
  ).toBeVisible()
  await firstPage.getByRole('searchbox', { name: 'Buscar' }).fill('Paginación')
  await expect(
    firstPage.getByRole('link', { name: /^Paginación \d{2}$/ }),
  ).toHaveCount(20)
  const concurrentAdmin = await browser.newContext({ storageState: adminState })
  for (const id of pageSeeds.slice(0, 2)) {
    const response = await post(
      concurrentAdmin.request,
      `/parties/${id}/archive`,
    )
    expect(response.status()).toBe(200)
  }
  await concurrentAdmin.close()
  const more = firstPage.getByRole('button', { name: 'Ver más resultados' })
  await more.focus()
  await firstPage.keyboard.press('Enter')
  await expect(more).toHaveCount(0)
  await expect(
    firstPage.getByRole('heading', { level: 2, name: 'Resultados' }),
  ).toBeFocused()
  expect(
    await firstPage.evaluate(() => document.activeElement?.tagName),
  ).not.toBe('BODY')
  await expectNoAccessibilityViolations(firstPage)

  await admin.close()
  await operator.close()
  await firstPage.context().close()
  await adminScreen.close()
  await operatorScreen.close()
})

async function post(request: APIRequestContext, path: string, data?: unknown) {
  return request.post(`/api/v1${path}`, { data, headers: { Origin: origin } })
}

async function createParty(
  request: APIRequestContext,
  body: unknown,
): Promise<string> {
  const response = await post(request, '/parties', body)
  expect(response.status(), `POST /parties: ${await response.text()}`).toBe(201)
  return ((await response.json()) as { id: string }).id
}

async function targetSize(locator: Locator) {
  const box = await locator.boundingBox()
  expect(box).not.toBeNull()
  expect(box!.width).toBeGreaterThanOrEqual(44)
  expect(box!.height).toBeGreaterThanOrEqual(44)
  return { min: 44 }
}
