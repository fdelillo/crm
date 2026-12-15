import { expect, type Locator, type Page } from '@playwright/test'

// T-002-F103 (002/DD-F13, DD-F12, P-F2, P-F3): geometry checks for the hallazgos 1, 2, 3 and 5 of
// T-F705 de 001. They measure what is rendered, never CSS classes.

async function box(locator: Locator) {
  const bounds = await locator.boundingBox()
  expect(bounds).not.toBeNull()
  return bounds!
}

// The target of a radio is the card <label> that wraps it, not the 16 px circle.
function radioCard(page: Page, name: string) {
  return page
    .locator('label')
    .filter({ has: page.getByRole('radio', { name }) })
}

// Hallazgo 2: the radio keeps its circle and its card is the 44 px target.
export async function expectCircleRadios(page: Page, names: string[]) {
  for (const name of names) {
    expect(
      (await box(page.getByRole('radio', { name }))).height,
    ).toBeLessThanOrEqual(24)
    expect((await box(radioCard(page, name))).height).toBeGreaterThanOrEqual(44)
  }
}

// Signup has a per-IP quota (5) that each CI group already spends, so this runs inside the
// journey of a verified administrator instead of registering a company of its own. It returns
// the page to /settings/users at the width it had.
export async function expectConfigurationTouchTargets(
  page: Page,
  administratorName: string,
) {
  const original = page.viewportSize()
  await page.setViewportSize({ width: 375, height: 812 })

  // P-F3 (hallazgo 5): neighbouring links of "Tu empresa" are 44 px tall and 8 px apart.
  await page.goto('/settings')
  await expect(
    page.getByRole('heading', { level: 1, name: 'Ajustes' }),
  ).toBeVisible()
  const company = await box(
    page.getByRole('link', { name: 'Datos de la empresa' }),
  )
  const users = await box(
    page.getByRole('link', { name: 'Usuarios', exact: true }),
  )
  expect(company.height).toBeGreaterThanOrEqual(44)
  expect(users.height).toBeGreaterThanOrEqual(44)
  expect(users.y - (company.y + company.height)).toBeGreaterThanOrEqual(8)

  // P-F2 (hallazgos 1 y 2): links that look like buttons are 44 px; role radios stay circles.
  await page.goto('/settings/users')
  const invite = page.getByRole('link', { name: '+ Invitar' })
  await expect(invite).toBeVisible()
  expect((await box(invite)).height).toBeGreaterThanOrEqual(44)
  await invite.click()
  await expect(
    page.getByRole('heading', { level: 1, name: 'Invitar a alguien' }),
  ).toBeVisible()
  await expectCircleRadios(page, ['Administrador', 'Operador'])
  expect(
    (await box(page.getByRole('link', { name: 'Cancelar' }))).height,
  ).toBeGreaterThanOrEqual(44)

  // P-F2 (hallazgo 3): a menu with a disabled action fits in the viewport and its text is not cut.
  for (const width of [375, 320]) {
    await page.setViewportSize({ width, height: 720 })
    await page.goto('/settings/users')
    await page
      .getByRole('button', { name: `Acciones para ${administratorName}` })
      .click()
    const menu = page.getByRole('menu')
    await expect(menu).toBeVisible()
    await expect(
      menu
        .getByText('Tiene que quedar al menos un administrador activo')
        .first(),
    ).toBeVisible()
    await expectInsideViewport(menu)
    await page.keyboard.press('Escape')
  }

  if (original) await page.setViewportSize(original)
}

// T-002-F602 (NFR-F3, NFR-F4, P-F3, ui.md §18): geometry of a whole screen. Same rule as above:
// everything is measured on the rendered page, never on CSS classes.

// What a person taps: buttons and links, plus the <label> card of each radio option (the 16 px
// circle itself is not the target, see expectCircleRadios).
// ui.md §18: for a choosable option (radio or checkbox) the target is its <label>, not the
// 16 px Radix control inside it, so those controls are measured through their label.
const tappable =
  'button:not([role="radio"]):not([role="checkbox"]), a[href], label:has([role="radio"]), label:has([role="checkbox"])'

async function visibleBoxes(scope: Locator) {
  const targets = scope.locator(tappable)
  const count = await targets.count()
  const boxes: Array<{
    name: string
    x: number
    y: number
    width: number
    height: number
  }> = []
  for (let index = 0; index < count; index += 1) {
    const target = targets.nth(index)
    const bounds = await target.boundingBox()
    if (!bounds || !(await target.isVisible())) continue
    const name =
      (await target.getAttribute('aria-label')) ??
      ((await target.innerText()).trim() || '(sin nombre)')
    boxes.push({ name, ...bounds })
  }
  return boxes
}

// NFR-F3: every button, link, menu trigger and option card of the screen is at least 44x44.
export async function expectTargetsAtLeast44(scope: Locator) {
  const boxes = await visibleBoxes(scope)
  expect(boxes.length, 'there are targets to measure').toBeGreaterThan(0)
  const small = boxes
    .filter(({ width, height }) => width < 44 || height < 44)
    .map(
      ({ name, width, height }) =>
        `"${name}" mide ${Math.round(width)}x${Math.round(height)}`,
    )
  expect(small, 'objetivos menores que 44x44 px').toEqual([])
}

// P-F3: the distance between the rectangles of two neighbouring targets is at least `min` px.
export async function expectTargetsSeparated(scope: Locator, min = 8) {
  const boxes = await visibleBoxes(scope)
  const tight: string[] = []
  for (const [index, a] of boxes.entries()) {
    for (const b of boxes.slice(index + 1)) {
      const dx = Math.max(0, a.x - (b.x + b.width), b.x - (a.x + a.width))
      const dy = Math.max(0, a.y - (b.y + b.height), b.y - (a.y + a.height))
      // A target that contains the other (a button inside a link card) is not its neighbour.
      const contains = (outer: typeof a, inner: typeof a) =>
        inner.x >= outer.x &&
        inner.y >= outer.y &&
        inner.x + inner.width <= outer.x + outer.width &&
        inner.y + inner.height <= outer.y + outer.height
      if (contains(a, b) || contains(b, a)) continue
      const distance = Math.hypot(dx, dy)
      if (distance < min)
        tight.push(
          `"${a.name}" y "${b.name}" a ${Math.round(distance * 10) / 10} px`,
        )
    }
  }
  expect(tight, `objetivos vecinos a menos de ${min} px`).toEqual([])
}

// P-F2 (hallazgo 2) for every radio of the scope: the circle stays small, its card is the target.
export async function expectAllOptionCards(scope: Locator) {
  const radios = scope.getByRole('radio')
  const count = await radios.count()
  for (let index = 0; index < count; index += 1) {
    const radio = radios.nth(index)
    if (!(await radio.isVisible())) continue
    expect((await box(radio)).height).toBeLessThanOrEqual(24)
    expect(
      (await box(radio.locator('xpath=ancestor::label[1]'))).height,
    ).toBeGreaterThanOrEqual(44)
  }
}

// NFR-F4: no horizontal scrolling of the page at this width.
export async function expectNoHorizontalScroll(page: Page, width: number) {
  const where = new URL(page.url()).pathname
  const { root, body } = await page.evaluate(() => ({
    root: document.documentElement.scrollWidth,
    body: document.body.scrollWidth,
  }))
  expect(root, `scrollWidth del documento en ${where}`).toBeLessThanOrEqual(
    width,
  )
  expect(body, `scrollWidth del body en ${where}`).toBeLessThanOrEqual(width)
}

// P-F2 (hallazgo 3): the whole box of an open menu or dialog sits inside the viewport, in both
// axes, and its text is not cut sideways. A dialog taller than the screen still has its box inside
// (max-h and overflow-y-auto), so only its horizontal content must not overflow.
export async function expectInsideViewport(layer: Locator) {
  const viewport = layer.page().viewportSize()
  expect(viewport).not.toBeNull()
  // A layer that is still entering (sonner slides toasts in from below) is measured mid-transition;
  // wait for its own animations and transitions to settle first, as the axe helper does. Polled, because
  // `animation.finished` rejects when an animation is cancelled and misses the one that replaces it.
  await expect
    .poll(
      () =>
        layer.evaluate((element) =>
          element
            .getAnimations({ subtree: true })
            .every((animation) => animation.playState !== 'running'),
        ),
      { message: 'animaciones de la capa terminadas antes de medirla' },
    )
    .toBe(true)
  const bounds = await box(layer)
  expect(bounds.x, 'borde izquierdo').toBeGreaterThanOrEqual(0)
  expect(bounds.x + bounds.width, 'borde derecho').toBeLessThanOrEqual(
    viewport!.width,
  )
  expect(bounds.y, 'borde superior').toBeGreaterThanOrEqual(0)
  expect(bounds.y + bounds.height, 'borde inferior').toBeLessThanOrEqual(
    viewport!.height,
  )
  expect(
    await layer.evaluate((element) => element.scrollWidth),
  ).toBeLessThanOrEqual(await layer.evaluate((element) => element.clientWidth))
}
