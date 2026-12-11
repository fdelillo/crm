import { randomUUID } from 'node:crypto'
import { readFileSync, statSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { expect, test, type Page } from '@playwright/test'
import { extractEmailLink, waitForEmail } from './support'
import {
  expectNoHorizontalScroll,
  expectTargetsAtLeast44,
} from './touchTargets'

const origin = process.env.E2E_BASE_URL ?? 'https://localhost:8443'
const password = 'Fictional project e2e password 123!'

async function registerVerifiedAdmin(page: Page) {
  const email = `project-admin-${randomUUID()}@example.test`
  const name = 'Administradora de obras'
  await page.goto('/signup')
  await page.getByLabel('Tu nombre').fill(name)
  await page.getByLabel('Email').fill(email)
  await page.getByLabel('Contraseña').fill(password)
  await page.getByLabel('Nombre de la empresa').fill(`Empresa ${randomUUID()}`)
  await page.getByRole('radio', { name: 'Genérico' }).check()
  await page.getByRole('button', { name: 'Crear cuenta' }).click()
  await expect(
    page.getByRole('heading', { level: 1, name: `Hola, ${name}` }),
  ).toBeVisible()
  const verification = await page.context().newPage()
  await verification.goto(
    extractEmailLink(await waitForEmail('Verificá tu email', email)).toString(),
  )
  await verification.getByRole('button', { name: 'Confirmar mi email' }).click()
  await expect(
    verification.getByText('¡Listo! Tu email quedó confirmado.'),
  ).toBeVisible()
  await verification.close()
}

// T-004-F103 (004/SC-001, NFR-F3, NFR-F4): create a project from the phone against the real binary.
// Written together with the frontend and NOT run against the real backend yet: it needs the 004 API
// deployed in the E2E stack.
test('create a project, open its record and find it in the list at 320 px', async ({
  page,
}) => {
  test.setTimeout(180_000)
  await page.setViewportSize({ width: 320, height: 640 })
  await registerVerifiedAdmin(page)

  const customer = await page.request.post('/api/v1/parties', {
    data: {
      name: 'Juan Pérez',
      kind: 'person',
      phones: [{ number: '11 4567-8901', label: 'Celular' }],
      roles: ['customer'],
    },
    headers: { Origin: origin },
  })
  expect(customer.status(), await customer.text()).toBe(201)

  const nav = page.getByRole('navigation').first()
  await page.getByRole('link', { name: 'Proyectos', exact: true }).click()
  await expect(
    page.getByRole('heading', { level: 1, name: 'Proyectos' }),
  ).toBeVisible()
  await expect(nav).toBeVisible()
  await expectNoHorizontalScroll(page, 320)
  await expectTargetsAtLeast44(page.getByRole('main'))

  const posts: string[] = []
  page.on('request', (request) => {
    if (
      request.method() === 'POST' &&
      new URL(request.url()).pathname === '/api/v1/projects'
    )
      posts.push(request.url())
  })
  await page.getByRole('link', { name: '+ Nuevo proyecto' }).click()
  await expect(page.getByLabel('Nombre del proyecto')).toBeFocused()
  await page.getByLabel('Nombre del proyecto').fill('Cocina integral')
  await page
    .getByRole('group', { name: 'Cliente' })
    .getByRole('button', { name: /Juan Pérez/u })
    .click()
  await expectNoHorizontalScroll(page, 320)
  await page.getByRole('button', { name: 'Guardar' }).click()
  await expect(
    page.getByRole('heading', { level: 1, name: /Cocina integral/u }),
  ).toBeVisible()
  expect(posts).toHaveLength(1)

  await page.getByRole('link', { name: '← Proyectos' }).click()
  await expect(
    page.getByRole('link', { name: /Cocina integral/u }),
  ).toBeVisible()
})

// T-004-F201..F203 (004/SC-002, SC-003, NFR-F3): board, stage change, edit with a currency reason and
// histories, from the phone. Written with the frontend and NOT run against the real backend yet: it
// needs the phase 2 API of 004 deployed in the E2E stack.
test('move a project between stages, correct its currency and read both histories at 320 px', async ({
  page,
}) => {
  test.setTimeout(180_000)
  await page.setViewportSize({ width: 320, height: 640 })
  await registerVerifiedAdmin(page)
  const customer = await page.request.post('/api/v1/parties', {
    data: {
      name: 'Juan Pérez',
      kind: 'person',
      phones: [{ number: '11 4567-8901', label: 'Celular' }],
      roles: ['customer'],
    },
    headers: { Origin: origin },
  })
  expect(customer.status(), await customer.text()).toBe(201)
  const customerId = ((await customer.json()) as { id: string }).id
  const created = await page.request.post('/api/v1/projects', {
    data: {
      request_id: randomUUID(),
      name: 'Cocina integral',
      customer_id: customerId,
      currency: 'ARS',
    },
    headers: { Origin: origin },
  })
  expect(created.status(), await created.text()).toBe(201)

  await page.goto('/projects')
  await expect(
    page.getByRole('link', { name: /Cocina integral/u }),
  ).toBeVisible()
  await expectNoHorizontalScroll(page, 320)
  await expectTargetsAtLeast44(page.getByRole('main'))
  await page.getByRole('button', { name: /^Cambiar etapa de P-/u }).click()
  const dialog = page.getByRole('dialog')
  await dialog.getByRole('radio', { name: /Aprobado/u }).check()
  await dialog.getByRole('button', { name: 'Guardar' }).click()
  await expect(page.getByText('Cambiaste la etapa a «Aprobado».')).toBeVisible()

  // On a phone the board shows one stage: the project now lives in the next one.
  await page.getByLabel('Etapa del tablero').selectOption({ label: 'Aprobado' })
  await page.getByRole('link', { name: /Cocina integral/u }).click()
  await page.getByRole('link', { name: 'Editar' }).click()
  await page.getByRole('radio', { name: 'USD' }).check()
  await page.getByLabel('Motivo del cambio de moneda').fill('Cobra en dólares')
  await page.getByRole('button', { name: 'Guardar' }).click()
  await page.getByRole('button', { name: 'Cambiar moneda y guardar' }).click()
  await expect(
    page.getByRole('heading', { level: 1, name: /Cocina integral/u }),
  ).toBeVisible()
  await page.getByRole('link', { name: 'Moneda' }).click()
  await expect(page.getByText('De ARS a USD')).toBeVisible()
  await page.getByRole('link', { name: 'Etapas' }).click()
  await expect(page.getByText('De Presupuesto a Aprobado')).toBeVisible()
  await expectNoHorizontalScroll(page, 320)
})

// T-004-F301 (004/US-6.1, FR-006, P-5): the log of a project from the phone: a note on an open and on a
// closed project, read by the operator with its author, and the "Ver más" of a long log.
test('add notes to an open and a closed project, read them as the operator and page the log at 320 px', async ({
  browser,
  page,
}) => {
  test.setTimeout(240_000)
  await page.setViewportSize({ width: 320, height: 640 })
  await registerVerifiedAdmin(page)
  const customer = await page.request.post('/api/v1/parties', {
    data: {
      name: 'Juan Pérez',
      kind: 'person',
      phones: [{ number: '11 4567-8901', label: 'Celular' }],
      roles: ['customer'],
    },
    headers: { Origin: origin },
  })
  expect(customer.status(), await customer.text()).toBe(201)
  const customerId = ((await customer.json()) as { id: string }).id
  const created = await page.request.post('/api/v1/projects', {
    data: {
      request_id: randomUUID(),
      name: 'Cocina integral',
      customer_id: customerId,
      currency: 'ARS',
    },
    headers: { Origin: origin },
  })
  expect(created.status(), await created.text()).toBe(201)
  const projectId = ((await created.json()) as { project: { id: string } })
    .project.id

  const notePosts: string[] = []
  page.on('request', (request) => {
    if (
      request.method() === 'POST' &&
      new URL(request.url()).pathname.endsWith('/notes')
    )
      notePosts.push(request.url())
  })
  await page.goto(`/projects/${projectId}`)
  await page.getByRole('link', { name: 'Notas' }).click()
  await expect(
    page.getByRole('heading', { level: 2, name: 'Notas' }),
  ).toBeFocused()
  await expect(page.getByText('Todavía no hay notas.')).toBeVisible()
  const field = page.getByRole('textbox', { name: 'Nota' })
  // A long word without spaces must wrap, never widen the page.
  const longWord = 'Medición'.repeat(30)
  await field.fill(`Se midió el vano.\n  ${longWord}`)
  await page.getByRole('button', { name: 'Agregar nota' }).click()
  await expect(page.getByText('Agregaste la nota.')).toBeVisible()
  await expect(field).toBeFocused()
  await expect(field).toHaveValue('')
  const log = page.getByRole('region', { name: 'Notas' }).getByRole('listitem')
  await expect(log).toHaveCount(1)
  await expect(log.first()).toContainText('Se midió el vano.')
  await expect(log.first()).toContainText('Administradora de obras')
  expect(notePosts).toHaveLength(1)
  await expectNoHorizontalScroll(page, 320)
  await expectTargetsAtLeast44(page.getByRole('main'))

  // A closed project still takes notes. The record read after the note carries the revision it left.
  const current = await page.request.get(`/api/v1/projects/${projectId}`)
  const { project } = (await current.json()) as {
    project: { revision: number }
  }
  const stages = await page.request.get('/api/v1/stages')
  const closing = (
    (await stages.json()) as { items: Array<{ id: string; type: string }> }
  ).items.find((stage) => stage.type === 'won')
  expect(closing).toBeDefined()
  const moved = await page.request.put(`/api/v1/projects/${projectId}/stage`, {
    data: { expected_revision: project.revision, stage_id: closing!.id },
    headers: { Origin: origin },
  })
  expect(moved.status(), await moved.text()).toBe(200)
  await page.reload()
  await expect(
    page.getByRole('heading', { level: 2, name: 'Notas' }),
  ).toBeVisible()
  await field.fill('Entrega firmada.')
  await page.getByRole('button', { name: 'Agregar nota' }).click()
  await expect(log).toHaveCount(2)
  await expect(log.first()).toContainText('Entrega firmada.')

  const operatorEmail = `project-operator-${randomUUID()}@example.test`
  const invite = await page.request.post('/api/v1/users/invitations', {
    data: { email: operatorEmail, role: 'operator' },
    headers: { Origin: origin },
  })
  expect(invite.status(), await invite.text()).toBe(201)
  const operator = await browser.newPage({
    viewport: { width: 320, height: 640 },
  })
  await operator.goto(
    extractEmailLink(
      await waitForEmail('Invitación a tu empresa', operatorEmail),
    ).toString(),
  )
  await operator.getByLabel('Tu nombre').fill('Operador de obras')
  await operator.getByLabel('Contraseña').fill(password)
  await operator.getByRole('button', { name: 'Aceptar invitación' }).click()
  await expect(
    operator.getByRole('heading', {
      level: 1,
      name: 'Hola, Operador de obras',
    }),
  ).toBeVisible()
  await operator.getByRole('link', { name: 'Proyectos', exact: true }).click()
  // On a phone the board shows one stage: the closed project lives in Finalizado.
  await operator
    .getByLabel('Etapa del tablero')
    .selectOption({ label: 'Finalizado' })
  await operator.getByRole('link', { name: /Cocina integral/u }).click()
  await operator.getByRole('link', { name: 'Notas' }).click()
  const operatorLog = operator
    .getByRole('region', { name: 'Notas' })
    .getByRole('listitem')
  await expect(operatorLog).toHaveCount(2)
  await expect(operatorLog.nth(1)).toContainText('Administradora de obras')
  await operator
    .getByRole('textbox', { name: 'Nota' })
    .fill('Pasé a ver la obra.')
  await operator.getByRole('button', { name: 'Agregar nota' }).click()
  await expect(operatorLog).toHaveCount(3)
  await expect(operatorLog.first()).toContainText('Operador de obras')
  await operator.close()

  // Back to the record from the list, with a log longer than one page.
  for (let index = 1; index <= 20; index++) {
    const note = await page.request.post(
      `/api/v1/projects/${projectId}/notes`,
      {
        data: { request_id: randomUUID(), body: `Seguimiento ${index}` },
        headers: { Origin: origin },
      },
    )
    expect(note.status(), await note.text()).toBe(201)
  }
  // A fresh load: the log this page read a moment ago may still be within its 30 s of freshness.
  await page.goto('/projects')
  await page
    .getByLabel('Etapa del tablero')
    .selectOption({ label: 'Finalizado' })
  await page.getByRole('link', { name: /Cocina integral/u }).click()
  await page.getByRole('link', { name: 'Notas' }).click()
  await expect(log).toHaveCount(20)
  await expect(log.first()).toContainText('Seguimiento 20')
  await page.getByRole('button', { name: 'Ver más resultados' }).click()
  await expect(log).toHaveCount(23)
  await expect(log.last()).toContainText('Se midió el vano.')
  await expect(
    page.getByRole('button', { name: /Editar|Borrar/u }),
  ).toHaveCount(0)
  await expectNoHorizontalScroll(page, 320)

  // An archived project keeps its log for reading and offers nothing to write.
  const latest = await page.request.get(`/api/v1/projects/${projectId}`)
  const archivedRevision = (
    (await latest.json()) as { project: { revision: number } }
  ).project.revision
  const archived = await page.request.put(
    `/api/v1/projects/${projectId}/archive`,
    {
      data: { expected_revision: archivedRevision },
      headers: { Origin: origin },
    },
  )
  expect(archived.status(), await archived.text()).toBe(200)
  await page.reload()
  await expect(
    page.getByText(
      'Archivado: solo consulta. Para agregar o editar, restauralo.',
    ),
  ).toBeVisible()
  await expect(log).toHaveCount(20)
  await expect(page.getByRole('textbox', { name: 'Nota' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Agregar nota' })).toHaveCount(
    0,
  )
})

interface AttachmentRow {
  id: string
  content_type: string
  download_name: string
  can_remove: boolean
}

async function listFiles(page: Page, projectId: string) {
  const response = await page.request.get(
    `/api/v1/projects/${projectId}/attachments`,
  )
  expect(response.status()).toBe(200)
  return ((await response.json()) as { items: AttachmentRow[] }).items
}

// T-004-F401/F402 (004/US-6.2 to US-6.6, SC-004, NFR-F11, INV-F14, ADR-036): private originals against
// the real binary and its S3: upload from the picker at 320 px, the exact limit and one byte more, open
// and download with the session, ETag/304, another operator that cannot retire and another company that
// cannot read, and the retirement by its author with the administrative view of the retired files.
test('upload, open, download and retire the private files of a project at 320 px', async ({
  page,
  browser,
}) => {
  test.setTimeout(300_000)
  await page.setViewportSize({ width: 320, height: 640 })
  await registerVerifiedAdmin(page)
  const customer = await page.request.post('/api/v1/parties', {
    data: {
      name: 'Juan Pérez',
      kind: 'person',
      phones: [{ number: '11 4567-8901', label: 'Celular' }],
      roles: ['customer'],
    },
    headers: { Origin: origin },
  })
  expect(customer.status(), await customer.text()).toBe(201)
  const customerId = ((await customer.json()) as { id: string }).id
  const created = await page.request.post('/api/v1/projects', {
    data: {
      request_id: randomUUID(),
      name: 'Cocina integral',
      customer_id: customerId,
      currency: 'ARS',
    },
    headers: { Origin: origin },
  })
  expect(created.status(), await created.text()).toBe(201)
  const projectId = ((await created.json()) as { project: { id: string } })
    .project.id
  const contentUrl = (id: string) =>
    `/api/v1/projects/${projectId}/attachments/${id}/content`

  await page.goto(`/projects/${projectId}?section=files`)
  await expect(
    page.getByRole('heading', { level: 2, name: 'Archivos' }),
  ).toBeVisible()
  await expect(page.getByText('Todavía no hay archivos.')).toBeVisible()
  await expectNoHorizontalScroll(page, 320)
  await expectTargetsAtLeast44(page.getByRole('main'))

  const picker = page.getByLabel('Elegir archivo')
  const add = page.getByRole('button', { name: 'Agregar archivo' })
  // The original travels as it is, camera data included (P-5).
  const photoPath = fileURLToPath(
    new URL('./fixtures/orientation-6-gps.jpg', import.meta.url),
  )
  await picker.setInputFiles(photoPath)
  await add.click()
  await expect(page.getByText('Agregaste el archivo.')).toBeVisible()
  await expect(picker).toBeFocused()
  await picker.setInputFiles(
    fileURLToPath(new URL('./fixtures/small-800x400.png', import.meta.url)),
  )
  await add.click()
  await expect(
    page.getByRole('region', { name: 'Archivos' }).getByRole('listitem'),
  ).toHaveCount(2)

  // One byte more than the limit is refused before sending; the server refuses it too.
  const beyond = Buffer.alloc(15_728_641, 0x20)
  beyond.write('%PDF-1.4\n', 0)
  await picker.setInputFiles({
    name: 'excedido.pdf',
    mimeType: 'application/pdf',
    buffer: beyond,
  })
  await expect(
    page.getByText('El archivo supera 15 MiB. Elegí uno más chico.'),
  ).toBeVisible()
  await expect(add).toBeDisabled()
  const tooLarge = await page.request.post(
    `/api/v1/projects/${projectId}/attachments`,
    {
      multipart: {
        request_id: randomUUID(),
        file: { name: 'x.pdf', mimeType: 'application/pdf', buffer: beyond },
      },
      headers: { Origin: origin },
    },
  )
  expect(tooLarge.status()).toBe(413)

  // A PDF of exactly 15 MiB is accepted.
  const limit = Buffer.alloc(15_728_640, 0x20)
  limit.write('%PDF-1.4\n', 0)
  await picker.setInputFiles({
    name: 'plano.pdf',
    mimeType: 'application/pdf',
    buffer: limit,
  })
  await add.click()
  await expect(
    page.getByRole('region', { name: 'Archivos' }).getByRole('listitem'),
  ).toHaveCount(3, { timeout: 60_000 })
  await expectNoHorizontalScroll(page, 320)

  const files = await listFiles(page, projectId)
  const photo = files.find((file) => file.content_type === 'image/jpeg')!
  const plan = files.find((file) => file.content_type === 'application/pdf')!
  expect(
    files.every((file) => file.download_name.startsWith('attachment-')),
  ).toBe(true)

  // The image opens in a new tab from a local copy read with the session.
  const popup = page.waitForEvent('popup')
  await page
    .getByRole('button', { name: `Abrir ${photo.download_name}` })
    .click()
  const tab = await popup
  expect(tab.url()).toMatch(/^blob:/u)
  await tab.close()

  // Opened again, the original is read in full: the browser keeps no copy to revalidate (ui.md DD-F19).
  const reads: Array<{ conditional: boolean; status: number }> = []
  page.on('response', (response) => {
    if (response.url().endsWith(contentUrl(photo.id)))
      reads.push({
        conditional: 'if-none-match' in response.request().headers(),
        status: response.status(),
      })
  })
  for (let attempt = 0; attempt < 2; attempt += 1) {
    const again = page.waitForEvent('popup')
    await page
      .getByRole('button', { name: `Abrir ${photo.download_name}` })
      .click()
    await (await again).close()
  }
  expect(reads).toEqual([
    { conditional: false, status: 200 },
    { conditional: false, status: 200 },
  ])

  // The PDF is downloaded with the generated name, never shown in a viewer.
  const download = page.waitForEvent('download')
  await page
    .getByRole('button', { name: `Descargar ${plan.download_name}` })
    .click()
  const saved = await download
  expect(saved.suggestedFilename()).toBe(plan.download_name)
  expect(statSync(await saved.path()).size).toBe(15_728_640)

  // Private bytes, untouched, revalidated by ETag.
  const content = await page.request.get(contentUrl(photo.id))
  expect(content.status()).toBe(200)
  expect(content.headers()['cache-control']).toBe('private, no-cache')
  expect(content.headers()['x-content-type-options']).toBe('nosniff')
  expect(Buffer.compare(await content.body(), readFileSync(photoPath))).toBe(0)
  const etag = content.headers()['etag']!
  const revalidated = await page.request.get(contentUrl(photo.id), {
    headers: { 'If-None-Match': etag },
  })
  expect(revalidated.status()).toBe(304)

  // Another operator of the company reads the files but cannot retire the administrator's.
  const operatorEmail = `project-operator-${randomUUID()}@example.test`
  const invite = await page.request.post('/api/v1/users/invitations', {
    data: { email: operatorEmail, role: 'operator' },
    headers: { Origin: origin },
  })
  expect(invite.status(), await invite.text()).toBe(201)
  const operatorContext = await browser.newContext()
  const operator = await operatorContext.newPage()
  await operator.setViewportSize({ width: 320, height: 640 })
  await operator.goto(
    extractEmailLink(
      await waitForEmail('Invitación a tu empresa', operatorEmail),
    ).toString(),
  )
  await operator.getByLabel('Tu nombre').fill('Operador de obra')
  await operator.getByLabel('Contraseña').fill(password)
  await operator.getByRole('button', { name: 'Aceptar invitación' }).click()
  await expect(
    operator.getByRole('heading', { level: 1, name: 'Hola, Operador de obra' }),
  ).toBeVisible()
  await operator.goto(`/projects/${projectId}?section=files`)
  await expect(
    operator.getByRole('button', { name: `Abrir ${photo.download_name}` }),
  ).toBeVisible()
  await expect(operator.getByRole('button', { name: /^Retirar / })).toHaveCount(
    0,
  )
  await expect(
    operator.getByRole('checkbox', { name: 'Mostrar retirados' }),
  ).toHaveCount(0)
  const refused = await operator.request.delete(
    `/api/v1/projects/${projectId}/attachments/${photo.id}`,
    { headers: { Origin: origin } },
  )
  expect(refused.status()).toBe(403)
  await operatorContext.close()

  // Another company never reads it, not even with the right ETag.
  const otherContext = await browser.newContext()
  const other = await otherContext.newPage()
  await registerVerifiedAdmin(other)
  expect((await other.request.get(contentUrl(photo.id))).status()).toBe(404)
  expect(
    (
      await other.request.get(contentUrl(photo.id), {
        headers: { 'If-None-Match': etag },
      })
    ).status(),
  ).toBe(404)
  await otherContext.close()

  // The author retires it; the next read is refused even with the same ETag.
  await page
    .getByRole('button', { name: `Retirar ${photo.download_name}` })
    .click()
  await page
    .getByRole('alertdialog')
    .getByRole('button', { name: 'Retirar' })
    .click()
  await expect(page.getByText('Retiraste el archivo.')).toBeVisible()
  await expect(
    page.getByRole('region', { name: 'Archivos' }).getByRole('listitem'),
  ).toHaveCount(2)
  expect(
    (
      await page.request.get(contentUrl(photo.id), {
        headers: { 'If-None-Match': etag },
      })
    ).status(),
  ).toBe(404)

  // The administrator can still see that it was retired, without a link to its content.
  await page.getByRole('checkbox', { name: 'Mostrar retirados' }).click()
  const retired = page
    .getByRole('listitem')
    .filter({ hasText: photo.download_name })
  await expect(retired).toContainText('Retirado')
  await expect(retired.getByRole('button', { name: /^Abrir / })).toHaveCount(0)
  await expectNoHorizontalScroll(page, 320)

  await archiveRestoreAndRetireFromArchived(page, { projectId, customerId })
})

// T-004-F501 (004/US-7.1 to US-7.3, FR-011, FR-013, INV-F8, INV-F9, ADR-034): archive a project that has a
// note and files, see it leave the lists and enter the archived ones, retire a file from the archived
// record, restore it with the same number and stage, and meet the server's refusal when the customer was
// archived meanwhile. Against the real binary: no mock of the API. It runs at the end of the files test
// because the registration burst of the group (5 signups) is already spent by the other tests.
async function archiveRestoreAndRetireFromArchived(
  page: Page,
  { projectId, customerId }: { projectId: string; customerId: string },
) {
  const note = await page.request.post(`/api/v1/projects/${projectId}/notes`, {
    data: { request_id: randomUUID(), body: 'Se midió el vano.' },
    headers: { Origin: origin },
  })
  expect(note.status(), await note.text()).toBe(201)
  // The files of the project: the photo was retired above, the PDF and the PNG are active.
  const fileName = (await listFiles(page, projectId)).find(
    (file) => file.content_type === 'application/pdf',
  )!.download_name

  const archiveWrites: string[] = []
  page.on('request', (request) => {
    if (new URL(request.url()).pathname.endsWith('/archive'))
      archiveWrites.push(request.method())
  })
  const commercial = /\/(finance|receipts|adjustments|costs|payment-schedule)/u
  const moneyReads: string[] = []
  page.on('request', (request) => {
    if (commercial.test(new URL(request.url()).pathname))
      moneyReads.push(request.url())
  })

  await page.goto(`/projects/${projectId}`)
  const title = page.getByRole('heading', {
    level: 1,
    name: /Cocina integral/u,
  })
  await expect(title).toBeVisible()
  await page.getByRole('button', { name: 'Archivar' }).click()
  const dialog = page.getByRole('alertdialog')
  await expect(dialog.getByText('¿Archivar este proyecto?')).toBeVisible()
  await expectNoHorizontalScroll(page, 320)
  await dialog.getByRole('button', { name: 'Archivar' }).click()
  const noticeText =
    'Archivado: solo consulta. Para agregar o editar, restauralo.'
  const notice = page.locator('main div[tabindex="-1"]', {
    hasText: noticeText,
  })
  await expect(notice).toBeFocused()
  await expect(title).toBeVisible()
  await expect(page.getByText('Presupuesto · Abierta')).toBeVisible()
  await expect(
    page.getByRole('button', { name: /^(Archivar|Cambiar etapa)$/u }),
  ).toHaveCount(0)
  await expect(page.getByRole('link', { name: 'Editar' })).toHaveCount(0)
  await expectNoHorizontalScroll(page, 320)
  await expectTargetsAtLeast44(page.getByRole('main'))

  // It leaves the usual list, enters the archived ones and keeps its record.
  await page.getByRole('link', { name: '← Proyectos' }).click()
  await page.goto('/projects?view=list')
  await expect(
    page.getByRole('heading', { level: 1, name: 'Proyectos' }),
  ).toBeVisible()
  await expect(page.getByText('Todavía no hay proyectos.')).toBeVisible()
  await expect(
    page.getByRole('link', { name: /Cocina integral/u }),
  ).toHaveCount(0)
  await page.getByRole('button', { name: 'Filtros' }).click()
  await page
    .getByLabel('Archivo', { exact: true })
    .selectOption({ label: 'Solo archivados' })
  await page.getByRole('link', { name: /Cocina integral/u }).click()
  await expect(notice).toBeVisible()

  // The log stays readable, nothing can be added, and the file can still be retired.
  await page.getByRole('link', { name: 'Notas' }).click()
  await expect(page.getByText('Se midió el vano.')).toBeVisible()
  await expect(page.getByRole('textbox', { name: 'Nota' })).toHaveCount(0)
  await page.getByRole('link', { name: 'Archivos' }).click()
  await expect(page.getByLabel('Elegir archivo')).toHaveCount(0)
  await page.getByRole('button', { name: `Retirar ${fileName}` }).click()
  await page
    .getByRole('alertdialog')
    .getByRole('button', { name: 'Retirar' })
    .click()
  await expect(page.getByText('Retiraste el archivo.')).toBeVisible()
  await expect(
    page.getByRole('region', { name: 'Archivos' }).getByRole('listitem'),
  ).toHaveCount(1)
  await expect(notice).toBeVisible()

  // Restoring keeps the number and the stage, and brings the actions back with the focus on Archivar.
  await page.getByRole('button', { name: 'Restaurar' }).click()
  await expect(page.getByRole('button', { name: 'Archivar' })).toBeFocused()
  await expect(
    page.getByRole('heading', { level: 1, name: /P-0001 · Cocina integral/u }),
  ).toBeVisible()
  await expect(page.getByText('Presupuesto · Abierta')).toBeVisible()
  await expect(
    page.getByRole('button', { name: 'Cambiar etapa' }),
  ).toBeVisible()
  await page.goto('/projects?view=list')
  await expect(
    page.getByRole('link', { name: /Cocina integral/u }),
  ).toBeVisible()

  // With the customer archived meanwhile the server refuses to restore, and the customer is left alone.
  await page.goto(`/projects/${projectId}`)
  await page.getByRole('button', { name: 'Archivar' }).click()
  await page
    .getByRole('alertdialog')
    .getByRole('button', { name: 'Archivar' })
    .click()
  await expect(notice).toBeFocused()
  const customerArchived = await page.request.post(
    `/api/v1/parties/${customerId}/archive`,
    { headers: { Origin: origin } },
  )
  expect(customerArchived.status(), await customerArchived.text()).toBe(200)
  await page.reload()
  await expect(
    page.getByText(
      'Para restaurar, primero debe estar activo el cliente y su rol.',
    ),
  ).toBeVisible()
  await expect(page.getByRole('link', { name: 'Ver en Agenda' })).toBeVisible()
  await page.getByRole('button', { name: 'Restaurar' }).click()
  await expect(
    page.getByText('No pudimos completar esta acción.'),
  ).toBeVisible()
  await expect(
    page.getByText('Revisá el estado del proyecto y de su cliente.'),
  ).toBeVisible()
  await expect(notice).toBeVisible()
  const party = await page.request.get(`/api/v1/parties/${customerId}`)
  expect(((await party.json()) as { archived: boolean }).archived).toBe(true)

  // Two archives and two restores at most: every command left once, and none looked at money.
  expect(archiveWrites).toEqual(['PUT', 'DELETE', 'PUT', 'DELETE'])
  expect(moneyReads).toEqual([])
}
