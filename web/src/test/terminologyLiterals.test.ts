/// <reference types="node" />
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, relative, sep } from 'node:path'
import { describe, expect, it } from 'vitest'
import { literalsNamingConcepts, sourceFiles } from './terminologyLiterals'

// T-002-F501 (002/INV-F1, ui.md §9.4): no screen writes the names of the renamed concepts by hand.
const src = join(process.cwd(), 'src')
// Public screens (no session, no names) and the screen that names the concepts it renames.
const excluded = (path: string) => {
  const relativePath = relative(src, path).split(sep).join('/')
  return (
    relativePath.startsWith('features/auth/') ||
    relativePath === 'features/configuration/labels/LabelsPage.tsx'
  )
}

describe('terminology literals', () => {
  it('finds none in the screens that use the names of the company', () => {
    const files = sourceFiles(src).filter((file) => !excluded(file))
    expect(files.length).toBeGreaterThan(10)
    const hits = files.flatMap(literalsNamingConcepts)
    expect(
      hits.map((hit) => `${relative(src, hit.file)}:${hit.line} ${hit.text}`),
    ).toEqual([])
  })

  it('fails naming the file when a JSX holds "Nuevo proyecto"', () => {
    const directory = mkdtempSync(join(tmpdir(), 'terminology-'))
    try {
      const file = join(directory, 'Offender.tsx')
      writeFileSync(
        file,
        'export const Offender = () => <button>Nuevo proyecto</button>\n',
      )
      const hits = literalsNamingConcepts(file)
      expect(hits).toHaveLength(1)
      expect(hits[0]?.file).toBe(file)
    } finally {
      rmSync(directory, { recursive: true })
    }
  })

  it('also finds the word in an attribute, a string and a template', () => {
    const directory = mkdtempSync(join(tmpdir(), 'terminology-'))
    try {
      const file = join(directory, 'Offender.tsx')
      writeFileSync(
        file,
        [
          'export const a = <input aria-label="Cliente" />',
          "export const b = 'Los Presupuestos'",
          'export const c = `Del ${a} proyecto`',
          "export const d = 'subproyecto'",
        ].join('\n'),
      )
      expect(literalsNamingConcepts(file).map((hit) => hit.line)).toEqual([
        1, 2, 3,
      ])
    } finally {
      rmSync(directory, { recursive: true })
    }
  })
})
