// Scratch (not for the repo): NFR-F6, render of the catalog list with N seeded items under CPU throttling.
// Usage: node catalog-render.mjs OUT_DIR BASE_URL ITEMS RUNS
// No instrumentation in production code: the marks come from a script injected by Playwright
// (MutationObserver + two requestAnimationFrame) and from the Performance API of the page.
import { createRequire } from 'node:module'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { randomUUID } from 'node:crypto'

const web = process.env.WEB_DIR ?? process.cwd() + '/web'
const require = createRequire(web + '/package.json')
const { chromium } = require('playwright')
const chromeLauncher = require('chrome-launcher')

const [out, base, itemsArg, runsArg, rateArg] = process.argv.slice(2)
const items = Number(itemsArg)
const runs = Number(runsArg)
mkdirSync(out, { recursive: true })

const chrome = await chromeLauncher.launch({
  chromePath: chromium.executablePath(),
  chromeFlags: ['--headless=new', '--no-sandbox'],
  port: 9350,
})
const browser = await chromium.connectOverCDP(`http://127.0.0.1:${chrome.port}`)
const context = browser.contexts()[0]
const results = []
try {
  const page = await context.newPage()
  await page.goto(`${base}/signup`)
  await page.getByLabel('Tu nombre').fill('Persona de prueba')
  await page.getByLabel('Email').fill(`perf-${randomUUID()}@example.test`)
  await page.getByLabel('Contraseña').fill('Example test password 123!')
  await page.getByLabel('Nombre de la empresa').fill(`Herrería perf ${randomUUID().slice(0, 8)}`)
  await page.getByRole('radio', { name: 'Genérico' }).check()
  await page.getByRole('button', { name: 'Crear cuenta' }).click()
  await page.getByRole('heading', { level: 1 }).filter({ hasText: 'Hola' }).waitFor()

  // Seed through the Administrator's API, ten at a time.
  const units = ['unit', 'square_meter', 'linear_meter', 'hour']
  const t0 = Date.now()
  for (let k = 0; k < items; k += 10) {
    await Promise.all(
      Array.from({ length: Math.min(10, items - k) }, async (_, j) => {
        const n = k + j
        const r = await context.request.post(`${base}/api/v1/catalog-items`, {
          data: {
            name: `Ítem de prueba ${String(n).padStart(4, '0')} para el catálogo`,
            description: n % 3 ? 'Descripción de prueba del ítem' : null,
            unit: units[n % units.length],
            reference_price: n % 5 ? { amount_cents: 100000 + n * 100, currency: n % 2 ? 'ARS' : 'USD' } : null,
          },
        })
        if (!r.ok()) throw new Error(`seed ${n}: ${r.status()} ${(await r.text()).slice(0, 200)}`)
      }),
    )
  }
  const list = await context.request.get(`${base}/api/v1/catalog-items?include_archived=true`)
  const count = (await list.json()).items.length
  const bodyBytes = (await list.body()).length
  console.log(`seeded ${count} items in ${Date.now() - t0} ms; list body ${bodyBytes} bytes (identity)`)
  if (count !== items) throw new Error(`expected ${items} items, API has ${count}`)

  const mark = `() => {
    window.__m = { painted: null, longTasks: 0, longest: 0 }
    new PerformanceObserver((l) => { for (const e of l.getEntries()) { window.__m.longTasks += e.duration; window.__m.longest = Math.max(window.__m.longest, e.duration) } }).observe({ type: 'longtask', buffered: true })
    const target = ${items}
    const mo = new MutationObserver(() => {
      if (window.__m.painted !== null) return
      if (document.querySelectorAll('main ul > li').length < target) return
      window.__m.painted = -1
      requestAnimationFrame(() => requestAnimationFrame(() => { window.__m.painted = performance.now(); console.timeStamp('catalog-painted') }))
    })
    mo.observe(document, { childList: true, subtree: true })
  }`


  const rate = Number(rateArg)
  for (let i = 0; i <= runs; i++) {
    const p = await context.newPage()
    await p.setViewportSize({ width: 412, height: 823 })
    const cdp = await context.newCDPSession(p)
    await cdp.send('Emulation.setCPUThrottlingRate', { rate })
    await p.addInitScript(`(${mark})()`)
    await p.goto(`${base}/settings`)
    await p.getByRole('link', { name: /Cat[aá]logo/ }).first().waitFor()
    const warm = i === 0
    if (!warm) await browser.startTracing(p, { path: join(out, `trace-${i}.json`), categories: ['-*', 'devtools.timeline', 'disabled-by-default-devtools.timeline', 'disabled-by-default-v8.cpu_profiler', 'disabled-by-default-v8.cpu_profiler.hires', 'v8', 'blink.user_timing', 'devtools.timeline.async'] })
    await p.getByRole('link', { name: /Cat[aá]logo/ }).first().click()
    await p.waitForFunction(() => window.__m.painted > 0, null, { timeout: 120000, polling: 50 })
    await new Promise((r) => setTimeout(r, 300))
    if (!warm) await browser.stopTracing()
    await cdp.send('Emulation.setCPUThrottlingRate', { rate: 1 })
    await p.close()
    console.log('traced', i)
  }
} finally {
  await browser.close().catch(() => {})
  await chrome.kill()
}
