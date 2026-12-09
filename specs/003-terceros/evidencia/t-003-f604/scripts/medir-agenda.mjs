// T-003-F604: browser performance runs for the approved third-party screens. No app instrumentation.
import { createRequire } from 'node:module'
import { createHash } from 'node:crypto'
import { execFileSync } from 'node:child_process'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { resolve, join } from 'node:path'
import { randomUUID } from 'node:crypto'
import { arch, cpus, freemem, platform, release, totalmem } from 'node:os'

const web = resolve('web')
const [outputArg, base = 'https://localhost:8443', ...options] = process.argv.slice(2)
if (!outputArg) throw new Error('Uso: node medir-agenda.mjs DIRECTORIO_DATOS [BASE_URL] [--from=NFR-F2|NFR-F3|NFR-F4] [--trace=NFR-F4|--profile=NFR-F4] [--dry-run]')
const dryRun = options.includes('--dry-run')
const unknownOptions = options.filter((option) => option !== '--dry-run' && !option.startsWith('--from=') && !option.startsWith('--trace=') && !option.startsWith('--profile='))
if (unknownOptions.length) throw new Error(`Opciones no válidas: ${unknownOptions.join(', ')}`)
const traceTarget = options.find((option) => option.startsWith('--trace='))?.slice('--trace='.length) ?? null
if (traceTarget && traceTarget !== 'NFR-F4') throw new Error(`Traza no disponible: ${traceTarget}`)
const profileTarget = options.find((option) => option.startsWith('--profile='))?.slice('--profile='.length) ?? null
if (profileTarget && profileTarget !== 'NFR-F4') throw new Error(`Perfil de CPU no disponible: ${profileTarget}`)
const fromOption = options.find((option) => option.startsWith('--from='))
if ((traceTarget || profileTarget) && fromOption) throw new Error('--trace=NFR-F4 y --profile=NFR-F4 son corridas de control separadas; no se combinan con --from')
if (traceTarget && profileTarget) throw new Error('--trace=NFR-F4 y --profile=NFR-F4 son corridas de control separadas')
const startAt = fromOption?.slice('--from='.length) ?? 'NFR-F2'
if (!['NFR-F2', 'NFR-F3', 'NFR-F4'].includes(startAt)) throw new Error(`Punto de inicio no válido: ${startAt}`)
const output = resolve(outputArg)
const previousStatistics = startAt === 'NFR-F3' || startAt === 'NFR-F4'
  ? JSON.parse(readFileSync(join(output, 'statistics.json'), 'utf8'))
  : null
if (startAt === 'NFR-F3' && !previousStatistics?.NFR_F2)
  throw new Error('Para iniciar en NFR-F3 se necesitan las estadísticas NFR_F2 existentes en el directorio de salida')
if (startAt === 'NFR-F4' && (!previousStatistics?.NFR_F2 || !previousStatistics?.NFR_F3))
  throw new Error('Para iniciar en NFR-F4 se necesitan las estadísticas NFR_F2 y NFR_F3 existentes en el directorio de salida')
if (dryRun) {
  process.stdout.write(JSON.stringify({
    dryRun: true,
    output,
    startAt: traceTarget || profileTarget ? null : startAt,
    controlRun: traceTarget ? 'trace:NFR-F4' : profileTarget ? 'profile:NFR-F4' : null,
    browserWillLaunch: false,
    filesToWrite: traceTarget
      ? ['trazas/nfr-f4-warmup.trace.json', 'trazas/nfr-f4-run-1.trace.json', 'trazas/nfr-f4-run-2.trace.json', 'trazas/nfr-f4-run-3.trace.json']
      : profileTarget
        ? ['trazas/nfr-f4-render.cpuprofile', 'trazas/nfr-f4-render-profile-metadata.json']
      : [
          ...(startAt === 'NFR-F2' ? ['create-runs.json'] : []),
          ...(startAt !== 'NFR-F4' ? ['search-runs.json'] : []),
          'page-render-runs.json', 'more-results-runs.json', 'statistics.json', 'served-assets.json', 'environment.json', 'seed-summary.json',
        ],
  }, null, 2) + '\n')
  process.exit(0)
}
const require = createRequire(join(web, 'package.json'))
const { chromium } = require('playwright')
mkdirSync(output, { recursive: true })
const save = (file, value) => writeFileSync(join(output, file), JSON.stringify(value, null, 2) + '\n')
const sourceSha = execFileSync('git', ['rev-parse', 'HEAD'], { encoding: 'utf8' }).trim()
const percentile75 = (values) => [...values].sort((a, b) => a - b)[Math.ceil(0.75 * values.length) - 1]
const summarize = (values) => ({
  samples: values,
  medianMs: [...values].sort((a, b) => a - b)[Math.floor(values.length / 2)],
  p75Ms: percentile75(values),
  percentileMethod: `nearest rank: ceil(0.75 * ${values.length}), observation ${Math.ceil(0.75 * values.length)} of ${values.length} sorted samples`,
})
const accountEmail = `perf-${randomUUID()}@example.test`
const company = `Empresa performance ${randomUUID().slice(0, 8)}`
const browser = await chromium.launch({
  headless: true,
  executablePath: process.env.CHROME_PATH || undefined,
  args: ['--no-sandbox'],
})
const context = await browser.newContext({ ignoreHTTPSErrors: true, viewport: { width: 412, height: 915 } })
const failure = []
const servedAssets = new Map()
const assetCaptureTasks = []
const assetCaptureFailures = []
context.on('response', (response) => {
  const url = new URL(response.url())
  if (url.origin !== new URL(base).origin || !url.pathname.startsWith('/assets/')) return
  if (!/\.(?:m?js|css)$/.test(url.pathname) || !response.ok()) return
  const task = response.body().then((body) => {
    servedAssets.set(url.pathname, {
      path: url.pathname,
      sha256: createHash('sha256').update(body).digest('hex'),
      bytes: body.length,
    })
  }).catch(() => {
    assetCaptureFailures.push(url.pathname)
  })
  assetCaptureTasks.push(task)
})

try {
  const setup = await context.newPage()
  await setup.goto(`${base}/signup`)
  await setup.getByLabel('Tu nombre').fill('Persona de prueba')
  await setup.getByLabel('Email').fill(accountEmail)
  await setup.getByLabel('Contraseña').fill('Performance test password 123!')
  await setup.getByLabel('Nombre de la empresa').fill(company)
  await setup.getByRole('radio', { name: 'Genérico' }).check()
  await setup.getByRole('button', { name: 'Crear cuenta' }).click()
  await setup.getByRole('heading', { level: 1 }).filter({ hasText: 'Hola' }).waitFor()

  const created = []
  const batchSize = 10
  for (let start = 0; start < 220; start += batchSize) {
    const end = Math.min(start + batchSize, 220)
    const responses = await Promise.all(Array.from({ length: end - start }, (_, offset) => {
      const index = start + offset
      const matching = index < 200
      const name = matching ? `NeedleBench ${String(index + 1).padStart(3, '0')}` : `AaPagingBench ${String(index - 199).padStart(3, '0')}`
      return context.request.post(`${base}/api/v1/parties`, {
        data: { name, roles: ['customer'], phones: [{ number: `555${String(index + 100000).slice(-6)}` }] },
      }).then(async (response) => {
        if (!response.ok()) throw new Error(`No se pudo sembrar un tercero de prueba: HTTP ${response.status()}`)
        const value = await response.json()
        created.push({ id: value.id, name })
      })
    }))
    void responses
  }
  const checks = await Promise.all([
    context.request.get(`${base}/api/v1/parties?limit=100&offset=0&q=NeedleBench`),
    context.request.get(`${base}/api/v1/parties?limit=100&offset=100&q=NeedleBench`),
    context.request.get(`${base}/api/v1/parties?limit=100&offset=200`),
  ])
  if (checks.some((response) => !response.ok())) throw new Error('No se pudo verificar la siembra de terceros')
  const countMatches = (await checks[0].json()).items.length + (await checks[1].json()).items.length
  const countAll = (await checks[2].json()).items.length
  if (countMatches !== 200 || countAll !== 20 || created.length !== 220)
    throw new Error(`Conteo de siembra inesperado: ${countMatches} resultados de búsqueda, ${created.length} creados`)
  await setup.close()

  const setupCdp = async (page, { network = false } = {}) => {
    await page.setViewportSize({ width: 412, height: 915 })
    const cdp = await context.newCDPSession(page)
    await cdp.send('Emulation.setCPUThrottlingRate', { rate: 4 })
    if (network) {
      await cdp.send('Network.enable')
      await cdp.send('Network.emulateNetworkConditions', {
        offline: false,
        latency: 60 * 2.75,
        downloadThroughput: ((9_000_000 / 8) * 0.9),
        uploadThroughput: ((1_500_000 / 8) * 0.9),
        connectionType: 'cellular4g',
      })
    }
    await page.addInitScript(() => {
      window.__partyPerf = { newPointer: null, nameFocusMs: null, savePointer: null, searchInput: null, searchKeys: [] }
      document.addEventListener('pointerdown', (event) => {
        const element = event.target instanceof Element ? event.target : null
        const link = element?.closest('a')
        const button = element?.closest('button')
        if (link?.textContent?.includes('Nuevo cliente')) window.__partyPerf.newPointer = performance.now()
        if (button?.textContent?.trim() === 'Guardar') window.__partyPerf.savePointer = performance.now()
      }, true)
      document.addEventListener('focusin', (event) => {
        if (event.target instanceof HTMLInputElement && event.target.id === 'party-name' && window.__partyPerf.newPointer !== null)
          window.__partyPerf.nameFocusMs = performance.now() - window.__partyPerf.newPointer
      }, true)
      document.addEventListener('input', (event) => {
        if (event.target instanceof HTMLInputElement && event.target.id === 'party-search')
          window.__partyPerf.searchInput = performance.now()
      }, true)
      window.__eventTimingSupported = PerformanceObserver.supportedEntryTypes?.includes('event') ?? false
      window.__typingEventDurations = []
      try {
        new PerformanceObserver((list) => {
          for (const entry of list.getEntries()) {
            const target = entry.target
            if (target instanceof HTMLInputElement && target.id === 'party-search' && entry.interactionId > 0)
              window.__typingEventDurations.push({ interactionId: entry.interactionId, duration: entry.duration, name: entry.name })
          }
        }).observe({ type: 'event', buffered: true, durationThreshold: 16 })
      } catch {
        window.__eventTimingSupported = false
      }
      document.addEventListener('keydown', (event) => {
        if (!(event.target instanceof HTMLInputElement) || event.target.id !== 'party-search') return
        const eventStart = performance.now()
        window.__partyPerf.searchKeys.push(eventStart)
        requestAnimationFrame(() => requestAnimationFrame(() => {
          window.__partyPerf.lastKeyToNextPaintMs = performance.now() - eventStart
        }))
      }, true)
    })
    return cdp
  }
  const paintFrames = (page) => page.evaluate(() => new Promise((resolveFrame) => requestAnimationFrame(() => requestAnimationFrame(() => resolveFrame(performance.now())))))
  const paintFrameClock = (page) => page.evaluate(() => new Promise((resolveFrame) => {
    requestAnimationFrame(() => requestAnimationFrame((rafMs) => resolveFrame({ rafMs, timeOriginMs: performance.timeOrigin })))
  }))
  const trimCpuProfile = (profile, startTime, endTime) => {
    if (!Number.isFinite(startTime) || !Number.isFinite(endTime) || endTime <= startTime)
      throw new Error('Límites de tiempo inválidos para recortar el perfil de CPU')
    if (profile.samples?.length !== profile.timeDeltas?.length)
      throw new Error('El perfil no tiene la misma cantidad de muestras y deltas temporales')
    const sampleTimes = []
    let timestamp = profile.startTime
    for (const delta of profile.timeDeltas ?? []) {
      timestamp += delta
      sampleTimes.push(timestamp)
    }
    const selected = sampleTimes.flatMap((sampleTime, index) => sampleTime >= startTime && sampleTime <= endTime
      ? [{ sample: profile.samples[index], timestamp: sampleTime }]
      : [])
    if (selected.length === 0) throw new Error('El perfil no tiene muestras dentro del intervalo respuesta→pintado')

    const hitCounts = new Map()
    const timeDeltas = selected.map(({ sample, timestamp: sampleTime }, index) => {
      hitCounts.set(sample, (hitCounts.get(sample) ?? 0) + 1)
      return index === 0 ? sampleTime - startTime : sampleTime - selected[index - 1].timestamp
    })
    const nodes = profile.nodes.map((node) => {
      const { positionTicks, ...rest } = node
      return { ...rest, hitCount: hitCounts.get(node.id) ?? 0 }
    })
    return {
      profile: {
        ...profile,
        startTime,
        endTime,
        nodes,
        samples: selected.map(({ sample }) => sample),
        timeDeltas,
      },
      sampleCount: selected.length,
      firstSampleOffsetUs: selected[0].timestamp - startTime,
      lastSampleOffsetUs: endTime - selected.at(-1).timestamp,
    }
  }
  const isAgendaResponse = (response, { offset = 0, query } = {}) => {
    try {
      const url = new URL(response.url())
      return url.pathname === '/api/v1/parties' &&
        url.searchParams.get('offset') === String(offset) &&
        (query === undefined ? !url.searchParams.has('q') : url.searchParams.get('q') === query)
    } catch { return false }
  }
  const waitInitialAgenda = async (page) => {
    const response = page.waitForResponse((candidate) => isAgendaResponse(candidate))
    await page.goto(`${base}/parties`)
    const result = await response
    if (!result.ok()) throw new Error(`No se pudo cargar la agenda: HTTP ${result.status()}`)
    await page.waitForFunction(() => document.querySelectorAll('main ul > li').length >= 20)
    await paintFrames(page)
  }
  const waitMoreReady = (page) => page.getByRole('button', { name: 'Ver más resultados', exact: true }).waitFor({ state: 'visible', timeout: 30000 })
  const loadNextAgendaPage = async (page, expectedRows) => {
    await waitMoreReady(page)
    const response = page.waitForResponse((candidate) => isAgendaResponse(candidate, { offset: expectedRows - 20 }))
    await page.getByRole('button', { name: 'Ver más resultados', exact: true }).click()
    const result = await response
    if (!result.ok()) throw new Error(`No se pudo cargar la página ${expectedRows / 20}: HTTP ${result.status()}`)
    await page.waitForFunction((count) => document.querySelectorAll('main ul > li').length >= count, expectedRows)
    await paintFrames(page)
  }

  const removeSensitiveTraceFields = (value) => {
    if (Array.isArray(value)) return value.map(removeSensitiveTraceFields)
    if (value && typeof value === 'object') {
      return Object.fromEntries(Object.entries(value)
        .filter(([key]) => !/(?:cookie|authorization|token|password|secret|headers?)/iu.test(key))
        .map(([key, child]) => [key, removeSensitiveTraceFields(child)]))
    }
    return value
  }

  if (traceTarget === 'NFR-F4' || profileTarget === 'NFR-F4') {
    const traceDirectory = join(output, 'trazas')
    mkdirSync(traceDirectory, { recursive: true })
    const runs = [{ name: 'warmup', measured: false }, ...Array.from({ length: 3 }, (_, index) => ({ name: `run-${index + 1}`, measured: true }))]
    let profileSummary = null
    for (const run of runs) {
      const page = await context.newPage()
      const cdp = await setupCdp(page)
      if (profileTarget) {
        // T-003-F604 (003/NFR-F4): profile before navigation, then trim to Network responseEnd and
        // the second animation-frame timestamp using the shared monotonic clock.
        const samplingIntervalUs = 100
        let agendaRequestId = null
        let agendaRequestClock = null
        let agendaResponseReceived = null
        let resolveAgendaLoadingFinished
        const agendaLoadingFinishedPromise = new Promise((resolveFinished) => { resolveAgendaLoadingFinished = resolveFinished })
        cdp.on('Network.requestWillBeSent', ({ request, requestId, timestamp, wallTime }) => {
          try {
            if (new URL(request.url).pathname === '/api/v1/parties') {
              agendaRequestId = requestId
              agendaRequestClock = { timestamp, wallTime }
            }
          } catch { /* Ignore unrelated or malformed URLs. */ }
        })
        cdp.on('Network.responseReceived', ({ requestId, response, timestamp }) => {
          try {
            if (new URL(response.url).pathname !== '/api/v1/parties') return
            agendaRequestId = requestId
            agendaResponseReceived = { timestamp }
          } catch { /* Ignore unrelated or malformed URLs. */ }
        })
        cdp.on('Network.loadingFinished', ({ requestId, timestamp }) => {
          if (requestId === agendaRequestId) resolveAgendaLoadingFinished(timestamp)
        })
        await cdp.send('Network.enable')
        await cdp.send('Profiler.enable')
        await cdp.send('Profiler.setSamplingInterval', { interval: samplingIntervalUs })
        const responsePromise = page.waitForResponse((response) => isAgendaResponse(response))
        await cdp.send('Profiler.start')
        await page.goto(`${base}/parties`)
        const response = await responsePromise
        if (!response.ok()) throw new Error(`No se pudo cargar la agenda: HTTP ${response.status()}`)
        if (!agendaResponseReceived || !agendaRequestClock) throw new Error('CDP no observó Network.requestWillBeSent/responseReceived para /api/v1/parties')
        const responseEndTime = await agendaLoadingFinishedPromise
        await page.evaluate(() => performance.mark('nfr-f4-response-observed'))
        await page.waitForFunction(() => document.querySelectorAll('main ul > li').length >= 20)
        const paintedAt = await paintFrameClock(page)
        const bounds = await page.evaluate((paintClock) => {
          performance.mark('nfr-f4-first-page-painted')
          const responseMark = performance.getEntriesByName('nfr-f4-response-observed').at(-1)
          const paintMark = performance.getEntriesByName('nfr-f4-first-page-painted').at(-1)
          return {
            responseMarkMs: responseMark?.startTime ?? null,
            paintMarkMs: paintMark?.startTime ?? paintClock.rafMs,
            paintTimeOriginMs: paintClock.timeOriginMs,
            rows: document.querySelectorAll('main ul > li').length,
          }
        }, paintedAt)
        const { profile } = await cdp.send('Profiler.stop')
        await cdp.send('Profiler.disable')
        if (typeof agendaRequestClock.wallTime !== 'number') throw new Error('CDP no entregó wallTime para correlacionar el responseEnd con performance.timeOrigin')
        const responseEndMonotonicUs = responseEndTime * 1_000_000
        const paintMonotonicUs = (agendaRequestClock.timestamp + ((bounds.paintTimeOriginMs + paintedAt.rafMs) / 1000 - agendaRequestClock.wallTime)) * 1_000_000
        const clipped = trimCpuProfile(profile, responseEndMonotonicUs, paintMonotonicUs)
        if (run.measured) {
          writeFileSync(join(traceDirectory, 'nfr-f4-render.cpuprofile'), JSON.stringify(removeSensitiveTraceFields(clipped.profile)) + '\n')
          writeFileSync(join(traceDirectory, 'nfr-f4-render-profile-metadata.json'), JSON.stringify({
            clockMapping: 'Network.MonotonicTime = Network.requestWillBeSent.timestamp + (wallClockAtPaint - Network.requestWillBeSent.wallTime); CPUProfile timestamps are microseconds on the same monotonic origin.',
            responseReceivedMonotonicSeconds: agendaResponseReceived.timestamp,
            responseEndMonotonicSeconds: responseEndTime,
            paintMonotonicSeconds: paintMonotonicUs / 1_000_000,
            requestStartMonotonicSeconds: agendaRequestClock.timestamp,
            requestStartWallTimeSeconds: agendaRequestClock.wallTime,
            paintWallTimeSeconds: (bounds.paintTimeOriginMs + paintedAt.rafMs) / 1000,
            responseEndToPaintMs: (paintMonotonicUs - responseEndMonotonicUs) / 1000,
            profileRangeMs: (profile.endTime - profile.startTime) / 1000,
            clippedSamples: clipped.sampleCount,
            firstSampleOffsetUs: clipped.firstSampleOffsetUs,
            lastSampleOffsetUs: clipped.lastSampleOffsetUs,
            nominalSamplingIntervalUs: samplingIntervalUs,
            precision: 'Boundary clipping is limited by V8 sampling cadence; wall/monotonic correlation uses Network.requestWillBeSent timestamp/wallTime and renderer performance.timeOrigin, so clock conversion may add sub-millisecond error.',
          }, null, 2) + '\n')
          profileSummary = {
            responseToPaint: bounds,
            profileSamples: clipped.sampleCount,
            profileDurationMs: (profile.endTime - profile.startTime) / 1000,
            responseEndToPaintMs: (paintMonotonicUs - responseEndMonotonicUs) / 1000,
          }
        }
        await page.close()
        if (run.measured) break
        continue
      }
      const traceEvents = []
      const onData = ({ value }) => traceEvents.push(...value)
      cdp.on('Tracing.dataCollected', onData)
      const traceComplete = new Promise((resolveTrace) => cdp.once('Tracing.tracingComplete', resolveTrace))
      await cdp.send('Tracing.start', {
        transferMode: 'ReportEvents',
        traceConfig: {
          includedCategories: [
            '-*',
            'devtools.timeline',
            'disabled-by-default-devtools.timeline',
            'disabled-by-default-v8.cpu_profiler',
            'disabled-by-default-v8.cpu_profiler.hires',
            'v8',
            'blink.user_timing',
            'devtools.timeline.async',
          ],
        },
      })
      const responsePromise = page.waitForResponse((response) => isAgendaResponse(response))
      await page.goto(`${base}/parties`)
      const response = await responsePromise
      if (!response.ok()) throw new Error(`No se pudo cargar la agenda: HTTP ${response.status()}`)
      await page.evaluate(() => performance.mark('nfr-f4-response-observed'))
      await page.waitForFunction(() => document.querySelectorAll('main ul > li').length >= 20)
      const paintedAt = await paintFrames(page)
      const bounds = await page.evaluate((paintAt) => {
        performance.mark('nfr-f4-first-page-painted')
        const responseMark = performance.getEntriesByName('nfr-f4-response-observed').at(-1)
        const paintMark = performance.getEntriesByName('nfr-f4-first-page-painted').at(-1)
        return {
          responseMarkMs: responseMark?.startTime ?? null,
          paintMarkMs: paintMark?.startTime ?? paintAt,
          rows: document.querySelectorAll('main ul > li').length,
        }
      }, paintedAt)
      await cdp.send('Tracing.end')
      await traceComplete
      const safeTrace = removeSensitiveTraceFields({
        traceEvents,
        metadata: {
          measurement: 'T-003-F604 NFR-F4 first page response to paint',
          run: run.name,
          measured: run.measured,
          cpuThrottleRate: 4,
          viewport: { width: 412, height: 915 },
          categories: ['-*', 'devtools.timeline', 'disabled-by-default-devtools.timeline', 'disabled-by-default-v8.cpu_profiler', 'disabled-by-default-v8.cpu_profiler.hires', 'v8', 'blink.user_timing', 'devtools.timeline.async'],
          bounds,
          responseStatus: response.status(),
          headersPersisted: false,
        },
      })
      writeFileSync(join(traceDirectory, `nfr-f4-${run.name}.trace.json`), JSON.stringify(safeTrace) + '\n')
      await page.close()
    }
    process.stdout.write(JSON.stringify(profileTarget
      ? {
          profileTarget,
          warmups: 1,
          measuredProfiles: 1,
          profileFile: join(traceDirectory, 'nfr-f4-render.cpuprofile'),
          samplingIntervalUs: 100,
          ...profileSummary,
        }
      : { traceTarget, warmups: 1, measuredTraces: 3, traceDirectory }, null, 2) + '\n')
  } else {

  // NFR-F2: each run starts on S-20; app navigation opens the precached S-21 form.
  let nfrF2 = previousStatistics?.NFR_F2 ?? null
  let nfrF3 = previousStatistics?.NFR_F3 ?? null
  let createRuns = null
  let searchRuns = null
  if (startAt === 'NFR-F2') {
  createRuns = []
  for (let run = 0; run <= 10; run++) {
    const page = await context.newPage()
    const cdp = await setupCdp(page, { network: true })
    await page.goto(`${base}/parties`)
    await page.getByRole('heading', { name: 'Agenda', level: 1 }).waitFor()
    await page.getByRole('link', { name: /Nuevo cliente/ }).click()
    await page.getByRole('textbox', { name: 'Nombre o razón social' }).waitFor()
    const nameMs = await page.evaluate(() => window.__partyPerf.nameFocusMs)
    if (nameMs === null) throw new Error('No se observó el foco del campo Nombre tras tocar Nuevo cliente')
    const partyName = `Performance ${run} ${randomUUID().slice(0, 8)}`
    await page.getByRole('textbox', { name: 'Nombre o razón social' }).fill(partyName)
    await page.getByRole('textbox', { name: /Teléfono/ }).fill(`555${String(900000 + run).slice(-6)}`)
    await page.getByRole('button', { name: 'Guardar', exact: true }).click()
    const heading = page.getByRole('heading', { name: partyName, level: 1 })
    await heading.waitFor()
    const paintedAt = await paintFrames(page)
    const saveToHeadingMs = await page.evaluate((end) => window.__partyPerf.savePointer === null ? null : end - window.__partyPerf.savePointer, paintedAt)
    if (saveToHeadingMs === null) throw new Error('No se observó el toque en Guardar')
    createRuns.push({ run: run === 0 ? 'warmup' : run, touchToNameFocusMs: run === 0 ? null : Math.round(nameMs), saveToPartyHeadingPaintMs: run === 0 ? null : Math.round(saveToHeadingMs) })
    await cdp.send('Emulation.setCPUThrottlingRate', { rate: 1 })
    await page.close()
  }
  const createMeasured = createRuns.slice(1)
  nfrF2 = {
    warmup: createRuns[0],
    touchToNameFocus: summarize(createMeasured.map((run) => run.touchToNameFocusMs)),
    saveToPartyHeadingPaint: summarize(createMeasured.map((run) => run.saveToPartyHeadingPaintMs)),
    budgetMs: 1000,
  }
  if (createRuns) save('create-runs.json', createRuns)
  save('statistics.json', { NFR_F2: nfrF2 })
  const f2Failures = [
    ['NFR-F2 touch to name focus', nfrF2.touchToNameFocus.p75Ms, 1000],
    ['NFR-F2 save to heading', nfrF2.saveToPartyHeadingPaint.p75Ms, 1000],
  ].filter(([, value, budget]) => value > budget)
  if (f2Failures.length)
    throw new Error(`Primer incumplimiento; se detiene la medición según T-003-F604: ${JSON.stringify(f2Failures)}`)
  }

  // NFR-F3: typed input to the first painted page of search results (300 ms debounce included).
  if (startAt !== 'NFR-F4') {
  searchRuns = []
  for (let run = 0; run <= 10; run++) {
    const page = await context.newPage()
    const cdp = await setupCdp(page, { network: true })
    await waitInitialAgenda(page)
    const search = page.getByRole('searchbox', { name: 'Buscar' })
    await search.waitFor()
    const needleRowInitiallyVisible = await page.evaluate(() =>
      [...document.querySelectorAll('main ul > li')]
        .some((item) => item.textContent?.includes('NeedleBench 020')),
    )
    if (needleRowInitiallyVisible)
      throw new Error('La fila de control de NFR-F3 ya está en la agenda inicial; no puede marcarse como resultado de búsqueda')
    await page.evaluate(() => {
      window.__partyPerf.searchResultsPaint = null
      const recordSearchRow = () => {
        const row = [...document.querySelectorAll('main ul > li')]
          .find((item) => item.textContent?.includes('NeedleBench 020'))
        if (row && window.__partyPerf.searchResultsPaint === null)
          window.__partyPerf.searchResultsPaint = performance.now()
      }
      new MutationObserver(recordSearchRow).observe(document.querySelector('main') ?? document.body, {
        childList: true, subtree: true, characterData: true,
      })
    })
    const searchResponse = page.waitForResponse((response) => isAgendaResponse(response, { query: 'NeedleBench' }))
    await search.pressSequentially('NeedleBench')
    const result = await searchResponse
    if (!result.ok()) throw new Error(`No se pudo buscar en la agenda: HTTP ${result.status()}`)
    await page.waitForFunction(() => window.__partyPerf.searchResultsPaint !== null, null, { timeout: 30000 })
    const paintedAt = await paintFrames(page)
    const elapsed = await page.evaluate((end) => window.__partyPerf.searchInput === null || window.__partyPerf.searchResultsPaint === null
      ? null
      : end - window.__partyPerf.searchInput, paintedAt)
    if (elapsed === null) throw new Error('No se observó el último cambio de la búsqueda')
    const rowCount = await page.locator('main ul > li').count()
    const typing = await page.evaluate(() => {
      const durations = window.__typingEventDurations ?? []
      const byInteraction = new Map()
      for (const entry of durations) {
        byInteraction.set(entry.interactionId, Math.max(byInteraction.get(entry.interactionId) ?? 0, entry.duration))
      }
      const interactionDurations = [...byInteraction.values()]
      return {
        eventTimingSupported: window.__eventTimingSupported === true,
        eventTimingInteractionCount: interactionDurations.length,
        eventTimingInpMs: interactionDurations.length ? Math.max(...interactionDurations) : null,
        lastKeyToNextPaintMs: window.__partyPerf.lastKeyToNextPaintMs ?? null,
      }
    })
    if (typing.lastKeyToNextPaintMs === null) throw new Error('No se observó la pintura posterior a la última tecla')
    searchRuns.push({
      run: run === 0 ? 'warmup' : run,
      resultRows: rowCount,
      lastInputToResultsPaintMs: run === 0 ? null : Math.round(elapsed),
      ...typing,
      typingInpMs: run === 0 ? null : Math.round(typing.eventTimingInpMs ?? typing.lastKeyToNextPaintMs),
      typingInpMeasurement: typing.eventTimingInpMs !== null
        ? 'Event Timing: maximum duration across keyboard interactions targeting #party-search'
        : 'Fallback: last keydown to the next painted frame; no qualifying Event Timing entry was emitted',
    })
    await cdp.send('Emulation.setCPUThrottlingRate', { rate: 1 })
    await page.close()
  }
  const searchMeasured = searchRuns.slice(1)
  nfrF3 = {
    warmup: searchRuns[0],
    lastInputToResultsPaint: summarize(searchMeasured.map((run) => run.lastInputToResultsPaintMs)),
    seededMatchingParties: countMatches,
    rowsPainted: searchMeasured.map((run) => run.resultRows),
    typingInp: summarize(searchMeasured.map((run) => run.typingInpMs)),
    typingInpMeasurement: searchMeasured.every((run) => run.eventTimingInpMs !== null)
      ? 'Event Timing for keyboard interactions targeting #party-search; p75 uses the maximum duration per run'
      : 'Event Timing where emitted; otherwise last keydown to the next painted frame is reported as an explicit proxy',
    eventTimingRuns: searchMeasured.filter((run) => run.eventTimingInpMs !== null).length,
    fallbackProxyRuns: searchMeasured.filter((run) => run.eventTimingInpMs === null).length,
    typingInpBudgetMs: 200,
    budgetMs: 1000,
  }
  save('search-runs.json', searchRuns)
  save('statistics.json', { NFR_F2: nfrF2, NFR_F3: nfrF3 })
  }

  // NFR-F4: responseEnd to the first page paint, plus a 11th-page interaction after 200 rows.
  const pageRenderRuns = []
  let pageRenderWarmup
  for (let run = 0; run <= 10; run++) {
    const page = await context.newPage()
    const cdp = await setupCdp(page)
    await page.addInitScript(() => {
      window.__eventDurations = []
      try {
        new PerformanceObserver((list) => {
          for (const entry of list.getEntries())
            if (entry.interactionId) window.__eventDurations.push({ interactionId: entry.interactionId, duration: entry.duration, name: entry.name })
        }).observe({ type: 'event', buffered: true, durationThreshold: 16 })
      } catch { /* Event Timing is optional; click-to-paint is kept as a transparent proxy. */ }
    })
    await waitInitialAgenda(page)
    const firstPaintAt = await paintFrames(page)
    const firstPage = await page.evaluate((paintAt) => {
      const list = performance.getEntriesByType('resource').filter((entry) => {
        try { return new URL(entry.name).pathname === '/api/v1/parties' } catch { return false }
      }).at(-1)
      return { paintAt, responseEnd: list?.responseEnd ?? null, rows: document.querySelectorAll('main ul > li').length }
    }, firstPaintAt)
    if (firstPage.responseEnd === null) throw new Error('No se encontró Resource Timing para la respuesta de la agenda')
    const renderMs = Math.round(firstPage.paintAt - firstPage.responseEnd)
    if (run === 0) pageRenderWarmup = { run: 'warmup', rows: firstPage.rows, responseToPaintMs: renderMs }
    else pageRenderRuns.push({ run, rows: firstPage.rows, responseToPaintMs: renderMs })

    if (run === 0) {
      // discard warmup interaction sequence
      for (let pageNumber = 2; pageNumber <= 10; pageNumber++) {
        await loadNextAgendaPage(page, pageNumber * 20)
      }
      await loadNextAgendaPage(page, 220)
    }
    await cdp.send('Emulation.setCPUThrottlingRate', { rate: 1 })
    await page.close()
  }

  // One measured interaction after 10 pages are loaded. Repeat with fresh contexts and newly seeded data.
  const moreRuns = []
  for (let run = 0; run < 10; run++) {
    const page = await context.newPage()
    const cdp = await setupCdp(page)
    await page.addInitScript(() => {
      window.__eventDurations = []
      try {
        new PerformanceObserver((list) => {
          for (const entry of list.getEntries())
            if (entry.interactionId) window.__eventDurations.push({ interactionId: entry.interactionId, duration: entry.duration, name: entry.name })
        }).observe({ type: 'event', buffered: true, durationThreshold: 16 })
      } catch {}
    })
    await waitInitialAgenda(page)
    for (let pageNumber = 2; pageNumber <= 10; pageNumber++) {
      await loadNextAgendaPage(page, pageNumber * 20)
    }
    const start = await page.evaluate(() => performance.now())
    await loadNextAgendaPage(page, 220)
    const paintedAt = await paintFrames(page)
    const result = await page.evaluate(({ startAt, endAt }) => {
      const entries = window.__eventDurations.filter((entry) => entry.name === 'click' && entry.duration > 0)
      return {
        loadedRows: document.querySelectorAll('main ul > li').length,
        interactionEventDurationMs: entries.length ? Math.max(...entries.map((entry) => entry.duration)) : null,
        clickToPaintMs: endAt - startAt,
      }
    }, { startAt: start, endAt: paintedAt })
    moreRuns.push({ run: run + 1, ...result })
    await cdp.send('Emulation.setCPUThrottlingRate', { rate: 1 })
    await page.close()
  }

  const renderMeasured = pageRenderRuns
  const inpSamples = moreRuns.map((run) => run.interactionEventDurationMs ?? run.clickToPaintMs)
  const stats = {
    NFR_F2: nfrF2,
    NFR_F3: nfrF3,
    NFR_F4: {
      firstPageResponseToPaint: summarize(renderMeasured.map((run) => run.responseToPaintMs)),
      firstPageRows: renderMeasured.map((run) => run.rows),
      renderBudgetMs: 100,
      tenPagesLoadedBeforeMore: 200,
      moreResultsInteraction: summarize(inpSamples.map(Math.round)),
      moreResultsSamples: moreRuns,
      inpMeasurement: moreRuns.some((run) => run.interactionEventDurationMs !== null)
        ? 'Event Timing click duration where available; click-to-paint used only for runs without an Event Timing entry'
        : 'click-to-paint proxy; Chromium did not emit Event Timing entries for the interaction',
      inpBudgetMs: 200,
    },
  }
  const environment = {
    baseOrigin: new URL(base).origin,
    node: process.version,
    sourceSha,
    chrome: await browser.version(),
    runner: {
      os: platform(), architecture: arch(), kernel: release(),
      cpu: cpus().map(({ model, speed }) => ({ model, speed })),
      memoryBytes: totalmem(), freeMemoryBytesAtStart: freemem(),
    },
    viewport: { width: 412, height: 915 },
    cpuThrottleRate: 4,
    fast4g: { latencyMs: 165, downloadBitsPerSecond: 8_100_000, uploadBitsPerSecond: 1_350_000, connectionType: 'cellular4g', preset: 'Puppeteer Fast 4G' },
    noTraceOrDevtoolsProtocolLog: true,
    notes: [
      'A single synthetic test account was created through the signup UI; its credentials and session stay in memory only.',
      '220 synthetic parties were created through POST /api/v1/parties: 200 share the search prefix and 20 extend pagination beyond ten pages.',
      'NFR-F2 and NFR-F3 use CPU 4x and Fast 4G. NFR-F4 uses CPU 4x and no network throttling to isolate response-to-render and interaction rendering on localhost.',
      'Each sampled flow has one discarded warmup except the NFR-F4 next-page interaction, which has 10 samples after fresh page loads.',
      'No browser trace, protocol log, storage dump, URL query, console output, or session-bearing file is written.',
    ],
  }
  if (searchRuns) save('search-runs.json', searchRuns)
  save('page-render-runs.json', [pageRenderWarmup, ...renderMeasured])
  save('more-results-runs.json', moreRuns)
  save('statistics.json', stats)
  await Promise.all(assetCaptureTasks)
  if (assetCaptureFailures.length)
    throw new Error(`No se pudieron hashear assets respondidos: ${[...new Set(assetCaptureFailures)].join(', ')}`)
  if (servedAssets.size === 0)
    throw new Error('La sesión de navegador no devolvió assets JS/CSS para identificar el build servido')
  save('served-assets.json', {
    sourceSha,
    baseOrigin: new URL(base).origin,
    assets: [...servedAssets.values()].sort((a, b) => a.path.localeCompare(b.path)),
  })
  save('environment.json', environment)
  save('seed-summary.json', { seededParties: created.length, searchMatches: countMatches, totalUnfilteredParties: 220, syntheticData: true })
  const failures = [
    ['NFR-F2 touch to name focus', stats.NFR_F2.touchToNameFocus.p75Ms, 1000],
    ['NFR-F2 save to heading', stats.NFR_F2.saveToPartyHeadingPaint.p75Ms, 1000],
    ['NFR-F3 search paint', stats.NFR_F3.lastInputToResultsPaint.p75Ms, 1000],
    ['NFR-F3 typing INP', stats.NFR_F3.typingInp.p75Ms, 200],
    ['NFR-F4 response to first-page paint', stats.NFR_F4.firstPageResponseToPaint.p75Ms, 100],
    ['NFR-F4 Ver más resultados interaction', stats.NFR_F4.moreResultsInteraction.p75Ms, 200],
  ].filter(([, value, budget]) => value > budget)
  if (failures.length) failure.push(...failures)
  process.stdout.write(JSON.stringify({ statistics: stats, failures }, null, 2) + '\n')
  }
} finally {
  await context.close().catch(() => {})
  await browser.close().catch(() => {})
}
