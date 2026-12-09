import { memo } from 'react'
import { Link } from 'react-router'
import type { PartySummary } from '@/api/types'
import type { PartyRole } from '@/api/types'
import type { Ref } from 'react'
import { PhoneActions } from './PhoneActions'
import { RoleBadges } from './RoleBadges'

// T-003-F604 (003/NFR-F4): unchanged party and role-label references skip redundant row renders.
export const PartyListItem = memo(function PartyListItem({
  party,
  roleLabels,
  linkRef,
}: {
  party: PartySummary
  roleLabels: Record<PartyRole, string>
  linkRef?: Ref<HTMLAnchorElement>
}) {
  const phone = party.primary_phone
  return (
    <li className="rounded-lg border bg-card p-4">
      <div className="space-y-2">
        <Link
          id={`party-${party.id}`}
          ref={linkRef}
          to={`/parties/${party.id}`}
          className="inline-flex min-h-11 max-w-full items-center text-lg font-semibold text-primary underline [overflow-wrap:anywhere]"
        >
          {party.name}
        </Link>
        <RoleBadges
          roles={party.roles}
          labels={roleLabels}
          archived={party.archived}
        />
        {phone ? (
          <PhoneActions
            phone={phone}
            subject={party.name}
            showWhatsAppHint={false}
            showUnavailable={false}
          />
        ) : party.email ? (
          <p className="min-w-0 [overflow-wrap:anywhere]">{party.email}</p>
        ) : null}
      </div>
    </li>
  )
})
