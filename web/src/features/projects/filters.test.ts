import { describe, expect, it } from 'vitest'
import {
  activeFilterCount,
  parseProjectFilters,
  parseProjectView,
  projectSearchParams,
} from './filters'

const customer = '0199bada-0000-7000-8000-00000000c001'
const stage = '0199bada-0000-7000-8000-00000000d001'
const parse = (query: string) => parseProjectFilters(new URLSearchParams(query))

// T-004-F102 (004/§6.1, INV-F3): the URL carries only safe filters, normalized, with defaults omitted.
describe('project filters from the URL', () => {
  it('starts from the defaults', () => {
    expect(parse('')).toEqual({
      customer_id: null,
      stage_id: null,
      status: 'all',
      archived: 'exclude',
      overdue: false,
    })
  })

  it('reads every filter together', () => {
    expect(
      parse(
        `customer_id=${customer}&stage_id=${stage}&status=closed&archived=only&overdue=1`,
      ),
    ).toEqual({
      customer_id: customer,
      stage_id: stage,
      status: 'closed',
      archived: 'only',
      overdue: true,
    })
  })

  it.each([
    'customer_id=Juan Pérez',
    'customer_id=123',
    'stage_id=%20',
    'status=won',
    'archived=yes',
    'overdue=true',
    'overdue=0',
  ])('drops the invalid value in %s', (query) => {
    expect(parse(query)).toEqual(parse(''))
  })

  it('never reads a search term from the URL', () => {
    expect(parse('q=cocina&name=Juan&address=Calle')).toEqual(parse(''))
  })
})

describe('project filters to the URL', () => {
  it('omits defaults and keeps a stable order', () => {
    expect(projectSearchParams(parse('')).toString()).toBe('')
    expect(
      projectSearchParams(
        parse(
          `overdue=1&archived=include&status=open&stage_id=${stage}&customer_id=${customer}`,
        ),
      ).toString(),
    ).toBe(
      `customer_id=${customer}&stage_id=${stage}&status=open&archived=include&overdue=1`,
    )
  })

  it('keeps a valid view and drops an invalid one', () => {
    expect(parseProjectView(new URLSearchParams('view=list'))).toBe('list')
    expect(parseProjectView(new URLSearchParams('view=board'))).toBe('board')
    expect(parseProjectView(new URLSearchParams('view=grid'))).toBeNull()
    expect(projectSearchParams(parse(''), 'list').toString()).toBe('view=list')
  })

  it('counts the filters that differ from the defaults, not the search', () => {
    expect(activeFilterCount(parse(''))).toBe(0)
    expect(
      activeFilterCount(
        parse(`customer_id=${customer}&status=open&archived=include&overdue=1`),
      ),
    ).toBe(4)
  })
})
