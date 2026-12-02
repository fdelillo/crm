import { expect, it } from 'vitest'
import { focusTargetAfterRemoval } from './removalFocus'

// T-002-F101 (002/INV-F6): focus goes to the next row, else the previous one, else nowhere.
it.each([
  [['a', 'b', 'c'], 'b', 'c'],
  [['a', 'b', 'c'], 'c', 'b'],
  [['a'], 'a', null],
  [['a', 'b'], 'zzz', null],
  [[], 'a', null],
])('%j without %s focuses %s', (ids, removed, target) => {
  expect(focusTargetAfterRemoval(ids, removed)).toBe(target)
})

// T-002-F302 (002/INV-F13): with `remainingIds`, only the rows that are still there count.
it.each([
  [['a', 'b', 'c', 'd'], 'b', ['a', 'd'], 'd'],
  [['a', 'b', 'c'], 'c', ['a'], 'a'],
  [['a', 'b', 'c'], 'b', [], null],
  [['a', 'b', 'c'], 'b', ['a', 'c'], 'c'],
])(
  '%j without %s with %j remaining focuses %s',
  (ids, removed, remaining, target) => {
    expect(focusTargetAfterRemoval(ids, removed, remaining)).toBe(target)
  },
)
