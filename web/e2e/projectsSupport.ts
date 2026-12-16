import { randomUUID } from 'node:crypto'
import { expect, type Browser, type Page } from '@playwright/test'
import { extractEmailLink, waitForEmail } from './support'

// What the end-to-end specs of the projects have in common: the origin the API expects on writes, a
// registered and verified administrator, and the files of a project as the API lists them.
export const origin = process.env.E2E_BASE_URL ?? 'https://localhost:8443'
export const password = 'Fictional project e2e password 123!'

export async function registerVerifiedAdmin(page: Page) {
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
  return { email, name }
}

// Parties and projects of the fictional company, created through the API so a test spends its time on
// what it verifies (the screens), not on the preparation.
export async function createCustomer(
  page: Page,
  name = 'Juan Pérez',
  roles = ['customer'],
) {
  const response = await page.request.post('/api/v1/parties', {
    data: {
      name,
      kind: 'person',
      phones: [{ number: '11 4567-8901', label: 'Celular' }],
      roles,
    },
    headers: { Origin: origin },
  })
  expect(response.status(), await response.text()).toBe(201)
  return ((await response.json()) as { id: string }).id
}

export async function createProject(
  page: Page,
  customerId: string,
  fields: { name?: string; address?: string; description?: string } = {},
) {
  const response = await page.request.post('/api/v1/projects', {
    data: {
      request_id: randomUUID(),
      name: 'Cocina integral',
      customer_id: customerId,
      currency: 'ARS',
      ...fields,
    },
    headers: { Origin: origin },
  })
  expect(response.status(), await response.text()).toBe(201)
  return ((await response.json()) as { project: { id: string } }).project.id
}

// An Operator of the administrator's company, signed in on a page of a context of its own.
export async function inviteOperator(
  admin: Page,
  browser: Browser,
  name: string,
  viewport = { width: 320, height: 640 },
) {
  const email = `project-operator-${randomUUID()}@example.test`
  const invite = await admin.request.post('/api/v1/users/invitations', {
    data: { email, role: 'operator' },
    headers: { Origin: origin },
  })
  expect(invite.status(), await invite.text()).toBe(201)
  const context = await browser.newContext({ viewport })
  const page = await context.newPage()
  await page.goto(
    extractEmailLink(
      await waitForEmail('Invitación a tu empresa', email),
    ).toString(),
  )
  await page.getByLabel('Tu nombre').fill(name)
  await page.getByLabel('Contraseña').fill(password)
  await page.getByRole('button', { name: 'Aceptar invitación' }).click()
  await expect(
    page.getByRole('heading', { level: 1, name: `Hola, ${name}` }),
  ).toBeVisible()
  return { page, context, email }
}

export interface AttachmentRow {
  id: string
  content_type: string
  download_name: string
  can_remove: boolean
}

export async function listFiles(page: Page, projectId: string) {
  const response = await page.request.get(
    `/api/v1/projects/${projectId}/attachments`,
  )
  expect(response.status()).toBe(200)
  return ((await response.json()) as { items: AttachmentRow[] }).items
}

export async function addNote(page: Page, projectId: string, body: string) {
  const note = await page.request.post(`/api/v1/projects/${projectId}/notes`, {
    data: { request_id: randomUUID(), body },
    headers: { Origin: origin },
  })
  expect(note.status(), await note.text()).toBe(201)
}

export async function uploadFile(
  page: Page,
  projectId: string,
  file: { name: string; mimeType: string; buffer: Buffer },
) {
  const response = await page.request.post(
    `/api/v1/projects/${projectId}/attachments`,
    {
      multipart: { request_id: randomUUID(), file },
      headers: { Origin: origin },
    },
  )
  expect(response.status(), await response.text()).toBe(201)
}
