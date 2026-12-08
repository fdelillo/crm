import type { PartyListFilters, PossibleDuplicatesQuery } from './types'

export const queryKeys = {
  session: ['session'] as const,
  tenant: ['tenant'] as const,
  users: ['users'] as const,
  industryTemplates: ['industry-templates'] as const,
  settings: {
    all: ['settings'] as const,
    stages: ['settings', 'stages'] as const,
    categories: ['settings', 'categories'] as const,
    catalogItems: ['settings', 'catalog-items'] as const,
    catalogItem: (id: string) => ['settings', 'catalog-items', id] as const,
    labels: ['settings', 'labels'] as const,
    quoteDefaults: ['settings', 'quote-defaults'] as const,
  },
  invitationPreview: (token: string) => ['invitation-preview', token] as const,
  // T-003-F101 (003/ui.md §11.3): independent list, detail and serialized writes.
  parties: {
    all: ['parties'] as const,
    lists: ['parties', 'list'] as const,
    list: (filters: PartyListFilters) => ['parties', 'list', filters] as const,
    detail: (id: string) => ['parties', 'detail', id] as const,
    duplicatesAll: ['parties', 'duplicates'] as const,
    duplicates: (probe: PossibleDuplicatesQuery) =>
      ['parties', 'duplicates', probe] as const,
    write: (id: string) => ['parties', 'write', id] as const,
  },
}
