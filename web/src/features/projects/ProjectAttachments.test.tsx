import { fireEvent, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { queryKeys } from '@/api/queryKeys'
import type { Attachment, SessionInfo } from '@/api/types'
import { base, problemResponse } from '@/test/company'
import { server } from '@/test/msw/server'
import { buildRenamedLabels } from '@/test/fixtures'
import { gate } from '@/test/gate'
import { nodeFile, sameBytes, useNodeMultipart } from '@/test/nodeFiles'
import {
  attachmentContentResponse,
  attachmentUuid,
  buildAttachment,
  generatedAttachments,
  serveAttachments,
  type AttachmentServerOptions,
} from '@/test/projectAttachments'
import {
  adminProjectSession,
  buildProject,
  operatorProjectSession,
  serveProjects,
  type ProjectServerOptions,
} from '@/test/projects'
import { renderApp } from '@/test/renderApp'

const project = buildProject()
const help =
  'JPEG, PNG o PDF, hasta 15 MiB (15.728.640 bytes). Imágenes de hasta 12.000 px por lado y 40 millones de píxeles. Se guarda el original y puede conservar datos de cámara o ubicación. Lo ven ambos roles de la empresa. Los comprobantes financieros se cargan en su sección protegida.'
const uncertainText = 'No pudimos confirmar si se guardó.'
const cancelledTitle = 'Dejamos de esperar la carga.'
const cancelledText =
  'Puede haberse guardado: actualizá los archivos o reintentá el mismo envío.'
const tooLarge = 'El archivo supera 15 MiB. Elegí uno más chico.'
const wrongType =
  'Este archivo no parece ser JPEG, PNG ni PDF; puede que no lo aceptemos.'
const refusedType = 'Elegí una imagen JPEG o PNG, o un PDF.'
const emptyFile = 'El archivo está vacío. Elegí otro.'
const blockedTab = 'El navegador no abrió una pestaña nueva.'
const invalidFile =
  'No pudimos aceptar este archivo. Revisá que sea válido y cumpla los límites indicados.'
const syncNotice = 'El cambio se guardó, pero no pudimos actualizar la ficha.'
const uuid = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/u

const jpeg = buildAttachment({
  id: attachmentUuid(1),
  content_type: 'image/jpeg',
  size_bytes: 2_456_789,
  width: 4000,
  height: 3000,
})
const pdf = buildAttachment({
  id: attachmentUuid(2),
  content_type: 'application/pdf',
  size_bytes: 120_000,
  width: null,
  height: null,
  created_at: '2026-11-04T12:00:00Z',
})
const png = buildAttachment({
  id: attachmentUuid(3),
  content_type: 'image/png',
  size_bytes: 900,
  width: 800,
  height: 400,
})

const photoBytes = () =>
  new Uint8Array([0xff, 0xd8, 0xff, 0xe1, 0x00, 0x10, 0x45, 0x78, 0x69, 0x66])
const photo = (name = 'foto de obra.jpg') =>
  nodeFile(photoBytes(), name, 'image/jpeg')
/** A file whose declared size is `size`, without holding that many bytes in memory. */
function sized(size: number, name = 'plano.pdf') {
  const file = nodeFile(
    new Uint8Array([0x25, 0x50, 0x44, 0x46]),
    name,
    'application/pdf',
  )
  Object.defineProperty(file, 'size', { value: size })
  return file
}

function setup(
  options: {
    session?: SessionInfo
    projectOverrides?: Parameters<typeof buildProject>[0]
    attachments?: Attachment[]
    projects?: Omit<ProjectServerOptions, 'session' | 'projects'>
  } & Omit<AttachmentServerOptions, 'session' | 'attachments'> = {},
) {
  const {
    session = adminProjectSession(),
    projectOverrides,
    attachments = [],
    projects: projectOptions,
    ...rest
  } = options
  const current = buildProject(projectOverrides)
  const projects = serveProjects({
    session,
    projects: [current],
    ...projectOptions,
  })
  const files = serveAttachments(projects, {
    session,
    attachments: { [current.id]: attachments },
    ...rest,
  })
  return { projects, files, current }
}

async function openFiles(
  user: ReturnType<typeof userEvent.setup>,
  id = project.id,
) {
  const view = renderApp([`/projects/${id}`])
  await screen.findByRole('heading', { level: 1, name: /Cocina integral/u })
  await user.click(
    within(screen.getByRole('navigation', { name: 'Secciones' })).getByRole(
      'link',
      {
        name: 'Archivos',
      },
    ),
  )
  await screen.findByRole('heading', { level: 2, name: 'Archivos' })
  return view
}
const region = () => screen.getByRole('region', { name: 'Archivos' })
const rows = () => within(region()).queryAllByRole('listitem')
const picker = () => screen.getByLabelText('Elegir archivo') as HTMLInputElement
const addButton = () => screen.getByRole('button', { name: 'Agregar archivo' })
const settle = () => new Promise((resolve) => setTimeout(resolve, 50))

let objectUrls: string[] = []
const createObjectURL = vi.fn((object: Blob | MediaSource) => {
  void object
  const url = `blob:files/${objectUrls.length + 1}`
  objectUrls.push(url)
  return url
})
const revokeObjectURL = vi.fn()

beforeEach(async () => {
  await useNodeMultipart()
  objectUrls = []
  createObjectURL.mockClear()
  revokeObjectURL.mockClear()
  vi.spyOn(URL, 'createObjectURL').mockImplementation(createObjectURL)
  vi.spyOn(URL, 'revokeObjectURL').mockImplementation(revokeObjectURL)
})
afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

// T-004-F401 (004/US-6.2, US-6.3, US-6.5, US-6.6, FR-006, FR-012, FR-013, SC-004, ADR-036, INV-F4, INV-F5,
// INV-F6, INV-F14, INV-F15, NFR-F11, ui.md §14.6): choosing, uploading and listing the files of a project.
describe('project files', () => {
  it('asks for the files only when the section is chosen and lists their metadata without reading any content', async () => {
    const user = userEvent.setup()
    const { files } = setup({ attachments: [jpeg, pdf] })
    renderApp([`/projects/${project.id}`])
    await screen.findByRole('heading', { level: 1, name: /Cocina integral/u })
    expect(files.listRequests).toEqual([])
    await user.click(screen.getByRole('link', { name: 'Archivos' }))
    expect(
      await screen.findByRole('heading', { level: 2, name: 'Archivos' }),
    ).toHaveFocus()
    await waitFor(() => expect(rows()).toHaveLength(2))
    const [first, second] = rows()
    expect(first).toHaveTextContent(jpeg.download_name)
    expect(first).toHaveTextContent('Imagen JPEG')
    expect(first).toHaveTextContent('2,4 MiB')
    expect(first).toHaveTextContent('4.000 × 3.000 px')
    expect(first).toHaveTextContent('Ana Gómez')
    expect(first).toHaveTextContent(/5\/11(\/2026)?, 12:00/u)
    expect(second).toHaveTextContent(pdf.download_name)
    expect(second).toHaveTextContent('PDF')
    expect(second).not.toHaveTextContent(/px/u)
    // Metadata only: no preview, no content read, no store key.
    expect(within(region()).queryByRole('img')).toBeNull()
    expect(files.contentRequests).toEqual([])
    const [request] = files.listRequests
    expect(request?.searchParams.get('limit')).toBe('20')
    expect(request?.searchParams.get('offset')).toBe('0')
    expect(request?.searchParams.has('include_removed')).toBe(false)
  })

  it('shows the help and offers the native picker for the three types without forcing the camera', async () => {
    const user = userEvent.setup()
    setup()
    await openFiles(user)
    expect(screen.getByText(help)).toBeVisible()
    const input = picker()
    expect(input).toHaveAttribute('type', 'file')
    expect(input).toHaveAttribute(
      'accept',
      'image/jpeg,image/png,application/pdf',
    )
    expect(input).not.toHaveAttribute('capture')
    expect(input).not.toHaveAttribute('multiple')
    expect(input).toHaveAccessibleDescription(help)
    expect(addButton()).toBeDisabled()
  })

  it('keeps its own loading, empty and error states inside the record', async () => {
    const user = userEvent.setup()
    const held = gate()
    let reads = 0
    setup({
      holdList: async () => {
        reads += 1
        if (reads === 1) await held.opened
      },
      listAnswer: () =>
        reads === 1 ? problemResponse('service_unavailable', 503) : undefined,
    })
    try {
      renderApp([`/projects/${project.id}?section=files`])
      expect(
        await screen.findByRole('region', { name: 'Cargando archivos' }),
      ).toHaveAttribute('aria-busy', 'true')
    } finally {
      held.open()
    }
    expect(
      await screen.findByText('No pudimos cargar esta información.'),
    ).toBeVisible()
    // The record is still there: the failure belongs to the section.
    expect(
      screen.getByRole('heading', { level: 1, name: /Cocina integral/u }),
    ).toBeVisible()
    await user.click(
      within(region()).getByRole('button', { name: 'Reintentar' }),
    )
    expect(await screen.findByText('Todavía no hay archivos.')).toBeVisible()
  })

  it('loads 20 files at a time with "Ver más"', async () => {
    const user = userEvent.setup()
    const { files } = setup({ attachments: generatedAttachments(25) })
    await openFiles(user)
    await waitFor(() => expect(rows()).toHaveLength(20))
    await user.click(screen.getByRole('button', { name: 'Ver más resultados' }))
    await waitFor(() => expect(rows()).toHaveLength(25))
    expect(
      files.listRequests.map((url) => url.searchParams.get('offset')),
    ).toEqual(['0', '20'])
  })

  it('refuses an empty file and one beyond 15 MiB before sending, and sends one of exactly 15 MiB', async () => {
    const user = userEvent.setup()
    const { files } = setup()
    await openFiles(user)
    await user.upload(
      picker(),
      nodeFile(new Uint8Array(0), 'vacio.pdf', 'application/pdf'),
    )
    expect(picker()).toHaveAccessibleDescription(
      expect.stringContaining(emptyFile),
    )
    expect(picker()).toHaveAttribute('aria-invalid', 'true')
    expect(addButton()).toBeDisabled()
    await user.upload(picker(), sized(15_728_641))
    expect(picker()).toHaveAccessibleDescription(
      expect.stringContaining(tooLarge),
    )
    expect(picker()).toHaveAttribute('aria-invalid', 'true')
    expect(addButton()).toBeDisabled()
    expect(files.uploads).toEqual([])
    // The exact limit is sent: real bytes, so the multipart is complete.
    await user.upload(
      picker(),
      nodeFile(new Uint8Array(15_728_640), 'plano.pdf', 'application/pdf'),
    )
    expect(screen.queryByText(tooLarge)).toBeNull()
    expect(screen.getByText(/plano\.pdf/u)).toBeVisible()
    await user.click(addButton())
    await waitFor(() => expect(files.uploads).toHaveLength(1))
  })

  it('warns about a declared type outside the three and lets the server decide', async () => {
    const user = userEvent.setup()
    const { files } = setup({
      uploadAnswer: () => problemResponse('unsupported_media_type', 415),
    })
    await openFiles(user)
    fireEvent.change(picker(), {
      target: {
        files: [nodeFile(new Uint8Array([1, 2, 3]), 'notas.txt', 'text/plain')],
      },
    })
    expect(await screen.findByText(wrongType)).toBeVisible()
    expect(addButton()).toBeEnabled()
    await user.click(addButton())
    await waitFor(() => expect(files.uploads).toHaveLength(1))
    // The server decides: its refusal replaces the warning and says what to do next.
    expect(await screen.findByText(refusedType)).toBeVisible()
    expect(screen.queryByText(wrongType)).toBeNull()
    // The selection stays so it can be inspected or changed.
    expect(screen.getByText(/notas\.txt/u)).toBeVisible()
  })

  it.each([
    [413, 'payload_too_large', tooLarge],
    [422, 'validation_failed', invalidFile],
  ] as const)(
    'keeps the selection after a %s and tells what to do next to the picker',
    async (status, code, text) => {
      const user = userEvent.setup()
      setup({
        uploadAnswer: () =>
          problemResponse(
            code,
            status,
            code === 'validation_failed'
              ? { errors: [{ field: 'file', code: 'invalid_value' }] }
              : {},
          ),
      })
      await openFiles(user)
      await user.upload(picker(), photo())
      await user.click(addButton())
      await waitFor(() =>
        expect(picker()).toHaveAccessibleDescription(
          expect.stringContaining(text),
        ),
      )
      expect(picker()).toHaveFocus()
      expect(screen.getByText(/foto de obra\.jpg/u)).toBeVisible()
    },
  )

  it('sends only the file and a request_id, with the boundary of the browser and the bytes untouched', async () => {
    const user = userEvent.setup()
    const { files, projects } = setup()
    await openFiles(user)
    const detailReads = projects.detailRequests.length
    await user.upload(picker(), photo())
    expect(screen.getByText(/foto de obra\.jpg/u)).toBeVisible()
    await user.click(addButton())
    expect(await screen.findByText('Agregaste el archivo.')).toBeVisible()
    const [upload] = files.uploads
    expect([...(upload?.parts ?? [])].sort()).toEqual(['file', 'request_id'])
    expect(upload?.requestId).toMatch(uuid)
    // The original name stays on the device; the type of the file is kept.
    expect(upload?.fileName).toBe('file')
    expect(upload?.contentType).toMatch(/^multipart\/form-data; boundary=/u)
    expect(sameBytes(upload!.bytes, photoBytes())).toBe(true)
    // The answer carries only a revision: the record and the list are read again.
    await waitFor(() => expect(rows()).toHaveLength(1))
    await waitFor(() =>
      expect(projects.detailRequests.length).toBeGreaterThan(detailReads),
    )
    expect(picker()).toHaveFocus()
    expect(screen.queryByText(/foto de obra\.jpg/u)).toBeNull()
    expect(addButton()).toBeDisabled()
  })

  it('shows an indeterminate progress, sends once on a double click and keeps the other writes waiting', async () => {
    const user = userEvent.setup()
    const held = gate()
    const { files } = setup({ holdUpload: () => held.opened })
    try {
      await openFiles(user)
      await user.upload(picker(), photo())
      await user.dblClick(addButton())
      await waitFor(() => expect(files.uploads).toHaveLength(1))
      expect(within(region()).getByText('Subiendo archivo…')).toBeVisible()
      expect(region()).not.toHaveTextContent('%')
      expect(
        screen.getByRole('button', { name: 'Cambiar etapa' }),
      ).toHaveAttribute('aria-disabled', 'true')
      await user.click(addButton())
      await settle()
      expect(files.uploads).toHaveLength(1)
    } finally {
      held.open()
    }
    expect(await screen.findByText('Agregaste el archivo.')).toBeVisible()
    expect(files.uploads).toHaveLength(1)
  })

  it('cancelling says it may have been saved, and the same upload sent again does not duplicate it', async () => {
    const user = userEvent.setup()
    const held = gate()
    const { files } = setup({
      holdUpload: (attempt) => (attempt === 1 ? held.opened : undefined),
    })
    try {
      await openFiles(user)
      await user.upload(picker(), photo())
      await user.click(addButton())
      await waitFor(() => expect(files.uploads).toHaveLength(1))
      await user.click(screen.getByRole('button', { name: 'Cancelar carga' }))
      expect(await screen.findByText(cancelledTitle)).toBeVisible()
      expect(screen.getByText(cancelledText)).toBeVisible()
      expect(screen.queryByText(/No se guardó/u)).toBeNull()
      expect(picker()).toBeDisabled()
    } finally {
      // The server went on and committed the first one.
      held.open()
    }
    await waitFor(() => expect(files.attachments[project.id]).toHaveLength(1))
    await user.click(
      screen.getByRole('button', { name: 'Reintentar el mismo envío' }),
    )
    expect(await screen.findByText('Agregaste el archivo.')).toBeVisible()
    expect(files.uploads).toHaveLength(2)
    expect(files.uploads[1]?.requestId).toBe(files.uploads[0]?.requestId)
    expect(sameBytes(files.uploads[1]!.bytes, files.uploads[0]!.bytes)).toBe(
      true,
    )
    await waitFor(() => expect(rows()).toHaveLength(1))
  })

  it.each([
    ['a lost answer', () => HttpResponse.error()],
    [
      'a failure of the store',
      () => problemResponse('service_unavailable', 503),
    ],
  ])(
    'treats %s as uncertain: nothing is sent by itself, and the same request goes again on demand',
    async (_case, failure) => {
      const user = userEvent.setup()
      const { files } = setup({
        uploadAnswer: (_upload, attempt) =>
          attempt === 1 ? failure() : undefined,
      })
      await openFiles(user)
      await user.upload(picker(), photo())
      await user.click(addButton())
      expect(await screen.findByText(uncertainText)).toBeVisible()
      const retry = screen.getByRole('button', {
        name: 'Reintentar el mismo envío',
      })
      expect(retry).toHaveFocus()
      expect(
        screen.getByRole('button', { name: 'Actualizar archivos' }),
      ).toBeVisible()
      await settle()
      expect(files.uploads).toHaveLength(1)
      await user.click(retry)
      expect(await screen.findByText('Agregaste el archivo.')).toBeVisible()
      expect(files.uploads.map((upload) => upload.requestId)).toEqual([
        files.uploads[0]?.requestId,
        files.uploads[0]?.requestId,
      ])
    },
  )

  it('choosing another file after an uncertain upload is an explicit decision and a new request', async () => {
    const user = userEvent.setup()
    const { files } = setup({
      uploadAnswer: (_upload, attempt) =>
        attempt === 1 ? HttpResponse.error() : undefined,
    })
    await openFiles(user)
    await user.upload(picker(), photo())
    await user.click(addButton())
    await screen.findByText(uncertainText)
    expect(picker()).toBeDisabled()
    // The warning describes the way out, so it is read with it (ui.md §18).
    expect(
      screen.getByRole('button', { name: 'Elegir otro archivo' }),
    ).toHaveAccessibleDescription(expect.stringContaining(cancelledText))
    await user.click(
      screen.getByRole('button', { name: 'Elegir otro archivo' }),
    )
    expect(picker()).toBeEnabled()
    expect(picker()).toHaveFocus()
    expect(screen.queryByText(/foto de obra\.jpg/u)).toBeNull()
    await user.upload(picker(), photo('otra foto.jpg'))
    await user.click(addButton())
    expect(await screen.findByText('Agregaste el archivo.')).toBeVisible()
    expect(files.uploads).toHaveLength(2)
    expect(files.uploads[1]?.requestId).not.toBe(files.uploads[0]?.requestId)
  })

  it('asks before leaving with an unconfirmed attempt, in its own words, and not for a file that was only chosen', async () => {
    const user = userEvent.setup()
    setup({
      uploadAnswer: (_upload, attempt) =>
        attempt === 1 ? HttpResponse.error() : undefined,
    })
    await openFiles(user)
    const sections = () => screen.getByRole('navigation', { name: 'Secciones' })
    // Chosen but not sent: nothing is lost by leaving.
    await user.upload(picker(), photo())
    await user.click(within(sections()).getByRole('link', { name: 'Datos' }))
    expect(screen.queryByRole('alertdialog')).toBeNull()
    expect(
      await screen.findByRole('heading', { level: 2, name: 'Datos' }),
    ).toBeVisible()
    await user.click(within(sections()).getByRole('link', { name: 'Archivos' }))
    await screen.findByRole('heading', { level: 2, name: 'Archivos' })
    await user.upload(picker(), photo())
    await user.click(addButton())
    await screen.findByText(uncertainText)
    await user.click(within(sections()).getByRole('link', { name: 'Datos' }))
    const dialog = await screen.findByRole('alertdialog', {
      name: 'El archivo todavía no está confirmado. ¿Salir igual?',
    })
    expect(dialog).toHaveTextContent(
      'Puede guardarse o haberse guardado. Si salís, no vas a poder reintentar el mismo envío: al volver, revisá los archivos antes de agregarlo de nuevo.',
    )
    await user.click(within(dialog).getByRole('button', { name: 'Quedarme' }))
    expect(screen.queryByRole('alertdialog')).toBeNull()
    expect(
      screen.getByRole('heading', { level: 2, name: 'Archivos' }),
    ).toBeVisible()
    await user.click(within(sections()).getByRole('link', { name: 'Datos' }))
    await user.click(
      within(await screen.findByRole('alertdialog')).getByRole('button', {
        name: 'Salir',
      }),
    )
    expect(
      await screen.findByRole('heading', { level: 2, name: 'Datos' }),
    ).toBeVisible()
  })

  it('a confirmed file whose record cannot be read again warns once and is not uploaded again', async () => {
    const user = userEvent.setup()
    let failing = false
    const { files } = setup({
      projects: {
        detailAnswer: () =>
          failing ? problemResponse('service_unavailable', 503) : undefined,
      },
    })
    await openFiles(user)
    failing = true
    await user.upload(picker(), photo())
    await user.click(addButton())
    // The notice, and the reason the blocked actions give, say the same.
    expect(
      await screen.findByRole('button', { name: 'Reintentar actualización' }),
    ).toBeVisible()
    expect(screen.getAllByText(syncNotice)[0]).toBeVisible()
    await waitFor(() => expect(rows()).toHaveLength(1))
    expect(files.uploads).toHaveLength(1)
    expect(
      screen.getByRole('button', { name: 'Cambiar etapa' }),
    ).toHaveAttribute('aria-disabled', 'true')
    failing = false
    await user.click(
      screen.getByRole('button', { name: 'Reintentar actualización' }),
    )
    await waitFor(() => expect(screen.queryByText(syncNotice)).toBeNull())
    expect(files.uploads).toHaveLength(1)
  })

  it('a refusal by an archived project names no cause and reads the project again, which is then read-only', async () => {
    const user = userEvent.setup()
    const { projects, files } = setup()
    await openFiles(user)
    projects.projects[0] = { ...projects.projects[0]!, archived: true }
    await user.upload(picker(), photo())
    await user.click(addButton())
    expect(
      await screen.findByText('No pudimos agregar el archivo.'),
    ).toBeVisible()
    expect(
      screen.getByText(
        'Revisá el estado del proyecto antes de volver a intentar.',
      ),
    ).toBeVisible()
    await waitFor(() =>
      expect(screen.queryByLabelText('Elegir archivo')).toBeNull(),
    )
    expect(files.uploads).toHaveLength(1)
  })

  it('names the configured project in the refusal of a new file and never says "trabajo"', async () => {
    const user = userEvent.setup()
    setup()
    server.use(
      http.get(`${base}/settings/labels`, () =>
        HttpResponse.json(buildRenamedLabels()),
      ),
    )
    await openFiles(user)
    await user.upload(picker(), photo())
    // Archived after the screen was read: the server refuses with a 409.
    server.use(
      http.post(`${base}/projects/:projectId/attachments`, () =>
        problemResponse('invalid_state', 409),
      ),
    )
    await user.click(addButton())
    expect(
      await screen.findByText('No pudimos agregar el archivo.'),
    ).toBeVisible()
    expect(
      screen.getByText(
        'Revisá el estado de la obra antes de volver a intentar.',
      ),
    ).toBeVisible()
    expect(screen.queryByText(/trabajo/iu)).toBeNull()
    // The selection stays intact for the next, separate command.
    expect(screen.getByText(/foto de obra\.jpg/u)).toBeVisible()
  })

  it('an expired session leaves through the central exit and a late answer publishes nothing', async () => {
    const user = userEvent.setup()
    const held = gate()
    const { files } = setup({
      attachments: [jpeg],
      holdUpload: () => held.opened,
      contentAnswer: () => problemResponse('unauthenticated', 401),
    })
    let view: ReturnType<typeof renderApp> | undefined
    try {
      view = await openFiles(user)
      await waitFor(() => expect(rows()).toHaveLength(1))
      await user.upload(picker(), photo())
      await user.click(addButton())
      await waitFor(() => expect(files.uploads).toHaveLength(1))
      // Another request finds the session expired while the upload is on its way.
      server.use(
        http.get(`${base}/me`, () => problemResponse('unauthenticated', 401)),
      )
      await user.click(
        screen.getByRole('button', { name: `Abrir ${jpeg.download_name}` }),
      )
      await waitFor(() =>
        expect(view!.router.state.location.pathname).toBe('/login'),
      )
    } finally {
      held.open()
    }
    await settle()
    expect(view!.router.state.location.pathname).toBe('/login')
    expect(screen.queryByText('Agregaste el archivo.')).toBeNull()
    expect(
      view!.queryClient.getQueryData(
        queryKeys.projects.attachments(project.id, false),
      ),
    ).toBeUndefined()
    expect(createObjectURL).not.toHaveBeenCalled()
  })
})

// T-004-F402 (004/US-6.4, US-6.6, US-7.2, FR-006, FR-012, SC-004, INV-F9, INV-F14, INV-F15, ui.md §14.6):
// reading a file only when asked, retiring it and the administrative view of the retired ones.
describe('opening and retiring project files', () => {
  it('opens an image only when asked, through the authenticated API, in a new tab, and releases it later', async () => {
    const user = userEvent.setup()
    const opened = vi
      .spyOn(window, 'open')
      .mockReturnValue({ opener: window } as unknown as Window)
    const { files } = setup({ attachments: [jpeg, png] })
    await openFiles(user)
    await waitFor(() => expect(rows()).toHaveLength(2))
    expect(files.contentRequests).toEqual([])
    await user.click(
      screen.getByRole('button', { name: `Abrir ${jpeg.download_name}` }),
    )
    await waitFor(() =>
      expect(opened).toHaveBeenCalledWith('blob:files/1', '_blank'),
    )
    expect(files.contentRequests).toEqual([jpeg.id])
    const blob = createObjectURL.mock.calls[0]![0] as Blob
    expect(blob.type).toBe('image/jpeg')
    expect(new TextDecoder().decode(await blob.arrayBuffer())).toBe(
      `bytes of ${jpeg.id}`,
    )
    // Opening another one replaces the first: its local address is released.
    await user.click(
      screen.getByRole('button', { name: `Abrir ${png.download_name}` }),
    )
    await waitFor(() =>
      expect(opened).toHaveBeenCalledWith('blob:files/2', '_blank'),
    )
    expect(revokeObjectURL).toHaveBeenCalledWith('blob:files/1')
    // Leaving the record releases what is left.
    await user.click(screen.getByRole('link', { name: '← Proyectos' }))
    await waitFor(() =>
      expect(revokeObjectURL).toHaveBeenCalledWith('blob:files/2'),
    )
  })

  it('offers explicit links when the browser blocks the new tab', async () => {
    const user = userEvent.setup()
    vi.spyOn(window, 'open').mockReturnValue(null)
    setup({ attachments: [jpeg] })
    await openFiles(user)
    await user.click(
      await screen.findByRole('button', {
        name: `Abrir ${jpeg.download_name}`,
      }),
    )
    const link = await screen.findByRole('link', { name: 'Abrir imagen' })
    expect(link).toHaveAttribute('href', 'blob:files/1')
    expect(link).toHaveAttribute('target', '_blank')
    expect(link).toHaveFocus()
    expect(link).toHaveAccessibleDescription(blockedTab)
    expect(screen.getByRole('link', { name: 'Descargar' })).toHaveAttribute(
      'download',
      jpeg.download_name,
    )
  })

  it('downloads a PDF with the generated name, without a viewer', async () => {
    const user = userEvent.setup()
    const opened = vi.spyOn(window, 'open')
    const downloads: Array<{ href: string; download: string }> = []
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (
      this: HTMLAnchorElement,
    ) {
      downloads.push({
        href: this.getAttribute('href') ?? '',
        download: this.download,
      })
    })
    setup({ attachments: [pdf] })
    await openFiles(user)
    await user.click(
      await screen.findByRole('button', {
        name: `Descargar ${pdf.download_name}`,
      }),
    )
    await waitFor(() =>
      expect(downloads).toEqual([
        { href: 'blob:files/1', download: pdf.download_name },
      ]),
    )
    expect(opened).not.toHaveBeenCalled()
    expect(document.querySelector('iframe, embed, object')).toBeNull()
    expect((createObjectURL.mock.calls[0]![0] as Blob).type).toBe(
      'application/pdf',
    )
  })

  it.each([
    [403, 'forbidden', 'No tenés permiso para hacer esto.'],
    [
      503,
      'service_unavailable',
      'El servicio no está disponible en este momento.',
    ],
  ] as const)(
    'a %s on reading never becomes a file and leaves the record usable',
    async (status, code, text) => {
      const user = userEvent.setup()
      const opened = vi.spyOn(window, 'open')
      setup({
        attachments: [jpeg],
        contentAnswer: () => problemResponse(code, status),
      })
      await openFiles(user)
      await user.click(
        await screen.findByRole('button', {
          name: `Abrir ${jpeg.download_name}`,
        }),
      )
      expect(await screen.findByText(text)).toBeVisible()
      expect(createObjectURL).not.toHaveBeenCalled()
      expect(opened).not.toHaveBeenCalled()
      expect(
        screen.getByRole('heading', { level: 1, name: /Cocina integral/u }),
      ).toBeVisible()
      expect(rows()).toHaveLength(1)
    },
  )

  it('a file that is no longer available loses its row and the focus goes to the notice', async () => {
    const user = userEvent.setup()
    const { files } = setup({
      attachments: [jpeg],
      contentAnswer: (id) => {
        files.attachments[project.id] = (
          files.attachments[project.id] ?? []
        ).map((item) =>
          item.id === id
            ? { ...item, removed_at: '2026-11-07T09:00:00Z' }
            : item,
        )
        return problemResponse('not_found', 404)
      },
    })
    await openFiles(user)
    await user.click(
      await screen.findByRole('button', {
        name: `Abrir ${jpeg.download_name}`,
      }),
    )
    const notice = await screen.findByText(
      'Este archivo ya no está disponible.',
    )
    await waitFor(() => expect(rows()).toHaveLength(0))
    expect(notice.closest('[tabindex="-1"]')).toHaveFocus()
    expect(createObjectURL).not.toHaveBeenCalled()
  })

  it('an expired session on reading leaves through the central exit', async () => {
    const user = userEvent.setup()
    setup({
      attachments: [jpeg],
      contentAnswer: () => problemResponse('unauthenticated', 401),
    })
    const view = await openFiles(user)
    await user.click(
      await screen.findByRole('button', {
        name: `Abrir ${jpeg.download_name}`,
      }),
    )
    await waitFor(() =>
      expect(view.router.state.location.pathname).toBe('/login'),
    )
    expect(createObjectURL).not.toHaveBeenCalled()
  })

  it('releases an opened file when the session ends', async () => {
    const user = userEvent.setup()
    vi.spyOn(window, 'open').mockReturnValue(null)
    let expired = false
    setup({
      attachments: [jpeg],
      listAnswer: () =>
        expired ? problemResponse('unauthenticated', 401) : undefined,
    })
    const view = await openFiles(user)
    await user.click(
      await screen.findByRole('button', {
        name: `Abrir ${jpeg.download_name}`,
      }),
    )
    await screen.findByRole('link', { name: 'Abrir imagen' })
    expired = true
    await user.click(
      screen.getByRole('checkbox', { name: 'Mostrar retirados' }),
    )
    await waitFor(() =>
      expect(view.router.state.location.pathname).toBe('/login'),
    )
    expect(revokeObjectURL).toHaveBeenCalledWith('blob:files/1')
  })

  it('a read that began before a retirement made in another session may finish, and the retired file offers no other read', async () => {
    const user = userEvent.setup()
    const opened = vi
      .spyOn(window, 'open')
      .mockReturnValue({ opener: window } as unknown as Window)
    const held = gate()
    const { files } = setup({
      attachments: [jpeg, png],
      // The server authorized this read before the retirement: its bytes still arrive.
      contentAnswer: async () => {
        await held.opened
        return attachmentContentResponse(jpeg)
      },
    })
    try {
      await openFiles(user)
      await user.click(
        await screen.findByRole('button', {
          name: `Abrir ${jpeg.download_name}`,
        }),
      )
      await waitFor(() => expect(files.contentRequests).toHaveLength(1))
      // Someone else retires it; this screen only learns when it reads the list again.
      files.attachments[project.id] = [
        { ...jpeg, removed_at: '2026-11-07T09:00:00Z' },
        png,
      ]
    } finally {
      held.open()
    }
    await waitFor(() => expect(opened).toHaveBeenCalledTimes(1))
    expect(files.contentRequests).toEqual([jpeg.id])
  })

  it('retiring a file in this screen cancels its read in progress: nothing opens afterwards', async () => {
    const user = userEvent.setup()
    const opened = vi
      .spyOn(window, 'open')
      .mockReturnValue({ opener: window } as unknown as Window)
    const held = gate()
    const { files } = setup({
      attachments: [jpeg, png],
      contentAnswer: async () => {
        await held.opened
        return attachmentContentResponse(jpeg)
      },
    })
    try {
      await openFiles(user)
      await user.click(
        await screen.findByRole('button', {
          name: `Abrir ${jpeg.download_name}`,
        }),
      )
      await waitFor(() => expect(files.contentRequests).toHaveLength(1))
      await user.click(
        screen.getByRole('button', { name: `Retirar ${jpeg.download_name}` }),
      )
      await user.click(
        within(screen.getByRole('alertdialog')).getByRole('button', {
          name: 'Retirar',
        }),
      )
      await waitFor(() => expect(rows()).toHaveLength(1))
    } finally {
      held.open()
    }
    await settle()
    expect(opened).not.toHaveBeenCalled()
    expect(createObjectURL).not.toHaveBeenCalled()
    expect(screen.queryByRole('link', { name: 'Abrir imagen' })).toBeNull()
    expect(
      screen.queryByRole('button', { name: `Abrir ${jpeg.download_name}` }),
    ).toBeNull()
  })

  it('releases the local copy of a blocked opening when the list shows the file retired', async () => {
    const user = userEvent.setup()
    vi.spyOn(window, 'open').mockReturnValue(null)
    const { files } = setup({ attachments: [jpeg, png] })
    await openFiles(user)
    await user.click(
      await screen.findByRole('button', {
        name: `Abrir ${jpeg.download_name}`,
      }),
    )
    expect(
      await screen.findByRole('link', { name: 'Abrir imagen' }),
    ).toBeVisible()
    expect(revokeObjectURL).not.toHaveBeenCalled()
    // Retired in another session: this screen finds out when the list is read again, here after a new file.
    files.attachments[project.id] = [
      { ...jpeg, removed_at: '2026-11-07T09:00:00Z' },
      png,
    ]
    await user.upload(picker(), photo())
    await user.click(addButton())
    expect(await screen.findByText('Agregaste el archivo.')).toBeVisible()
    await waitFor(() =>
      expect(revokeObjectURL).toHaveBeenCalledWith('blob:files/1'),
    )
    expect(screen.queryByRole('link', { name: 'Abrir imagen' })).toBeNull()
  })

  it('shows Retirar only where the server allows it, asks first and hands the focus to the next file', async () => {
    const user = userEvent.setup()
    const first = buildAttachment({ id: attachmentUuid(11), can_remove: true })
    const middle = buildAttachment({
      id: attachmentUuid(12),
      can_remove: false,
      author: { id: attachmentUuid(99), name: 'Otra persona' },
    })
    const last = buildAttachment({ id: attachmentUuid(13), can_remove: true })
    const { files } = setup({
      session: operatorProjectSession(),
      attachments: [first, middle, last],
    })
    await openFiles(user)
    await waitFor(() => expect(rows()).toHaveLength(3))
    expect(
      screen.queryByRole('button', { name: `Retirar ${middle.download_name}` }),
    ).toBeNull()
    const trigger = screen.getByRole('button', {
      name: `Retirar ${first.download_name}`,
    })
    await user.click(trigger)
    const dialog = screen.getByRole('alertdialog', {
      name: '¿Retirar este archivo?',
    })
    expect(dialog).toHaveTextContent(
      'Deja de estar disponible en el proyecto. Se conserva la referencia de su retiro.',
    )
    await user.click(within(dialog).getByRole('button', { name: 'Cancelar' }))
    await waitFor(() => expect(trigger).toHaveFocus())
    expect(files.removals).toEqual([])

    await user.click(trigger)
    await user.click(
      within(screen.getByRole('alertdialog')).getByRole('button', {
        name: 'Retirar',
      }),
    )
    expect(await screen.findByText('Retiraste el archivo.')).toBeVisible()
    expect(files.removals).toEqual([first.id])
    await waitFor(() => expect(rows()).toHaveLength(2))
    // The next file receives the focus.
    await waitFor(() =>
      expect(screen.getByText(middle.download_name)).toHaveFocus(),
    )

    // Retiring the last one sends the focus to the previous file.
    await user.click(
      screen.getByRole('button', { name: `Retirar ${last.download_name}` }),
    )
    await user.click(
      within(screen.getByRole('alertdialog')).getByRole('button', {
        name: 'Retirar',
      }),
    )
    await waitFor(() => expect(rows()).toHaveLength(1))
    await waitFor(() =>
      expect(screen.getByText(middle.download_name)).toHaveFocus(),
    )
  })

  it('names the configured project in the confirmation', async () => {
    const user = userEvent.setup()
    setup({ attachments: [jpeg] })
    server.use(
      http.get(`${base}/settings/labels`, () =>
        HttpResponse.json(buildRenamedLabels()),
      ),
    )
    await openFiles(user)
    await user.click(
      await screen.findByRole('button', {
        name: `Retirar ${jpeg.download_name}`,
      }),
    )
    expect(screen.getByRole('alertdialog')).toHaveTextContent(
      'Deja de estar disponible en la obra. Se conserva la referencia de su retiro.',
    )
  })

  it('retiring the only file hands the focus to the heading of the section', async () => {
    const user = userEvent.setup()
    setup({ attachments: [jpeg] })
    await openFiles(user)
    await user.click(
      await screen.findByRole('button', {
        name: `Retirar ${jpeg.download_name}`,
      }),
    )
    await user.click(
      within(screen.getByRole('alertdialog')).getByRole('button', {
        name: 'Retirar',
      }),
    )
    expect(await screen.findByText('Todavía no hay archivos.')).toBeVisible()
    await waitFor(() =>
      expect(
        screen.getByRole('heading', { level: 2, name: 'Archivos' }),
      ).toHaveFocus(),
    )
  })

  it('a refused retirement becomes a notice that names no author, and its action goes away', async () => {
    const user = userEvent.setup()
    setup({
      session: operatorProjectSession(),
      attachments: [jpeg, png],
      removeAnswer: () => problemResponse('forbidden', 403),
    })
    await openFiles(user)
    await user.click(
      await screen.findByRole('button', {
        name: `Retirar ${jpeg.download_name}`,
      }),
    )
    await user.click(
      within(screen.getByRole('alertdialog')).getByRole('button', {
        name: 'Retirar',
      }),
    )
    const notice = await screen.findByText('No tenés permiso para hacer esto.')
    await waitFor(() => expect(notice.closest('[tabindex="-1"]')).toHaveFocus())
    expect(region()).not.toHaveTextContent(/autor|subió/iu)
    expect(
      screen.queryByRole('button', { name: `Retirar ${jpeg.download_name}` }),
    ).toBeNull()
    expect(rows()).toHaveLength(2)
  })

  it('a file already gone when retiring leaves its row and the focus falls back the same way', async () => {
    const user = userEvent.setup()
    const { files } = setup({
      attachments: [jpeg, png],
      // Someone else retired it a moment before.
      removeAnswer: (id) => {
        files.attachments[project.id] = (
          files.attachments[project.id] ?? []
        ).map((item) =>
          item.id === id
            ? { ...item, removed_at: '2026-11-07T09:00:00Z' }
            : item,
        )
        return problemResponse('not_found', 404)
      },
    })
    await openFiles(user)
    await user.click(
      await screen.findByRole('button', {
        name: `Retirar ${jpeg.download_name}`,
      }),
    )
    await user.click(
      within(screen.getByRole('alertdialog')).getByRole('button', {
        name: 'Retirar',
      }),
    )
    expect(
      await screen.findByText('Este archivo ya no está disponible.'),
    ).toBeVisible()
    await waitFor(() =>
      expect(screen.queryByText(jpeg.download_name)).toBeNull(),
    )
    await waitFor(() =>
      expect(screen.getByText(png.download_name)).toHaveFocus(),
    )
  })

  it('retires a file of an archived project without restoring it, and never offers to add one', async () => {
    const user = userEvent.setup()
    const { files } = setup({
      projectOverrides: { archived: true },
      attachments: [jpeg],
    })
    await openFiles(user)
    await waitFor(() => expect(rows()).toHaveLength(1))
    expect(screen.queryByLabelText('Elegir archivo')).toBeNull()
    expect(screen.queryByRole('button', { name: 'Agregar archivo' })).toBeNull()
    await user.click(
      screen.getByRole('button', { name: `Retirar ${jpeg.download_name}` }),
    )
    await user.click(
      within(screen.getByRole('alertdialog')).getByRole('button', {
        name: 'Retirar',
      }),
    )
    expect(await screen.findByText('Todavía no hay archivos.')).toBeVisible()
    expect(files.removals).toEqual([jpeg.id])
  })

  it('never shows the retired files to an operator nor asks for them', async () => {
    const user = userEvent.setup()
    const { files } = setup({
      session: operatorProjectSession(),
      attachments: [jpeg],
    })
    await openFiles(user)
    await waitFor(() => expect(rows()).toHaveLength(1))
    expect(
      screen.queryByRole('checkbox', { name: 'Mostrar retirados' }),
    ).toBeNull()
    expect(
      files.listRequests.every(
        (url) => !url.searchParams.has('include_removed'),
      ),
    ).toBe(true)
  })

  it('lets an administrator see the retired files, without a link, and retry a pending cleanup', async () => {
    const user = userEvent.setup()
    const pending = buildAttachment({
      id: attachmentUuid(21),
      removed_at: '2026-11-07T09:00:00Z',
      cleanup_pending: true,
    })
    const done = buildAttachment({
      id: attachmentUuid(22),
      content_type: 'application/pdf',
      width: null,
      height: null,
      removed_at: '2026-11-07T10:00:00Z',
    })
    const { files } = setup({
      attachments: [jpeg, pending, done],
      cleanupStaysPending: true,
    })
    await openFiles(user)
    await waitFor(() => expect(rows()).toHaveLength(1))
    await user.click(
      screen.getByRole('checkbox', { name: 'Mostrar retirados' }),
    )
    await waitFor(() => expect(rows()).toHaveLength(3))
    expect(files.listRequests.at(-1)?.searchParams.get('include_removed')).toBe(
      'true',
    )
    const [, pendingRow, doneRow] = rows()
    expect(pendingRow).toHaveTextContent('Retirado; limpieza pendiente')
    expect(doneRow).toHaveTextContent('Retirado')
    expect(doneRow).not.toHaveTextContent('limpieza pendiente')
    for (const row of [pendingRow!, doneRow!]) {
      expect(
        within(row).queryByRole('button', {
          name: /^(Abrir|Descargar|Retirar) /u,
        }),
      ).toBeNull()
      expect(within(row).queryByRole('link')).toBeNull()
    }
    expect(
      within(doneRow!).queryByRole('button', { name: /Reintentar limpieza/u }),
    ).toBeNull()
    const reads = files.listRequests.length
    await user.click(
      within(pendingRow!).getByRole('button', {
        name: `Reintentar limpieza ${pending.download_name}`,
      }),
    )
    expect(
      await screen.findByText(
        'La solicitud de limpieza terminó; actualizá para comprobar su estado.',
      ),
    ).toBeVisible()
    expect(files.removals).toEqual([pending.id])
    await waitFor(() =>
      expect(files.listRequests.length).toBeGreaterThan(reads),
    )
    // The server still reports the cleanup as pending: nothing claims it was erased.
    expect(rows()[1]).toHaveTextContent('Retirado; limpieza pendiente')
    expect(region()).not.toHaveTextContent(/eliminad|borrad/iu)
  })
})
