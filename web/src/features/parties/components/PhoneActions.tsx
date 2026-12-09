import type { Phone } from '@/api/types'
import { telHref, whatsAppHref } from '../phones'

// T-003-F202 (003/BR-F10): links use the API's validated telephone values.
export function PhoneActions({
  subject,
  accessibleName,
  phone,
  showWhatsAppHint,
  showUnavailable = true,
}: {
  subject: string
  accessibleName?: string
  phone: Phone
  showWhatsAppHint: boolean
  showUnavailable?: boolean
}) {
  return (
    <div className="flex flex-wrap items-center gap-2">
      <span>
        {phone.number}
        {phone.label ? ` · ${phone.label}` : ''}
      </span>
      <a
        className="inline-flex min-h-11 items-center rounded-md border px-3 text-sm"
        href={telHref(phone.number)}
        aria-label={
          accessibleName ? `Llamar al ${accessibleName}` : `Llamar a ${subject}`
        }
      >
        Llamar
      </a>
      {phone.whatsapp_number && (
        <a
          className="inline-flex min-h-11 items-center rounded-md border px-3 text-sm"
          href={whatsAppHref(phone.whatsapp_number)}
          target="_blank"
          rel="noopener noreferrer"
          aria-label={
            accessibleName
              ? `WhatsApp al ${accessibleName} (se abre en otra pestaña)`
              : `WhatsApp a ${subject} (se abre en otra pestaña)`
          }
        >
          WhatsApp
        </a>
      )}
      {!phone.whatsapp_number && showUnavailable && (
        <span>
          WhatsApp no disponible para este número.
          {showWhatsAppHint &&
            ' Para WhatsApp, escribilo con el código de área y sin el 15, por ejemplo 11 4567-8901.'}
        </span>
      )}
    </div>
  )
}
