import { Search } from 'lucide-react'

export function PartySearchBar({
  value,
  onChange,
  onBlur,
  searching,
}: {
  value: string
  onChange: (value: string) => void
  onBlur: () => void
  searching: boolean
}) {
  return (
    <form
      role="search"
      className="space-y-2"
      onSubmit={(event) => event.preventDefault()}
    >
      <label htmlFor="party-search" className="block font-medium">
        Buscar
      </label>
      <div className="flex min-h-12 items-center gap-2 rounded-md border px-3 focus-within:ring-[3px] focus-within:ring-ring/50">
        <Search aria-hidden="true" className="size-5 text-muted-foreground" />
        <input
          id="party-search"
          aria-describedby="party-search-help"
          type="search"
          enterKeyHint="search"
          autoComplete="off"
          value={value}
          onChange={(event) => onChange(event.currentTarget.value)}
          onBlur={onBlur}
          className="min-h-11 min-w-0 flex-1 bg-transparent outline-none"
        />
        {searching && (
          <span aria-hidden="true" className="text-sm text-muted-foreground">
            Buscando…
          </span>
        )}
      </div>
      <p id="party-search-help" className="text-sm text-muted-foreground">
        Para buscar por teléfono o documento, escribí al menos 3 números.
      </p>
    </form>
  )
}
