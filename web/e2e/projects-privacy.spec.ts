import { randomUUID } from 'node:crypto'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import {
  errors,
  expect,
  test,
  type BrowserContext,
  type Page,
} from '@playwright/test'
import {
  createCustomer,
  createProject,
  inviteOperator,
  listFiles,
  origin,
  password,
  registerVerifiedAdmin,
} from './projectsSupport'

// This spec spends 4 of the 5 signups of the burst per IP (one in each of the first two tests, two in the
// third) and 2 of the 20 invitation requests (one preview and one accept for the Operator of the second
// test). It runs in its own CI group, after a server restart.
//
// D-1/D-2/D-3 (plan §12.3, docs/operacion-despliegue.md "Proyectos"): what this spec proves is the
// browser's side (the URL of the SPA, its console, its storage, what an Operator receives). The server's
// log and audit are proved by TestProjectRoutesLeaveNoCanaryInTheServerLogNorTheAudit; the reverse proxy,
// CDN, tracing or APM, provider access logs and the 15 MiB + 64 KiB body limit of a proxy do not exist in
// this repository and are recorded there as pending, not verified by assumption. The values below are the
// canaries of that procedure, so a run of this spec against a binary can be searched in its log with the
// same patterns.

const phone = { width: 360, height: 740 }
const fixture = (name: string) =>
  fileURLToPath(new URL(`./fixtures/${name}`, import.meta.url))

const day = new Date().toISOString().slice(0, 10).replaceAll('-', '')
const canaries = {
  searchTerm: `d1-proyecto-${day}`,
  name: 'Canario P Alta',
  address: 'Calle Canario 8811',
  description: 'descripcion-canario-8812',
  renamed: 'Canario P Cambio',
  reason: 'motivo-canario-8813',
  note: 'nota-canario-8814',
  fileName: 'plano-canario-8816.png',
  fileBytes: 'bytes-canario-8817',
}
const canaryValues = [
  canaries.searchTerm,
  canaries.name,
  canaries.address,
  canaries.description,
  canaries.renamed,
  canaries.reason,
  canaries.note,
  canaries.fileName,
  canaries.fileBytes,
  'canario',
]
const containsCanary = (text: string) =>
  canaryValues.some((value) => text.toLowerCase().includes(value.toLowerCase()))

// Everything the browser says: console messages with their arguments, page errors and every address the
// page shows in its bar (full navigations and history changes alike).
function watchBrowser(page: Page) {
  const consoleMessages: string[] = []
  const pageErrors: string[] = []
  const addresses: string[] = []
  const pending: Promise<void>[] = []
  page.on('console', (message) => {
    pending.push(
      (async () => {
        const args = await Promise.all(
          message.args().map(async (argument) => {
            try {
              return JSON.stringify(await argument.jsonValue())
            } catch {
              return '[unserializable]'
            }
          }),
        )
        consoleMessages.push(
          `${message.text()} ${args.join(' ')} ${message.location().url}`,
        )
      })(),
    )
  })
  page.on('pageerror', (error) =>
    pageErrors.push(`${error.message} ${error.stack ?? ''}`),
  )
  page.on('framenavigated', (frame) => {
    if (frame === page.mainFrame()) addresses.push(frame.url())
  })
  return {
    addresses,
    async expectClean() {
      await Promise.all(pending)
      expect(
        consoleMessages.filter(containsCanary),
        'consola del navegador sin canarios',
      ).toEqual([])
      expect(
        pageErrors.filter(containsCanary),
        'errores de página sin canarios',
      ).toEqual([])
      expect(
        addresses.filter((address) => containsCanary(decodeURI(address))),
        'URL de la SPA (ruta, query y fragmento) sin canarios',
      ).toEqual([])
      expect(addresses.length, 'hubo navegaciones observadas').toBeGreaterThan(
        0,
      )
    },
  }
}

// What the browser keeps for later: Web Storage, IndexedDB, Cache Storage and the cookie that is the
// session. The values are read in the page and only compared here, never printed.
async function storedText(page: Page) {
  return page.evaluate(async () => {
    const parts: string[] = []
    parts.push(JSON.stringify(localStorage), JSON.stringify(sessionStorage))
    parts.push(document.cookie)
    const databases = (await indexedDB.databases?.()) ?? []
    for (const { name } of databases) {
      if (!name) continue
      parts.push(`db:${name}`)
      const db = await new Promise<IDBDatabase>((resolve, reject) => {
        const request = indexedDB.open(name)
        request.onsuccess = () => resolve(request.result)
        request.onerror = () => reject(request.error)
      })
      for (const store of Array.from(db.objectStoreNames)) {
        const rows = await new Promise<unknown[]>((resolve, reject) => {
          const request = db
            .transaction(store, 'readonly')
            .objectStore(store)
            .getAll()
          request.onsuccess = () => resolve(request.result)
          request.onerror = () => reject(request.error)
        })
        parts.push(`store:${store}`, JSON.stringify(rows))
      }
      db.close()
    }
    for (const key of await caches.keys()) {
      const cache = await caches.open(key)
      for (const request of await cache.keys()) parts.push(request.url)
    }
    return parts.join('\n')
  })
}

async function expectNothingStored(page: Page, context: BrowserContext) {
  const stored = await storedText(page)
  expect(containsCanary(stored), 'almacenamiento sin canarios').toBe(false)
  expect(
    stored,
    'ninguna llamada del API en caché del navegador',
  ).not.toContain('/api/')
  const session = (await context.cookies()).find((cookie) =>
    cookie.name.endsWith('crm_session'),
  )
  expect(
    session?.httpOnly,
    'la cookie de sesión no se lee desde JavaScript',
  ).toBe(true)
  expect(stored).not.toContain(session!.value)
}

// Object URLs are tracked in the page: every one that was created must be revoked once the record that
// holds the local copy is gone.
async function trackObjectUrls(page: Page) {
  await page.addInitScript(() => {
    const created = new Set<string>()
    const revoked = new Set<string>()
    const create = URL.createObjectURL.bind(URL)
    const revoke = URL.revokeObjectURL.bind(URL)
    URL.createObjectURL = (object: Blob | MediaSource) => {
      const url = create(object)
      created.add(url)
      return url
    }
    URL.revokeObjectURL = (url: string) => {
      revoked.add(url)
      revoke(url)
    }
    Object.assign(window, {
      __objectUrls: () => ({
        created: [...created],
        revoked: [...revoked],
      }),
    })
  })
}
async function objectUrls(page: Page) {
  return page.evaluate(() =>
    (
      window as unknown as {
        __objectUrls: () => { created: string[]; revoked: string[] }
      }
    ).__objectUrls(),
  )
}

// T-004-F601 (004/INV-F1, INV-F14, NFR-F8, ADR-033, D-1/D-2): a canary in the name, address, description,
// search term, reason, note and file never reaches the address bar, the console, the storage or a
// cache of the browser, with the way out of a record releasing its local copy of a file.
test('canaries of the search, forms, note and file stay out of the URL, console and storage', async ({
  context,
  page,
}, testInfo) => {
  test.setTimeout(240_000)
  await page.setViewportSize(phone)
  await trackObjectUrls(page)
  const browser = watchBrowser(page)
  await registerVerifiedAdmin(page)
  await createCustomer(page)

  // Creation from the form.
  await page.goto('/projects/new')
  await page.getByLabel(/^Nombre del proyecto/u).fill(canaries.name)
  await page.getByRole('button', { name: /Más datos/u }).click()
  await page.getByLabel(/^Dirección/u).fill(canaries.address)
  await page.getByLabel(/^Descripción/u).fill(canaries.description)
  await page
    .getByRole('group', { name: 'Cliente' })
    .getByRole('button', { name: /Juan Pérez/u })
    .click()
  await page.getByRole('button', { name: 'Guardar' }).click()
  await expect(
    page.getByRole('heading', { level: 1, name: new RegExp(canaries.name) }),
  ).toBeVisible()
  const projectId = new URL(page.url()).pathname.split('/').at(-1)!

  // Search by every canary, settle with Enter and with blur, open the record, come back and reload.
  await page.goto('/projects?view=list')
  const search = page.getByRole('searchbox', {
    name: 'Buscar por nombre, número o dirección',
  })
  for (const term of [canaries.name, canaries.address, canaries.searchTerm]) {
    await search.fill(term)
    await search.press('Enter')
    if (term === canaries.searchTerm)
      await expect(
        page.getByText('No encontramos resultados con estos filtros.'),
      ).toBeVisible()
    else
      await expect(
        page.getByRole('link', { name: new RegExp(canaries.name) }),
      ).toBeVisible()
    expect(containsCanary(decodeURI(page.url()))).toBe(false)
  }
  await search.fill(canaries.name)
  await expect(
    page.getByRole('link', { name: new RegExp(canaries.name) }),
  ).toBeVisible()
  await page.getByRole('link', { name: new RegExp(canaries.name) }).click()
  await expect(
    page.getByRole('heading', { level: 1, name: new RegExp(canaries.name) }),
  ).toBeVisible()
  expect(containsCanary(decodeURI(page.url()))).toBe(false)
  await page.goBack()
  await expect(search).toHaveValue(canaries.name)
  // ADR-033: the term lives in history.state, never in the URL. Only its keys are recorded here.
  const stateKeys = await page.evaluate(() => {
    const state = history.state as { usr?: Record<string, unknown> } | null
    return Object.keys(state?.usr ?? {})
  })
  expect(stateKeys).toEqual(['projectSearch'])
  await page.reload()
  const afterReload = await page
    .getByRole('searchbox', { name: 'Buscar por nombre, número o dirección' })
    .inputValue()
  testInfo.annotations.push({
    type: 'history.state tras recargar',
    description:
      afterReload === canaries.name
        ? 'el navegador conserva el término de búsqueda en history.state (ADR-033)'
        : 'el navegador no conserva el término tras recargar',
  })

  // Correction with a reason (the currency changes), a note and files.
  await page.goto(`/projects/${projectId}/edit`)
  await page.getByLabel(/^Nombre del proyecto/u).fill(canaries.renamed)
  await page.getByRole('radio', { name: 'USD' }).check()
  await page.getByLabel('Motivo del cambio de moneda').fill(canaries.reason)
  await page.getByRole('button', { name: 'Guardar' }).click()
  await page.getByRole('button', { name: 'Cambiar moneda y guardar' }).click()
  await expect(
    page.getByRole('heading', { level: 1, name: new RegExp(canaries.renamed) }),
  ).toBeVisible()
  await page.goto(`/projects/${projectId}?section=notes`)
  await page.getByRole('textbox', { name: 'Nota' }).fill(canaries.note)
  await page.getByRole('button', { name: 'Agregar nota' }).click()
  await expect(page.getByText('Agregaste la nota.')).toBeVisible()
  await page.getByRole('link', { name: 'Archivos' }).click()
  const picker = page.getByLabel('Elegir archivo')
  await picker.setInputFiles({
    name: canaries.fileName,
    mimeType: 'image/png',
    buffer: readFileSync(fixture('small-800x400.png')),
  })
  await page.getByRole('button', { name: 'Agregar archivo' }).click()
  await expect(page.getByText('Agregaste el archivo.')).toBeVisible()
  const pdf = Buffer.from(`%PDF-1.4\n${canaries.fileBytes}\n%%EOF\n`)
  await picker.setInputFiles({
    name: 'plano-canario-8816.pdf',
    mimeType: 'application/pdf',
    buffer: pdf,
  })
  await page.getByRole('button', { name: 'Agregar archivo' }).click()
  await expect(
    page.getByRole('region', { name: 'Archivos' }).getByRole('listitem'),
  ).toHaveCount(2)
  // The names the person sees are generated, never the original name.
  const files = await listFiles(page, projectId)
  expect(files.some((file) => containsCanary(file.download_name))).toBe(false)
  await expect(
    page.getByRole('region', { name: 'Archivos' }).getByText(/canario/iu),
  ).toHaveCount(0)

  // Open the image (a local copy of the bytes) and leave the record: the address is released.
  const image = files.find((file) => file.content_type === 'image/png')!
  const popup = page.waitForEvent('popup')
  await page
    .getByRole('button', { name: `Abrir ${image.download_name}` })
    .click()
  await (await popup).close()
  const whileOpen = await objectUrls(page)
  expect(whileOpen.created).toHaveLength(1)
  await page.getByRole('link', { name: '← Proyectos' }).click()
  await expect(
    page.getByRole('heading', { level: 1, name: 'Proyectos' }),
  ).toBeVisible()
  const afterLeaving = await objectUrls(page)
  expect(afterLeaving.revoked).toEqual(afterLeaving.created)

  await expectNothingStored(page, context)
  await browser.expectClean()
})

// T-004-F601 (004/BR-F19, INV-F7, FR-012, NFR-F9): an Operator receives and asks for nothing of money,
// costs, margin or cash, on any screen of the projects, with a canary that only the Administrator may
// see sitting in the same company.
test('the Operator requests no money and receives no sensitive field on any projects screen', async ({
  browser,
  page,
}) => {
  test.setTimeout(240_000)
  await page.setViewportSize(phone)
  await registerVerifiedAdmin(page)
  const customerId = await createCustomer(page)
  const projectId = await createProject(page, customerId, {
    name: 'Cocina integral',
    address: 'Calle Falsa 123',
  })
  // The Administrator alone sees a reference pay: its amount is the canary of what must not arrive.
  const employee = await page.request.post('/api/v1/parties', {
    data: {
      name: 'Empleado de referencia',
      kind: 'person',
      phones: [{ number: '11 4567-0000', label: 'Celular' }],
      roles: ['employee'],
      employee_reference_pay: {
        amount: { amount_cents: 987654321, currency: 'ARS' },
        period: 'day',
      },
    },
    headers: { Origin: origin },
  })
  expect(employee.status(), await employee.text()).toBe(201)
  await page.goto(`/projects/${projectId}?section=notes`)
  await page.getByRole('textbox', { name: 'Nota' }).fill('Medidas tomadas.')
  await page.getByRole('button', { name: 'Agregar nota' }).click()
  await expect(page.getByText('Agregaste la nota.')).toBeVisible()
  await page.getByRole('link', { name: 'Archivos' }).click()
  await page
    .getByLabel('Elegir archivo')
    .setInputFiles(fixture('small-800x400.png'))
  await page.getByRole('button', { name: 'Agregar archivo' }).click()
  await expect(page.getByText('Agregaste el archivo.')).toBeVisible()

  // Not available yet is said, never an amount of zero: the Administrator sees the sections of money
  // as "Todavía no disponible", and nothing in the project can be approved, charged or paid.
  for (const section of ['commercial', 'schedule', 'costs']) {
    await page.goto(`/projects/${projectId}?section=${section}`)
    await expect(
      page.getByText(/^Todavía no disponible\./u).first(),
    ).toBeVisible()
    await expect(page.locator('main')).not.toContainText(
      /\b0,00\b|ARS 0|USD 0/u,
    )
    await expect(
      page.getByRole('button', {
        name: /aprobar|cobrar|pagar|registrar cobro|emitir/iu,
      }),
    ).toHaveCount(0)
  }
  await page.goto('/projects?view=list')
  const card = page.getByRole('listitem').filter({ hasText: 'P-0001' })
  await expect(card).toBeVisible()
  await expect(card).not.toContainText(/\d[\d.]*,\d{2}|saldo|cobr|deuda/iu)

  const operatorSession = await inviteOperator(
    page,
    browser,
    'Operador de obra',
    phone,
  )
  const operator = operatorSession.page
  const requests: string[] = []
  const bodies: Array<{ url: string; text: string }> = []
  const redirects: string[] = []
  operator.on('request', (request) => {
    const { pathname } = new URL(request.url())
    if (pathname.startsWith('/api/'))
      requests.push(`${request.method()} ${pathname}`)
  })
  // Each answer is read on its way to the page. Reading it from the 'response' event loses the ones that
  // a navigation interrupts, and Playwright may leave that read pending forever. A redirect is not
  // followed here, because its destination would be requested without showing up in `requests`.
  await operator.route(
    ({ pathname }) => pathname.startsWith('/api/'),
    async (route) => {
      const response = await route.fetch({ maxRedirects: 0 })
      const { pathname } = new URL(response.url())
      const { location, 'content-type': contentType } = response.headers()
      if (response.status() >= 300 && response.status() < 400 && location)
        redirects.push(`${pathname} -> ${location}`)
      if (contentType?.includes('json'))
        bodies.push({
          url: pathname,
          text: await response.text(),
        })
      await route.fulfill({ response })
    },
  )

  // Every screen of the projects, and the Agenda that they link to.
  await operator.goto('/projects')
  await expect(
    operator.getByRole('heading', { level: 1, name: 'Proyectos' }),
  ).toBeVisible()
  await expect(
    operator.getByRole('link', { name: /Cocina integral/u }),
  ).toBeVisible()
  await operator.goto('/projects?view=list&archived=include')
  await expect(
    operator.getByRole('link', { name: /Cocina integral/u }),
  ).toBeVisible()
  await operator.getByRole('link', { name: /Cocina integral/u }).click()
  await expect(
    operator.getByRole('heading', { level: 1, name: /Cocina integral/u }),
  ).toBeVisible()
  // The Operator reads the commercial agreement, so those two sections say "Todavía no disponible" too;
  // costs are not even offered, and reaching them by the URL says "Sin permiso.".
  await expect(
    operator.getByRole('link', { name: /^(Comercial|Cuotas)$/u }),
  ).toHaveCount(2)
  await expect(operator.getByRole('link', { name: 'Costos' })).toHaveCount(0)
  for (const section of [
    'stages',
    'currency',
    'notes',
    'files',
    'commercial',
    'schedule',
    'costs',
  ]) {
    await operator.goto(`/projects/${projectId}?section=${section}`)
    await expect(
      operator.getByRole('heading', { level: 2 }).first(),
    ).toBeVisible()
    if (section === 'commercial' || section === 'schedule')
      await expect(
        operator.getByText(/^Todavía no disponible\./u).first(),
      ).toBeVisible()
    if (section === 'costs')
      await expect(operator.getByText('Sin permiso.')).toBeVisible()
  }
  await operator.goto(`/projects/${projectId}/edit`)
  await expect(
    operator.getByRole('heading', { level: 1, name: 'Editar datos' }),
  ).toBeVisible()
  await operator.goto('/projects/new')
  await operator.getByLabel(/^Nombre del proyecto/u).fill('Placard')
  await operator
    .getByRole('group', { name: 'Cliente' })
    .getByRole('button', { name: /Juan Pérez/u })
    .click()
  await operator.getByRole('button', { name: 'Guardar' }).click()
  await expect(
    operator.getByRole('heading', { level: 1, name: /Placard/u }),
  ).toBeVisible()
  await operator.goto('/parties')
  await expect(
    operator.getByRole('heading', { level: 1, name: 'Agenda' }),
  ).toBeVisible()
  await operator.goto(`/parties/${customerId}`)
  await expect(
    operator.getByRole('heading', { level: 1, name: 'Juan Pérez' }),
  ).toBeVisible()
  await expect(
    operator.getByRole('region', { name: 'Proyectos' }),
  ).toBeVisible()
  await operator.unrouteAll({ behavior: 'wait' })

  const moneyRequest =
    /\/(finance|receipts|adjustments|costs|margin|payment-schedule|opening|cash|movements|balances)\b/u
  expect(
    requests.filter((request) => moneyRequest.test(request)),
    'pedidos de dinero, costos, margen o caja del Operador',
  ).toEqual([])
  expect(requests.some((request) => request.includes('/api/v1/projects'))).toBe(
    true,
  )
  expect(redirects, 'la API no redirige a otro recurso').toEqual([])
  expect(bodies.length, 'se leyeron respuestas JSON').toBeGreaterThan(5)
  // A field with the name of money is only accepted as a flag of what the record can do (capabilities).
  const sensitiveField =
    /cost|margin|cash|salary|sueldo|reference_pay|balance|receipt|price|total_amount/iu
  for (const { url, text } of bodies) {
    expect(
      sensitiveFields(JSON.parse(text) as unknown),
      `campos sensibles en ${url}`,
    ).toEqual([])
    expect(text, `canario de importe en ${url}`).not.toContain('987654321')
    expect(text).not.toContain('Empleado de referencia')
  }
  function sensitiveFields(value: unknown, parent = ''): string[] {
    if (Array.isArray(value))
      return value.flatMap((item) => sensitiveFields(item, parent))
    if (value === null || typeof value !== 'object') return []
    return Object.entries(value).flatMap(([key, child]) => {
      const flag = parent === 'capabilities' && typeof child === 'boolean'
      const own = sensitiveField.test(key) && !flag ? [key] : []
      return [...own, ...sensitiveFields(child, key)]
    })
  }
  await operatorSession.context.close()
})

async function login(page: Page, email: string) {
  await page.getByLabel('Email').fill(email)
  await page.getByLabel('Contraseña').fill(password)
  await page.getByRole('button', { name: 'Ingresar' }).click()
}

// T-004-F601 (004/INV-F15, INV-F6, FR-013, §6.2): ending the session and entering with another account
// leaves nothing of the first one, not even from an answer that arrives late; and a session that expires
// while saving or downloading with unsaved changes leaves at once and does not resend anything after the
// login.
test('ending the session leaves nothing for the next account and an expired one does not resend', async ({
  browser,
  context,
  page,
}) => {
  test.setTimeout(300_000)
  await page.setViewportSize(phone)
  await trackObjectUrls(page)
  const first = await registerVerifiedAdmin(page)
  const customerId = await createCustomer(page)
  const projectId = await createProject(page, customerId, {
    name: 'Obra de la primera empresa',
  })
  await page.request
    .post(`/api/v1/projects/${projectId}/attachments`, {
      multipart: {
        request_id: randomUUID(),
        file: {
          name: 'foto.png',
          mimeType: 'image/png',
          buffer: readFileSync(fixture('small-800x400.png')),
        },
      },
      headers: { Origin: origin },
    })
    .then((response) => expect(response.status()).toBe(201))
  const files = await listFiles(page, projectId)

  // Another company, with its own account.
  const otherContext = await browser.newContext({ viewport: phone })
  const otherPage = await otherContext.newPage()
  const second = await registerVerifiedAdmin(otherPage)
  const otherCustomer = await createCustomer(otherPage, 'María Gómez')
  const otherProject = await createProject(otherPage, otherCustomer, {
    name: 'Obra de la segunda empresa',
  })
  await otherContext.close()

  // The first account opens a file (a local copy) and asks for its record; the answer will be late.
  await page.goto(`/projects/${projectId}?section=files`)
  const popup = page.waitForEvent('popup')
  await page
    .getByRole('button', { name: `Abrir ${files[0]!.download_name}` })
    .click()
  await (await popup).close()
  const liveAtLogout = await objectUrls(page)
  expect(liveAtLogout.created).toHaveLength(1)
  expect(liveAtLogout.revoked).toEqual([])
  // The desktop shell can log out without leaving the file section first. The URL must still be
  // alive when logout starts, and the same document's tracker must observe its release.
  await page.setViewportSize({ width: 1280, height: 800 })
  await page
    .getByRole('button', { name: `${first.name} · Administrador` })
    .click()
  expect(await objectUrls(page)).toEqual(liveAtLogout)
  await page.getByRole('menuitem', { name: 'Cerrar sesión' }).click()
  await expect(page).toHaveURL(/\/login\?reason=logged_out$/u)
  await expect
    .poll(async () => (await objectUrls(page)).revoked)
    .toEqual(liveAtLogout.created)
  const releasedAtLogout = await objectUrls(page)
  expect(releasedAtLogout.created).toEqual(liveAtLogout.created)
  expect(releasedAtLogout.revoked).toEqual(liveAtLogout.created)
  await login(page, first.email)
  await expect(
    page.getByRole('heading', { level: 1, name: `Hola, ${first.name}` }),
  ).toBeVisible()
  await page.setViewportSize(phone)
  await page.goto('/projects?view=list')
  await expect(
    page.getByRole('link', { name: /Obra de la primera empresa/u }),
  ).toBeVisible()
  let releaseResponse!: () => void
  const heldResponse = new Promise<void>((resolve) => {
    releaseResponse = resolve
  })
  let responseReady!: () => void
  const delayedReady = new Promise<void>((resolve) => {
    responseReady = resolve
  })
  let finishResponse!: () => void
  const delayedFinished = new Promise<void>((resolve) => {
    finishResponse = resolve
  })
  await page.route(`**/api/v1/projects/${projectId}`, async (route) => {
    try {
      const response = await route.fetch()
      responseReady()
      await heldResponse
      // Logout cancels the old request in some browsers. Either way wait until fulfillment has
      // actually settled before inspecting the next account, never just until the handler starts.
      await route.fulfill({ response }).catch(() => undefined)
    } finally {
      finishResponse()
    }
  })
  await page.getByRole('link', { name: /Obra de la primera empresa/u }).click()
  await delayedReady
  // SPA navigation keeps this document and its pending response alive until logout.
  await page
    .getByRole('navigation', { name: 'Navegación principal' })
    .getByRole('link', { name: 'Ajustes' })
    .click()
  await page.getByRole('button', { name: 'Cerrar sesión' }).click()
  await expect(page).toHaveURL(/\/login\?reason=logged_out$/u)
  await login(page, second.email)
  await expect(
    page.getByRole('heading', { level: 1, name: `Hola, ${second.name}` }),
  ).toBeVisible()
  // Wait for the late answer, then look at what the new account sees and what the browser kept.
  releaseResponse()
  await delayedFinished
  await page
    .getByRole('navigation', { name: 'Navegación principal' })
    .getByRole('link', { name: 'Proyectos', exact: true })
    .click()
  await expect(
    page.getByRole('link', { name: /Obra de la segunda empresa/u }),
  ).toBeVisible()
  await expect(page.locator('body')).not.toContainText(
    /primera empresa|Juan Pérez/u,
  )
  expect(await storedText(page)).not.toMatch(/primera empresa|Juan Pérez/u)
  await page.unroute(`**/api/v1/projects/${projectId}`)
  // Back through the SPA history reaches the first record without resetting this document or
  // its query cache. A late old response must not make the first company's record readable.
  await page.goBack()
  await expect(
    page.getByRole('heading', { level: 1, name: `Hola, ${second.name}` }),
  ).toBeVisible()
  await page.goBack()
  await expect(page).toHaveURL(new RegExp(`/projects/${projectId}$`, 'u'))
  await expect(page.getByText('No encontramos este proyecto.')).toBeVisible()
  await expect(page.locator('body')).not.toContainText('primera empresa')

  // Expiry while saving with unsaved changes: leaves at once, no question, and nothing is resent.
  await trackObjectUrls(page)
  const writes: string[] = []
  page.on('request', (request) => {
    if (
      request.method() !== 'GET' &&
      new URL(request.url()).pathname.startsWith('/api/v1/projects')
    )
      writes.push(`${request.method()} ${new URL(request.url()).pathname}`)
  })
  await page.goto(`/projects/${otherProject}/edit`)
  await page.getByLabel(/^Nombre del proyecto/u).fill('Nombre sin guardar')
  await expireSession(context)
  await page.getByRole('button', { name: 'Guardar' }).click()
  await expect(page).toHaveURL(
    new RegExp(
      `/login\\?next=${encodeURIComponent(`/projects/${otherProject}/edit`)}&reason=session_expired$`,
    ),
  )
  await expect(
    page.getByText('Tu sesión se cerró. Ingresá de nuevo para seguir.'),
  ).toBeVisible()
  await expect(page.getByRole('alertdialog')).toHaveCount(0)
  expect(writes).toEqual([`PATCH /api/v1/projects/${otherProject}`])
  await login(page, second.email)
  await expect(
    page.getByRole('heading', { level: 1, name: 'Editar datos' }),
  ).toBeVisible()
  await expect(page.getByLabel(/^Nombre del proyecto/u)).toHaveValue(
    'Obra de la segunda empresa',
  )
  const saved = await page.request.get(`/api/v1/projects/${otherProject}`)
  expect(
    ((await saved.json()) as { project: { name: string } }).project.name,
  ).toBe('Obra de la segunda empresa')
  // T-004-F601 (INV-F15): after the visible remount, observe two seconds for an automatic replay.
  // Mutations have no configured retry/delay: this bounded window covers the remount effects;
  // the APIRequestContext read above only verifies saved data and cannot close this window.
  let replayWindowExpired = false
  try {
    await page.waitForRequest(
      (request) =>
        request.method() !== 'GET' &&
        new URL(request.url()).pathname.startsWith('/api/v1/projects'),
      { timeout: 2_000 },
    )
  } catch (error) {
    if (!(error instanceof errors.TimeoutError)) throw error
    replayWindowExpired = true
  }
  expect(
    replayWindowExpired,
    'no hubo reenvío durante la ventana de observación',
  ).toBe(true)
  expect(writes, 'nada se reenvió después de entrar de nuevo').toEqual([
    `PATCH /api/v1/projects/${otherProject}`,
  ])

  // Expiry while opening a file with another one chosen and not sent: same exit, and the file is not read again.
  const secondFile = await page.request.post(
    `/api/v1/projects/${otherProject}/attachments`,
    {
      multipart: {
        request_id: randomUUID(),
        file: {
          name: 'foto.png',
          mimeType: 'image/png',
          buffer: readFileSync(fixture('small-800x400.png')),
        },
      },
      headers: { Origin: origin },
    },
  )
  expect(secondFile.status(), await secondFile.text()).toBe(201)
  const otherFiles = await listFiles(page, otherProject)
  const reads: string[] = []
  page.on('request', (request) => {
    if (new URL(request.url()).pathname.endsWith('/content'))
      reads.push(request.url())
  })
  await page.goto(`/projects/${otherProject}?section=files`)
  const opened = page.waitForEvent('popup')
  await page
    .getByRole('button', { name: `Abrir ${otherFiles[0]!.download_name}` })
    .click()
  await (await opened).close()
  const liveAtExpiry = await objectUrls(page)
  expect(liveAtExpiry.created).toHaveLength(1)
  expect(liveAtExpiry.revoked).toEqual([])
  await page
    .getByLabel('Elegir archivo')
    .setInputFiles(fixture('small-800x400.png'))
  await expect(
    page.getByRole('button', { name: `Abrir ${otherFiles[0]!.download_name}` }),
  ).toBeVisible()
  expect(await objectUrls(page)).toEqual(liveAtExpiry)
  await expireSession(context)
  await page
    .getByRole('button', { name: `Abrir ${otherFiles[0]!.download_name}` })
    .click()
  await expect(page).toHaveURL(/\/login\?next=.*&reason=session_expired$/u)
  await expect(page.getByRole('alertdialog')).toHaveCount(0)
  expect(reads).toHaveLength(2)
  await expect
    .poll(async () => (await objectUrls(page)).revoked)
    .toEqual(liveAtExpiry.created)
  const released = await objectUrls(page)
  expect(released.created).toEqual(liveAtExpiry.created)
  expect(released.created.length).toBeGreaterThan(0)
  expect(released.revoked).toEqual(released.created)
  await login(page, second.email)
  await expect(
    page.getByRole('heading', {
      level: 1,
      name: /Obra de la segunda empresa/u,
    }),
  ).toBeVisible()
  // The files section has remounted and its list is visible after login. That lifecycle must not
  // reopen the previous content or restore the File that was only chosen locally.
  await expect(
    page.getByRole('button', { name: `Abrir ${otherFiles[0]!.download_name}` }),
  ).toBeVisible()
  expect(
    await page
      .getByLabel('Elegir archivo')
      .evaluate((element: HTMLInputElement) => element.files?.length),
  ).toBe(0)
  // T-004-F601 (INV-F15): content is opened only by an explicit action, with no scheduled retry.
  // Observe two seconds after the visible files remount to catch an automatic read from its effects.
  let contentWindowExpired = false
  try {
    await page.waitForRequest(
      (request) => new URL(request.url()).pathname.endsWith('/content'),
      { timeout: 2_000 },
    )
  } catch (error) {
    if (!(error instanceof errors.TimeoutError)) throw error
    contentWindowExpired = true
  }
  expect(
    contentWindowExpired,
    'no hubo relectura durante la ventana de observación',
  ).toBe(true)
  expect(reads, 'el archivo no se volvió a leer solo').toHaveLength(2)
  expect(first.email).not.toBe(second.email)
})

// A session that the server no longer knows: the cookie is gone, as when it expires.
async function expireSession(context: BrowserContext) {
  await context.clearCookies()
}
