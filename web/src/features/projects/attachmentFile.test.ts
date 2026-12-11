import { describe, expect, it } from 'vitest'
import {
  attachmentAccept,
  attachmentSizeProblem,
  attachmentTypeLabel,
  formatAttachmentDimensions,
  formatAttachmentSize,
  isDeclaredTypeAccepted,
} from './attachmentFile'

// T-004-F401 (004/NFR-F11, ui.md §14.6): what the screen can say about a chosen file before sending it.
// Only bytes and the declared type: the server decides signature and dimensions.
describe('chosen file', () => {
  it('refuses an empty file and one beyond the exact limit, and accepts the limit itself', () => {
    expect(attachmentSizeProblem(0)).toBe('empty')
    expect(attachmentSizeProblem(1)).toBeNull()
    expect(attachmentSizeProblem(15_728_640)).toBeNull()
    expect(attachmentSizeProblem(15_728_641)).toBe('too_large')
  })

  it('offers the three accepted types in the picker and judges only what the browser declares', () => {
    expect(attachmentAccept).toBe('image/jpeg,image/png,application/pdf')
    expect(isDeclaredTypeAccepted('image/jpeg')).toBe(true)
    expect(isDeclaredTypeAccepted('image/png')).toBe(true)
    expect(isDeclaredTypeAccepted('application/pdf')).toBe(true)
    // Some pickers declare nothing: the server reads the content and decides.
    expect(isDeclaredTypeAccepted('')).toBe(true)
    expect(isDeclaredTypeAccepted('image/heic')).toBe(false)
    expect(isDeclaredTypeAccepted('text/plain')).toBe(false)
  })

  it('says "1 byte" in the singular', () => {
    expect(formatAttachmentSize(1)).toBe('1 byte')
    expect(formatAttachmentSize(0)).toBe('0 bytes')
    expect(formatAttachmentSize(1_023)).toBe('1.023 bytes')
  })

  it('rounds the decimal up, so a file over the limit never reads as the limit', () => {
    expect(formatAttachmentSize(15_728_641)).toBe('15,1 MiB')
    expect(formatAttachmentSize(1_025)).toBe('1,1 KiB')
    // Just under a mebibyte reads as one, not as "1.024 KiB".
    expect(formatAttachmentSize(1_048_575)).toBe('1 MiB')
  })

  it('writes sizes, types and dimensions in words a person reads', () => {
    expect(formatAttachmentSize(900)).toBe('900 bytes')
    expect(formatAttachmentSize(2_048)).toBe('2 KiB')
    expect(formatAttachmentSize(2_456_789)).toBe('2,4 MiB')
    expect(formatAttachmentSize(15_728_640)).toBe('15 MiB')
    expect(attachmentTypeLabel('image/jpeg')).toBe('Imagen JPEG')
    expect(attachmentTypeLabel('image/png')).toBe('Imagen PNG')
    expect(attachmentTypeLabel('application/pdf')).toBe('PDF')
    expect(formatAttachmentDimensions(4000, 3000)).toBe('4.000 × 3.000 px')
    expect(formatAttachmentDimensions(null, null)).toBeNull()
  })
})
