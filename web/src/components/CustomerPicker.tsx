import { useEffect, useId, useRef } from 'react'
import { LoaderCircle } from 'lucide-react'
import { FormAlert } from '@/components/FormAlert'
import { LiveRegion } from '@/components/LiveRegion'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import type { PageActions, ReadState } from './listState'

export interface CustomerOption {
  id: string
  name: string
  contactHint?: string
}

export interface CustomerPickerTexts {
  label: string
  searchLabel: string
  change: string
  loading: string
  empty: string
  resultsLabel: string
  more: string
  moreLoading: string
  refresh: string
  addInAgenda: string
}

export interface CustomerPickerProps {
  texts: CustomerPickerTexts
  required?: boolean
  search: string
  onSearchChange: (value: string) => void
  onSearchBlur: () => void
  selected: { id: string; name: string } | null
  state: ReadState<readonly CustomerOption[]>
  pages: PageActions
  disabled: boolean
  error: string | null
  onSelect: (id: string, trigger: HTMLElement) => void
  onClear: () => void
  onRefresh: () => void
  // A fixed route, never carrying personal data.
  addCustomerHref: string
}

// T-004-F102 (004/C-17, BR-F7): choose a customer in place, with native controls and a plain list of
// buttons instead of an improvised combobox.
export function CustomerPicker({
  texts,
  required = false,
  search,
  onSearchChange,
  onSearchBlur,
  selected,
  state,
  pages,
  disabled,
  error,
  onSelect,
  onClear,
  onRefresh,
  addCustomerHref,
}: CustomerPickerProps) {
  const labelId = useId()
  const inputId = useId()
  const errorId = useId()
  const changeRef = useRef<HTMLButtonElement>(null)
  const inputRef = useRef<HTMLInputElement>(null)
  // After the person chooses or clears, the control that replaced the one they used takes the focus.
  const focusAfterChange = useRef<'summary' | 'search' | null>(null)
  useEffect(() => {
    const target = focusAfterChange.current
    if (target === 'summary' && selected) changeRef.current?.focus()
    if (target === 'search' && !selected) inputRef.current?.focus()
    if (target) focusAfterChange.current = null
  }, [selected])

  const { buttonRef, retryRef, firstNewRef, firstNewId, headingRef } = pages
  const options = state.status === 'success' ? state.value : []
  const refreshing = state.status === 'success' && state.refreshing
  return (
    <div
      role="group"
      aria-labelledby={labelId}
      aria-describedby={error ? errorId : undefined}
      className="min-w-0 space-y-3"
    >
      <p id={labelId} className="font-medium">
        {texts.label}
        {required && <span aria-hidden="true"> *</span>}
      </p>
      {selected ? (
        <div className="flex flex-wrap items-center gap-3 rounded-md border p-3">
          <p className="min-w-0 flex-1 [overflow-wrap:anywhere]">
            {selected.name}
          </p>
          <Button
            ref={changeRef}
            type="button"
            variant="outline"
            className="h-auto min-h-11 min-w-0 max-w-full whitespace-normal [overflow-wrap:anywhere]"
            disabled={disabled}
            onClick={() => {
              focusAfterChange.current = 'search'
              onClear()
            }}
          >
            {texts.change}
          </Button>
        </div>
      ) : (
        <div className="space-y-3">
          <div className="space-y-1">
            <label htmlFor={inputId} className="block text-sm">
              {texts.searchLabel}
            </label>
            <input
              id={inputId}
              ref={inputRef}
              type="search"
              autoComplete="off"
              enterKeyHint="search"
              disabled={disabled}
              aria-invalid={error ? true : undefined}
              value={search}
              onChange={(event) => onSearchChange(event.currentTarget.value)}
              onBlur={onSearchBlur}
              onKeyDown={(event) => {
                // Enter settles the term; it must not submit the project form around it.
                if (event.key === 'Enter') {
                  event.preventDefault()
                  onSearchBlur()
                }
              }}
              className="min-h-11 w-full min-w-0 rounded-md border border-input bg-transparent px-3 text-base outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50"
            />
          </div>
          <LiveRegion>{pages.announcement}</LiveRegion>
          {state.status === 'loading' || state.status === 'idle' ? (
            <div aria-busy="true" className="space-y-2">
              <Skeleton className="h-11" />
              <Skeleton className="h-11" />
              <span className="sr-only">{texts.loading}</span>
            </div>
          ) : state.status === 'error' ? (
            <FormAlert
              variant="error"
              title={state.message.title}
              {...(state.message.description
                ? { description: state.message.description }
                : {})}
              action={{ label: 'Reintentar', onClick: state.onRetry }}
            />
          ) : state.status === 'empty' ? (
            <p>{texts.empty}</p>
          ) : (
            <>
              {refreshing && (
                <p className="text-sm text-muted-foreground">Buscando…</p>
              )}
              <ul
                ref={headingRef as React.Ref<HTMLUListElement>}
                tabIndex={-1}
                aria-label={texts.resultsLabel}
                aria-busy={refreshing || undefined}
                className="space-y-2"
              >
                {options.map((option) => (
                  <li key={option.id}>
                    <button
                      type="button"
                      ref={
                        option.id === firstNewId
                          ? (firstNewRef as React.Ref<HTMLButtonElement>)
                          : undefined
                      }
                      aria-disabled={refreshing || disabled || undefined}
                      className={`flex min-h-11 w-full min-w-0 flex-col items-start rounded-md border px-3 py-2 text-left [overflow-wrap:anywhere] hover:bg-accent ${refreshing || disabled ? 'opacity-60' : ''}`}
                      onClick={(event) => {
                        if (refreshing || disabled) return
                        focusAfterChange.current = 'summary'
                        onSelect(option.id, event.currentTarget)
                      }}
                    >
                      <span className="font-medium">{option.name}</span>
                      {option.contactHint && (
                        <span className="text-sm text-muted-foreground">
                          {option.contactHint}
                        </span>
                      )}
                    </button>
                  </li>
                ))}
              </ul>
              {state.refreshError && (
                <FormAlert variant="warning" title={state.refreshError.title} />
              )}
              {pages.hasMore && (
                <Button
                  ref={buttonRef}
                  type="button"
                  variant="outline"
                  className="h-auto min-h-11 min-w-0 max-w-full whitespace-normal [overflow-wrap:anywhere]"
                  aria-disabled={pages.pending || undefined}
                  onClick={() => {
                    if (!pages.pending) pages.onMore()
                  }}
                >
                  {pages.pending ? (
                    <>
                      <LoaderCircle
                        aria-hidden="true"
                        className="size-4 animate-spin"
                      />{' '}
                      {texts.moreLoading}
                    </>
                  ) : (
                    texts.more
                  )}
                </Button>
              )}
              {pages.error && (
                <FormAlert
                  variant="error"
                  title={pages.error.title}
                  action={{ label: 'Reintentar', onClick: pages.onRetry }}
                  actionRef={retryRef}
                />
              )}
            </>
          )}
          <div className="flex flex-wrap gap-3">
            <Button
              type="button"
              variant="outline"
              className="h-auto min-h-11 min-w-0 max-w-full whitespace-normal [overflow-wrap:anywhere]"
              onClick={onRefresh}
            >
              {texts.refresh}
            </Button>
            <a
              href={addCustomerHref}
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex min-h-11 items-center text-primary underline"
            >
              {texts.addInAgenda}
            </a>
          </div>
        </div>
      )}
      {error && (
        <p id={errorId} className="text-sm text-destructive">
          {error}
        </p>
      )}
    </div>
  )
}
