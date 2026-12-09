import type { PartyRole } from '@/api/types'

// T-003-F202 (003/BR-F1, BR-F21): show only caller-supplied visible role names.
export function RoleBadges({
  roles,
  labels,
  archived = false,
}: {
  roles: readonly PartyRole[]
  labels: Record<PartyRole, string>
  archived?: boolean
}) {
  const badges = roles.map((role) => labels[role])
  if (archived) badges.push('Archivado')
  return (
    <p className="min-w-0 text-sm text-muted-foreground [overflow-wrap:anywhere]">
      {badges.join(' · ')}
    </p>
  )
}
