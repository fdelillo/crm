import { useInfiniteQuery } from '@tanstack/react-query'
import { api } from './client'
import { unwrap, type ApiError } from './errors'
import { queryKeys } from './queryKeys'
import type { Attachment, AttachmentList } from './types'

const PAGE_SIZE = 20

// T-004-F401 (004/C-24, ui.md §11.2/§11.3): the files of one project, newest first, pages of 20 and an
// offset of pages received. include_removed is sent only when asked (an administrator's view); the
// default list is a separate cache entry so the two never mix.
export function useProjectAttachments(
  id: string,
  includeRemoved: boolean,
  { enabled = true }: { enabled?: boolean } = {},
) {
  return useInfiniteQuery<AttachmentList, ApiError>({
    queryKey: queryKeys.projects.attachments(id, includeRemoved),
    queryFn: async ({ pageParam, signal }) =>
      unwrap(
        await api.GET('/projects/{projectId}/attachments', {
          params: {
            path: { projectId: id },
            query: {
              limit: PAGE_SIZE,
              offset: pageParam as number,
              ...(includeRemoved ? { include_removed: true } : {}),
            },
          },
          signal,
        }),
      ),
    initialPageParam: 0,
    getNextPageParam: (lastPage, pages) =>
      lastPage.has_more ? pages.length * PAGE_SIZE : undefined,
    enabled,
    staleTime: 30_000,
  })
}

// Concurrent changes can make offset pages overlap; keep the first appearance in server order.
export function flattenAttachments(
  pages: readonly AttachmentList[] | undefined,
): Attachment[] {
  const seen = new Set<string>()
  const items: Attachment[] = []
  for (const page of pages ?? [])
    for (const item of page.items) {
      if (seen.has(item.id)) continue
      seen.add(item.id)
      items.push(item)
    }
  return items
}

export interface AttachmentContent {
  blob: Blob
  downloadName: string
  contentType: string
}

// The generated name the server put in Content-Disposition (quoted or not).
function dispositionName(header: string | null): string | null {
  const match = header && /filename\s*=\s*"?([^";]+)"?/iu.exec(header)
  return match?.[1]?.trim() || null
}

// T-004-F402 (004/INV-F14, DD-F11, ui.md §14.6): the bytes of a file, read only by an explicit action of
// the person, through the same authenticated API. A refusal (401/403/404/503) is normalized into an
// ApiError before anything becomes a Blob, so a Problem is never opened as if it were the file. The
// bytes are returned to the caller and never kept in a cache or in storage.
export async function readProjectAttachment(
  projectId: string,
  attachmentId: string,
  signal: AbortSignal,
): Promise<AttachmentContent> {
  const result = await api.GET(
    '/projects/{projectId}/attachments/{attachmentId}/content',
    {
      params: { path: { projectId, attachmentId } },
      parseAs: 'blob',
      // The original must not stay in the HTTP cache of the browser after the session (004/INV-F14, DD-F19).
      cache: 'no-store',
      signal,
    },
  )
  const blob = unwrap(result) as unknown as Blob
  return {
    blob,
    contentType:
      result.response.headers.get('Content-Type')?.split(';')[0]?.trim() ??
      blob.type,
    downloadName:
      dispositionName(result.response.headers.get('Content-Disposition')) ??
      `attachment-${attachmentId}`,
  }
}
