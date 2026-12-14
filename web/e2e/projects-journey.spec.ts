import { randomUUID } from 'node:crypto'
import { fileURLToPath } from 'node:url'
import { expect, test } from '@playwright/test'
import {
  createCustomer,
  createProject,
  inviteOperator,
  listFiles,
  origin,
  registerVerifiedAdmin,
} from './projectsSupport'
import {
  expectNoHorizontalScroll,
  expectTargetsAtLeast44,
} from './touchTargets'

// This spec spends 2 of the 5 signups of the burst per IP (the company of the journey and another one)
// and 2 of the 20 invitation requests (one preview and one accept for its Operator). It runs in its own
// CI group, after a server restart.

const phone = { width: 360, height: 740 }
const fixture = (name: string) =>
  fileURLToPath(new URL(`./fixtures/${name}`, import.meta.url))

// T-004-F601 (004/SC-001 operativo, SC-003, FR-001/002/006/007/008/011/012/013/014/016, INV-F6/F8):
// the whole operational record against the real binary and its S3, with no mock of the API: an
// Administrator creates from the customer's own page, searches, corrects, moves, writes a note, attaches
// a file, archives and restores; an Operator of the same company does what its role allows; another
// company reads nothing of it. Everything is done at phone width.
test('create, find, correct, move, annotate, attach, archive and restore a project as Administrator and Operator, with another company reading nothing', async ({
  browser,
  page,
}) => {
  test.setTimeout(300_000)
  await page.setViewportSize(phone)
  await registerVerifiedAdmin(page)
  const customerId = await createCustomer(page)
  const consoleErrors: string[] = []
  page.on('console', (message) => {
    if (message.type() === 'error') consoleErrors.push(message.text())
  })

  // The customer's page offers its projects: creation starts there, with the customer already chosen.
  await page.goto(`/parties/${customerId}`)
  await expect(
    page.getByRole('heading', { level: 1, name: 'Juan Pérez' }),
  ).toBeVisible()
  await expect(
    page.getByText('No hay proyectos para este cliente.'),
  ).toBeVisible()
  await page.getByRole('link', { name: 'Nuevo proyecto' }).click()
  await expect(page.getByLabel('Nombre del proyecto')).toBeFocused()
  await page.getByLabel('Nombre del proyecto').fill('Cocina integral')
  await page.getByRole('button', { name: /Más datos/u }).click()
  await page.getByLabel(/^Dirección/u).fill('Calle Falsa 123')
  await page.getByRole('button', { name: 'Guardar' }).click()
  const title = page.getByRole('heading', {
    level: 1,
    name: 'P-0001 · Cocina integral',
  })
  await expect(title).toBeVisible()
  const projectId = new URL(page.url()).pathname.split('/').at(-1)!
  await expect(page.getByText('Juan Pérez')).toBeVisible()

  // Back on the customer's page the project is listed with its stage, and opens its record.
  await page.goto(`/parties/${customerId}`)
  const related = page.getByRole('link', { name: /P-0001 · Cocina integral/u })
  await expect(related).toBeVisible()

  // Find it by name and by address in the list, and see that a different term finds nothing.
  await page.goto('/projects?view=list')
  const search = page.getByRole('searchbox', {
    name: 'Buscar por nombre, número o dirección',
  })
  await search.fill('cocina')
  await expect(
    page.getByRole('link', { name: /Cocina integral/u }),
  ).toBeVisible()
  await search.fill('falsa 123')
  await expect(
    page.getByRole('link', { name: /Cocina integral/u }),
  ).toBeVisible()
  await search.fill('no-existe-este-trabajo')
  await expect(
    page.getByText('No encontramos resultados con estos filtros.'),
  ).toBeVisible()
  await page.getByRole('button', { name: 'Limpiar filtros' }).click()
  await expect(search).toHaveValue('')
  await expect(
    page.getByRole('link', { name: /Cocina integral/u }),
  ).toBeVisible()
  await expectNoHorizontalScroll(page, phone.width)
  await expectTargetsAtLeast44(page.getByRole('main'))

  // Correct the name and the delivery date from the record.
  await page.getByRole('link', { name: /Cocina integral/u }).click()
  await page.getByRole('link', { name: 'Editar' }).click()
  await page.getByLabel(/^Nombre del proyecto/u).fill('Cocina y comedor')
  await page.getByLabel(/^Entrega estimada/u).fill('2031-03-15')
  await page.getByRole('button', { name: 'Guardar' }).click()
  await expect(
    page.getByRole('heading', {
      level: 1,
      name: 'P-0001 · Cocina y comedor',
    }),
  ).toBeVisible()
  await expect(page.getByText(/Entrega estimada: .*2031/u)).toBeVisible()

  // Move it to another stage from the board of the list, and read the history on the record.
  await page.goto('/projects')
  await expect(
    page.getByRole('link', { name: /Cocina y comedor/u }),
  ).toBeVisible()
  await page.getByRole('button', { name: 'Cambiar etapa de P-0001' }).click()
  const dialog = page.getByRole('dialog')
  await dialog.getByRole('radio', { name: /Aprobado/u }).check()
  await dialog.getByRole('button', { name: 'Guardar' }).click()
  await expect(page.getByText('Cambiaste la etapa a «Aprobado».')).toBeVisible()
  await page.goto(`/projects/${projectId}?section=stages`)
  await expect(page.getByText('De Presupuesto a Aprobado')).toBeVisible()

  // A note and a file stay on the record.
  await page.goto(`/projects/${projectId}?section=notes`)
  await page.getByRole('textbox', { name: 'Nota' }).fill('Medidas tomadas.')
  await page.getByRole('button', { name: 'Agregar nota' }).click()
  await expect(page.getByText('Agregaste la nota.')).toBeVisible()
  await expect(
    page.getByRole('region', { name: 'Notas' }).getByRole('listitem'),
  ).toHaveCount(1)
  await page.goto(`/projects/${projectId}?section=files`)
  await page
    .getByLabel('Elegir archivo')
    .setInputFiles(fixture('small-800x400.png'))
  await page.getByRole('button', { name: 'Agregar archivo' }).click()
  await expect(page.getByText('Agregaste el archivo.')).toBeVisible()
  const files = await listFiles(page, projectId)
  expect(files).toHaveLength(1)

  // The Operator of the company reads all of it and does what its role allows.
  const operatorSession = await inviteOperator(
    page,
    browser,
    'Operador de obra',
    phone,
  )
  const operator = operatorSession.page
  await operator.goto('/projects?view=list')
  await expect(
    operator.getByRole('link', { name: /Cocina y comedor/u }),
  ).toBeVisible()
  await operator.getByRole('link', { name: /Cocina y comedor/u }).click()
  await operator.getByRole('link', { name: 'Notas' }).click()
  await expect(
    operator.getByRole('region', { name: 'Notas' }).getByRole('listitem'),
  ).toHaveCount(1)
  await operator
    .getByRole('textbox', { name: 'Nota' })
    .fill('Pasé a ver la obra.')
  await operator.getByRole('button', { name: 'Agregar nota' }).click()
  await expect(
    operator.getByRole('region', { name: 'Notas' }).getByRole('listitem'),
  ).toHaveCount(2)
  await operator.getByRole('link', { name: 'Archivos' }).click()
  await expect(
    operator.getByRole('button', { name: `Abrir ${files[0]!.download_name}` }),
  ).toBeVisible()
  await expect(operator.getByRole('button', { name: /^Retirar / })).toHaveCount(
    0,
  )
  // The Operator creates a project with the customer chosen in the picker.
  await operator.goto('/projects/new')
  await operator.getByLabel('Nombre del proyecto').fill('Placard dormitorio')
  await operator
    .getByRole('group', { name: 'Cliente' })
    .getByRole('button', { name: /Juan Pérez/u })
    .click()
  await operator.getByRole('button', { name: 'Guardar' }).click()
  await expect(
    operator.getByRole('heading', {
      level: 1,
      name: 'P-0002 · Placard dormitorio',
    }),
  ).toBeVisible()
  await operator.getByRole('button', { name: 'Cambiar etapa' }).click()
  await operator
    .getByRole('dialog')
    .getByRole('radio', { name: /Aprobado/u })
    .check()
  await operator
    .getByRole('dialog')
    .getByRole('button', { name: 'Guardar' })
    .click()
  await expect(
    operator.getByText('Cambiaste la etapa a «Aprobado».'),
  ).toBeVisible()
  await operatorSession.context.close()

  // Archive it as the Administrator: it leaves the usual list; restoring brings it back as it was.
  await page.goto(`/projects/${projectId}`)
  await page.getByRole('button', { name: 'Archivar' }).click()
  await page
    .getByRole('alertdialog')
    .getByRole('button', { name: 'Archivar' })
    .click()
  await expect(page.getByText('Archivaste el proyecto.')).toBeVisible()
  await page.goto('/projects?view=list')
  await expect(
    page.getByRole('link', { name: /Cocina y comedor/u }),
  ).toHaveCount(0)
  await expect(
    page.getByRole('link', { name: /Placard dormitorio/u }),
  ).toBeVisible()
  await page.goto(`/projects/${projectId}`)
  await page.getByRole('button', { name: 'Restaurar' }).click()
  await expect(page.getByText('Restauraste el proyecto.')).toBeVisible()
  await expect(page.getByText('Aprobado · Abierta')).toBeVisible()
  await page.goto('/projects?view=list')
  await expect(
    page.getByRole('link', { name: /Cocina y comedor/u }),
  ).toBeVisible()

  // Another company reads nothing of it: lists, record, notes, files and the stage history.
  const otherContext = await browser.newContext({ viewport: phone })
  const other = await otherContext.newPage()
  await registerVerifiedAdmin(other)
  await other.goto('/projects?view=list')
  await expect(other.getByText('Todavía no hay proyectos.')).toBeVisible()
  await expect(
    other.getByRole('link', { name: /Cocina|Placard/u }),
  ).toHaveCount(0)
  for (const path of [
    `/projects/${projectId}`,
    `/projects/${projectId}/notes`,
    `/projects/${projectId}/attachments`,
    `/projects/${projectId}/attachments/${files[0]!.id}/content`,
    `/projects/${projectId}/stage-history`,
  ]) {
    const response = await other.request.get(`/api/v1${path}`)
    expect(response.status(), path).toBe(404)
  }
  const foreign = await other.request.post(
    `/api/v1/projects/${projectId}/notes`,
    {
      data: { request_id: randomUUID(), body: 'Intruso' },
      headers: { Origin: origin },
    },
  )
  expect(foreign.status()).toBe(404)
  await other.goto(`/projects/${projectId}`)
  await expect(other.getByText('No encontramos este proyecto.')).toBeVisible()
  await expect(other.getByText('Cocina y comedor')).toHaveCount(0)
  await otherContext.close()

  expect(consoleErrors).toEqual([])
})

// T-004-F601 (004/SC-003, FR-014, §6.1, ADR-033): the customer's page, the project and back keep the
// way home: the filters travel in the URL and the search term in the history state of the real browser.
test('go from a customer to a project and its customer and back keeping the filters and the search', async ({
  page,
}) => {
  test.setTimeout(180_000)
  await page.setViewportSize(phone)
  await registerVerifiedAdmin(page)
  const customerId = await createCustomer(page)
  const other = await createCustomer(page, 'María Gómez')
  const projectId = await createProject(page, customerId, {
    name: 'Cocina integral',
  })
  await createProject(page, other, { name: 'Cocina de María' })

  await page.goto(`/parties/${customerId}`)
  const related = page.getByRole('region', { name: 'Proyectos' })
  await expect(related.getByRole('listitem')).toHaveCount(1)
  await expect(related).not.toContainText('Cocina de María')
  await related.getByRole('link', { name: /Cocina integral/u }).click()
  await expect(
    page.getByRole('heading', { level: 1, name: /Cocina integral/u }),
  ).toBeVisible()
  await expect(page.getByText('Juan Pérez')).toBeVisible()
  // Without a list behind, "← Proyectos" goes to the plain list.
  await page.goBack()
  await expect(
    page.getByRole('heading', { level: 1, name: 'Juan Pérez' }),
  ).toBeVisible()

  // The list with a filter and a term in the box: the record brings the person back to the same list.
  await page.goto('/projects?view=list&status=open')
  const search = page.getByRole('searchbox', {
    name: 'Buscar por nombre, número o dirección',
  })
  await search.fill('cocina')
  await expect(
    page.getByRole('link', { name: /Cocina de María/u }),
  ).toBeVisible()
  await expect(
    page.getByRole('link', { name: /Cocina integral/u }),
  ).toBeVisible()
  await expect(page.getByText('2 cargados', { exact: true })).toBeVisible()
  await page.getByRole('link', { name: /Cocina integral/u }).click()
  await expect(
    page.getByRole('heading', { level: 1, name: /Cocina integral/u }),
  ).toBeVisible()
  await page.getByRole('link', { name: '← Proyectos' }).click()
  await expect(page).toHaveURL(/\/projects\?view=list&status=open$/u)
  await expect(search).toHaveValue('cocina')
  await expect(page.getByText('2 cargados', { exact: true })).toBeVisible()

  // The record leads to its customer in the Agenda (archived and restored there), and the browser's
  // back button returns to the record and then to the list with the same filter and term.
  await page.getByRole('link', { name: /Cocina integral/u }).click()
  await page.getByRole('button', { name: 'Archivar' }).click()
  await page
    .getByRole('alertdialog')
    .getByRole('button', { name: 'Archivar' })
    .click()
  await expect(page.getByText('Archivaste el proyecto.')).toBeVisible()
  const archivedCustomer = await page.request.post(
    `/api/v1/parties/${customerId}/archive`,
    { headers: { Origin: origin } },
  )
  expect(archivedCustomer.status(), await archivedCustomer.text()).toBe(200)
  await page.reload()
  await page.getByRole('link', { name: 'Ver en Agenda' }).click()
  await expect(
    page.getByRole('heading', { level: 1, name: 'Juan Pérez' }),
  ).toBeVisible()
  expect(new URL(page.url()).pathname).toBe(`/parties/${customerId}`)
  await page.goBack()
  await expect(
    page.getByRole('heading', { level: 1, name: /Cocina integral/u }),
  ).toBeVisible()
  expect(new URL(page.url()).pathname).toBe(`/projects/${projectId}`)
  await page.getByRole('link', { name: '← Proyectos' }).click()
  await expect(page).toHaveURL(/\/projects\?view=list&status=open$/u)
  await expect(search).toHaveValue('cocina')
  await expect(
    page.getByRole('link', { name: /Cocina de María/u }),
  ).toBeVisible()
  // The archived project is no longer in an open, unarchived list: only the other customer's remains.
  await expect(page.getByText('1 cargados', { exact: true })).toBeVisible()
})
