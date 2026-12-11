import { http, HttpResponse } from 'msw'
import type { Attachment, SessionInfo } from '@/api/types'
import { base, problemResponse } from '@/test/company'
import { server } from '@/test/msw/server'
import { adminProjectSession, type ProjectServer } from '@/test/projects'

// T-004-F401/F402 (004/C-24, ADR-036): synthetic files of a project, answered at the HTTP edge with the
// rules of the contract: one file and one request_id per upload, the same request_id answers the same
// file, the generated name, retirement by author or administrator and include_removed only for settings.manage.
const timestamp = '2026-11-05T15:00:00Z'
export const attachmentUuid = (n: number) =>
  `0199bada-0000-7000-8000-${String(n + 7_000).padStart(12, '0')}`

const extensions: Record<Attachment['content_type'], string> = {
  'image/jpeg': 'jpg',
  'image/png': 'png',
  'application/pdf': 'pdf',
}

export function buildAttachment(
  overrides: Partial<Attachment> = {},
): Attachment {
  const id = overrides.id ?? attachmentUuid(1)
  const contentType = overrides.content_type ?? 'image/jpeg'
  return {
    id,
    content_type: contentType,
    size_bytes: 2_456_789,
    width: contentType === 'application/pdf' ? null : 4000,
    height: contentType === 'application/pdf' ? null : 3000,
    download_name: `attachment-${id}.${extensions[contentType]}`,
    author: { id: '0199bada-0000-7000-8000-000000000a01', name: 'Ana Gómez' },
    can_remove: true,
    created_at: timestamp,
    removed_at: null,
    cleanup_pending: false,
    ...overrides,
  }
}

/** `count` active files, newest first, as the server lists them. */
export function generatedAttachments(count: number): Attachment[] {
  return Array.from({ length: count }, (_, index) =>
    buildAttachment({ id: attachmentUuid(100 + index) }),
  )
}

export interface UploadRecord {
  projectId: string
  parts: string[]
  requestId: string
  /** The file name the multipart part carries: the original one must not leave the device. */
  fileName: string | null
  bytes: Uint8Array
  contentType: string | null
}

export interface AttachmentServerOptions {
  session?: SessionInfo
  /** Files by project id, newest first; a retired one has removed_at. */
  attachments?: Record<string, Attachment[]>
  holdList?: (url: URL) => Promise<void> | void
  listAnswer?: (
    url: URL,
  ) => Response | Promise<Response | undefined> | undefined
  /** Holds each upload after it was recorded, before the answer. */
  holdUpload?: (attempt: number) => Promise<void> | void
  uploadAnswer?: (
    upload: UploadRecord,
    attempt: number,
  ) => Response | Promise<Response | undefined> | undefined
  holdRemove?: (attachmentId: string) => Promise<void> | void
  removeAnswer?: (
    attachmentId: string,
    attempt: number,
  ) => Response | Promise<Response | undefined> | undefined
  /** Whether the physical cleanup of a retirement stays pending (default: it does not). */
  cleanupStaysPending?: boolean
  contentAnswer?: (
    attachmentId: string,
  ) => Response | Promise<Response | undefined> | undefined
  /** The bytes each file serves; by default a few bytes that name the file. */
  contentBytes?: (attachment: Attachment) => Uint8Array<ArrayBuffer>
}

export interface AttachmentServer {
  attachments: Record<string, Attachment[]>
  listRequests: URL[]
  uploads: UploadRecord[]
  removals: string[]
  contentRequests: string[]
}

export function serveAttachments(
  projects: ProjectServer,
  options: AttachmentServerOptions = {},
): AttachmentServer {
  const session = options.session ?? adminProjectSession()
  const state: AttachmentServer = {
    attachments: Object.fromEntries(
      Object.entries(options.attachments ?? {}).map(([id, rows]) => [
        id,
        [...rows],
      ]),
    ),
    listRequests: [],
    uploads: [],
    removals: [],
    contentRequests: [],
  }
  const byRequest = new Map<string, Attachment>()
  const isAdmin = session.permissions.includes('settings.manage')
  const find = (projectId: string, attachmentId: string) =>
    (state.attachments[projectId] ?? []).find(
      (item) => item.id === attachmentId,
    )
  const bump = (projectId: string) => {
    const index = projects.projects.findIndex((item) => item.id === projectId)
    const current = projects.projects[index]
    if (!current) return 1
    projects.projects[index] = { ...current, revision: current.revision + 1 }
    return current.revision + 1
  }
  server.use(
    http.get(
      `${base}/projects/:projectId/attachments`,
      async ({ params, request }) => {
        const url = new URL(request.url)
        state.listRequests.push(url)
        await options.holdList?.(url)
        const answer = await options.listAnswer?.(url)
        if (answer) return answer
        const id = String(params.projectId)
        if (!projects.projects.some((item) => item.id === id))
          return problemResponse('not_found', 404)
        const includeRemoved =
          url.searchParams.get('include_removed') === 'true'
        if (includeRemoved && !isAdmin) return problemResponse('forbidden', 403)
        const rows = (state.attachments[id] ?? []).filter(
          (item) => includeRemoved || item.removed_at === null,
        )
        const limit = Number(url.searchParams.get('limit') ?? 20)
        const offset = Number(url.searchParams.get('offset') ?? 0)
        return HttpResponse.json({
          items: rows.slice(offset, offset + limit),
          has_more: rows.length > offset + limit,
        })
      },
    ),
    http.post(
      `${base}/projects/:projectId/attachments`,
      async ({ params, request }) => {
        const projectId = String(params.projectId)
        const form = await request.formData()
        const file = form.get('file') as File | null
        const record: UploadRecord = {
          projectId,
          parts: [...(form as unknown as Iterable<[string, unknown]>)].map(
            ([key]) => key,
          ),
          requestId: String(form.get('request_id') ?? ''),
          fileName: file?.name ?? null,
          bytes: file
            ? new Uint8Array(await file.arrayBuffer())
            : new Uint8Array(),
          contentType: request.headers.get('Content-Type'),
        }
        state.uploads.push(record)
        const attempt = state.uploads.length
        await options.holdUpload?.(attempt)
        const answer = await options.uploadAnswer?.(record, attempt)
        if (answer) return answer
        const project = projects.projects.find((item) => item.id === projectId)
        if (!project) return problemResponse('not_found', 404)
        const previous = byRequest.get(record.requestId)
        if (previous)
          return HttpResponse.json(
            { attachment: previous, project_revision: project.revision },
            { status: 201 },
          )
        if (project.archived) return problemResponse('invalid_state', 409)
        const type = (file?.type || 'image/jpeg') as Attachment['content_type']
        const created = buildAttachment({
          id: attachmentUuid(500 + attempt),
          content_type: type,
          size_bytes: record.bytes.length || 1,
          author: { id: session.user.id, name: session.user.name },
          created_at: '2026-11-06T10:00:00Z',
        })
        byRequest.set(record.requestId, created)
        state.attachments[projectId] = [
          created,
          ...(state.attachments[projectId] ?? []),
        ]
        return HttpResponse.json(
          { attachment: created, project_revision: bump(projectId) },
          { status: 201 },
        )
      },
    ),
    http.delete(
      `${base}/projects/:projectId/attachments/:attachmentId`,
      async ({ params }) => {
        const projectId = String(params.projectId)
        const attachmentId = String(params.attachmentId)
        state.removals.push(attachmentId)
        await options.holdRemove?.(attachmentId)
        const answer = await options.removeAnswer?.(
          attachmentId,
          state.removals.length,
        )
        if (answer) return answer
        const current = find(projectId, attachmentId)
        if (!current) return problemResponse('not_found', 404)
        if (!current.can_remove && !isAdmin)
          return problemResponse('forbidden', 403)
        if (current.removed_at === null)
          state.attachments[projectId] = (
            state.attachments[projectId] ?? []
          ).map((item) =>
            item.id === attachmentId
              ? {
                  ...item,
                  removed_at: '2026-11-07T09:00:00Z',
                  cleanup_pending: options.cleanupStaysPending ?? false,
                }
              : item,
          )
        return new HttpResponse(null, { status: 204 })
      },
    ),
    http.get(
      `${base}/projects/:projectId/attachments/:attachmentId/content`,
      async ({ params }) => {
        const projectId = String(params.projectId)
        const attachmentId = String(params.attachmentId)
        state.contentRequests.push(attachmentId)
        const answer = await options.contentAnswer?.(attachmentId)
        if (answer) return answer
        const current = find(projectId, attachmentId)
        if (!current || current.removed_at !== null)
          return problemResponse('not_found', 404)
        return attachmentContentResponse(
          current,
          options.contentBytes?.(current),
        )
      },
    ),
  )
  return state
}

/** The answer of the content route for a file: its bytes with the headers of the contract. */
export function attachmentContentResponse(
  attachment: Attachment,
  bytes: Uint8Array<ArrayBuffer> = new TextEncoder().encode(
    `bytes of ${attachment.id}`,
  ),
) {
  return new HttpResponse(bytes, {
    headers: {
      'Content-Type': attachment.content_type,
      'Content-Disposition': `${
        attachment.content_type === 'application/pdf' ? 'attachment' : 'inline'
      }; filename=${attachment.download_name}`,
      'Cache-Control': 'private, no-cache',
      ETag: `"${attachment.id}"`,
      'X-Content-Type-Options': 'nosniff',
    },
  })
}
