import { expect, it } from 'vitest'
import { queryKeys } from './queryKeys'

// T-002-F101 (002/§11.3): keys nest under ['settings'] so one invalidation covers a family.
it('builds the settings keys', () => {
  expect(queryKeys.settings.stages).toEqual(['settings', 'stages'])
  expect(queryKeys.settings.catalogItem('x')).toEqual([
    'settings',
    'catalog-items',
    'x',
  ])
  expect(queryKeys.settings.all).toEqual(['settings'])
  expect(queryKeys.settings.labels).toEqual(['settings', 'labels'])
  expect(queryKeys.settings.quoteDefaults).toEqual([
    'settings',
    'quote-defaults',
  ])
  expect(queryKeys.settings.categories).toEqual(['settings', 'categories'])
  expect(queryKeys.settings.catalogItems).toEqual(['settings', 'catalog-items'])
})

// T-003-F101 (003/§11.3): party cache keys distinguish lists, detail and writes.
it('builds party list, detail and write keys', () => {
  const filters = { q: 'per', role: null, includeArchived: false }
  const duplicates = { phones: ['1145678901'], email: null, tax_id: null }
  expect(queryKeys.parties.all).toEqual(['parties'])
  expect(queryKeys.parties.lists).toEqual(['parties', 'list'])
  expect(queryKeys.parties.list(filters)).toEqual(['parties', 'list', filters])
  expect(queryKeys.parties.detail('x')).toEqual(['parties', 'detail', 'x'])
  expect(queryKeys.parties.duplicatesAll).toEqual(['parties', 'duplicates'])
  expect(queryKeys.parties.duplicates(duplicates)).toEqual([
    'parties',
    'duplicates',
    duplicates,
  ])
  expect(queryKeys.parties.write('x')).toEqual(['parties', 'write', 'x'])
})
