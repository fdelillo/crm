// T-003-F604: map S-20..S-23 to their Vite chunks without changing production code.
import { readFileSync, writeFileSync } from 'node:fs'
import { resolve, join } from 'node:path'

const [directoryArg] = process.argv.slice(2)
if (!directoryArg) throw new Error('Uso: node medir-chunks.mjs DIRECTORIO_BUILD')
const directory = resolve(directoryArg)
const manifest = JSON.parse(readFileSync(join(directory, 'manifest.json'), 'utf8'))
const identity = JSON.parse(readFileSync(join(directory, 'build-identity.json'), 'utf8'))
const gzipBytes = Object.fromEntries(identity.assets.map((asset) => [asset.name, asset.gzipBytes]))
const closure = (key, seen = new Set()) => {
  if (!key || seen.has(key)) return seen
  seen.add(key)
  for (const imported of manifest[key]?.imports ?? []) closure(imported, seen)
  return seen
}
const screens = [
  ['S-20 Agenda', 'PartiesPage'],
  ['S-21 Alta rápida', 'PartyNewPage'],
  ['S-22 Ficha', 'PartyPage'],
  ['S-23 Editar tercero', 'PartyEditPage'],
]
const results = screens.map(([screen, basename]) => {
  const key = Object.keys(manifest).find((candidate) => candidate.endsWith(`/${basename}.tsx`))
  if (!key) throw new Error(`No se encontró ${basename} en el manifest de Vite`)
  const screenClosure = [...closure(key)]
  return {
    screen,
    manifestKey: key,
    ownChunk: manifest[key].file,
    ownGzipBytes: gzipBytes[manifest[key].file],
    importedChunks: screenClosure
      .filter((item) => item !== key)
      .map((item) => ({ file: manifest[item].file, gzipBytes: gzipBytes[manifest[item].file] }))
      .sort((a, b) => a.file.localeCompare(b.file)),
    closureGzipBytes: screenClosure.reduce((sum, item) => sum + gzipBytes[manifest[item].file], 0),
    budgetBytes: 40000,
    ownChunkPass: gzipBytes[manifest[key].file] <= 40000,
  }
})
const output = { sourceSha: identity.sourceSha, vite: identity.vite, screens: results }
writeFileSync(join(directory, 'screen-chunks.json'), JSON.stringify(output, null, 2) + '\n')
for (const result of results)
  process.stdout.write(`${result.screen}: ${result.ownChunk} ${result.ownGzipBytes} gzip bytes; ${result.ownChunkPass ? 'PASS' : 'FAIL'}\n`)
