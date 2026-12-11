import { randomUUID } from 'node:crypto'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { expect, test, type Page } from '@playwright/test'
import { listFiles, origin, registerVerifiedAdmin } from './projectsSupport'
import {
  expectNoHorizontalScroll,
  expectTargetsAtLeast44,
} from './touchTargets'

// This spec spends 2 of the 5 signups of the burst per IP (one per test) and no invitation requests. It
// runs in its own CI group, after a server restart, so it does not depend on what the other specs left.

const fixture = (name: string) =>
  readFileSync(fileURLToPath(new URL(`./fixtures/${name}`, import.meta.url)))
const noticeText =
  'Archivado: solo consulta. Para agregar o editar, restauralo.'

async function createParty(page: Page, roles: string[]) {
  const response = await page.request.post('/api/v1/parties', {
    data: {
      name: 'Juan Pérez',
      kind: 'person',
      phones: [{ number: '11 4567-8901', label: 'Celular' }],
      roles,
    },
    headers: { Origin: origin },
  })
  expect(response.status(), await response.text()).toBe(201)
  return ((await response.json()) as { id: string }).id
}

async function createProject(page: Page, customerId: string) {
  const response = await page.request.post('/api/v1/projects', {
    data: {
      request_id: randomUUID(),
      name: 'Cocina integral',
      customer_id: customerId,
      currency: 'ARS',
    },
    headers: { Origin: origin },
  })
  expect(response.status(), await response.text()).toBe(201)
  return ((await response.json()) as { project: { id: string } }).project.id
}

async function addNote(page: Page, projectId: string) {
  const note = await page.request.post(`/api/v1/projects/${projectId}/notes`, {
    data: { request_id: randomUUID(), body: 'Se midió el vano.' },
    headers: { Origin: origin },
  })
  expect(note.status(), await note.text()).toBe(201)
}

async function uploadFile(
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

// The confirmation dialog and its "Archivar", as the person does it.
async function archiveFromRecord(page: Page) {
  await page.getByRole('button', { name: 'Archivar' }).click()
  await page
    .getByRole('alertdialog')
    .getByRole('button', { name: 'Archivar' })
    .click()
}

const archivedNotice = (page: Page) =>
  page.locator('main div[tabindex="-1"]', { hasText: noticeText })

// Counts the commands of archive and the reads of money that the screen makes while the test runs.
function watchRequests(page: Page) {
  const archiveWrites: string[] = []
  const commercial = /\/(finance|receipts|adjustments|costs|payment-schedule)/u
  const moneyReads: string[] = []
  page.on('request', (request) => {
    const { pathname } = new URL(request.url())
    if (pathname.endsWith('/archive')) archiveWrites.push(request.method())
    if (commercial.test(pathname)) moneyReads.push(request.url())
  })
  return { archiveWrites, moneyReads }
}

// T-004-F501 (004/US-7.1 to US-7.3, FR-011, FR-013, INV-F8, INV-F9, ADR-034, ui.md §14.7): archive a
// project that has a note and files, see it leave the lists and enter the archived ones, retire a file from
// the archived record, and restore it with the same number and stage. Against the real binary.
test('archive a project with a note and files, retire a file while archived and restore it with the same number and stage at 320 px', async ({
  page,
}) => {
  test.setTimeout(180_000)
  await page.setViewportSize({ width: 320, height: 640 })
  await registerVerifiedAdmin(page)
  const customerId = await createParty(page, ['customer'])
  const projectId = await createProject(page, customerId)
  await addNote(page, projectId)
  await uploadFile(page, projectId, {
    name: 'foto.jpg',
    mimeType: 'image/jpeg',
    buffer: fixture('orientation-6-gps.jpg'),
  })
  await uploadFile(page, projectId, {
    name: 'plano.png',
    mimeType: 'image/png',
    buffer: fixture('small-800x400.png'),
  })
  const fileName = (await listFiles(page, projectId)).find(
    (file) => file.content_type === 'image/png',
  )!.download_name
  const { archiveWrites, moneyReads } = watchRequests(page)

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
  await expect(page.getByText('Archivaste el proyecto.')).toBeVisible()
  const notice = archivedNotice(page)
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

  // The log stays readable, nothing can be added, and a file can still be retired.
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
  await expect(page.getByText('Restauraste el proyecto.')).toBeVisible()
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

  // One archive and one restore, each sent once, and none looked at money.
  expect(archiveWrites).toEqual(['PUT', 'DELETE'])
  expect(moneyReads).toEqual([])
})

// T-004-F501 (004/US-7.3, US-1.7, P-2, P-3, ui.md §13.1, §14.7; 002/S-13, 003/S-22): the server refuses to
// restore with the customer archived or its role retired, and the stage and the customer role in use by a
// project are not removed while it is not archived. Against the real binary: no mock of the API.
test('restore is refused with the customer archived or its role retired, and 002/003 respect the projects in use', async ({
  page,
}) => {
  test.setTimeout(240_000)
  await page.setViewportSize({ width: 320, height: 640 })
  await registerVerifiedAdmin(page)
  // Supplier too: otherwise removing the customer role would be refused as the only role.
  const customerId = await createParty(page, ['customer', 'supplier'])
  const projectId = await createProject(page, customerId)
  const { archiveWrites } = watchRequests(page)

  // The project sits in a middle stage, so that stage is in use.
  const stageList = await page.request.get('/api/v1/stages')
  const stages = (
    (await stageList.json()) as {
      items: Array<{ id: string; name: string; type: string }>
    }
  ).items
  const middle = stages.find(
    (stage, index) => index > 0 && stage.type === 'open',
  )!
  const current = await page.request.get(`/api/v1/projects/${projectId}`)
  const { project } = (await current.json()) as {
    project: { revision: number }
  }
  const moved = await page.request.put(`/api/v1/projects/${projectId}/stage`, {
    data: { expected_revision: project.revision, stage_id: middle.id },
    headers: { Origin: origin },
  })
  expect(moved.status(), await moved.text()).toBe(200)

  // 002: a stage in use is not deleted.
  await page.goto('/settings/stages')
  await page
    .getByRole('button', { name: `Acciones para ${middle.name}` })
    .click()
  await page.getByRole('menuitem', { name: 'Eliminar' }).click()
  await page
    .getByRole('alertdialog')
    .getByRole('button', { name: 'Eliminar' })
    .click()
  await expect(
    page.getByText(/una etapa en uso no se puede eliminar ni cambiar de tipo/u),
  ).toBeVisible()
  const afterDelete = await page.request.get('/api/v1/stages')
  expect(
    ((await afterDelete.json()) as { items: Array<{ id: string }> }).items.map(
      (stage) => stage.id,
    ),
  ).toContain(middle.id)

  // 003: the customer role of a customer with an unarchived project is not removed.
  const removeCustomerRole = async () => {
    await page.goto(`/parties/${customerId}`)
    await page.getByRole('button', { name: 'Quitar rol de Cliente' }).click()
    await page
      .getByRole('alertdialog')
      .getByRole('button', { name: 'Quitar rol' })
      .click()
  }
  const partyRoles = async () =>
    (
      (await (
        await page.request.get(`/api/v1/parties/${customerId}`)
      ).json()) as {
        roles: Array<{ role: string }>
      }
    ).roles.map(({ role }) => role)
  await removeCustomerRole()
  await expect(
    page.getByText('No pudimos quitar el rol de cliente.'),
  ).toBeVisible()
  await expect(
    page.getByText(
      'Puede que sea su único rol o que tenga proyectos sin archivar.',
    ),
  ).toBeVisible()
  expect(await partyRoles()).toContain('customer')

  // Archived, the project no longer holds the role: it can be removed, and the record says so.
  await page.goto(`/projects/${projectId}`)
  await archiveFromRecord(page)
  await expect(page.getByText('Archivaste el proyecto.')).toBeVisible()
  await removeCustomerRole()
  await expect(page.getByText(/Le quitaste el rol de cliente/u)).toBeVisible()
  expect(await partyRoles()).not.toContain('customer')

  await page.goto(`/projects/${projectId}`)
  const roleExplanation =
    'Rol de cliente retirado: para restaurar este proyecto, primero agregá ese rol en Agenda.'
  await expect(
    page.getByText('Rol de cliente retirado', { exact: true }),
  ).toBeVisible()
  await expect(page.getByText(roleExplanation)).toBeVisible()
  await expect(
    page.getByRole('button', { name: 'Restaurar' }),
  ).toHaveAccessibleDescription(roleExplanation)
  await page.getByRole('button', { name: 'Restaurar' }).click()
  await expect(
    page.getByText('No pudimos completar esta acción.'),
  ).toBeVisible()
  await expect(
    page.getByText('Revisá el estado del proyecto y de su cliente.'),
  ).toBeVisible()
  await expect(archivedNotice(page)).toBeVisible()
  await expect(page.getByText('Restauraste el proyecto.')).toHaveCount(0)

  // The role comes back and the customer is archived: the explanation changes with the cause.
  const assigned = await page.request.put(
    `/api/v1/parties/${customerId}/roles/customer`,
    { data: {}, headers: { Origin: origin } },
  )
  expect(assigned.status(), await assigned.text()).toBe(200)
  const archivedParty = await page.request.post(
    `/api/v1/parties/${customerId}/archive`,
    { headers: { Origin: origin } },
  )
  expect(archivedParty.status(), await archivedParty.text()).toBe(200)
  await page.goto(`/projects/${projectId}`)
  const archivedExplanation =
    'Cliente archivado: para restaurar este proyecto, primero restauralo en Agenda.'
  await expect(page.getByText(archivedExplanation)).toBeVisible()
  await page.getByRole('button', { name: 'Restaurar' }).click()
  await expect(
    page.getByText('No pudimos completar esta acción.'),
  ).toBeVisible()
  await expect(archivedNotice(page)).toBeVisible()
  const party = await page.request.get(`/api/v1/parties/${customerId}`)
  expect(((await party.json()) as { archived: boolean }).archived).toBe(true)

  // The customer is restored in the Agenda and the person comes back: the record is not reread within its
  // freshness window, so it still shows the explanation, and Restaurar is still sent: the server decides.
  await page.getByRole('link', { name: 'Ver en Agenda' }).click()
  await page.getByRole('button', { name: 'Restaurar' }).click()
  await expect(page.getByRole('button', { name: 'Archivar' })).toBeVisible()
  await page.goBack()
  await expect(page.getByText(archivedExplanation)).toBeVisible()
  await page.getByRole('button', { name: 'Restaurar' }).click()
  await expect(page.getByText('Restauraste el proyecto.')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Archivar' })).toBeFocused()
  await expect(page.getByText(`${middle.name} · Abierta`)).toBeVisible()
  await expect(page.getByText(archivedExplanation)).toHaveCount(0)

  // One archive, two refused restores and the one that works: every command left once.
  expect(archiveWrites).toEqual(['PUT', 'DELETE', 'DELETE', 'DELETE'])
})
