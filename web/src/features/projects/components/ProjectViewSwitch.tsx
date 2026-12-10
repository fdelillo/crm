// T-004-F201 (004/§3, §14.1): Tablero and Lista are two presentations of the same filtered resource.
const views = [
  { value: 'board', label: 'Tablero' },
  { value: 'list', label: 'Lista' },
] as const

export function ProjectViewSwitch({
  view,
  onChange,
}: {
  view: 'board' | 'list'
  onChange: (view: 'board' | 'list') => void
}) {
  return (
    <div role="group" aria-label="Vista" className="flex gap-2">
      {views.map(({ value, label }) => (
        <button
          key={value}
          type="button"
          aria-pressed={view === value}
          className="min-h-11 min-w-11 rounded-md border px-4 aria-pressed:bg-primary aria-pressed:text-primary-foreground"
          onClick={() => onChange(value)}
        >
          {label}
        </button>
      ))}
    </div>
  )
}
