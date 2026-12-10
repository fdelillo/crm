import { randomUUID } from 'node:crypto'
import { expect, test } from '@playwright/test'
import { extractEmailLink, waitForEmail } from './support'
import {
  expectNoHorizontalScroll,
  expectTargetsAtLeast44,
} from './touchTargets'

const origin = process.env.E2E_BASE_URL ?? 'https://localhost:8443'
const password = 'Fictional project e2e password 123!'

// T-004-F103 (004/SC-001, NFR-F3, NFR-F4): create a project from the phone against the real binary.
// Written together with the frontend and NOT run against the real backend yet: it needs the 004 API
// deployed in the E2E stack.
test('create a project, open its record and find it in the list at 320 px', async ({
  page,
}) => {
  test.setTimeout(180_000)
  await page.setViewportSize({ width: 320, height: 640 })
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
  await expect(page.getByLabel('Nombre del trabajo')).toBeFocused()
  await page.getByLabel('Nombre del trabajo').fill('Cocina integral')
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
