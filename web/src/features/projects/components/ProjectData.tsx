import type { Project } from '@/api/types'
import { formatCalendarDate, formatDateTime } from '@/lib/format'

// T-004-F103 (004/§14.3): saved data; a missing value is said in words, never as zero or a made-up date.
export function ProjectData({
  project,
  timeZone,
  headingRef,
  originOngoing,
}: {
  project: Project
  // "{Cargado/Cargada:proyecto} en curso", with the company's own word.
  originOngoing: string
  timeZone: string
  headingRef: React.Ref<HTMLHeadingElement>
}) {
  const rows: Array<[string, string]> = [
    ['Dirección', project.address ?? 'Sin dirección'],
    [
      'Entrega estimada',
      project.estimated_delivery_date
        ? formatCalendarDate(project.estimated_delivery_date)
        : 'Sin fecha de entrega',
    ],
    ['Descripción', project.description ?? 'Sin descripción'],
    ['Moneda', project.currency],
    ...(project.origin === 'ongoing'
      ? ([['Origen', originOngoing]] as Array<[string, string]>)
      : []),
    ['Creado', formatDateTime(project.created_at, timeZone)],
    ['Actualizado', formatDateTime(project.updated_at, timeZone)],
  ]
  return (
    <section aria-labelledby="project-data-heading" className="space-y-3">
      <h2
        id="project-data-heading"
        ref={headingRef}
        tabIndex={-1}
        className="text-lg font-semibold"
      >
        Datos
      </h2>
      <dl className="grid min-w-0 gap-3 sm:grid-cols-[max-content_1fr]">
        {rows.map(([label, value]) => (
          <div key={label} className="contents">
            <dt className="text-muted-foreground">{label}</dt>
            <dd className="min-w-0 whitespace-pre-wrap [overflow-wrap:anywhere]">
              {value}
            </dd>
          </div>
        ))}
      </dl>
    </section>
  )
}
