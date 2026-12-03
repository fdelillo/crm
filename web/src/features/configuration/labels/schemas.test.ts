import { describe, expect, it } from 'vitest'
import { buildLabels } from '@/test/fixtures'
import { labelsSchema } from './schemas'

// T-002-F501 (002/INV-F10, DD-F3, ui.md §9): the names form; required with trimSpace, lengths in code points.
function issuesOf(singular: string, plural = 'Proyectos') {
  const labels = buildLabels()
  const result = labelsSchema().safeParse({
    ...labels,
    project: { ...labels.project, singular, plural },
  })
  return result.success
    ? []
    : result.error.issues.map((issue) => [issue.path.join('.'), issue.message])
}

describe('labelsSchema', () => {
  it('accepts the default names', () => {
    expect(labelsSchema().safeParse(buildLabels()).success).toBe(true)
  })

  it.each([
    ['singular', '', 'Proyectos', 'project.singular'],
    ['singular', '   ', 'Proyectos', 'project.singular'],
    ['plural', 'Proyecto', '', 'project.plural'],
    ['plural', 'Proyecto', '\u0085  ', 'project.plural'],
  ])('requires the %s (%j, %j)', (_field, singular, plural, path) => {
    expect(issuesOf(singular, plural)).toEqual([[path, 'Escribí el nombre.']])
  })

  it('does not treat U+FEFF as empty, as the server does not', () => {
    expect(issuesOf('﻿')).toEqual([])
  })

  it('rejects 41 code points and accepts 40', () => {
    expect(issuesOf('a'.repeat(40))).toEqual([])
    expect(issuesOf('a'.repeat(41))).toEqual([
      ['project.singular', 'Es demasiado largo (máximo 40 caracteres).'],
    ])
    expect(issuesOf('Proyecto', 'b'.repeat(41))).toEqual([
      ['project.plural', 'Es demasiado largo (máximo 40 caracteres).'],
    ])
  })

  it('counts an emoji as one character', () => {
    expect(issuesOf('😀'.repeat(40))).toEqual([])
    expect(issuesOf('😀'.repeat(41))).toHaveLength(1)
  })

  it('does not count the spaces around the name', () => {
    expect(issuesOf(` ${'a'.repeat(40)} `)).toEqual([])
  })

  it('reports each entity in its own path', () => {
    const labels = buildLabels()
    const result = labelsSchema().safeParse({
      ...labels,
      customer: { ...labels.customer, singular: '' },
      quote: { ...labels.quote, plural: '' },
    })
    expect(
      result.success ? [] : result.error.issues.map((i) => i.path.join('.')),
    ).toEqual(['customer.singular', 'quote.plural'])
  })
})
