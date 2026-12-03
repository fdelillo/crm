/// <reference types="node" />
import { readFileSync, readdirSync } from 'node:fs'
import { join } from 'node:path'
import ts from 'typescript'

// T-002-F501 (002/INV-F1, ui.md §9.4): finds the text literals that name the renamed concepts.
export const terminologyWord = /\b(proyecto|cliente|presupuesto)s?\b/i

export interface LiteralHit {
  file: string
  line: number
  text: string
}

export function literalsNamingConcepts(file: string): LiteralHit[] {
  const source = ts.createSourceFile(
    file,
    readFileSync(file, 'utf8'),
    ts.ScriptTarget.ES2023,
    true,
    ts.ScriptKind.TSX,
  )
  const hits: LiteralHit[] = []
  const visit = (node: ts.Node) => {
    const isText =
      ts.isJsxText(node) ||
      ts.isStringLiteral(node) ||
      ts.isNoSubstitutionTemplateLiteral(node) ||
      ts.isTemplateHead(node) ||
      ts.isTemplateMiddle(node) ||
      ts.isTemplateTail(node)
    if (isText && terminologyWord.test(node.text)) {
      const { line } = source.getLineAndCharacterOfPosition(node.getStart())
      hits.push({ file, line: line + 1, text: node.text.trim() })
    }
    ts.forEachChild(node, visit)
  }
  visit(source)
  return hits
}

/** Every `.tsx` under `directory`, without tests. */
export function sourceFiles(directory: string): string[] {
  return readdirSync(directory, { withFileTypes: true }).flatMap((entry) => {
    const path = join(directory, entry.name)
    if (entry.isDirectory()) return sourceFiles(path)
    return entry.name.endsWith('.tsx') && !/\.test\./.test(entry.name)
      ? [path]
      : []
  })
}
