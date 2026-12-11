import { randomUUID } from 'node:crypto'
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
  await expect(page.getByText('Solo se puede consultar.')).toBeVisible()
  await expect(log).toHaveCount(20)
  await expect(page.getByRole('textbox', { name: 'Nota' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Agregar nota' })).toHaveCount(
    0,
  )
})
