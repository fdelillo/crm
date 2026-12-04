// Scratch (not for the repo): authenticated Lighthouse mobile runs of `/`, interleaved between targets.
// Usage: node lh-auth.mjs OUT_DIR RUNS label=baseURL [label=baseURL ...]
// Each target gets its own Chrome (chrome-launcher, same flags as the CLI collector), one fresh
// account created through the UI, and Lighthouse attached by port (the session cookie stays in that
// browser; it is never written to disk or to the reports).
import { createRequire } from 'node:module'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { randomUUID } from 'node:crypto'

const web = process.env.WEB_DIR ?? process.cwd() + '/web'
const require = createRequire(web + '/package.json')
const { chromium } = require('playwright')
const chromeLauncher = require('chrome-launcher')
const lighthouse = (await import(web + '/node_modules/lighthouse/core/index.js')).default
const perfConfig = (await import(web + '/node_modules/lighthouse/core/config/perf-config.js')).default

const config = { ...perfConfig, settings: { ...perfConfig.settings, formFactor: 'mobile', throttlingMethod: process.env.METHOD ?? 'simulate' } }
const [out, runsArg, ...targetArgs] = process.argv.slice(2)
const runs = Number(runsArg)
mkdirSync(out, { recursive: true })
const route = process.env.ROUTE ?? '/'
const targets = []
for (const [i, arg] of targetArgs.entries()) {
  const [label, base] = arg.split('=')
  const chrome = await chromeLauncher.launch({
    chromePath: chromium.executablePath(),
    chromeFlags: ['--headless=new', '--no-sandbox'],
    port: 9340 + i,
  })
  const browser = await chromium.connectOverCDP(`http://127.0.0.1:${chrome.port}`)
  const context = browser.contexts()[0]
  const page = await context.newPage()
  await page.goto(`${base}/signup`)
  await page.getByLabel('Tu nombre').fill('Persona de prueba')
  await page.getByLabel('Email').fill(`perf-${randomUUID()}@example.test`)
  await page.getByLabel('Contraseña').fill('Example test password 123!')
  await page.getByLabel('Nombre de la empresa').fill(`Herrería perf ${randomUUID().slice(0, 8)}`)
  await page.getByRole('radio', { name: 'Genérico' }).check()
  await page.getByRole('button', { name: 'Crear cuenta' }).click()
  await page.getByRole('heading', { level: 1 }).filter({ hasText: 'Hola' }).waitFor()
  if (process.env.SEED) {
    const n = Number(process.env.SEED)
    const units = ['unit', 'square_meter', 'linear_meter', 'hour']
    let done = 0
    const post = async (k) => {
      const r = await context.request.post(`${base}/api/v1/catalog-items`, {
        data: {
          name: `Ítem de prueba ${String(k).padStart(4, '0')} para el catálogo`,
          description: k % 3 ? 'Descripción de prueba del ítem' : null,
          unit: units[k % units.length],
          reference_price: k % 5 ? { amount_cents: 100000 + k * 100, currency: k % 2 ? 'ARS' : 'USD' } : null,
        },
      })
      if (!r.ok()) throw new Error(`seed ${k}: ${r.status()} ${(await r.text()).slice(0, 200)}`)
      done++
    }
    for (let k = 0; k < n; k += 10) await Promise.all(Array.from({ length: Math.min(10, n - k) }, (_, j) => post(k + j)))
    console.log(label, 'seeded', done)
  }
  await page.goto('about:blank')
  for (const p of context.pages()) if (p !== page) await p.close()
  targets.push({ label, base, chrome, browser, results: [] })
}

try {
  for (let i = 0; i <= runs; i++) {
    const warmup = i === 0
    for (const t of i % 2 ? targets : [...targets].reverse()) {
      const url = `${t.base}${route}`
      const { lhr } = await lighthouse(url, { port: t.chrome.port, output: 'json', logLevel: 'error' }, config)
      if (lhr.runtimeError) throw new Error(`${t.label}: ${lhr.runtimeError.code}`)
      const m = lhr.audits.metrics.details.items[0]
      const row = {
        label: t.label, run: warmup ? 'warmup' : i, finalUrl: new URL(lhr.finalDisplayedUrl).pathname,
        lcpMs: Math.round(lhr.audits['largest-contentful-paint'].numericValue),
        fcpMs: Math.round(lhr.audits['first-contentful-paint'].numericValue),
        observedLcpMs: m.observedLargestContentfulPaint, observedFcpMs: m.observedFirstContentfulPaint,
        tbtMs: Math.round(lhr.audits['total-blocking-time'].numericValue),
        cls: lhr.audits['cumulative-layout-shift'].numericValue,
        benchmarkIndex: Math.round(lhr.environment.benchmarkIndex),
        lcpElement: lhr.audits['largest-contentful-paint-element']?.details?.items?.[0]?.items?.[0]?.node?.snippet?.slice(0, 80) ?? null,
        version: lhr.lighthouseVersion, throttling: lhr.configSettings.throttlingMethod,
        formFactor: lhr.configSettings.formFactor,
        userAgent: lhr.environment.hostUserAgent,
        cpuSlowdown: lhr.configSettings.throttling.cpuSlowdownMultiplier,
        rttMs: lhr.configSettings.throttling.rttMs, kbps: lhr.configSettings.throttling.throughputKbps,
      }
      t.results.push(row)
      console.log(JSON.stringify({ ...row, userAgent: undefined }))
    }
  }
} finally {
  writeFileSync(join(out, 'runs.json'), JSON.stringify(targets.map((t) => ({ label: t.label, base: t.base, route, results: t.results })), null, 2) + '\n')
  for (const t of targets) { await t.browser.close().catch(() => {}); await t.chrome.kill() }
}
