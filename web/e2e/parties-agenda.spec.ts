import { randomUUID } from 'node:crypto'
import { expect, test, type Page } from '@playwright/test'
import { extractEmailLink, waitForEmail } from './support'

const origin = process.env.E2E_BASE_URL ?? 'https://localhost:8443'
const password = 'Fictional party e2e password 123!'

function expectPersonalCanariesOutsideUrl(page: Page, canaries: string[]) {
  const url = decodeURIComponent(page.url()).toLowerCase()
  for (const value of canaries) expect(url).not.toContain(value.toLowerCase())
}

// T-003-F601 (003/SC-001, INV-F1, NFR-F8): run the agenda against the real HTTPS binary.
test('agenda, party roles, search privacy, and browser console', async ({
  browser,
  page,
}, testInfo) => {
  test.setTimeout(300_000)
  await page.setViewportSize({ width: 412, height: 915 })
  const consoleMessages: string[] = []
  const pageErrors: string[] = []
  const pendingArguments: Promise<void>[] = []
  const trackedPages: Page[] = [page]
  const trackConsole = (target: Page) => {
    target.on('console', (message) => {
      pendingArguments.push(
        (async () => {
          const args = await Promise.all(
            message.args().map(async (argument) => {
              try {
                return await argument.jsonValue()
              } catch {
                return '[unserializable]'
              }
            }),
          )
          consoleMessages.push(`${message.text()} ${JSON.stringify(args)}`)
        })(),
      )
    })
    target.on('pageerror', (error) => pageErrors.push(error.message))
  }
  trackConsole(page)

  const adminEmail = `party-admin-${randomUUID()}@example.test`
  const operatorEmail = `party-operator-${randomUUID()}@example.test`
  const adminName = 'Administradora de terceros'
  await page.goto('/signup')
  await page.getByLabel('Tu nombre').fill(adminName)
  await page.getByLabel('Email').fill(adminEmail)
  await page.getByLabel('Contraseña').fill(password)
  await page.getByLabel('Nombre de la empresa').fill(`Empresa ${randomUUID()}`)
  await page.getByRole('radio', { name: 'Genérico' }).check()
  await page.getByRole('button', { name: 'Crear cuenta' }).click()
  await expect(
    page.getByRole('heading', { level: 1, name: `Hola, ${adminName}` }),
  ).toBeVisible()
  const adminVerification = await page.context().newPage()
  trackedPages.push(adminVerification)
  trackConsole(adminVerification)
  await adminVerification.goto(
    extractEmailLink(
      await waitForEmail('Verificá tu email', adminEmail),
    ).toString(),
  )
  await adminVerification
    .getByRole('button', { name: 'Confirmar mi email' })
    .click()
  await expect(
    adminVerification.getByText('¡Listo! Tu email quedó confirmado.'),
  ).toBeVisible()
  await adminVerification.close()

  const adminRequest = page.request
  const canaryResponse = await adminRequest.post('/api/v1/parties', {
    data: {
      name: 'Canario Consola',
      kind: 'person',
      tax_id: '20123456783',
      phones: [{ number: '11 5550-0199', label: 'Celular' }],
      email: 'canario-consola@example.test',
      roles: ['customer'],
    },
    headers: { Origin: origin },
  })
  expect(canaryResponse.status(), await canaryResponse.text()).toBe(201)
  const invite = await adminRequest.post('/api/v1/users/invitations', {
    data: { email: operatorEmail, role: 'operator' },
    headers: { Origin: origin },
  })
  expect(invite.status(), await invite.text()).toBe(201)
  const operator = await browser.newPage({
    viewport: { width: 412, height: 915 },
  })
  trackedPages.push(operator)
  trackConsole(operator)
  await operator.goto(
    extractEmailLink(
      await waitForEmail('Invitación a tu empresa', operatorEmail),
    ).toString(),
  )
  await operator.getByLabel('Tu nombre').fill('Operador de agenda')
  await operator.getByLabel('Contraseña').fill(password)
  await operator.getByRole('button', { name: 'Aceptar invitación' }).click()
  await expect(
    operator.getByRole('heading', {
      level: 1,
      name: 'Hola, Operador de agenda',
    }),
  ).toBeVisible()

  const personalCanaries = [
    'Canario Consola',
    '11 5550-0199',
    '1155500199',
    'canario-consola@example.test',
    '20123456783',
    'canariobusq',
    'Juan Pérez',
    '11 4567-8901',
    '1145678901',
    'juan@example.test',
    'perez',
    'PÉREZ',
    '8901',
  ]
  const partyPosts: string[] = []
  operator.on('request', (request) => {
    if (
      request.method() === 'POST' &&
      new URL(request.url()).pathname === '/api/v1/parties'
    )
      partyPosts.push(request.url())
  })
  await operator.getByRole('link', { name: 'Agenda', exact: true }).click()
  await expect(
    operator.getByRole('heading', { level: 1, name: 'Agenda' }),
  ).toBeVisible()
  await operator.getByRole('link', { name: '+ Nuevo cliente' }).click()
  await expect(
    operator.getByRole('heading', { level: 1, name: 'Nuevo cliente' }),
  ).toBeVisible()
  await operator.getByLabel('Nombre o razón social').fill('Juan Pérez')
  await operator.getByLabel('Teléfono 1 · Principal').fill('11 4567-8901')
  await operator.getByLabel('Teléfono 1 · Principal').press('Enter')
  await expect(
    operator.getByRole('heading', { level: 1, name: 'Juan Pérez' }),
  ).toBeVisible()
  expectPersonalCanariesOutsideUrl(operator, personalCanaries)
  expect(partyPosts).toHaveLength(1)
  await expect(
    operator.getByRole('link', { name: 'Llamar al 11 4567-8901' }),
  ).toHaveAttribute('href', 'tel:1145678901')
  await expect(
    operator.getByRole('link', {
      name: 'WhatsApp al 11 4567-8901 (se abre en otra pestaña)',
    }),
  ).toHaveAttribute('href', 'https://wa.me/5491145678901')
  expectPersonalCanariesOutsideUrl(operator, personalCanaries)

  await operator.getByRole('link', { name: '← Agenda' }).click()
  const search = operator.getByRole('searchbox', {
    name: 'Buscar',
  })
  for (const term of ['perez', 'PÉREZ', '8901']) {
    await search.fill(term)
    await expect(
      operator.getByRole('link', { name: 'Juan Pérez', exact: true }),
    ).toBeVisible()
    expectPersonalCanariesOutsideUrl(operator, personalCanaries)
  }
  await search.fill('perez')
  await expect(operator.getByText('Buscando…')).toBeVisible()
  // BR-F14 / DD-F5: open the row only after this term has settled in history.state.
  await expect(operator.getByText('Buscando…')).toBeHidden()
  await expect(
    operator.getByRole('link', { name: 'Juan Pérez', exact: true }),
  ).toBeVisible()
  await operator.getByRole('link', { name: 'Juan Pérez', exact: true }).click()
  await expect(
    operator.getByRole('heading', { level: 1, name: 'Juan Pérez' }),
  ).toBeVisible()
  expectPersonalCanariesOutsideUrl(operator, personalCanaries)
  // ui.md "Botón atrás del navegador" (ADR-033): the term comes back with browser history; the
  // "← Agenda" link is a fresh navigation to /parties and does not promise to restore it.
  await operator.goBack()
  await expect(search).toHaveValue('perez')
  expectPersonalCanariesOutsideUrl(operator, personalCanaries)
  // P-F10 / ADR-033: a row opened before the 300 ms debounce settles still leaves the typed term in
  // history; tapping the row blurs the field, which stores it (the result list is the previous one).
  await search.fill('juan')
  await operator.getByRole('link', { name: 'Juan Pérez', exact: true }).click()
  await expect(
    operator.getByRole('heading', { level: 1, name: 'Juan Pérez' }),
  ).toBeVisible()
  await operator.goBack()
  await expect(search).toHaveValue('juan')
  expectPersonalCanariesOutsideUrl(operator, personalCanaries)
  await search.fill('')
  await operator.getByRole('link', { name: '+ Nuevo cliente' }).click()
  await operator
    .getByLabel('Nombre o razón social')
    .fill('Juan Pérez duplicado')
  await operator.getByLabel('Teléfono 1 · Principal').fill('011 15 4567-8901')
  await expect(
    operator.getByRole('heading', { name: 'Posibles duplicados' }),
  ).toBeVisible()
  await expect(operator.getByText('Juan Pérez', { exact: true })).toBeVisible()
  await operator.getByRole('button', { name: 'Guardar' }).click()
  await expect(
    operator.getByRole('heading', { level: 1, name: 'Juan Pérez duplicado' }),
  ).toBeVisible()
  expectPersonalCanariesOutsideUrl(operator, personalCanaries)
  await expect(
    operator.getByRole('link', {
      name: 'WhatsApp al 011 15 4567-8901 (se abre en otra pestaña)',
    }),
  ).toHaveCount(0)

  // The contact-only supplier is editable by an Operator, who cannot retire its supplier role.
  await operator.getByRole('link', { name: '← Agenda' }).click()
  await operator.getByRole('link', { name: '+ Nuevo cliente' }).click()
  await operator.getByLabel('Nombre o razón social').fill('Vidriería Norte')
  await operator.getByLabel('Teléfono 1 · Principal').fill('11 4567-0101')
  await operator.getByRole('checkbox', { name: 'Proveedor' }).check()
  await operator.getByRole('checkbox', { name: 'Cliente' }).uncheck()
  await operator.getByRole('button', { name: 'Guardar' }).click()
  await expect(
    operator.getByRole('heading', { name: 'Vidriería Norte' }),
  ).toBeVisible()
  expectPersonalCanariesOutsideUrl(operator, personalCanaries)
  const supplierId = new URL(operator.url()).pathname.split('/').at(-1)!
  await expect(operator.getByRole('button', { name: 'Archivar' })).toHaveCount(
    0,
  )
  await expect(
    operator.getByRole('button', { name: 'Quitar rol de Proveedor' }),
  ).toHaveCount(0)
  await operator.getByRole('link', { name: 'Editar' }).click()
  await operator.getByLabel('Teléfono 1 · Principal').fill('11 4567-0102')
  await operator.getByRole('button', { name: 'Guardar' }).click()
  await expect(
    operator.getByRole('heading', { name: 'Editar datos' }),
  ).toHaveCount(0)
  await expect(
    operator.getByText('11 4567-0102', { exact: true }),
  ).toBeVisible()
  expectPersonalCanariesOutsideUrl(operator, personalCanaries)

  await operator.getByRole('button', { name: 'Agregar rol' }).click()
  await operator.getByRole('menuitem', { name: 'Cliente' }).click()
  await expect(operator.getByText('Cliente', { exact: true })).toBeVisible()
  expectPersonalCanariesOutsideUrl(operator, personalCanaries)

  await operator.getByRole('link', { name: '← Agenda' }).click()
  await operator
    .getByRole('link', { name: 'Juan Pérez duplicado', exact: true })
    .click()
  await operator.getByRole('button', { name: 'Archivar' }).click()
  await expect(
    operator.getByRole('button', { name: 'Restaurar' }),
  ).toBeVisible()
  await operator.getByRole('button', { name: 'Restaurar' }).click()
  await expect(operator.getByRole('button', { name: 'Archivar' })).toBeVisible()
  expectPersonalCanariesOutsideUrl(operator, personalCanaries)

  await page.goto(`/parties/${supplierId}`)
  await expect(
    page.getByRole('heading', { level: 1, name: 'Vidriería Norte' }),
  ).toBeVisible()
  await page.getByRole('button', { name: 'Quitar rol de Proveedor' }).click()
  await page.getByRole('button', { name: 'Quitar rol' }).click()
  await expect(page.getByText('Cliente', { exact: true })).toBeVisible()
  await expect(page.getByText('Proveedor', { exact: true })).toHaveCount(0)

  // Administrator creates the employee and the partner/employee; hidden matches expose count only.
  await page.getByRole('link', { name: 'Agenda', exact: true }).click()
  await page.getByRole('link', { name: '+ Nuevo cliente' }).click()
  await page.getByLabel('Nombre o razón social').fill('Carlos Gómez')
  await page.getByLabel('Teléfono 1 · Principal').fill('11 5550-0101')
  await page.getByRole('checkbox', { name: 'Cliente' }).uncheck()
  await page.getByRole('checkbox', { name: 'Empleado' }).check()
  await page.getByLabel('Más datos').click()
  await page.getByLabel('Importe').fill('25000')
  await page.getByRole('radio', { name: 'Por día' }).check()
  await page.getByRole('button', { name: 'Guardar' }).click()
  await expect(
    page.getByRole('heading', { name: 'Carlos Gómez', exact: true }),
  ).toBeVisible()
  await expect(
    page
      .getByRole('listitem', { name: 'Empleado' })
      .getByText('Dato de referencia: ARS 25.000,00 por día', {
        exact: true,
      }),
  ).toBeVisible()

  await page.getByRole('link', { name: '← Agenda' }).click()
  await page.getByRole('link', { name: '+ Nuevo cliente' }).click()
  await page.getByLabel('Nombre o razón social').fill('Ana Ruiz')
  await page.getByLabel('Email').fill('ana-ruiz@example.test')
  await page.getByRole('checkbox', { name: 'Cliente' }).uncheck()
  await page.getByRole('checkbox', { name: 'Socio' }).check()
  await page.getByRole('checkbox', { name: 'Empleado' }).check()
  await page.getByRole('button', { name: 'Guardar' }).click()
  await expect(
    page.getByRole('heading', { name: 'Ana Ruiz', exact: true }),
  ).toBeVisible()

  await operator
    .getByRole('link', { name: '← Agenda' })
    .click()
    .catch(() => {})
  await operator.goto('/parties')
  await operator.getByRole('link', { name: '+ Nuevo cliente' }).click()
  await operator.getByLabel('Nombre o razón social').fill('Consulta oculta')
  await operator.getByLabel('Teléfono 1 · Principal').fill('11 5550-0101')
  const hiddenMatchNotice = operator
    .getByRole('region', { name: 'Posibles duplicados' })
    .getByText(/Además, hay 1 coincidencia con alguien que no ves/)
  await expect(hiddenMatchNotice).toBeVisible()
  await expect(
    operator.getByRole('form', { name: 'Nuevo cliente' }).getByRole('status'),
  ).toHaveText(/Además, hay 1 coincidencia con alguien que no ves/)
  await expect(operator.getByText('Carlos Gómez', { exact: true })).toHaveCount(
    0,
  )
  await expect(operator.getByText('Ana Ruiz', { exact: true })).toHaveCount(0)

  // A synthetic console canary verifies that browser logging does not expose PII or query text.
  await operator.goto('/parties')
  await operator.getByRole('searchbox', { name: 'Buscar' }).fill('canariobusq')
  await expect(
    operator.getByText('No encontramos «canariobusq».', { exact: true }),
  ).toBeVisible()
  expectPersonalCanariesOutsideUrl(operator, personalCanaries)
  for (const pageError of pageErrors) {
    for (const value of personalCanaries)
      expect(pageError.toLowerCase()).not.toContain(value.toLowerCase())
  }
  await Promise.all(pendingArguments)
  for (const message of consoleMessages) {
    for (const value of personalCanaries)
      expect(message.toLowerCase()).not.toContain(value.toLowerCase())
  }
  const storageSnapshots = await Promise.all(
    [page, operator].map((sessionPage) =>
      sessionPage.evaluate(() => ({
        local: JSON.stringify(localStorage),
        session: JSON.stringify(sessionStorage),
      })),
    ),
  )
  const storedPersonalCanaries = [
    adminName,
    adminEmail,
    operatorEmail,
    ...personalCanaries,
  ]
  for (const storage of storageSnapshots)
    for (const value of storedPersonalCanaries) {
      expect(storage.local.toLowerCase()).not.toContain(value.toLowerCase())
      expect(storage.session.toLowerCase()).not.toContain(value.toLowerCase())
    }
  await testInfo.attach('browser-console-summary', {
    body: JSON.stringify({
      consoleMessages: consoleMessages.length,
      pageErrors: pageErrors.length,
    }),
    contentType: 'application/json',
  })
  for (const target of trackedPages)
    if (!target.isClosed()) await target.close()
})
