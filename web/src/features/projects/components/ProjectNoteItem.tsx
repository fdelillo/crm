import { memo, type Ref } from 'react'
import { formatDateTime } from '@/lib/format'

// T-004-F604 (004/NFR-F4): primitive props stay stable when a refreshed page prepends a new note.
export const ProjectNoteItem = memo(function ProjectNoteItem({
  body,
  authorName,
  createdAt,
  timeZone,
  bodyRef,
}: {
  body: string
  authorName: string
  createdAt: string
  timeZone: string
  // Participates in memo comparison: formatDateTime reads the current company year implicitly.
  currentYear: string
  bodyRef?: Ref<HTMLParagraphElement>
}) {
  return (
    <li className="min-w-0 space-y-1 rounded-lg border bg-card p-3 [overflow-wrap:anywhere]">
      <p
        ref={bodyRef}
        tabIndex={bodyRef !== undefined ? -1 : undefined}
        className="whitespace-pre-wrap"
      >
        {body}
      </p>
      <p className="text-sm text-muted-foreground">
        {authorName} · {formatDateTime(createdAt, timeZone)}
      </p>
    </li>
  )
})
