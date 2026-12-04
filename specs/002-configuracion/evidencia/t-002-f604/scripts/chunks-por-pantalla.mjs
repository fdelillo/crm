import { readFileSync } from 'node:fs'
const dir = process.argv[2]
const m = JSON.parse(readFileSync(dir + '/manifest.json', 'utf8'))
const id = JSON.parse(readFileSync(dir + '/build-identity.json', 'utf8'))
const gz = Object.fromEntries(id.assets.map((a) => [a.name, a.gzipBytes]))
const raw = Object.fromEntries(id.assets.map((a) => [a.name, a.bytes]))
const closure = (key, seen = new Set()) => {
  if (seen.has(key)) return seen
  seen.add(key)
  for (const i of m[key].imports ?? []) closure(i, seen)
  return seen
}
const entry = Object.keys(m).find((k) => m[k].isEntry)
const base = closure(entry)
const shell = Object.keys(m).find((k) => k.endsWith('app/AppShell.tsx'))
const shellSet = closure(shell)
for (const k of base) shellSet.delete(k)
const pages = {
  'S-13 Etapas': 'StagesPage', 'S-14 Categorias': 'CategoriesPage', 'S-15 Catalogo': 'CatalogPage',
  'S-16 Nuevo item': 'CatalogItemNewPage', 'S-17 Editar item': 'CatalogItemEditPage',
  'S-18 Nombres': 'LabelsPage', 'S-19 Condiciones': 'QuoteDefaultsPage',
  '(ref) Ajustes': 'SettingsPage', '(ref) Empresa': 'CompanyPage', '(ref) Shell': 'AppShell',
}
const kb = (n) => (n / 1000).toFixed(2)
const out = []
for (const [name, file] of Object.entries(pages)) {
  const key = Object.keys(m).find((k) => k.endsWith('/' + file + '.tsx'))
  const own = m[key].file
  const c = closure(key)
  const extra = [...c].filter((k) => k !== key && !base.has(k) && !shellSet.has(k) && k !== shell)
  const sum = extra.reduce((s, k) => s + gz[m[k].file], 0)
  out.push({ name, own, ownGz: gz[own], ownRaw: raw[own], extra: extra.map((k) => m[k].file + ':' + kb(gz[m[k].file])), total: gz[own] + sum })
  console.log(`| ${name} | ${own} | ${kb(raw[own])} | ${kb(gz[own])} | ${extra.map((k) => m[k].file.replace('assets/','') + ' ' + kb(gz[m[k].file])).join('; ') || '-'} | ${kb(gz[own] + sum)} |`)
}
console.log('entry', m[entry].file, kb(gz[m[entry].file]), 'base closure gz', kb([...base].reduce((s,k)=>s+gz[m[k].file],0)))
console.log('shell closure extra', [...shellSet].map(k=>m[k].file+' '+kb(gz[m[k].file])).join('; '))
