import { describe, expect, it } from 'vitest'

const sources = import.meta.glob('/src/**/*.{ts,tsx}', {
  query: '?raw',
  import: 'default',
  eager: true,
}) as Record<string, string>

// T-002-F402 (002/§18, DD-F17, Refactor): a button that waits with the focus is `aria-disabled`, not
// `disabled`, and it must look disabled. That look is defined once, in the shared Button, and no screen
// repeats classes for it.
describe('look of an aria-disabled button', () => {
  const using = Object.entries(sources)
    .filter(([file]) => !/\.test\.tsx?$/.test(file))
    .filter(([, code]) => code.includes('aria-disabled:'))
    .map(([file]) => file)

  it('is defined in the shared Button and nowhere else', () => {
    expect(using).toEqual(['/src/components/ui/button.tsx'])
  })
})
