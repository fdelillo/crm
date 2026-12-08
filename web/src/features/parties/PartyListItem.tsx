import { Link } from 'react-router'
import type { PartySummary } from '@/api/types'
import type { Terminology } from '@/lib/terminology'
import { partyRoleLabels } from './labels'
import { telHref, whatsAppHref } from './phones'

export function PartyListItem({
  party,
  terminology,
}: {
  party: PartySummary
  terminology: Terminology
}) {
  const roles = partyRoleLabels(terminology)
  const phone = party.primary_phone
  return (
    <li className="rounded-lg border bg-card p-4">
      <div className="space-y-2">
        <Link
          id={`party-${party.id}`}
          to={`/parties/${party.id}`}
          className="inline-flex min-h-11 items-center text-lg font-semibold text-primary underline"
        >
          {party.name}
        </Link>
        <p className="text-sm text-muted-foreground">
          {party.roles.map((role) => roles[role].singular).join(' · ')}
        </p>
        {phone ? (
          <div className="flex flex-wrap items-center gap-2">
            <span>
              {phone.number}
              {phone.label ? ` · ${phone.label}` : ''}
            </span>
            <a
              className="inline-flex min-h-11 items-center rounded-md border px-3 text-sm"
              href={telHref(phone.number)}
              aria-label={`Llamar a ${party.name}`}
            >
              Llamar
            </a>
            {phone.whatsapp_number && (
              <a
                className="inline-flex min-h-11 items-center rounded-md border px-3 text-sm"
                href={whatsAppHref(phone.whatsapp_number)}
                target="_blank"
                rel="noopener noreferrer"
                aria-label={`WhatsApp a ${party.name} (se abre en otra pestaña)`}
              >
                WhatsApp
              </a>
            )}
          </div>
        ) : party.email ? (
          <p>{party.email}</p>
        ) : null}
      </div>
    </li>
  )
}
