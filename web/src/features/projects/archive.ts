import type { Project } from '@/api/types'
import { isApiError } from '@/api/errors'

// T-004-F501 (004/C-25, FR-011, INV-F8): the one place that says what an archived project allows.
// These are derived from the Project the server confirmed and only decide what the screen offers: the
// server refuses the same commands on its own, so none of this is a security rule.

/** An archived project is only read: no edit, no stage change, no new note or file. */
export function isReadOnly(project: Project): boolean {
  return project.archived
}

/** Why the customer of a project does not allow reopening or restoring it, if the project says so. */
export function customerInactiveReason(
  project: Project,
): 'archived' | 'role' | null {
  if (project.customer.archived) return 'archived'
  if (!project.customer.role_active) return 'role'
  return null
}

/** Restoring needs an active customer; the server decides, the screen only explains what it already knows. */
export function restoreBlockedBy(project: Project): 'archived' | 'role' | null {
  return project.archived ? customerInactiveReason(project) : null
}

export type ArchiveOperation = 'archive' | 'restore'

/** The state the command wants is already the known one: nothing to send (the server answers a no-op). */
export function archiveAlreadyReached(
  project: Project,
  operation: ArchiveOperation,
): boolean {
  return project.archived === (operation === 'archive')
}

/** An answer that never came, or a server that failed: the command may or may not have been applied. */
export function isUncertainWrite(error: unknown): boolean {
  return (
    isApiError(error) &&
    (error.kind === 'network' || (error.status !== null && error.status >= 500))
  )
}
