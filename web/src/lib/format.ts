const MINUTE_MS = 60_000

// Hour of the retry in the browser's time zone (no session, so no company zone: ADR-023, INV-F12).
const clockFormat = new Intl.DateTimeFormat('es-AR', {
  hour: '2-digit',
  minute: '2-digit',
  hourCycle: 'h23',
})

// T-F102 (P-F16, P-F17), ui.md §13.2: rounds up to the next minute (an exact minute does not move);
// minutes are wall-clock minutes from `now` truncated to the minute, never less than 1.
export function formatRetryAt(
  retryAfterSeconds: number,
  now: Date,
): { time: string; minutes: number } {
  const target = now.getTime() + retryAfterSeconds * 1000
  const shown = Math.ceil(target / MINUTE_MS) * MINUTE_MS
  const nowMinute = Math.floor(now.getTime() / MINUTE_MS) * MINUTE_MS
  return {
    time: clockFormat.format(shown),
    minutes: Math.max(1, Math.round((shown - nowMinute) / MINUTE_MS)),
  }
}

// T-004-F604 (004/NFR-F4): cache only Intl configuration, never formatted dates or business data.
const dateTimeFormats = new Map<
  string,
  ReturnType<typeof createDateTimeFormats>
>()

function createDateTimeFormats(timeZone: string) {
  return {
    year: new Intl.DateTimeFormat('en', { year: 'numeric', timeZone }),
    date: new Intl.DateTimeFormat('es-AR', {
      day: 'numeric',
      month: 'numeric',
      timeZone,
    }),
    dateWithYear: new Intl.DateTimeFormat('es-AR', {
      day: 'numeric',
      month: 'numeric',
      year: 'numeric',
      timeZone,
    }),
    time: new Intl.DateTimeFormat('es-AR', {
      hour: '2-digit',
      minute: '2-digit',
      hourCycle: 'h23',
      timeZone,
    }),
  }
}

function getDateTimeFormats(timeZone: string) {
  let formats = dateTimeFormats.get(timeZone)
  if (!formats) {
    formats = createDateTimeFormats(timeZone)
    dateTimeFormats.set(timeZone, formats)
  }
  return formats
}

// A primitive clock dependency for memoized views; the company year can differ from UTC.
export function dateTimeYear(timeZone: string, now = new Date()): string {
  return getDateTimeFormats(timeZone).year.format(now)
}

// T-F501 (ADR-023, DD-25): show invitation timestamps in the tenant's time zone.
export function formatDateTime(
  iso: string,
  timeZone: string,
  now = new Date(),
): string {
  const formats = getDateTimeFormats(timeZone)
  const date = new Date(iso)
  const year = formats.year.format(date)
  const currentYear = dateTimeYear(timeZone, now)
  const dateText = (
    year !== currentYear ? formats.dateWithYear : formats.date
  ).format(date)
  return `${dateText}, ${formats.time.format(date)}`
}

const calendarDate = /^(\d{4})-(\d{2})-(\d{2})$/u

// T-004-F102 (004/§17): a date without hour is a calendar day; building a Date from it would move
// the day in some zones, so it is only rearranged as text.
export function formatCalendarDate(value: string): string {
  const match = calendarDate.exec(value)
  if (!match) return value
  const [, year, month, day] = match
  return `${day}/${month}/${year}`
}
