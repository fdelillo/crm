import { toast } from 'sonner'
import { messageForError } from '@/api/errorMessages'
import { isApiError } from '@/api/errors'

// 002/§13.1: a failed action of a row or a button is a toast with the title and, if there is one, the description.
export function toastCatalogError(error: unknown) {
  // 401 and 403 are handled by the session layer (INV-F8): it refreshes /me and the screen follows.
  if (
    isApiError(error) &&
    (error.code === 'unauthenticated' || error.code === 'forbidden')
  )
    return
  const message = messageForError(error, 'catalogItem')
  toast(
    message.description
      ? `${message.title} ${message.description}`
      : message.title,
  )
}
