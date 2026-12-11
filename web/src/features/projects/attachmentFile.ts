import type { Attachment } from '@/api/types'

// T-004-F401 (004/NFR-F11, P-5, ui.md §14.6): what the screen may judge about a chosen file before sending
// it. Only its bytes and the type the browser declares; the signature and the dimensions are the server's.
export const ATTACHMENT_MAX_BYTES = 15_728_640
const acceptedTypes: readonly Attachment['content_type'][] = [
  'image/jpeg',
  'image/png',
  'application/pdf',
]
export const attachmentAccept = acceptedTypes.join(',')

export function attachmentSizeProblem(
  size: number,
): 'empty' | 'too_large' | null {
  if (size <= 0) return 'empty'
  if (size > ATTACHMENT_MAX_BYTES) return 'too_large'
  return null
}

// A picker that declares nothing leaves the decision to the server, which reads the content.
export function isDeclaredTypeAccepted(type: string): boolean {
  return type === '' || (acceptedTypes as readonly string[]).includes(type)
}

const decimal = new Intl.NumberFormat('es-AR', { maximumFractionDigits: 1 })
const integer = new Intl.NumberFormat('es-AR', { maximumFractionDigits: 0 })

// One decimal at most, rounded up: a file over the limit never reads as "15 MiB". Dividing by a power of
// two and multiplying by ten is exact here, so no value lands a hair above its decimal.
const roundUp = (value: number) => Math.ceil(value * 10) / 10

// Binary units, the same ones the help uses for the limit (15 MiB).
export function formatAttachmentSize(bytes: number): string {
  if (bytes < 1024)
    return `${integer.format(bytes)} ${bytes === 1 ? 'byte' : 'bytes'}`
  const kib = roundUp(bytes / 1024)
  if (kib < 1024) return `${decimal.format(kib)} KiB`
  return `${decimal.format(roundUp(bytes / (1024 * 1024)))} MiB`
}

const typeLabels: Record<Attachment['content_type'], string> = {
  'image/jpeg': 'Imagen JPEG',
  'image/png': 'Imagen PNG',
  'application/pdf': 'PDF',
}
export function attachmentTypeLabel(type: Attachment['content_type']): string {
  return typeLabels[type]
}

export function formatAttachmentDimensions(
  width: number | null,
  height: number | null,
): string | null {
  if (width === null || height === null) return null
  return `${integer.format(width)} × ${integer.format(height)} px`
}
