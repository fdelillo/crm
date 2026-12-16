import { expect, test } from '@playwright/test'
import type { SignupRequest } from '../src/api/types'

// T-F106/T-F107 (review: long valid company name): check rendered geometry, not CSS classes.
test('reserves the full company name above desktop navigation', async ({
  page,
}) => {
  const companyName = 'W'.repeat(120)
  const signup: SignupRequest = {
    name: 'Persona de prueba',
    email: `shell-layout-${Date.now()}@example.test`,
    password: 'Fictional test password 123!',
    company_name: companyName,
    base_currency: 'ARS',
    industry_template_code: 'generic',
    timezone: 'America/Argentina/Buenos_Aires',
  }
  // Setup uses the real API and its HttpOnly cookie; no application API is intercepted.
  const response = await page.request.post('/api/v1/auth/signup', {
    data: signup,
    headers: {
      Origin: new URL(
        test.info().project.use.baseURL ?? 'https://localhost:8443',
      ).origin,
    },
  })
  expect(response.status()).toBe(201)
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto('/settings')
  await expect(
    page.getByRole('heading', { name: 'Ajustes', exact: true }),
  ).toBeVisible()
  const name = page.getByText(companyName, { exact: true })
  const navigation = page.getByRole('navigation', {
    name: 'Navegación principal',
  })
  try {
    for (const viewport of [
      { width: 1440, height: 900 },
      { width: 375, height: 812 },
      { width: 320, height: 640 },
    ]) {
      await page.setViewportSize(viewport)
      await expect(name).toBeVisible()
      await expect(
        navigation.getByRole('link', { name: 'Inicio', exact: true }),
      ).toBeVisible()
      // T-003-F202 (003/DD-F1): "Agenda" sits between "Inicio" and "Ajustes" at every width.
      await expect(
        navigation.getByRole('link', { name: 'Agenda', exact: true }),
      ).toBeVisible()
      await expect(
        navigation.getByRole('link', { name: 'Ajustes', exact: true }),
      ).toBeVisible()
      const brand = await name.boundingBox()
      const nav = await navigation.boundingBox()
      expect(brand).not.toBeNull()
      expect(nav).not.toBeNull()
      expect(brand!.y + brand!.height).toBeLessThanOrEqual(nav!.y)
      expect(
        await page.evaluate(() => document.documentElement.scrollWidth),
      ).toBeLessThanOrEqual(viewport.width)
    }

    // 001/DD-F37: a notice rests on the bottom bar and never covers its destinations, also between the
    // 600 px of sonner and the 1024 px where the bar moves to the side.
    for (const [index, viewport] of [
      { width: 320, height: 640 },
      { width: 375, height: 812 },
      { width: 820, height: 1180 },
      { width: 1440, height: 900 },
    ].entries()) {
      await page.setViewportSize(viewport)
      await page.goto('/settings/company')
      await page.getByLabel('Dirección', { exact: true }).fill(`Calle ${index}`)
      await page.getByRole('button', { name: 'Guardar cambios' }).click()
      const notice = page
        .locator('[data-sonner-toast]')
        .filter({ hasText: 'Guardamos los datos de la empresa.' })
      await expect(notice).toBeVisible()
      // Read once the entrance has ended: it slides in from below.
      await notice.evaluate(async (element) => {
        await Promise.allSettled(
          element.getAnimations().map((animation) => animation.finished),
        )
      })
      const box = (await notice.boundingBox())!
      const bar = (await navigation.boundingBox())!
      expect(box.y).toBeGreaterThanOrEqual(0)
      expect(box.y + box.height).toBeLessThanOrEqual(
        viewport.width < 1024 ? bar.y : viewport.height,
      )
    }
  } finally {
    await page.request.post('/api/v1/auth/logout', {
      headers: {
        Origin: new URL(
          test.info().project.use.baseURL ?? 'https://localhost:8443',
        ).origin,
      },
    })
  }
})
