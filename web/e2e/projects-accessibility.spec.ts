import { randomUUID } from 'node:crypto'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import {
  expect,
  test,
  type BrowserContext,
  type Locator,
  type Page,
} from '@playwright/test'
import { expectNoAccessibilityViolations, pressTab } from './support'
import {
  createCustomer,
  createProject,
  inviteOperator,
  listFiles,
  origin,
  registerVerifiedAdmin,
} from './projectsSupport'
import {
  expectInsideViewport,
  expectNoHorizontalScroll,
  expectTargetsAtLeast44,
  expectTargetsSeparated,
} from './touchTargets'

// T-004-F602 (004/NFR-F1/2/7, INV-F9/10/11/12, ui.md §18/19): one company with its data, prepared once, is
// read by an Administrator and an Operator at phone width. This spec spends 1 of the 5 signups of the burst
// per IP and 2 of the 20 invitation requests (one preview and one accept for the Operator). It runs in its
// own CI group, after a server restart. The tests are serial: they share the prepared company.
test.describe.configure({ mode: 'serial' })

const phone = { width: 320, height: 640 }
const fixture = (name: string) =>
  fileURLToPath(new URL(`./fixtures/${name}`, import.meta.url))
const unbroken = (length: number) => 'L'.repeat(length)

interface Seeds {
  customerId: string
  longCustomerId: string
  baseId: string
  longId: string
  // Each paging scenario has its own data, found by its own term in the search box.
  historyId: string
  currencyId: string
  notesId: string
  filesId: string
  // Two projects of files: one to retire from, one with more than a page.
  retireId: string
  // The ids of the projects of the paging scenarios, oldest first.
  pagB: string[]
}

let admin: BrowserContext
let operator: BrowserContext
let seeds: Seeds

async function api(page: Page, path: string, data: unknown, method = 'POST') {
  const response = await page.request.fetch(`/api/v1${path}`, {
    method,
    data,
    headers: { Origin: origin },
  })
  expect(
    response.status(),
    `${method} ${path}: ${await response.text()}`,
  ).toBeLessThan(300)
  return response
}

async function revisionOf(page: Page, projectId: string) {
  const response = await page.request.get(`/api/v1/projects/${projectId}`)
  return ((await response.json()) as { project: { revision: number } }).project
    .revision
}

async function stageIds(page: Page) {
  const response = await page.request.get('/api/v1/stages')
  return (
    (await response.json()) as { items: Array<{ id: string; type: string }> }
  ).items
    .filter((stage) => stage.type === 'open')
    .map((stage) => stage.id)
}

// Moves a project between two open stages as many times as asked: each one is a row of its history.
async function moveBetweenStages(page: Page, projectId: string, times: number) {
  const [first, second] = await stageIds(page)
  const read = await page.request.get(`/api/v1/projects/${projectId}`)
  const current = (
    (await read.json()) as {
      project: { revision: number; stage: { id: string } }
    }
  ).project
  let revision = current.revision
  let target = current.stage.id === first ? second : first
  for (let index = 0; index < times; index += 1) {
    const response = await api(
      page,
      `/projects/${projectId}/stage`,
      { expected_revision: revision, stage_id: target },
      'PUT',
    )
    revision = ((await response.json()) as { project: { revision: number } })
      .project.revision
    target = target === first ? second : first
  }
}

// Switches the currency as many times as asked, with its reason: each one is a row of its history.
async function switchCurrency(page: Page, projectId: string, times: number) {
  const read = await page.request.get(`/api/v1/projects/${projectId}`)
  let { project } = (await read.json()) as {
    project: { revision: number; currency: string }
  }
  for (let index = 0; index < times; index += 1) {
    const response = await api(
      page,
      `/projects/${projectId}`,
      {
        expected_revision: project.revision,
        currency: project.currency === 'ARS' ? 'USD' : 'ARS',
        currency_change_reason: `Corrección ${index}`,
      },
      'PATCH',
    )
    project = ((await response.json()) as { project: typeof project }).project
  }
}

async function addNotes(page: Page, projectId: string, count: number) {
  for (let index = 0; index < count; index += 1)
    await api(page, `/projects/${projectId}/notes`, {
      request_id: randomUUID(),
      body: `Seguimiento ${index}`,
    })
}

async function addFiles(page: Page, projectId: string, count: number) {
  for (let index = 0; index < count; index += 1) {
    const response = await page.request.post(
      `/api/v1/projects/${projectId}/attachments`,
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
    expect(response.status(), await response.text()).toBe(201)
  }
}

test.beforeAll(async ({ browser }, testInfo) => {
  testInfo.setTimeout(420_000)
  admin = await browser.newContext({ viewport: phone })
  const page = await admin.newPage()
  await registerVerifiedAdmin(page)
  const customerId = await createCustomer(page)
  const longCustomerId = await createCustomer(page, unbroken(120))
  // Three terms of search, each with a page and one row more: A is read as it is, B loses its oldest row
  // and C gains a page of newer ones while the first page is open.
  const pagB: string[] = []
  for (const term of ['PagA', 'PagB', 'PagC'])
    for (let index = 0; index < 21; index += 1) {
      const id = await createProject(page, customerId, {
        name: `${term} ${String(index).padStart(2, '0')}`,
      })
      if (term === 'PagB') pagB.push(id)
    }
  // The rest is created last, so it is on the first page of the board.
  const baseId = await createProject(page, customerId, {
    name: 'Cocina integral',
    address: 'Calle Falsa 123',
    description: 'Cocina con isla y alacena.',
  })
  await api(page, `/projects/${baseId}/notes`, {
    request_id: randomUUID(),
    body: 'Se midió el vano.',
  })
  await addFiles(page, baseId, 1)
  const longId = await createProject(page, longCustomerId, {
    name: unbroken(120),
    address: unbroken(300),
    description: unbroken(2000),
  })
  await api(page, `/projects/${longId}/notes`, {
    request_id: randomUUID(),
    body: unbroken(2000),
  })
  const historyId = await createProject(page, customerId, {
    name: 'Historial largo',
  })
  await moveBetweenStages(page, historyId, 21)
  const currencyId = await createProject(page, customerId, {
    name: 'Moneda corregida',
  })
  await switchCurrency(page, currencyId, 21)
  const notesId = await createProject(page, customerId, {
    name: 'Notas largas',
  })
  await addNotes(page, notesId, 21)
  const filesId = await createProject(page, customerId, {
    name: 'Archivos muchos',
  })
  await addFiles(page, filesId, 21)
  const retireId = await createProject(page, customerId, {
    name: 'Archivos para retirar',
  })
  await addFiles(page, retireId, 2)
  seeds = {
    retireId,
    pagB,
    customerId,
    longCustomerId,
    baseId,
    longId,
    historyId,
    currencyId,
    notesId,
    filesId,
  }
  operator = (await inviteOperator(page, browser, 'Operador de obra', phone))
    .context
  await page.close()
})

test.afterAll(async () => {
  await admin?.close()
  await operator?.close()
})

// The structure every screen must have: one main landmark, one level-1 heading, a named navigation.
async function expectStructure(page: Page) {
  await expect(page.getByRole('main')).toHaveCount(1)
  await expect(page.getByRole('heading', { level: 1 })).toHaveCount(1)
  await expect(
    page.getByRole('navigation', { name: 'Navegación principal' }),
  ).toBeVisible()
}

async function scan(page: Page) {
  await expectStructure(page)
  await expectNoAccessibilityViolations(page)
}

// A layer hides the rest of the page from assistive technology: only the scan applies.
const scanLayer = expectNoAccessibilityViolations

const roles = [
  { name: 'Administrador', context: () => admin, costs: true },
  { name: 'Operador', context: () => operator, costs: false },
] as const

for (const role of roles) {
  // T-004-F602 (NFR-F1, ui.md §18): S-24 to S-27, each section of the record and C-17/C-21/C-25 under
  // axe's WCAG 2.2 AA rules (no exceptions: any violation fails), for both permission sets.
  test(`${role.name}: every screen, section and layer of projects passes axe with its landmarks and headings`, async () => {
    test.setTimeout(240_000)
    const page = await role.context().newPage()
    await page.setViewportSize(phone)

    // S-24: board with its column, list, filters open and the customer picker (C-17) with its results.
    await page.goto('/projects')
    await expect(
      page.getByRole('heading', { level: 1, name: 'Proyectos' }),
    ).toBeVisible()
    await expect(
      page.getByRole('link', { name: /Cocina integral/u }),
    ).toBeVisible()
    await scan(page)
    await page.goto('/projects?view=list')
    await expect(
      page.getByRole('link', { name: /Cocina integral/u }),
    ).toBeVisible()
    await scan(page)
    await page.getByRole('button', { name: 'Filtros', exact: true }).click()
    await expect(page.getByRole('combobox', { name: 'Estado' })).toBeVisible()
    await scan(page)
    await page
      .getByRole('group', { name: 'Cliente' })
      .getByRole('button', { name: /Juan Pérez/u })
      .click()
    await expect(page).toHaveURL(/customer_id=/u)
    await scan(page)
    await page
      .getByRole('searchbox', { name: 'Buscar por nombre, número o dirección' })
      .fill('no-existe-este-trabajo')
    await expect(
      page.getByText('No encontramos resultados con estos filtros.'),
    ).toBeVisible()
    await scan(page)

    // S-25 and its validation summary.
    await page.goto('/projects/new')
    await expect(page.getByLabel(/^Nombre del proyecto/u)).toBeFocused()
    await scan(page)
    await page.getByRole('button', { name: 'Guardar' }).click()
    await expect(page.getByRole('alert').first()).toBeVisible()
    await scan(page)

    // S-26: the record with every remote section it offers to this role.
    await page.goto(`/projects/${seeds.baseId}`)
    await expect(
      page.getByRole('heading', { level: 1, name: /Cocina integral/u }),
    ).toBeVisible()
    await scan(page)
    const sections = [
      ['stages', 'Etapas'],
      ['currency', 'Moneda'],
      ['notes', 'Notas'],
      ['files', 'Archivos'],
      ['commercial', 'Comercial'],
      ['schedule', 'Cuotas'],
      ...(role.costs ? ([['costs', 'Costos']] as const) : []),
    ] as const
    for (const [section, title] of sections) {
      await page.goto(`/projects/${seeds.baseId}?section=${section}`)
      await expect(
        page.getByRole('heading', { level: 2, name: title }),
      ).toBeVisible()
      await expect(page.getByText(/cargando/iu)).toHaveCount(0)
      await scan(page)
    }
    // The record of a project with the longest texts.
    await page.goto(`/projects/${seeds.longId}`)
    await expect(
      page.getByRole('heading', { level: 1, name: new RegExp(unbroken(120)) }),
    ).toBeVisible()
    await scan(page)

    // S-27 and the confirmation of a change of currency.
    await page.goto(`/projects/${seeds.baseId}/edit`)
    await expect(
      page.getByRole('heading', { level: 1, name: 'Editar datos' }),
    ).toBeVisible()
    await scan(page)
    await page.getByRole('radio', { name: 'USD' }).check()
    await page
      .getByLabel('Motivo del cambio de moneda')
      .fill('Cobra en dólares')
    await scan(page)
    await page.getByRole('button', { name: 'Guardar' }).click()
    const confirmation = page.getByRole('alertdialog')
    await expect(confirmation).toBeVisible()
    await scanLayer(page)
    await page.keyboard.press('Escape')

    // C-21 (stage) and C-25 (archive) as layers over the record, and the archived record itself.
    await page.goto(`/projects/${seeds.baseId}`)
    await page.getByRole('button', { name: 'Cambiar etapa' }).click()
    await expect(page.getByRole('dialog')).toBeVisible()
    await expect(page.getByRole('radio').first()).toBeVisible()
    await scanLayer(page)
    await page.keyboard.press('Escape')
    await page.getByRole('button', { name: 'Archivar' }).click()
    await expect(page.getByRole('alertdialog')).toBeVisible()
    await scanLayer(page)
    await page.keyboard.press('Escape')
    await page.close()
  })
}

const loadedCount = (page: Page) =>
  page.getByText(/^\d+ cargados( · Hay más)?$/u)

const search = (page: Page) =>
  page.getByRole('searchbox', { name: 'Buscar por nombre, número o dirección' })

// The element with the focus is the given one or inside it.
async function expectFocusWithin(locator: Locator) {
  await expect(locator.locator(':focus')).toHaveCount(1)
}

// The paging announcements are the text of the polite status of the screen: the exact words of §14.1.
const announced = (page: Page, text: string | RegExp) =>
  page.getByRole('status').filter({ hasText: text })

async function listPage(page: Page, term: string) {
  await page.goto('/projects?view=list')
  await search(page).fill(term)
  await search(page).press('Enter')
  await expect(
    page.getByText('20 cargados · Hay más', { exact: true }),
  ).toBeVisible()
}

async function failNextPage(page: Page, pathname: string) {
  const handler = (route: import('@playwright/test').Route) => {
    const url = new URL(route.request().url())
    if (url.pathname === pathname && url.searchParams.get('offset') === '20')
      return route.abort()
    return route.fallback()
  }
  await page.route('**/api/v1/**', handler)
  return () => page.unroute('**/api/v1/**', handler)
}

// T-004-F602 (INV-F9, ui.md §14.1): what "Ver más" does with the focus and with the words, by keyboard.
test('Ver más of the list: a failed page keeps the retry focused and the last rows go to the first new one', async () => {
  test.setTimeout(120_000)
  const page = await admin.newPage()
  await page.setViewportSize(phone)
  await listPage(page, 'PagA')
  const heading = page.getByRole('heading', { level: 2, name: 'Resultados' })
  const unroute = await failNextPage(page, '/api/v1/projects')
  const more = page.getByRole('button', { name: 'Ver más resultados' })
  await more.focus()
  await page.keyboard.press('Enter')
  const retry = page.getByRole('button', { name: 'Reintentar' })
  await expect(
    page.getByText('No pudimos cargar más resultados.'),
  ).toBeVisible()
  await expect(retry).toBeFocused()
  await expect(page.getByRole('alert')).toHaveCount(1)
  await expectNoAccessibilityViolations(page)
  await unroute()
  await page.keyboard.press('Enter')
  await expect(more).toHaveCount(0)
  await expect(page.getByRole('link', { name: /PagA 00/u })).toBeFocused()
  await expect(announced(page, 'Se agregaron 1 resultados.')).toHaveCount(1)
  await expect(heading).not.toBeFocused()
  await page.close()
})

test('Ver más of the list: no new row and none left goes to the heading; no new row with more keeps the button', async () => {
  test.setTimeout(150_000)
  const page = await admin.newPage()
  await page.setViewportSize(phone)

  // B: the oldest row is archived while the first page is open: the next page is empty and the last one.
  await listPage(page, 'PagB')
  await api(
    page,
    `/projects/${seeds.pagB[0]}/archive`,
    { expected_revision: await revisionOf(page, seeds.pagB[0]!) },
    'PUT',
  )
  const more = page.getByRole('button', { name: 'Ver más resultados' })
  await more.focus()
  await page.keyboard.press('Enter')
  await expect(more).toHaveCount(0)
  await expect(
    page.getByRole('heading', { level: 2, name: 'Resultados' }),
  ).toBeFocused()
  await expect(announced(page, 'No hay más resultados.')).toHaveCount(1)

  // C: twenty newer rows arrive: the next page only repeats rows already shown, and there is more.
  await listPage(page, 'PagC')
  const customer = seeds.customerId
  for (let index = 0; index < 20; index += 1)
    await createProject(page, customer, { name: `PagC nueva ${index}` })
  await more.focus()
  await page.keyboard.press('Enter')
  await expect(
    announced(page, 'No se agregaron resultados nuevos.'),
  ).toHaveCount(1)
  await expect(more).toBeFocused()
  await page.close()
})

// A section of the record with its own list: the same words and focus as the list of S-24.
const recordLists = [
  {
    name: 'stage history',
    section: 'stages',
    heading: 'Etapas',
    id: () => seeds.historyId,
    path: (id: string) => `/api/v1/projects/${id}/stage-history`,
    rows: (page: Page) =>
      page.getByRole('region', { name: 'Etapas' }).getByRole('listitem'),
    grow: (page: Page, id: string) => moveBetweenStages(page, id, 20),
  },
  {
    name: 'currency history',
    section: 'currency',
    heading: 'Historial de moneda',
    id: () => seeds.currencyId,
    path: (id: string) => `/api/v1/projects/${id}/currency-history`,
    rows: (page: Page) =>
      page
        .getByRole('region', { name: 'Historial de moneda' })
        .getByRole('listitem'),
    grow: (page: Page, id: string) => switchCurrency(page, id, 20),
  },
  {
    name: 'notes',
    section: 'notes',
    heading: 'Notas',
    id: () => seeds.notesId,
    path: (id: string) => `/api/v1/projects/${id}/notes`,
    rows: (page: Page) =>
      page.getByRole('region', { name: 'Notas' }).getByRole('listitem'),
    grow: (page: Page, id: string) => addNotes(page, id, 20),
  },
] as const

for (const list of recordLists) {
  test(`Ver más of the ${list.name}: a failed page, the last rows and a page of repeated rows`, async () => {
    test.setTimeout(150_000)
    const page = await admin.newPage()
    await page.setViewportSize(phone)
    const open = async () => {
      await page.goto(`/projects/${list.id()}?section=${list.section}`)
      await expect(list.rows(page)).toHaveCount(20)
    }
    const more = page.getByRole('button', { name: 'Ver más resultados' })
    await open()
    // A failed page keeps its retry focused; the retry brings the last rows and the focus goes to the first.
    const unroute = await failNextPage(page, list.path(list.id()))
    await more.focus()
    await page.keyboard.press('Enter')
    await expect(page.getByRole('button', { name: 'Reintentar' })).toBeFocused()
    await expect(page.getByRole('alert')).toHaveCount(1)
    await unroute()
    await page.keyboard.press('Enter')
    await expect(more).toHaveCount(0)
    await expectFocusWithin(list.rows(page).nth(20))
    await expect(
      announced(page, /^Se agregaron \d+ resultados\.$/u),
    ).toHaveCount(1)

    // Newer rows arrive while the first page is open: the next page repeats rows, and there is more.
    await open()
    await list.grow(page, list.id())
    await more.focus()
    await page.keyboard.press('Enter')
    await expect(
      announced(page, 'No se agregaron resultados nuevos.'),
    ).toHaveCount(1)
    await expect(more).toBeFocused()
    await page.close()
  })
}

// T-004-F602 (INV-F9, DD-F22): data already on screen that could not be refreshed. The retry that recovers
// takes its own notice away, and the focus goes to the heading that stays instead of being lost.
const refreshNotices = [
  {
    name: 'record',
    section: 'data',
    heading: { level: 1, name: /Cocina/u },
    path: '',
  },
  {
    name: 'notes',
    section: 'notes',
    heading: { level: 2, name: 'Notas' },
    path: '/notes',
  },
  {
    name: 'files',
    section: 'files',
    heading: { level: 2, name: 'Archivos' },
    path: '/attachments',
  },
] as const

for (const surface of refreshNotices) {
  test(`the retry of the refresh notice of the ${surface.name} hands the focus to its heading`, async () => {
    const page = await admin.newPage()
    await page.setViewportSize(phone)
    await page.clock.install()
    await page.goto(`/projects/${seeds.baseId}?section=${surface.section}`)
    await expect(page.getByRole('heading', surface.heading)).toBeVisible()
    await expect(page.locator('[aria-busy="true"]')).toHaveCount(0)
    const isRead = (url: URL) =>
      url.pathname === `/api/v1/projects/${seeds.baseId}${surface.path}`
    await page.route(isRead, (route) => route.fulfill(problem('internal', 500)))
    // Coming back to the tab after the data got old reads it again.
    await page.clock.fastForward(61_000)
    await page.evaluate(() =>
      window.dispatchEvent(new Event('visibilitychange')),
    )
    const notice = page.getByText('No pudimos actualizar esta información.')
    await expect(notice).toHaveCount(1)
    await scan(page)
    await page.unroute(isRead)
    const retry = page.getByRole('button', { name: 'Reintentar' })
    await retry.focus()
    await page.keyboard.press('Enter')
    await expect(notice).toHaveCount(0)
    await expect(page.getByRole('heading', surface.heading)).toBeFocused()
    await page.close()
  })
}

test('Ver más of the files: a failed page, the last rows and the retirement of the last file', async () => {
  test.setTimeout(150_000)
  const page = await admin.newPage()
  await page.setViewportSize(phone)
  const rows = page
    .getByRole('region', { name: 'Archivos' })
    .getByRole('listitem')
  const more = page.getByRole('button', { name: 'Ver más resultados' })
  const open = async () => {
    await page.goto(`/projects/${seeds.filesId}?section=files`)
    await expect(rows).toHaveCount(20)
  }
  await open()
  const unroute = await failNextPage(
    page,
    `/api/v1/projects/${seeds.filesId}/attachments`,
  )
  await more.focus()
  await page.keyboard.press('Enter')
  await expect(page.getByRole('button', { name: 'Reintentar' })).toBeFocused()
  await unroute()
  await page.keyboard.press('Enter')
  await expect(more).toHaveCount(0)
  await expectFocusWithin(rows.nth(20))

  // The oldest file is retired elsewhere while the first page is open: nothing new, nothing left.
  await open()
  const all = await listFiles(page, seeds.filesId)
  await api(
    page,
    `/projects/${seeds.filesId}/attachments/${all.at(-1)!.id}`,
    undefined,
    'DELETE',
  )
  await more.focus()
  await page.keyboard.press('Enter')
  await expect(more).toHaveCount(0)
  await expect(
    page.getByRole('heading', { level: 2, name: 'Archivos' }),
  ).toBeFocused()
  await expect(announced(page, 'No hay más resultados.')).toHaveCount(1)
  await page.close()
})

test('Ver más of a column of the board: a failed page and the last rows', async () => {
  test.setTimeout(120_000)
  const page = await admin.newPage()
  await page.setViewportSize(phone)
  await page.goto('/projects')
  await search(page).fill('PagA')
  await search(page).press('Enter')
  const column = page.getByRole('heading', { level: 2, name: 'Presupuesto' })
  await expect(column).toBeVisible()
  await expect(page.getByText('20 cargados · Hay más')).toBeVisible()
  const unroute = await failNextPage(page, '/api/v1/projects')
  const more = page.getByRole('button', { name: 'Ver más resultados' })
  await more.focus()
  await page.keyboard.press('Enter')
  await expect(page.getByRole('button', { name: 'Reintentar' })).toBeFocused()
  await unroute()
  await page.keyboard.press('Enter')
  await expect(more).toHaveCount(0)
  await expect(page.getByRole('link', { name: /PagA 00/u })).toBeFocused()
  await expect(
    announced(page, 'Presupuesto: Se agregaron 1 resultados.'),
  ).toHaveCount(1)
  await page.close()
})

// What the person would hear for the element that has the focus: its own name, never its structure.
async function focusedName(page: Page) {
  return page.evaluate(() => {
    const element = document.activeElement as HTMLElement | null
    if (!element || element === document.body) return '(body)'
    const labelled = element.getAttribute('aria-label')
    const label = (element as HTMLInputElement).labels?.[0]?.innerText
    const text = (labelled ?? label ?? element.innerText ?? '').trim()
    return `${element.tagName.toLowerCase()}:${text.replace(/\s+/gu, ' ').slice(0, 40)}`
  })
}

async function tabStops(page: Page, count: number) {
  const stops: string[] = []
  for (let index = 0; index < count; index += 1) {
    await pressTab(page)
    stops.push(await focusedName(page))
  }
  return stops
}

// Presses Tab until the element is the one with the focus (the order is what is under test, so a limit).
async function tabTo(page: Page, target: Locator, limit = 12) {
  for (let index = 0; index < limit; index += 1) {
    await pressTab(page)
    if (await target.evaluate((element) => element === document.activeElement))
      return
  }
  throw new Error('el foco no llegó al elemento con el teclado')
}

// T-004-F602 (NFR-F1, INV-F10, ui.md §18): the order by keyboard of the screens and the way each layer
// gives the focus back, written as the sequence of names a person would go through.
test('the keyboard reaches the list in its reading order and opens and closes the filters', async () => {
  test.setTimeout(120_000)
  const page = await admin.newPage()
  await page.setViewportSize(phone)
  await page.goto('/projects?view=list')
  await search(page).fill('PagA')
  await search(page).press('Enter')
  await expect(
    page.getByText('20 cargados · Hay más', { exact: true }),
  ).toBeVisible()
  await search(page).focus()
  const stops = await tabStops(page, 7)
  expect(stops.slice(0, 4)).toEqual([
    'button:Tablero',
    'button:Lista',
    'button:Filtros',
    'button:Actualizar resultados',
  ])
  expect(stops[4]).toMatch(/^a:P-\d{4} · PagA 20$/u)
  expect(stops[5]).toMatch(/^button:Cambiar etapa de P-\d{4}$/u)
  expect(stops[6]).toMatch(/^a:P-\d{4} · PagA 19$/u)

  // The filters open with Enter, their controls follow the button, and closing leaves the focus on it.
  const filters = page.getByRole('button', { name: 'Filtros', exact: true })
  await filters.focus()
  await page.keyboard.press('Enter')
  await expect(filters).toHaveAttribute('aria-expanded', 'true')
  await expect(filters).toBeFocused()
  // The customer picker comes first (its search, its options, its refresh), then the selects and the checkbox.
  const names = await tabStops(page, 9)
  expect(names[0]).toBe('input:Buscar cliente')
  expect(names.filter((name) => /^(input|select)/u.test(name))).toEqual([
    'input:Buscar cliente',
    'select:Etapa',
    'select:Estado',
    'select:Archivo',
  ])
  expect(names.at(-1)).toMatch(/Solo entregas atrasadas/u)
  await filters.focus()
  await page.keyboard.press('Enter')
  await expect(filters).toHaveAttribute('aria-expanded', 'false')
  await expect(filters).toBeFocused()
  await page.close()
})

test('the stage dialog and the confirmations return the focus to what opened them, with Escape and with Cancelar', async () => {
  test.setTimeout(150_000)
  const page = await admin.newPage()
  await page.setViewportSize(phone)

  // C-21 from a card of the list: trapped while open, back to the card button when it closes.
  await page.goto('/projects?view=list')
  await search(page).fill('PagA')
  await search(page).press('Enter')
  const trigger = page
    .getByRole('button', { name: /^Cambiar etapa de P-/u })
    .first()
  await expect(trigger).toBeVisible()
  // Rows of the previous search answer nothing while the list is read again (BR-F6).
  await expect(
    page.getByText('20 cargados · Hay más', { exact: true }),
  ).toBeVisible()
  await expect(trigger).not.toHaveAttribute('aria-disabled', 'true')
  await trigger.focus()
  await page.keyboard.press('Enter')
  const dialog = page.getByRole('dialog')
  await expect(dialog).toBeVisible()
  const stops: string[] = []
  for (let index = 0; index < 8; index += 1) {
    await pressTab(page)
    stops.push(await focusedName(page))
    expect(
      await page.evaluate(
        () => document.activeElement?.closest('[role="dialog"]') !== null,
      ),
      'el foco queda dentro del diálogo',
    ).toBe(true)
  }
  // Every control of the dialog in its order, and from the last one back to the first.
  expect(stops).toEqual([
    'button:Cancelar',
    'button:Guardar',
    'button:Presupuesto · Abierta (actual)',
    'button:Cancelar',
    'button:Guardar',
    'button:Presupuesto · Abierta (actual)',
    'button:Cancelar',
    'button:Guardar',
  ])
  await page.keyboard.press('Escape')
  await expect(dialog).toHaveCount(0)
  await expect(trigger).toBeFocused()
  await page.keyboard.press('Space')
  await expect(dialog).toBeVisible()
  await tabTo(page, dialog.getByRole('button', { name: 'Cancelar' }))
  await page.keyboard.press('Enter')
  await expect(dialog).toHaveCount(0)
  await expect(trigger).toBeFocused()

  // C-25: the archive confirmation, from the record.
  await page.goto(`/projects/${seeds.baseId}`)
  const archive = page.getByRole('button', { name: 'Archivar' })
  await archive.focus()
  await page.keyboard.press('Enter')
  const confirmation = page.getByRole('alertdialog')
  await expect(confirmation).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(confirmation).toHaveCount(0)
  await expect(archive).toBeFocused()
  await page.keyboard.press('Enter')
  await tabTo(page, confirmation.getByRole('button', { name: 'Cancelar' }))
  await page.keyboard.press('Enter')
  await expect(confirmation).toHaveCount(0)
  await expect(archive).toBeFocused()

  // The retirement of a file: back to its button, then to the next file, then to the heading.
  await page.goto(`/projects/${seeds.retireId}?section=files`)
  const rows = page
    .getByRole('region', { name: 'Archivos' })
    .getByRole('listitem')
  await expect(rows).toHaveCount(2)
  const retire = rows.first().getByRole('button', { name: /^Retirar / })
  await retire.focus()
  await page.keyboard.press('Enter')
  await page.keyboard.press('Escape')
  await expect(page.getByRole('alertdialog')).toHaveCount(0)
  await expect(retire).toBeFocused()
  await page.keyboard.press('Enter')
  await tabTo(
    page,
    page.getByRole('alertdialog').getByRole('button', { name: 'Cancelar' }),
  )
  await page.keyboard.press('Enter')
  await expect(retire).toBeFocused()
  await page.keyboard.press('Enter')
  await tabTo(
    page,
    page.getByRole('alertdialog').getByRole('button', { name: 'Retirar' }),
  )
  await page.keyboard.press('Enter')
  await expect(rows).toHaveCount(1)
  await expectFocusWithin(rows.first())
  const last = rows.first().getByRole('button', { name: /^Retirar / })
  await last.focus()
  await page.keyboard.press('Enter')
  await tabTo(
    page,
    page.getByRole('alertdialog').getByRole('button', { name: 'Retirar' }),
  )
  await page.keyboard.press('Enter')
  await expect(
    page.getByRole('heading', { level: 2, name: 'Archivos' }),
  ).toBeFocused()
  await page.close()
})

test('the customer picker is chosen and changed by keyboard with the focus on the control that replaces the one used', async () => {
  test.setTimeout(90_000)
  const page = await admin.newPage()
  await page.setViewportSize(phone)
  await page.goto('/projects/new')
  const group = page.getByRole('group', { name: 'Cliente' })
  const field = group.getByRole('searchbox', { name: 'Buscar cliente' })
  await field.focus()
  await field.fill('Juan')
  const option = group.getByRole('button', { name: /Juan Pérez/u })
  // While the list is read again its options answer nothing (BR-F6): the person waits for the search.
  await expect(option).toBeVisible()
  await expect(option).not.toHaveAttribute('aria-disabled', 'true')
  await expect(group.getByText('Buscando…', { exact: true })).toHaveCount(0)
  await pressTab(page)
  await expect(option).toBeFocused()
  await page.keyboard.press('Enter')
  const change = group.getByRole('button', { name: 'Cambiar cliente' })
  await expect(change).toBeFocused()
  await page.keyboard.press('Enter')
  await expect(field).toBeFocused()
  await page.close()
})

// T-004-F602 (INV-F9, ui.md §14.3): after a confirmed move, the focus goes to the heading of the column the
// card left; in the list, to the heading of the results; and when no row is left, to a heading that stays.
test('moving a card out of its column or list hands the focus to a heading that stays, never to the body', async () => {
  test.setTimeout(150_000)
  const page = await admin.newPage()
  await page.setViewportSize(phone)
  const [first] = await stageIds(page)
  for (const name of ['Mover A', 'Mover B', 'Mover C'])
    await createProject(page, seeds.customerId, { name })
  const move = async (trigger: Locator) => {
    await expect(trigger).not.toHaveAttribute('aria-disabled', 'true')
    await trigger.focus()
    await page.keyboard.press('Enter')
    const dialog = page.getByRole('dialog')
    await dialog.getByRole('radio', { name: /Aprobado/u }).check()
    await dialog.getByRole('button', { name: 'Guardar' }).focus()
    await page.keyboard.press('Enter')
    await expect(dialog).toHaveCount(0)
  }

  // Board: the column keeps its heading while the card leaves it.
  await page.goto('/projects')
  await search(page).fill('Mover')
  await search(page).press('Enter')
  await expect(page.getByRole('link', { name: /Mover A/u })).toBeVisible()
  const columnHeading = page.getByRole('heading', {
    level: 2,
    name: 'Presupuesto',
  })
  await move(
    page.getByRole('button', { name: /^Cambiar etapa de P-/u }).first(),
  )
  await expect(page.getByText('Cambiaste la etapa a «Aprobado».')).toBeVisible()
  await expect(columnHeading).toBeFocused()

  // List filtered by the stage the cards are leaving: the heading of the results receives the focus.
  await page.goto(`/projects?view=list&stage_id=${first}`)
  await search(page).fill('Mover')
  await search(page).press('Enter')
  await expect(page.getByText('2 cargados', { exact: true })).toBeVisible()
  await move(
    page.getByRole('button', { name: /^Cambiar etapa de P-/u }).first(),
  )
  await expect(page.getByText('1 cargados', { exact: true })).toBeVisible()
  await expect(
    page.getByRole('heading', { level: 2, name: 'Resultados' }),
  ).toBeFocused()

  // The last card of the filtered list leaves: what is left is a heading, still not the body.
  await move(
    page.getByRole('button', { name: /^Cambiar etapa de P-/u }).first(),
  )
  await expect(
    page.getByText('No encontramos resultados con estos filtros.'),
  ).toBeVisible()
  await expect(
    page.getByRole('heading', {
      level: 2,
      name: 'No encontramos resultados con estos filtros.',
    }),
  ).toBeFocused()
  await page.close()
})

// A problem answer as the API gives it, for the failures that cannot be provoked with real data.
function problem(code: string, status: number) {
  return {
    status,
    contentType: 'application/problem+json',
    body: JSON.stringify({
      type: `/problems/${code}`,
      title: 'Error de prueba',
      status,
      code,
    }),
  }
}

// T-004-F602 (NFR-F1, INV-F9, ui.md §13.1, §14, §18): loading, empty, error and refetch of the list, the
// board, the record and its refusals: each alert once, readable, with its action and with the focus never lost.
test('loading, empty, error, refetch, 404 and 403 are readable alerts with their actions and the focus kept', async () => {
  test.setTimeout(240_000)
  const page = await admin.newPage()
  await page.setViewportSize(phone)
  const listRequest = (url: URL) =>
    url.pathname === '/api/v1/projects' && !url.searchParams.has('stage_id')

  // Loading: the skeleton is named and the screen is busy.
  let release: () => void = () => undefined
  const gate = new Promise<void>((resolve) => (release = resolve))
  await page.route(
    (url) => listRequest(url),
    async (route) => {
      await gate
      await route.fallback()
    },
  )
  await page.goto('/projects?view=list')
  const loading = page.getByRole('region', { name: 'Cargando proyectos' })
  await expect(loading).toHaveAttribute('aria-busy', 'true')
  // The pulse of a skeleton never ends, and the scan waits for the animations: with reduced motion (which
  // the stylesheet honours) it ends at once, and that is the state that is scanned.
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await scan(page)
  await page.emulateMedia({ reducedMotion: null })
  release()
  await expect(loadedCount(page)).toBeVisible()
  await page.unrouteAll({ behavior: 'ignoreErrors' })

  // Error of the first read: one alert, its retry works and then the list is there.
  await page.route(
    (url) => listRequest(url),
    (route) => route.fulfill(problem('internal', 500)),
  )
  await page.goto('/projects?view=list')
  await expect(
    page.getByText('No pudimos cargar esta información.'),
  ).toHaveCount(1)
  await expect(page.getByRole('alert')).toHaveCount(1)
  await scan(page)
  await page.unrouteAll({ behavior: 'ignoreErrors' })
  await page.getByRole('button', { name: 'Reintentar' }).click()
  await expect(loadedCount(page)).toBeVisible()

  // Empty list without filters, with its suggested action.
  await page.route(
    (url) => listRequest(url),
    (route) =>
      route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({ items: [], has_more: false }),
      }),
  )
  await page.goto('/projects?view=list')
  await expect(page.getByText('Todavía no hay proyectos.')).toBeVisible()
  await expect(
    page.getByRole('link', { name: 'Nuevo proyecto' }).first(),
  ).toBeVisible()
  await scan(page)
  await page.unrouteAll({ behavior: 'ignoreErrors' })

  // Refetch that fails: the rows stay, the warning is one and "Actualizar resultados" keeps the focus.
  await page.goto('/projects?view=list')
  await expect(loadedCount(page)).toBeVisible()
  await page.route(
    (url) => listRequest(url),
    (route) => route.fulfill(problem('internal', 500)),
  )
  const update = page.getByRole('button', { name: 'Actualizar resultados' })
  await update.focus()
  await page.keyboard.press('Enter')
  await expect(
    page.getByText('No pudimos actualizar esta información.'),
  ).toHaveCount(1)
  await expect(
    page.getByRole('list', { name: 'Resultados' }).getByRole('link').first(),
  ).toBeVisible()
  await expect(update).toBeFocused()
  await scan(page)
  await page.unrouteAll({ behavior: 'ignoreErrors' })

  // Error of one column of the board: the filters and the rest stay, and the retry is the column's own.
  await page.route(
    (url) =>
      url.pathname === '/api/v1/projects' && url.searchParams.has('stage_id'),
    (route) => route.fulfill(problem('internal', 500)),
  )
  await page.goto('/projects')
  await expect(
    page.getByText('No pudimos cargar esta información.'),
  ).toHaveCount(1)
  await expect(search(page)).toBeVisible()
  await scan(page)
  await page.unrouteAll({ behavior: 'ignoreErrors' })

  // 404 of the record: the same "No encontramos" for malformed, foreign and missing, with a way out. Reached
  // by a link that no longer leads anywhere (a navigation of the SPA), the heading takes the focus.
  await page.goto('/projects?view=list')
  await expect(loadedCount(page)).toBeVisible()
  const missing = randomUUID()
  await page.evaluate((id) => {
    window.history.pushState({}, '', `/projects/${id}`)
    window.dispatchEvent(new PopStateEvent('popstate'))
  }, missing)
  const notFound = page.getByRole('heading', {
    level: 1,
    name: 'No encontramos este proyecto.',
  })
  await expect(notFound).toBeFocused()
  await expect(
    page.getByRole('link', { name: 'Volver a proyectos' }),
  ).toBeVisible()
  await scan(page)

  // 403 when archiving: the trigger is withdrawn, the notice takes the focus and says it once.
  await page.route(
    (url) => url.pathname === `/api/v1/projects/${seeds.baseId}/archive`,
    (route) => route.fulfill(problem('forbidden', 403)),
  )
  await page.goto(`/projects/${seeds.baseId}`)
  await page.getByRole('button', { name: 'Archivar' }).click()
  await page
    .getByRole('alertdialog')
    .getByRole('button', { name: 'Archivar' })
    .click()
  await expect(page.getByRole('alert')).toHaveCount(1)
  await expect(page.getByRole('button', { name: 'Archivar' })).toHaveCount(0)
  await expect
    .poll(() =>
      page.evaluate(() => {
        const focused = document.activeElement
        return (
          focused !== null &&
          focused.tagName !== 'BODY' &&
          focused.tagName !== 'MAIN' &&
          (focused.matches('[role="alert"]') ||
            focused.querySelector('[role="alert"]') !== null)
        )
      }),
    )
    .toBe(true)
  await expect(page.getByRole('alert')).toContainText(/permiso/iu)
  await scan(page)
  await page.unrouteAll({ behavior: 'ignoreErrors' })

  // 404 of a file that was retired elsewhere: its row leaves and the notice, not the body, has the focus.
  const lostId = await createProject(page, seeds.customerId, {
    name: 'Archivo perdido',
  })
  await addFiles(page, lostId, 1)
  await page.goto(`/projects/${lostId}?section=files`)
  const rows = page
    .getByRole('region', { name: 'Archivos' })
    .getByRole('listitem')
  await expect(rows).toHaveCount(1)
  const [gone] = await listFiles(page, lostId)
  await api(
    page,
    `/projects/${lostId}/attachments/${gone!.id}`,
    undefined,
    'DELETE',
  )
  await page
    .getByRole('button', { name: `Abrir ${gone!.download_name}` })
    .click()
  await expect(page.getByRole('alert')).toHaveCount(1)
  // The notice is a wrapper that takes the focus and contains the alert: either one counts.
  await expect
    .poll(() =>
      page.evaluate(() => {
        const alert = document.querySelector('[role="alert"]')
        const active = document.activeElement
        return (
          alert !== null &&
          active !== null &&
          active !== document.body &&
          (alert.contains(active) || active.contains(alert))
        )
      }),
    )
    .toBe(true)
  await scan(page)
  await page.close()
})

// Every visible text field is read at 16 px or more, so a phone does not zoom in when it takes the focus.
async function expectFieldsAtLeast16(page: Page) {
  const small = await page.evaluate(() =>
    Array.from(
      document.querySelectorAll<HTMLElement>('input, textarea, select'),
    )
      .filter((field) => field.getBoundingClientRect().width > 0)
      .filter((field) => parseFloat(getComputedStyle(field).fontSize) < 16)
      .map((field) => field.getAttribute('id') ?? field.tagName),
  )
  expect(small, 'campos de texto menores que 16 px').toEqual([])
}

// What the end of the page leaves above the bottom bar: the last thing of the screen is not under it.
async function expectContentAboveBottomNav(page: Page) {
  let previousScrollHeight: number | null = null
  await expect(async () => {
    const { scrollHeight, gap } = await page.evaluate(() => {
      window.scrollTo(0, document.documentElement.scrollHeight)
      const scrollHeight = document.documentElement.scrollHeight
      const nav = document.querySelector(
        'nav[aria-label="Navegación principal"]',
      )
      const main = document.querySelector('main')
      if (!nav || !main) return { scrollHeight, gap: null }
      const navTop = nav.getBoundingClientRect().top
      const bottoms = Array.from(main.querySelectorAll<HTMLElement>('*'))
        .map((element) => element.getBoundingClientRect())
        .filter((box) => box.width > 0 && box.height > 0)
        .map((box) => box.bottom)
      return { scrollHeight, gap: navTop - Math.max(...bottoms) }
    })
    const stable = scrollHeight === previousScrollHeight
    previousScrollHeight = scrollHeight
    expect(stable, 'la altura del documento se estabiliza').toBe(true)
    expect(
      gap,
      'el contenido termina por encima de la barra inferior',
    ).not.toBeNull()
    expect(gap!).toBeGreaterThanOrEqual(0)
  }).toPass({ timeout: 5_000 })
}

const reflowScreens = () => [
  '/projects',
  '/projects?view=list',
  '/projects/new',
  `/projects/${seeds.longId}`,
  `/projects/${seeds.longId}?section=notes`,
  `/projects/${seeds.longId}?section=files`,
  `/projects/${seeds.longId}/edit`,
]

// T-004-F602 (NFR-F2, INV-F11, ui.md §18/§19): the longest name, address, note and customer at 320 px and at
// the height of 400 % zoom, without horizontal scroll, with targets of 44 px and 8 px apart and fields of 16 px.
test('the longest texts reflow at 320 px and at 400 % zoom, with targets of 44 px, fields of 16 px and room above the bottom bar', async () => {
  test.setTimeout(240_000)
  const page = await admin.newPage()
  for (const size of [phone, { width: 320, height: 256 }]) {
    await page.setViewportSize(size)
    for (const path of reflowScreens()) {
      await page.goto(path)
      await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
      await expect(page.getByText(/^cargando/iu)).toHaveCount(0)
      if (path.startsWith('/projects?view=list') || path === '/projects') {
        await search(page).fill('LLLLLLLLLL')
        await search(page).press('Enter')
        await expect(
          page.getByRole('link', { name: new RegExp(unbroken(120)) }),
        ).toBeVisible()
        // The rows of the previous search are measured no more: wait for the search to settle.
        await expect(
          page.getByText('1 cargados', { exact: true }),
        ).toBeVisible()
      } else if (path === '/projects/new') {
        await expect(page.getByText(/^Comienza en «/u)).toBeVisible()
      } else if (path.endsWith('?section=notes')) {
        await expect(
          page.getByText(unbroken(2000), { exact: true }),
        ).toBeVisible()
      } else if (path.endsWith('?section=files')) {
        await expect(
          page.getByText('Todavía no hay archivos.', { exact: true }),
        ).toBeVisible()
      }
      await expect(
        page.getByRole('region', { name: /^Cargando/iu }),
      ).toHaveCount(0)
      await expectNoHorizontalScroll(page, 320)
      await expectTargetsAtLeast44(page.getByRole('main'))
      await expectTargetsSeparated(page.getByRole('main'))
      await expectFieldsAtLeast16(page)
      await expectContentAboveBottomNav(page)
    }
    // The layers over the record of the longest project fit the screen and do not overflow sideways.
    await page.goto(`/projects/${seeds.longId}`)
    await page.getByRole('button', { name: 'Cambiar etapa' }).click()
    const stageDialog = page.getByRole('dialog')
    await expectInsideViewport(stageDialog)
    await expect(stageDialog.getByRole('radio').first()).toBeVisible()
    await expect(
      stageDialog.getByRole('button', { name: 'Cancelar' }),
    ).toBeVisible()
    await expect(
      stageDialog.getByRole('button', { name: 'Guardar' }),
    ).toBeVisible()
    await expectTargetsAtLeast44(stageDialog)
    await expectTargetsSeparated(stageDialog)
    await page.keyboard.press('Escape')
    await page.getByRole('button', { name: 'Archivar' }).click()
    const archiveDialog = page.getByRole('alertdialog')
    await expectInsideViewport(archiveDialog)
    await expect(
      archiveDialog.getByRole('button', { name: 'Cancelar' }),
    ).toBeVisible()
    await expect(
      archiveDialog.getByRole('button', { name: 'Archivar', exact: true }),
    ).toBeVisible()
    await expectTargetsAtLeast44(archiveDialog)
    await expectTargetsSeparated(archiveDialog)
    await page.keyboard.press('Escape')
  }
  await page.close()
})

// T-004-F602 (INV-F11, ui.md §3.1, ADR-030): with Obra, Comitente and Cotización and a plural that fills the
// bottom bar, no word of the default names remains on the screens and nothing overflows at 320 px.
test('with another terminology of both genders the screens show only the configured names and still fit at 320 px', async () => {
  test.setTimeout(240_000)
  const page = await admin.newPage()
  await page.setViewportSize(phone)
  const saved = await page.request.put('/api/v1/settings/labels', {
    data: {
      project: {
        singular: 'Obra',
        plural: 'Obras de remodelación integral',
        gender: 'feminine',
      },
      customer: {
        singular: 'Comitente',
        plural: 'Comitentes de remodelación',
        gender: 'masculine',
      },
      quote: {
        singular: 'Cotización',
        plural: 'Cotizaciones',
        gender: 'feminine',
      },
    },
    headers: { Origin: origin },
  })
  expect(saved.status(), await saved.text()).toBe(200)
  // The names of the default terminology, as a person would read them (the stage names are data).
  const leftover = /\b(proyectos?|clientes?)\b/iu
  const screens: Array<[string, () => Promise<void>]> = [
    ['/projects', async () => undefined],
    ['/projects?view=list', async () => undefined],
    ['/projects?view=list&archived=only', async () => undefined],
    ['/projects/new', async () => undefined],
    [`/projects/${seeds.baseId}`, async () => undefined],
    [`/projects/${seeds.baseId}/edit`, async () => undefined],
  ]
  for (const [path, prepare] of screens) {
    await page.goto(path)
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
    await expect(page.getByText(/^cargando/iu)).toHaveCount(0)
    await prepare()
    const snapshot = await page.locator('body').ariaSnapshot()
    expect(
      snapshot.match(leftover)?.[0] ?? null,
      `un nombre por defecto quedó en ${path}`,
    ).toBeNull()
    await expectNoHorizontalScroll(page, 320)
    await expectTargetsAtLeast44(page.getByRole('main'))
    await scan(page)
  }
  await page.goto('/projects?view=list')
  await expect(loadedCount(page)).toBeVisible()
  await expect(page.getByRole('region', { name: /^Cargando/iu })).toHaveCount(0)
  await expect(
    page.getByRole('heading', {
      level: 1,
      name: 'Obras de remodelación integral',
    }),
  ).toBeVisible()
  await expect(
    page.getByText('Para buscar por comitente, usá el filtro de comitente.'),
  ).toBeVisible()
  await expect(page.getByRole('link', { name: '+ Nueva obra' })).toBeVisible()
  await expect(
    page
      .getByRole('navigation', { name: 'Navegación principal' })
      .getByRole('link', {
        name: 'Obras de remodelación integral',
      }),
  ).toBeVisible()
  // The longest names in the bottom bar and in the title are measured at the narrowest width.
  await page.setViewportSize({ width: 320, height: 640 })
  await expectNoHorizontalScroll(page, 320)
  await expectContentAboveBottomNav(page)
  await expectTargetsAtLeast44(
    page.getByRole('navigation', { name: 'Navegación principal' }),
  )
  await page.close()
})

// Presses Tab through the screen and reports every stop that the bottom bar (or the top of the page) covers:
// a focus ring that cannot be seen is a failure of 2.4.11, however the page scrolls.
async function obscuredFocusStops(page: Page, stops: number) {
  const hidden: string[] = []
  const seen = new Set<string>()
  for (let index = 0; index < stops; index += 1) {
    await pressTab(page)
    const report = await page.evaluate(async () => {
      const element = document.activeElement as HTMLElement | null
      if (!element || element === document.body) return null
      // The skip link of the shell slides in from above the page by design (001), and is not a stop of 004.
      if (element.getAttribute('href') === '#main') return null
      const nav = document.querySelector(
        'nav[aria-label="Navegación principal"]',
      )
      const insideNav = nav?.contains(element) ?? false
      const label = (
        element.getAttribute('aria-label') ||
        element.innerText ||
        element.id
      )
        .trim()
        .slice(0, 40)
      const measure = () => {
        const box = element.getBoundingClientRect()
        const navTop = nav ? nav.getBoundingClientRect().top : Infinity
        const covered =
          box.width > 0 &&
          !insideNav &&
          (box.bottom > navTop + 0.5 ||
            box.top < -0.5 ||
            box.bottom > innerHeight + 0.5)
        return { box, navTop, covered }
      }
      // WebKit brings a text field into view some frames after it takes the focus: what counts is where
      // it ends, so a field that stays covered is still reported.
      let { box, navTop, covered } = measure()
      const limit = performance.now() + 1000
      while (covered && performance.now() < limit) {
        await new Promise(requestAnimationFrame)
        ;({ box, navTop, covered } = measure())
      }
      return {
        name: `${element.tagName.toLowerCase()}:${label}`,
        covered,
        where: `top=${Math.round(box.top)} bottom=${Math.round(box.bottom)} navTop=${Math.round(navTop)} inner=${innerHeight} scrollY=${Math.round(scrollY)}`,
      }
    })
    if (!report) continue
    seen.add(report.name)
    if (report.covered) hidden.push(`${report.name} (${report.where})`)
  }
  // A walk that stayed on the same few stops proves nothing.
  expect(seen.size, 'paradas distintas recorridas').toBeGreaterThanOrEqual(12)
  return hidden
}

// T-004-F602 (NFR-F7, DD-F23): the caret is already visible before Tab, but the whole field is required.
test('keyboard focus reveals the whole notes field when only its first line fits above the bottom bar', async () => {
  const page = await admin.newPage()
  await page.setViewportSize(phone)
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.goto(`/projects/${seeds.notesId}?section=notes`)
  const notes = page.getByRole('region', { name: 'Notas' })
  await expect(notes.getByRole('listitem')).toHaveCount(20)
  const field = notes.getByRole('textbox', { name: 'Nota', exact: true })
  const previous = page.getByRole('link', { name: 'Costos', exact: true })
  await previous.evaluate((element) => element.focus({ preventScroll: true }))
  await expect(previous).toBeFocused()

  // Use the actual font, padding and navigation height, not the position produced by another Tab walk.
  const before = await field.evaluate((element) => {
    const nav = document.querySelector(
      'nav[aria-label="Navegación principal"]',
    )!
    const navTop = nav.getBoundingClientRect().top
    const style = getComputedStyle(element)
    const firstLine =
      parseFloat(style.borderTopWidth) +
      parseFloat(style.paddingTop) +
      parseFloat(style.lineHeight)
    const top = navTop - firstLine - 4
    window.scrollTo(0, scrollY + element.getBoundingClientRect().top - top)
    const box = element.getBoundingClientRect()
    return {
      top: box.top,
      bottom: box.bottom,
      firstLineBottom: box.top + firstLine,
      navTop,
    }
  })
  expect(
    before.top,
    'the first line starts inside the viewport',
  ).toBeGreaterThanOrEqual(0)
  expect(
    before.firstLineBottom,
    'the caret line is already above the bar',
  ).toBeLessThan(before.navTop)
  expect(
    before.bottom,
    'the bottom of the field starts under the bar',
  ).toBeGreaterThan(before.navTop)
  const previousBox = await previous.boundingBox()
  expect(previousBox).not.toBeNull()
  expect(previousBox!.y).toBeGreaterThanOrEqual(0)
  expect(previousBox!.y + previousBox!.height).toBeLessThanOrEqual(
    before.navTop,
  )

  await pressTab(page)
  await expect(field).toBeFocused()
  const after = await field.evaluate((element) => {
    const box = element.getBoundingClientRect()
    const navTop = document
      .querySelector('nav[aria-label="Navegación principal"]')!
      .getBoundingClientRect().top
    return { top: box.top, bottom: box.bottom, navTop }
  })
  expect(after.top).toBeGreaterThanOrEqual(0)
  expect(after.bottom).toBeLessThanOrEqual(after.navTop + 0.5)
  await page.close()
})

// T-004-F602 (NFR-F7, ui.md §18/§19): with reduced motion nothing animates; a long screen walked by keyboard never
// leaves the focus under the bottom bar, at 320 px high as at 640; and a tall layer scrolls with its focus visible.
test('with reduced motion nothing runs, and the keyboard never loses the focus under the bottom bar or in a tall dialog', async () => {
  test.setTimeout(240_000)
  const page = await admin.newPage()
  await page.emulateMedia({ reducedMotion: 'reduce' })
  for (const size of [phone, { width: 320, height: 256 }]) {
    await page.setViewportSize(size)

    // The record is long: walk all of it. The notes are 20 rows plus a form.
    await page.goto(`/projects/${seeds.notesId}?section=notes`)
    await expect(
      page.getByRole('region', { name: 'Notas' }).getByRole('listitem'),
    ).toHaveCount(20)
    await page.locator('#main').focus()
    expect(
      await obscuredFocusStops(page, 40),
      `foco tapado en ${size.height} px de alto`,
    ).toEqual([])

    // The list with its cards.
    await page.goto('/projects?view=list')
    await expect(loadedCount(page)).toBeVisible()
    await page.locator('#main').focus()
    expect(
      await obscuredFocusStops(page, 40),
      `foco tapado en la lista a ${size.height} px de alto`,
    ).toEqual([])

    // A long form of text fields, which WebKit brings into view by their caret and not by their box.
    await page.goto('/settings/company')
    await expect(page.getByLabel('Dirección', { exact: true })).toBeVisible()
    await page.locator('#main').focus()
    expect(
      await obscuredFocusStops(page, 24),
      `foco tapado en la empresa a ${size.height} px de alto`,
    ).toEqual([])
  }

  // A tall layer at 256 px: inside the screen, scrollable, every control reachable and visible by Tab.
  await page.goto(`/projects/${seeds.baseId}`)
  await page.getByRole('button', { name: 'Cambiar etapa' }).click()
  const dialog = page.getByRole('dialog')
  await expectInsideViewport(dialog)
  // Reduced motion: the layer shows at once and no animation is left running.
  expect(
    await page.evaluate(
      () =>
        document
          .getAnimations()
          .filter(
            (animation) =>
              animation.playState === 'running' &&
              Number(animation.effect?.getComputedTiming().duration ?? 0) > 1,
          ).length,
    ),
  ).toBe(0)
  const reached: string[] = []
  for (let index = 0; index < 10; index += 1) {
    await pressTab(page)
    const state = await page.evaluate(() => {
      const element = document.activeElement as HTMLElement | null
      const layer = document.querySelector('[role="dialog"]')
      if (!element || !layer?.contains(element)) return null
      const box = element.getBoundingClientRect()
      const center = document.elementFromPoint(
        box.left + box.width / 2,
        box.top + box.height / 2,
      )
      return {
        name: (element.getAttribute('aria-label') ?? element.innerText)
          .trim()
          .slice(0, 30),
        visible: box.top >= -0.5 && box.bottom <= innerHeight + 0.5,
        notCovered: center !== null && element.contains(center),
      }
    })
    expect(state, 'el foco sigue dentro del diálogo').not.toBeNull()
    expect(state!.visible, `"${state!.name}" visible en el diálogo alto`).toBe(
      true,
    )
    expect(state!.notCovered, `"${state!.name}" no tapado`).toBe(true)
    reached.push(state!.name)
  }
  expect(reached.join('|')).toContain('Cancelar')
  expect(reached.join('|')).toContain('Guardar')
  // Nothing waits for an animation to end: Escape closes it at once.
  await page.keyboard.press('Escape')
  await expect(dialog).toHaveCount(0)
  await page.close()
})
