import { describe, expect, it } from 'vitest'
import { readReturnTo, returnLocation } from './returnContext'

// T-004-F102/F103 (004/ui.md §6.1, ADR-033): the way back never trusts what history state holds.
describe('return context', () => {
  it('keeps a safe query and a term up to 120 code points', () => {
    const projectSearch = '🏠'.repeat(120)
    expect(
      readReturnTo({ returnTo: { search: '?status=open', projectSearch } }),
    ).toEqual({ search: '?status=open', projectSearch })
  })

  it('drops a term of 121 code points but keeps the filters', () => {
    expect(
      readReturnTo({
        returnTo: { search: '?status=open', projectSearch: '🏠'.repeat(121) },
      }),
    ).toEqual({ search: '?status=open', projectSearch: '' })
  })

  it.each([
    [undefined],
    [null],
    ['texto'],
    [{}],
    [{ returnTo: null }],
    [{ returnTo: 'x' }],
    [{ returnTo: { search: 42, projectSearch: {} } }],
    [{ returnTo: { search: 'https://evil.test', projectSearch: '' } }],
    [{ returnTo: { search: '//evil.test?a<b', projectSearch: '' } }],
  ])('ignores a malformed state %j', (state) => {
    expect(readReturnTo(state)).toBeNull()
    expect(returnLocation(state)).toEqual({
      to: { pathname: '/projects', search: '' },
      state: undefined,
      carry: undefined,
    })
  })

  it('always goes to the fixed list route', () => {
    expect(
      returnLocation({ returnTo: { search: '?q=1', projectSearch: 'coc' } }),
    ).toEqual({
      to: { pathname: '/projects', search: '?q=1' },
      state: { projectSearch: 'coc' },
      carry: { returnTo: { search: '?q=1', projectSearch: 'coc' } },
    })
  })
})
