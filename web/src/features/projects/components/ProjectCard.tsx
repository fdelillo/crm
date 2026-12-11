import { memo, useId, useState, type Ref } from 'react'
import { Link } from 'react-router'
import type { Project, StageColor } from '@/api/types'
import { formatCalendarDate } from '@/lib/format'
import { isReadOnly } from '../archive'
import { stageTypeLabels, type ProjectLabels } from '../labels'

// Whole class names so Tailwind finds them; the color decorates, the words carry the meaning.
const stageDot: Record<StageColor, string> = {
  gray: 'bg-stage-gray',
  blue: 'bg-stage-blue',
  teal: 'bg-stage-teal',
  green: 'bg-stage-green',
  yellow: 'bg-stage-yellow',
  orange: 'bg-stage-orange',
  red: 'bg-stage-red',
  purple: 'bg-stage-purple',
}

// T-004-F102 (004/C-19, BR-F1, BR-F2, DD-F13): number, name, customer, delivery and stage; never an
// amount. Overdue, closed and archived come from the server. The address opens on request.
export const ProjectCard = memo(function ProjectCard({
  project,
  labels,
  linkRef,
  linkState,
  busy = false,
  onChangeStage,
}: {
  project: Project
  labels: ProjectLabels
  linkRef?: Ref<HTMLAnchorElement>
  linkState?: unknown
  // The rows belong to another combination of filters, or are being reread: no change on them yet.
  busy?: boolean
  onChangeStage?: (project: Project, trigger: HTMLButtonElement) => void
}) {
  const [addressOpen, setAddressOpen] = useState(false)
  const addressId = useId()
  const { customer, stage } = project
  return (
    <li className="min-w-0 space-y-2 rounded-lg border bg-card p-4">
      <Link
        ref={linkRef}
        to={`/projects/${project.id}`}
        state={linkState}
        className="inline-flex min-h-11 max-w-full items-center text-lg font-semibold text-primary underline [overflow-wrap:anywhere]"
      >
        {project.number} · {project.name}
      </Link>
      <p className="min-w-0 [overflow-wrap:anywhere]">{customer.name}</p>
      {(customer.archived || !customer.role_active) && (
        <p className="text-sm text-muted-foreground">
          {[
            customer.archived ? labels.customerArchived : null,
            !customer.role_active ? labels.customerRoleRetired : null,
          ]
            .filter(Boolean)
            .join(' · ')}
        </p>
      )}
      <p>
        {project.estimated_delivery_date
          ? `Entrega estimada: ${formatCalendarDate(project.estimated_delivery_date)}`
          : 'Sin fecha de entrega'}
      </p>
      <p className="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1 text-sm [overflow-wrap:anywhere]">
        <span className="inline-flex items-center gap-2">
          <span
            aria-hidden="true"
            className={`size-3 shrink-0 rounded-full ${stageDot[stage.color]}`}
          />
          {stage.name} · {stageTypeLabels[stage.type]}
        </span>
        {project.delivery_overdue && (
          <span className="font-medium text-destructive">Entrega atrasada</span>
        )}
        {project.archived && (
          <span className="font-medium text-warning">
            {labels.archivedBadge}
          </span>
        )}
        <span className="text-muted-foreground">{project.currency}</span>
      </p>
      {onChangeStage && !isReadOnly(project) && (
        <button
          type="button"
          className="mr-3 min-h-11 text-primary underline"
          aria-label={`Cambiar etapa de ${project.number}`}
          aria-disabled={busy || undefined}
          onClick={(event) => {
            if (!busy) onChangeStage(project, event.currentTarget)
          }}
        >
          Cambiar etapa
        </button>
      )}
      {project.address && (
        <div className="inline-block">
          <button
            type="button"
            className="min-h-11 text-primary underline"
            aria-expanded={addressOpen}
            aria-controls={addressId}
            aria-label={`Ver dirección de ${project.number}`}
            onClick={() => setAddressOpen((open) => !open)}
          >
            {addressOpen ? 'Ocultar dirección' : 'Ver dirección'}
          </button>
          <p
            id={addressId}
            hidden={!addressOpen}
            className="min-w-0 [overflow-wrap:anywhere]"
          >
            {project.address}
          </p>
        </div>
      )}
    </li>
  )
})
