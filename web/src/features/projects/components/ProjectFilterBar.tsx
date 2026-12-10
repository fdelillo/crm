import { useId, useState, type ReactNode } from 'react'
import type { Stage } from '@/api/types'
import { Checkbox } from '@/components/ui/checkbox'
import type { ProjectUrlFilters } from '../filters'
import type { ProjectLabels } from '../labels'

const selectClass =
  'min-h-11 w-full min-w-0 rounded-md border border-input bg-background px-3 text-base outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50'

// T-004-F102 (004/§14.1): the filters of the list. On a phone they open from a button that says how
// many are active; the state of that panel is only presentation.
export function ProjectFilterBar({
  filters,
  stages,
  labels,
  activeCount,
  customerPicker,
  onChange,
  onClear,
  showClear,
}: {
  filters: ProjectUrlFilters
  stages: readonly Stage[]
  labels: ProjectLabels
  activeCount: number
  customerPicker: ReactNode
  onChange: (patch: Partial<ProjectUrlFilters>) => void
  onClear: () => void
  showClear: boolean
}) {
  const [open, setOpen] = useState(false)
  const panelId = useId()
  const stageId = useId()
  const statusId = useId()
  const archivedId = useId()
  const overdueId = useId()
  // An id in the URL that the current stage list does not know stays selectable, never silently reset.
  const knownStage =
    filters.stage_id === null ||
    stages.some((stage) => stage.id === filters.stage_id)
  return (
    <div className="space-y-3">
      <button
        type="button"
        aria-expanded={open}
        aria-controls={panelId}
        className="min-h-11 rounded-md border px-4 lg:hidden"
        onClick={() => setOpen((value) => !value)}
      >
        {activeCount > 0 ? `Filtros (${activeCount})` : 'Filtros'}
      </button>
      <div
        id={panelId}
        className={`grid gap-4 md:grid-cols-2 ${open ? '' : 'hidden lg:grid'}`}
      >
        <div className="md:col-span-2">{customerPicker}</div>
        <div className="space-y-1">
          <label htmlFor={stageId} className="block font-medium">
            Etapa
          </label>
          <select
            id={stageId}
            className={selectClass}
            value={filters.stage_id ?? ''}
            onChange={(event) =>
              onChange({ stage_id: event.currentTarget.value || null })
            }
          >
            <option value="">Todas</option>
            {!knownStage && filters.stage_id && (
              <option value={filters.stage_id}>Etapa elegida</option>
            )}
            {stages.map((stage) => (
              <option key={stage.id} value={stage.id}>
                {stage.name}
              </option>
            ))}
          </select>
        </div>
        <div className="space-y-1">
          <label htmlFor={statusId} className="block font-medium">
            Estado
          </label>
          <select
            id={statusId}
            className={selectClass}
            value={filters.status}
            onChange={(event) =>
              onChange({
                status: event.currentTarget
                  .value as ProjectUrlFilters['status'],
              })
            }
          >
            <option value="all">{labels.statusAll}</option>
            <option value="open">{labels.statusOpen}</option>
            <option value="closed">{labels.statusClosed}</option>
          </select>
        </div>
        <div className="space-y-1">
          <label htmlFor={archivedId} className="block font-medium">
            Archivo
          </label>
          <select
            id={archivedId}
            className={selectClass}
            value={filters.archived}
            onChange={(event) =>
              onChange({
                archived: event.currentTarget
                  .value as ProjectUrlFilters['archived'],
              })
            }
          >
            <option value="exclude">{labels.archiveExclude}</option>
            <option value="include">{labels.archiveInclude}</option>
            <option value="only">{labels.archiveOnly}</option>
          </select>
        </div>
        <label
          htmlFor={overdueId}
          className="flex min-h-11 cursor-pointer items-center gap-3 self-end"
        >
          <Checkbox
            id={overdueId}
            checked={filters.overdue}
            onCheckedChange={(checked) =>
              onChange({ overdue: checked === true })
            }
          />
          <span>Solo entregas atrasadas</span>
        </label>
        {showClear && (
          <button
            type="button"
            className="min-h-11 justify-self-start rounded-md border px-4"
            onClick={onClear}
          >
            Limpiar filtros
          </button>
        )}
      </div>
    </div>
  )
}
