import type {
  PartyListFilters,
  PossibleDuplicatesQuery,
  ProjectFilters,
} from './types'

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
  // T-004-F101 (004/ui.md §11.3): lists, detail and the serialized writes of one project.
  projects: {
    all: ['projects'] as const,
    lists: ['projects', 'list'] as const,
    list: (filters: ProjectFilters) => ['projects', 'list', filters] as const,
    detail: (id: string) => ['projects', 'detail', id] as const,
    write: (id: string) => ['projects', 'write', id] as const,
    // T-004-F401/F402 (ui.md §11.3): the files of a project, active or with the retired ones.
    attachmentsAll: (id: string) => ['projects', id, 'attachments'] as const,
    attachments: (id: string, includeRemoved: boolean) =>
      ['projects', id, 'attachments', { includeRemoved }] as const,
    // T-004-F203 (ui.md §11.3): the two histories and the balance read, one key each per project.
    stageHistory: (id: string) => ['projects', id, 'stage-history'] as const,
    currencyHistory: (id: string) =>
      ['projects', id, 'currency-history'] as const,
    finance: (id: string) => ['projects', id, 'finance'] as const,
    // T-004-F301 (ui.md §11.3): the log of one project.
    notes: (id: string) => ['projects', id, 'notes'] as const,
  },
}
