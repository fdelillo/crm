// Scratch: summarize the "render after response" window of a Chrome trace.
// Usage: node analyze-trace.mjs TRACE.json DIST_ASSETS_DIR [--top]
import { readFileSync, existsSync } from 'node:fs'
import { createRequire } from 'node:module'
const web = process.env.WEB_DIR ?? process.cwd() + '/web'
const require = createRequire(web + '/package.json')
const { TraceMap, originalPositionFor } = require('@jridgewell/trace-mapping')

const [file, assets, flag] = process.argv.slice(2)
const t = JSON.parse(readFileSync(file, 'utf8'))
const ev = t.traceEvents ?? t
const painted = ev.find((e) => e.name === 'TimeStamp' && e.args?.data?.name === 'catalog-painted')
const pid = painted.pid, tid = painted.tid
const send = ev.find((e) => e.name === 'ResourceSendRequest' && e.pid === pid && e.args.data.url.includes('/catalog-items'))
const fin = ev.find((e) => e.name === 'ResourceFinish' && e.pid === pid && e.args.data.requestId === send.args.data.requestId)
const t0 = fin.ts, t1 = painted.ts
const W = (t1 - t0) / 1000

// --- category self time on the main thread ---
const cat = (n) => {
  if (/^(FunctionCall|EvaluateScript|v8\.callFunction|v8\.compile|v8\.run|EventDispatch|TimerFire|RunMicrotasks|FireAnimationFrame|v8\.newInstance|V8\.GC|MajorGC|MinorGC|v8\.deserialize|v8\.parseOnBackground)/.test(n)) return 'Scripting'
  if (/^(UpdateLayoutTree|Layout$|PrePaint|Layerize|HitTest|IntersectionObserverController|ScheduleStyleRecalculation|StyleRecalc|UpdateLayer$)/.test(n)) return 'Rendering'
  if (/^(Paint|PaintImage|Commit|CompositeLayers|BeginCommitCompositorFrame|UpdateLayer)/.test(n)) return 'Painting'
  return 'System'
}
const xs = ev.filter((e) => e.pid === pid && e.tid === tid && e.ph === 'X' && e.name !== 'RunTask' && e.dur != null)
  .map((e) => ({ n: e.name, s: e.ts, e: e.ts + e.dur }))
  .sort((a, b) => a.s - b.s || b.e - a.e)
const self = {}
const stack = []
const add = (n, a, b) => { const lo = Math.max(a, t0), hi = Math.min(b, t1); if (hi > lo) self[cat(n)] = (self[cat(n)] ?? 0) + (hi - lo) }
for (const x of xs) {
  while (stack.length && stack.at(-1).e <= x.s) { const f = stack.pop(); add(f.n, f.cur, f.e) }
  if (stack.length) { const p = stack.at(-1); add(p.n, p.cur, x.s); p.cur = Math.min(x.e, p.e) }
  stack.push({ ...x, cur: x.s })
}
while (stack.length) { const f = stack.pop(); add(f.n, f.cur, f.e) }
const busy = Object.values(self).reduce((a, b) => a + b, 0)

// --- CPU profile ---
const nodes = new Map(), samples = []
let startTime = null
for (const e of ev) {
  if (e.name === 'Profile' && e.pid === pid) startTime = e.args.data.startTime
  if (e.name !== 'ProfileChunk' || e.pid !== pid) continue
  const cp = e.args.data.cpuProfile
  for (const n of cp.nodes ?? []) nodes.set(n.id, { ...n })
  let ts = e.args.data.__ts ?? null
  samples.push({ ids: cp.samples ?? [], deltas: e.args.data.timeDeltas ?? [] })
}
// parents
for (const n of nodes.values()) for (const c of n.children ?? []) if (nodes.get(c)) nodes.get(c).parent = n.id
const maps = new Map()
const mapper = (url) => {
  const f = url.split('/').pop()
  if (!maps.has(f)) {
    const p = `${assets}/${f}.map`
    maps.set(f, existsSync(p) ? new TraceMap(JSON.parse(readFileSync(p, 'utf8'))) : null)
  }
  return maps.get(f)
}
const orig = (n) => {
  if (n.orig) return n.orig
  const cf = n.callFrame
  let o = { name: cf.functionName || '(anonymous)', src: cf.url || '' }
  if (cf.url?.includes('/assets/')) {
    const m = mapper(cf.url)
    if (m) {
      const p = originalPositionFor(m, { line: cf.lineNumber + 1, column: cf.columnNumber })
      if (p.source) o = { name: p.name ?? o.name, src: p.source.replace(/^(\.\.\/)+/, ''), minName: o.name }
    }
  }
  return (n.orig = o)
}
let ts = startTime
const stats = { total: 0, numberFormat: 0, link: 0, linkFrames: {}, top: {} }
const isLink = (o) => /react-router/.test(o.src) && (o.name === 'usePrefetchBehavior' || (o.name === '(anonymous)' && /dom\/lib\.js$/.test(o.src)) || /^(Link|LinkWithRef|useHref|useLinkClickHandler|useResolvedPath|useNavigate|useLocation|useInRouterContext|useRenderedMatches|useNavigateUnstable|useNavigateStable|useIsomorphicLayoutEffect|shouldProcessLinkClick|createPath|resolveTo|encodeLocation|useRouteContext|useSearchParams|useRoutePathContext)$/.test(o.name))
for (const ch of samples) {
  for (let i = 0; i < ch.ids.length; i++) {
    ts += ch.deltas[i]
    const next = ts + (ch.deltas[i + 1] ?? 0)
    if (ts < t0 || ts >= t1) continue
    const w = (ch.deltas[i + 1] ?? 1000) / 1000
    stats.total += w
    let n = nodes.get(ch.ids[i]), nf = false, lk = false, fm = false
    const leaf = orig(n)
    stats.top[leaf.name + ' @' + leaf.src.split('/').slice(-2).join('/')] = (stats.top[leaf.name + ' @' + leaf.src.split('/').slice(-2).join('/')] ?? 0) + w
    const seen = new Set()
    while (n) {
      const o = orig(n)
      if (/react-router/.test(o.src)) { const k = o.name + ' @' + o.src.split('/').slice(-2).join('/'); if (!seen.has(k)) { seen.add(k); stats.rr = stats.rr ?? {}; stats.rr[k] = (stats.rr[k] ?? 0) + w } }
      if (n.callFrame.functionName === 'NumberFormat' || /NumberFormat/.test(n.callFrame.functionName)) nf = true
      if (/lib\/money/.test(o.src) && o.name === 'formatMoney') fm = true
      if (isLink(o)) { lk = true; stats.linkFrames[o.name] = 1 }
      n = nodes.get(n.parent)
    }
    if (fm) stats.formatMoney = (stats.formatMoney ?? 0) + w
    if (nf) stats.numberFormat += w
    if (lk) stats.link += w
  }
}
const r = (x) => Math.round(x * 10) / 10
console.log(JSON.stringify({
  file: file.split('/').pop(), windowMs: r(W),
  categoriesMs: Object.fromEntries(Object.entries(self).map(([k, v]) => [k, r(v / 1000)])),
  mainThreadBusyMs: r(busy / 1000), idleMs: r(W - busy / 1000),
  profileSampledMs: r(stats.total), formatMoneyMs: r(stats.formatMoney ?? 0), numberFormatNamedMs: r(stats.numberFormat), linkMs: r(stats.link),
  linkFrames: Object.keys(stats.linkFrames),
}))
if (flag === '--rr') console.log(Object.entries(stats.rr).sort((a, b) => b[1] - a[1]).slice(0, 40).map(([k, v]) => `${r(v)} ${k}`).join('\n'))
if (flag === '--top') console.log(Object.entries(stats.top).sort((a, b) => b[1] - a[1]).slice(0, 25).map(([k, v]) => `${r(v)} ${k}`).join('\n'))
