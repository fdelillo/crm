import { countCodePoints } from '@/lib/textLength'

// The list leaves its filters (URL query) and its settled search term (history state, ADR-033) in the
// state of the links it opens; the record and the form carry it along to bring the person back.
const MAX_SEARCH = 120

export interface ReturnTo {
  search: string
  projectSearch: string
}

export interface ReturnLocation {
  to: { pathname: string; search: string }
  state: { projectSearch: string } | undefined
  // The state a link to another screen of the flow must carry to keep the way back.
  carry: { returnTo: ReturnTo } | undefined
}

// location.state is not trusted: only a safe query string and a bounded term survive.
export function readReturnTo(state: unknown): ReturnTo | null {
  const raw =
    state !== null && typeof state === 'object'
      ? (state as { returnTo?: unknown }).returnTo
      : undefined
  if (raw === null || typeof raw !== 'object') return null
  const { search, projectSearch } = raw as {
    search?: unknown
    projectSearch?: unknown
  }
  const safeSearch =
    typeof search === 'string' && /^(\?[\w=&%.-]*)?$/u.test(search)
      ? search
      : ''
  const term =
    typeof projectSearch === 'string' &&
    countCodePoints(projectSearch) <= MAX_SEARCH
      ? projectSearch
      : ''
  return safeSearch || term ? { search: safeSearch, projectSearch: term } : null
}

export function returnLocation(state: unknown): ReturnLocation {
  const returnTo = readReturnTo(state)
  return {
    to: { pathname: '/projects', search: returnTo?.search ?? '' },
    state: returnTo?.projectSearch
      ? { projectSearch: returnTo.projectSearch }
      : undefined,
    carry: returnTo ? { returnTo } : undefined,
  }
}
