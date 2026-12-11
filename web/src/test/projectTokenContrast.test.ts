import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'

// T-004-F602 (004/NFR-F1, ui.md §18/§19): the contrast of each pair of tokens that the projects screens
// actually paint, measured here from the real values of globals.css and not assumed from passing axe (which
// does not see states it does not render). Text needs 4.5:1 (1.4.3), the border of a control and the focus
// ring need 3:1 (1.4.11). The colors of the stages decorate: the words carry the meaning, so they are not here.
const css = readFileSync('src/styles/globals.css', 'utf8')

function token(name: string): string {
  const match = css.match(new RegExp(`--${name}:\\s*(#[0-9a-fA-F]{6})\\s*;`))
  if (!match) throw new Error(`token --${name} not found in globals.css`)
  return match[1]!
}

function luminance(hex: string): number {
  const channels = [1, 3, 5].map((start) => {
    const value = parseInt(hex.slice(start, start + 2), 16) / 255
    return value <= 0.03928 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4
  })
  return 0.2126 * channels[0]! + 0.7152 * channels[1]! + 0.0722 * channels[2]!
}

function contrast(foreground: string, background: string): number {
  const [light, dark] = [
    luminance(token(foreground)),
    luminance(token(background)),
  ].sort((a, b) => b - a)
  return (light! + 0.05) / (dark! + 0.05)
}

// [foreground, background, where the pair is used]
const text: Array<[string, string, string]> = [
  ['foreground', 'background', 'body text of every screen'],
  ['card-foreground', 'card', 'cards of the list, columns and forms'],
  [
    'primary',
    'background',
    'links (number and name of a card, section links, "← Proyectos")',
  ],
  ['primary', 'card', 'links inside cards and columns'],
  [
    'primary-foreground',
    'primary',
    'primary buttons and the selected view (Tablero/Lista)',
  ],
  [
    'accent-foreground',
    'accent',
    'the current section of the record (aria-current)',
  ],
  ['muted-foreground', 'background', 'help text, dates and counters'],
  ['muted-foreground', 'card', 'secondary lines inside cards'],
  ['destructive', 'background', '"Entrega atrasada" and field errors'],
  ['destructive', 'card', '"Entrega atrasada" inside a card'],
  ['destructive-hover', 'background', 'destructive actions on hover'],
  ['warning', 'card', '"Archivado" badge in a card'],
  [
    'warning',
    'warning-muted',
    'warning notices (archived record, partial reads)',
  ],
  ['success', 'success-muted', 'confirmations'],
]
const nonText: Array<[string, string, string]> = [
  ['input', 'background', 'border of the search, selects and fields'],
  ['input', 'card', 'border of the fields inside cards and forms'],
  ['ring', 'background', 'focus ring on the page'],
  ['ring', 'card', 'focus ring inside cards'],
]

describe('contrast of the tokens that the projects screens paint', () => {
  it.each(text)('%s on %s reaches 4.5:1 (%s)', (foreground, background) => {
    expect(contrast(foreground, background)).toBeGreaterThanOrEqual(4.5)
  })
  it.each(nonText)(
    '%s against %s reaches 3:1 (%s)',
    (foreground, background) => {
      expect(contrast(foreground, background)).toBeGreaterThanOrEqual(3)
    },
  )
})
