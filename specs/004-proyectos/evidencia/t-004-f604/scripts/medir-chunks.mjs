// T-004-F604: inventory the existing npm run build output; never invoke Vite or alter the build.
import { createHash } from 'node:crypto'
import { execFileSync } from 'node:child_process'
import { mkdirSync, readFileSync, readdirSync, writeFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { join, resolve } from 'node:path'
import { gzipSync } from 'node:zlib'
import {
  chunkBudgets,
  emittedImports,
  validateChunkDependencies,
} from './performance.mjs'
import { trackedDiffIdentity } from './build-identity.mjs'
const [out, ...options] = process.argv.slice(2)
if (!out || options.some((s) => s !== '--dry-run'))
  throw new Error('Usage: medir-chunks.mjs OUTPUT_BUILD [--dry-run]')
const output = resolve(out)
if (options.includes('--dry-run')) {
  process.stdout.write(
    JSON.stringify(
      {
        dryRun: true,
        browserWillLaunch: false,
        buildWillRun: false,
        filesToWrite: [
          'build-identity.json',
          'manifest.json',
          'screen-chunks.json',
        ].map((name) => join(output, name)),
      },
      null,
      2,
    ) + '\n',
  )
  process.exit(0)
}
const require = createRequire(resolve('web/package.json'))
const ts = require('typescript')
const dependencies = {
  reactRouterVersion: require('react-router/package.json').version,
}
validateChunkDependencies(dependencies)
const dynamicImportExceptions = []
const sha256 = (bytes) => createHash('sha256').update(bytes).digest('hex')
const files = (prefix = '') =>
  readdirSync(join('web/dist', prefix), { withFileTypes: true })
    .flatMap((e) =>
      e.isDirectory() ? files(join(prefix, e.name)) : [join(prefix, e.name)],
    )
    .filter((name) => name !== '.gitkeep')
const assets = files()
  .sort()
  .map((name) => {
    const contents = readFileSync(join('web/dist', name))
    const parsed = name.endsWith('.js')
      ? emittedImports(ts, name, contents.toString(), dependencies)
      : { imports: [], dynamicImports: [], dynamicImportExceptions: [] }
    const { imports, dynamicImports } = parsed
    dynamicImportExceptions.push(...parsed.dynamicImportExceptions)
    return {
      name,
      sha256: sha256(contents),
      bytes: contents.length,
      gzipBytes: gzipSync(contents).length,
      imports: [...new Set(imports)],
      dynamicImports: [...new Set(dynamicImports)],
    }
  })
const root = (basename) => {
  const matches = assets.filter((a) =>
    new RegExp(`(?:^|/)${basename}-[^/]+\\.js$`).test(a.name),
  )
  if (matches.length !== 1)
    throw new Error(`Expected one ${basename} chunk, got ${matches.length}`)
  return matches[0].name
}
const html = readFileSync('web/dist/index.html', 'utf8')
const entry = html.match(/<script\b[^>]*\bsrc="\/?([^"?]+\.js)"/u)?.[1]
if (!entry) throw new Error('Missing HTML module entry')
const operationalRoots = [
  'ProjectsPage',
  'ProjectNewPage',
  'ProjectPage',
  'ProjectEditPage',
].map(root)
const publicRoots = [entry, root('LoginPage')]
const panelRoots = [root('AppShell'), root('DashboardPage')]
const floors = chunkBudgets(assets, publicRoots, panelRoots, operationalRoots)
// Shared chunks already reachable through any 001–003 screen are not new 004 bytes.
const oldScreens = assets
  .filter(
    (a) =>
      /(?:Page|AppShell)-[^/]+\.js$/.test(a.name) &&
      !operationalRoots.includes(a.name),
  )
  .map((a) => a.name)
const increment = chunkBudgets(
  assets,
  publicRoots,
  oldScreens,
  operationalRoots,
)
const identity = {
  sourceSha: execFileSync('git', ['rev-parse', 'HEAD'], {
    encoding: 'utf8',
  }).trim(),
  worktreeStatus: execFileSync('git', ['status', '--porcelain'], {
    encoding: 'utf8',
  })
    .trim()
    .split('\n')
    .filter(Boolean),
  trackedDiffSha256: trackedDiffIdentity(),
  scriptHashes: readdirSync(new URL('.', import.meta.url))
    .filter((s) => s.endsWith('.mjs'))
    .sort()
    .map((name) => ({
      name,
      sha256: sha256(readFileSync(new URL(name, import.meta.url))),
    })),
  binarySha256: sha256(readFileSync('bin/crm')),
  node: process.version,
  vite: require('vite/package.json').version,
  dependencies,
  dynamicImportExceptions,
  assets,
  inventoryMethod:
    'TypeScript AST of existing emitted ESM; static imports only for closure, dynamic route roots explicit; no rebuild',
}
mkdirSync(output, { recursive: true })
const save = (name, value) =>
  writeFileSync(join(output, name), JSON.stringify(value, null, 2) + '\n')
save('build-identity.json', identity)
save(
  'manifest.json',
  Object.fromEntries(
    assets
      .filter((a) => a.name.endsWith('.js'))
      .map((a) => [
        a.name,
        { file: a.name, imports: a.imports, dynamicImports: a.dynamicImports },
      ]),
  ),
)
save('screen-chunks.json', {
  sourceSha: identity.sourceSha,
  floors,
  priorScreens: oldScreens,
  priorChunks: assets.filter((a) => oldScreens.includes(a.name)),
  operational: {
    ...increment,
    publicGzipBytes: floors.publicGzipBytes,
    panelGzipBytes: floors.panelGzipBytes,
    panelPass: floors.panelPass,
    panelChunks: floors.panelChunks,
  },
})
if (
  !floors.publicPass ||
  !floors.panelPass ||
  !increment.operationalPass ||
  increment.exclusive.some((a) => !a.pass)
)
  process.exitCode = 1
