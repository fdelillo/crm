import { randomUUID } from 'node:crypto'
import { expect, type Page } from '@playwright/test'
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
