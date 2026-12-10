import type { Project } from '@/api/types'
import { formatCalendarDate } from '@/lib/format'
import { stageTypeLabels, type ProjectLabels } from '../labels'

// T-004-F103 (004/S-26, BR-F2): customer, stage and delivery as the server states them.
export function ProjectSummary({
  project,
  labels,
}: {
  project: Project
  labels: ProjectLabels
}) {
  const { customer, stage } = project
  return (
    <div className="mb-6 min-w-0 space-y-2 [overflow-wrap:anywhere]">
      <p>
        <span className="text-muted-foreground">{labels.customer}: </span>
        <span>{customer.name}</span>
      </p>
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
      <p className="font-medium">
        {stage.name} · {stageTypeLabels[stage.type]}
      </p>
      <p>
        {project.estimated_delivery_date
          ? `Entrega estimada: ${formatCalendarDate(project.estimated_delivery_date)}`
          : 'Sin fecha de entrega'}
      </p>
      {project.delivery_overdue && (
        <p className="font-medium text-destructive">Entrega atrasada</p>
      )}
    </div>
  )
}
