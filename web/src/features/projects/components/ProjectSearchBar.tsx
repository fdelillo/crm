import { Search } from 'lucide-react'
import { useId } from 'react'

const MAX_CODE_POINTS = 120

// T-004-F102 (004/§14.1): the search settles with Enter or when leaving the field; typing never moves focus.
export function ProjectSearchBar({
  value,
  help,
  searching,
  onChange,
  onSettle,
}: {
  value: string
  help: string
  searching: boolean
  onChange: (value: string) => void
  onSettle: () => void
}) {
  const inputId = useId()
  const helpId = useId()
  return (
    <form
      role="search"
      className="space-y-2"
      onSubmit={(event) => {
        event.preventDefault()
        onSettle()
      }}
    >
      <label htmlFor={inputId} className="block font-medium">
        Buscar por nombre, número o dirección
      </label>
      <div className="flex min-h-12 items-center gap-2 rounded-md border px-3 focus-within:ring-[3px] focus-within:ring-ring/50">
        <Search aria-hidden="true" className="size-5 text-muted-foreground" />
        <input
          id={inputId}
          aria-describedby={helpId}
          type="search"
          enterKeyHint="search"
          autoComplete="off"
          value={value}
          onChange={(event) =>
            onChange(
              Array.from(event.currentTarget.value)
                .slice(0, MAX_CODE_POINTS)
                .join(''),
            )
          }
          onBlur={onSettle}
          className="min-h-11 min-w-0 flex-1 bg-transparent outline-none"
        />
        {searching && (
          <span aria-hidden="true" className="text-sm text-muted-foreground">
            Buscando…
          </span>
        )}
      </div>
      <p id={helpId} className="text-sm text-muted-foreground">
        {help}
      </p>
    </form>
  )
}
