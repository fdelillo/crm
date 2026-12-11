import { http, HttpResponse } from 'msw'
import { describe, expect, it, vi } from 'vitest'
import { base, problemResponse } from '@/test/company'
import { server } from '@/test/msw/server'
import { isApiError } from './errors'
import { attachmentRefusals, messageForError } from './errorMessages'
import { readProjectAttachment } from './projectAttachments'
import { queryKeys } from './queryKeys'
import { toApiError } from './errors'
import { problem } from '@/test/fixtures'
import type { ErrorCode } from './types'

const projectId = '0199bada-0000-7000-8000-000000005001'
const attachmentId = '0199bada-0000-7000-8000-000000007001'
const contentUrl = `${base}/projects/${projectId}/attachments/${attachmentId}/content`
const signal = () => new AbortController().signal

const apiError = (code: ErrorCode, status: number, fields?: object[]) =>
  toApiError({
    response: new Response(null, {
      status,
      headers: { 'Content-Type': 'application/problem+json' },
    }),
    body: problem(code, status, fields ? { errors: fields as never } : {}),
  })

// T-004-F402 (004/INV-F14, ui.md §14.6): the bytes of a file are read only through the authenticated API,
// and a refusal is an error, never a file to open.
describe('reading the content of a file', () => {
  it('returns the bytes, their type and the name the server generated', async () => {
    const bytes = new Uint8Array([0x25, 0x50, 0x44, 0x46, 0x2d])
    server.use(
      http.get(contentUrl, () =>
        HttpResponse.arrayBuffer(bytes.buffer, {
          headers: {
            'Content-Type': 'application/pdf',
            'Content-Disposition': `attachment; filename=attachment-${attachmentId}.pdf`,
            'Cache-Control': 'private, no-cache',
          },
        }),
      ),
    )
    const content = await readProjectAttachment(
      projectId,
      attachmentId,
      signal(),
    )
    expect(content.contentType).toBe('application/pdf')
    expect(content.downloadName).toBe(`attachment-${attachmentId}.pdf`)
    expect(new Uint8Array(await content.blob.arrayBuffer())).toEqual(bytes)
  })

  it('asks for the bytes without the HTTP cache of the browser', async () => {
    server.use(
      http.get(contentUrl, () =>
        HttpResponse.arrayBuffer(new Uint8Array([1]).buffer, {
          headers: { 'Content-Type': 'image/png' },
        }),
      ),
    )
    // The request as the browser receives it: the cache mode is set before the network layer.
    const sent: Request[] = []
    const real = globalThis.fetch
    const spy = vi
      .spyOn(globalThis, 'fetch')
      .mockImplementation((input, init) => {
        if (input instanceof Request) sent.push(input)
        return real(input, init)
      })
    try {
      await readProjectAttachment(projectId, attachmentId, signal())
    } finally {
      spy.mockRestore()
    }
    expect(sent.map((request) => request.cache)).toEqual(['no-store'])
  })

  it('reads a quoted name too', async () => {
    server.use(
      http.get(contentUrl, () =>
        HttpResponse.arrayBuffer(new Uint8Array([1]).buffer, {
          headers: {
            'Content-Type': 'image/png',
            'Content-Disposition': 'inline; filename="attachment-x.png"',
          },
        }),
      ),
    )
    const content = await readProjectAttachment(
      projectId,
      attachmentId,
      signal(),
    )
    expect(content.downloadName).toBe('attachment-x.png')
  })

  it.each([
    ['unauthenticated', 401],
    ['forbidden', 403],
    ['not_found', 404],
    ['service_unavailable', 503],
  ] as const)(
    'turns a %s answer into an error, not into a file',
    async (code, status) => {
      server.use(http.get(contentUrl, () => problemResponse(code, status)))
      const failure = await readProjectAttachment(
        projectId,
        attachmentId,
        signal(),
      ).catch((error: unknown) => error)
      expect(isApiError(failure)).toBe(true)
      expect(failure).toMatchObject({ status, code })
    },
  )

  it('turns a lost connection into a network error', async () => {
    server.use(http.get(contentUrl, () => HttpResponse.error()))
    const failure = await readProjectAttachment(
      projectId,
      attachmentId,
      signal(),
    ).catch((error: unknown) => error)
    expect(failure).toMatchObject({ kind: 'network' })
  })
})

// T-004-F401/F402 (004/ui.md §11.3, §13.1): keys and messages of the files of a project.
describe('files of a project', () => {
  it('keeps the active list apart from the one with the retired files, under one family', () => {
    expect(queryKeys.projects.attachmentsAll('x')).toEqual([
      'projects',
      'x',
      'attachments',
    ])
    expect(queryKeys.projects.attachments('x', false)).toEqual([
      'projects',
      'x',
      'attachments',
      { includeRemoved: false },
    ])
    expect(queryKeys.projects.attachments('x', true)).toEqual([
      'projects',
      'x',
      'attachments',
      { includeRemoved: true },
    ])
  })

  it('says what was wrong with a refused upload', () => {
    expect(
      messageForError(apiError('validation_failed', 422), 'projectAttachment')
        .title,
    ).not.toBe(attachmentRefusals.empty.title)
    expect(attachmentRefusals.empty.title).toBe(
      'El archivo está vacío. Elegí otro.',
    )
    expect(attachmentRefusals.typeWarning.title).toBe(
      'Este archivo no parece ser JPEG, PNG ni PDF; puede que no lo aceptemos.',
    )
    expect(
      messageForError(apiError('payload_too_large', 413), 'projectAttachment')
        .title,
    ).toBe('El archivo supera 15 MiB. Elegí uno más chico.')
    expect(
      messageForError(
        apiError('unsupported_media_type', 415),
        'projectAttachment',
      ).title,
    ).toBe('Elegí una imagen JPEG o PNG, o un PDF.')
    expect(
      messageForError(
        apiError('validation_failed', 422, [
          { field: 'file', code: 'invalid_value' },
        ]),
        'projectAttachment',
      ).title,
    ).toBe(
      'No pudimos aceptar este archivo. Revisá que sea válido y cumpla los límites indicados.',
    )
  })

  it('names no cause for a refused upload and says a missing file is no longer available', () => {
    const conflict = messageForError(
      apiError('invalid_state', 409),
      'projectAttachment',
    )
    // The second sentence names the project, so the screen adds it from the terminology.
    expect(conflict).toEqual({
      title: 'No pudimos agregar el archivo.',
      retryable: false,
    })
    expect(
      messageForError(apiError('not_found', 404), 'projectAttachment').title,
    ).toBe('Este archivo ya no está disponible.')
    // A refused retirement does not say whose file it is.
    const forbidden = messageForError(
      apiError('forbidden', 403),
      'projectAttachment',
    )
    expect(`${forbidden.title} ${forbidden.description ?? ''}`).not.toMatch(
      /autor|subió|otra persona/iu,
    )
  })
})
