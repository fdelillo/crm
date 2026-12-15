import { afterEach, describe, expect, it, vi } from 'vitest'
import { formatDateTime, formatRetryAt, formatCalendarDate } from './format'

// Local-time constructors keep these cases independent of the machine's time zone.
const at = (h: number, m: number, s = 0) => new Date(2026, 9, 16, h, m, s)
const clock = (d: Date) => d.toTimeString().slice(0, 8)

afterEach(() => vi.useRealTimers())

// T-F101 (P-F16, P-F17), ui.md §13.2: next-minute rounding and wall-clock minutes, minimum 1.
describe('formatRetryAt', () => {
  it.each([
    [900, at(14, 20, 0), { time: '14:35', minutes: 15 }],
    [900, at(14, 20, 30), { time: '14:36', minutes: 16 }],
    [10, at(14, 20, 30), { time: '14:21', minutes: 1 }],
    [60, at(14, 20, 0), { time: '14:21', minutes: 1 }],
    [900, at(23, 50, 0), { time: '00:05', minutes: 15 }],
  ])('retry in %i s', (seconds, now, expected) => {
    expect(formatRetryAt(seconds, now), clock(now)).toEqual(expected)
  })
  it('does not mutate the received date', () => {
    const now = at(14, 20, 30)
    formatRetryAt(900, now)
    expect(now.getTime()).toBe(at(14, 20, 30).getTime())
  })
})

// T-F501 (ADR-023, DD-25): dates use the company zone and include the year only when needed.
describe('formatDateTime', () => {
  // T-004-F604 (004/NFR-F4): formatter construction stays bounded per zone as notes accumulate.
  it('reuses formatters per time zone and preserves year boundaries and both date options', async () => {
    vi.resetModules()
    const { formatDateTime: formatFresh } = await import('./format')
    const constructors = vi.spyOn(Intl, 'DateTimeFormat')
    const iso = '2027-01-01T01:30:00Z'
    const now = new Date('2027-01-01T04:00:00Z')
    expect(formatFresh(iso, 'America/Argentina/Buenos_Aires', now)).toBe(
      '31/12/2026, 22:30',
    )
    const firstZoneCount = constructors.mock.calls.length
    expect(
      formatFresh(
        '2027-02-01T15:00:00Z',
        'America/Argentina/Buenos_Aires',
        now,
      ),
    ).toBe('1/2, 12:00')
    expect(formatFresh(iso, 'America/Argentina/Buenos_Aires', now)).toBe(
      '31/12/2026, 22:30',
    )
    expect(constructors).toHaveBeenCalledTimes(firstZoneCount)
    expect(formatFresh(iso, 'UTC', now)).toBe('1/1, 01:30')
    const bothZonesCount = constructors.mock.calls.length
    expect(bothZonesCount).toBeGreaterThan(firstZoneCount)
    expect(formatFresh(iso, 'UTC', new Date('2026-12-31T23:00:00Z'))).toBe(
      '1/1/2027, 01:30',
    )
    expect(constructors).toHaveBeenCalledTimes(bothZonesCount)
  })

  it('formats invitation expiry in the company time zone and omits the current year', () => {
    expect(
      formatDateTime(
        '2026-10-06T17:30:00Z',
        'America/Argentina/Buenos_Aires',
        new Date('2026-09-29T12:00:00Z'),
      ),
    ).toBe('6/10, 14:30')
  })
  it('includes the year when the invitation expires in another year', () => {
    expect(
      formatDateTime(
        '2026-10-06T17:30:00Z',
        'America/Argentina/Buenos_Aires',
        new Date('2025-09-29T12:00:00Z'),
      ),
    ).toBe('6/10/2026, 14:30')
  })
})

// T-004-F102 (004/§17): a calendar day never shifts with the time zone of the device.
describe('formatCalendarDate', () => {
  it('rearranges the day as written, without building a Date', () => {
    expect(formatCalendarDate('2026-12-24')).toBe('24/12/2026')
    expect(formatCalendarDate('2026-01-01')).toBe('01/01/2026')
  })

  it('leaves a value that is not a calendar day as it came', () => {
    expect(formatCalendarDate('mañana')).toBe('mañana')
  })
})
