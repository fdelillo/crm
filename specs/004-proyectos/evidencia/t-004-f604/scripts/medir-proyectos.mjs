// T-004-F604: independent real-HTTPS performance blocks; dry-run exits before dependency import.
import { createHash, randomUUID } from 'node:crypto'
import { execFileSync } from 'node:child_process'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { createServer } from 'node:net'
import {
  arch,
  cpus,
  freemem,
  loadavg,
  platform,
  release,
  totalmem,
} from 'node:os'
import { dirname, join, resolve } from 'node:path'
import { pathToFileURL } from 'node:url'
import {
  blocks,
  httpFailure,
  interactionStatistics,
  observeHostLoad,
  waitForLoadGate,
  measurementVerdict,
  measureLighthouseLoad,
  parseOptions,
  protocol,
  statistics,
  typeOpenStateFilter,
  verifyRequests,
  watchHttpFailures,
  withAuthenticatedContext,
} from './performance.mjs'
import { seedProjects } from './seed-projects.mjs'
import { installObservers } from './browser-observers.mjs'
const opts = parseOptions(process.argv.slice(2))
const selected = opts.diagnostic
  ? [opts.diagnosticBlock]
  : opts.only
    ? [opts.only]
    : blocks.slice(blocks.indexOf(opts.from))
const outputRoot = resolve(opts.directory)
const planned = [
  'environment.json',
  'served-assets.json',
  'seed-summary.json',
  'measurement-status.json',
  ...selected.map((b) => `${b}.json`),
]
if (opts.dryRun) {
  process.stdout.write(
    JSON.stringify(
      {
        dryRun: true,
        browserWillLaunch: false,
        accountsToCreate: 2,
        blocks: selected,
        protocol,
        skipLoadGate: opts.skipLoadGate,
        loadGate: {
          ...protocol.machineLoad,
          after: 'dataset seed',
          before: 'browser launch (all selected blocks)',
        },
        diagnostic: opts.diagnostic,
        filesToWrite: planned.map((name) => join(outputRoot, 'RUN_ID', name)),
        ...(opts.diagnostic
          ? {
              diagnosticWrites: [100, 1000].flatMap((count) => {
                const labels =
                  opts.diagnosticBlock === 'render'
                    ? ['list', 'mobile', 'desktop'].map(
                        (variant) => `${count}-${variant}-0`,
                      )
                    : opts.diagnosticBlock === 'interactions'
                      ? ['typing', 'filter', 'dialog', 'note'].map(
                          (action) => `${count}-${action}-0`,
                        )
                      : [
                          'list',
                          'search',
                          'filter',
                          'page',
                          'mobile',
                          'desktop',
                          'column',
                          'detail',
                          'attachments',
                        ].map((scenario) => `${count}-${scenario}`)
                return labels.map((label) =>
                  join(
                    dirname(outputRoot),
                    'diagnostics',
                    'RUN_ID',
                    `${label}.${opts.diagnostic === 'profile' ? 'cpuprofile' : 'trace.json'}`,
                  ),
                )
              }),
            }
          : {}),
      },
      null,
      2,
    ) + '\n',
  )
  process.exit(0)
}
const require = createRequire(resolve('web/package.json'))
const { chromium } = require('playwright')
const puppeteer = require('puppeteer-core')
const { default: lighthouse } = await import(
  pathToFileURL(require.resolve('lighthouse')).href
)
const identity = JSON.parse(
  readFileSync(join(outputRoot, 'build/build-identity.json'), 'utf8'),
)
const sha256 = (bytes) => createHash('sha256').update(bytes).digest('hex')
const sourceSha = execFileSync('git', ['rev-parse', 'HEAD'], {
  encoding: 'utf8',
}).trim()
if (
  sourceSha !== identity.sourceSha ||
  sha256(readFileSync('bin/crm')) !== identity.binarySha256
)
  throw new Error('Build identity differs; rebuild and inventory first')
const trackedDiffSha256 = sha256(
  execFileSync('git', ['diff', 'HEAD', '--binary']),
)
if (trackedDiffSha256 !== identity.trackedDiffSha256)
  throw new Error('Worktree differs from build inventory')
for (const script of identity.scriptHashes)
  if (
    sha256(readFileSync(new URL(script.name, import.meta.url))) !==
    script.sha256
  )
    throw new Error('Harness changed after build inventory')
const runId = `${new Date().toISOString().replaceAll(':', '-')}-${randomUUID().slice(0, 8)}`
const output = join(outputRoot, runId)
mkdirSync(output, { recursive: true })
const save = (name, value) =>
  writeFileSync(join(output, name), JSON.stringify(value, null, 2) + '\n')
const port = await new Promise((done, fail) => {
  const server = createServer()
  server.on('error', fail)
  server.listen(0, '127.0.0.1', () => {
    const port = server.address().port
    server.close(() => done(port))
  })
})
const environment = {
  sourceSha,
  trackedDiffSha256,
  binarySha256: identity.binarySha256,
  scriptHashes: identity.scriptHashes,
  protocol,
  node: process.version,
  browser: null,
  lighthouse: require('lighthouse/package.json').version,
  playwright: require('playwright/package.json').version,
  platform: platform(),
  kernel: release(),
  architecture: arch(),
  cpus: cpus().map(({ model, speed }) => ({ model, speed })),
  totalMemoryBytes: totalmem(),
  freeMemoryBytes: freemem(),
  base: opts.base,
  selectedBlocks: selected,
  networkByBlock: {
    load: 'Lighthouse devtools throttling, exact configured values in each sample',
    render:
      'Local unthrottled network; responseEnd excludes latency/body transfer',
    interactions: protocol.network,
    requests: 'Local unthrottled network',
  },
  machineLoad: {
    ...protocol.machineLoad,
    skipLoadGate: opts.skipLoadGate,
    gates: [],
    scopes: [],
  },
  started: new Date().toISOString(),
  diagnostic: opts.diagnostic,
  limitations: [
    'Chromium desktop CPU4x emulation is not a physical mobile device; F603 remains pending.',
    'Double requestAnimationFrame is an approximation of paint, not a React commit or compositor presentation timestamp.',
    'Event Timing durationThreshold16: missing applicable entries remain unknown, never zero or a proxy.',
    'Interaction samples are controlled Event Timing observations, not field INP for a population.',
  ],
}
save('environment.json', environment)
let browser
const servedAssets = new Map(),
  datasets = [],
  results = {},
  diagnosticFiles = []
let failure = null
const httpMonitors = []
try {
  for (const count of [100, 1000]) {
    await observeScope('dataset', count, async () => {
      const fixture = await seedProjects(opts.base, count)
      datasets.push(fixture.summary)
      save('seed-summary.json', datasets)
      const gate = {
        dataset: count,
        bypass: opts.skipLoadGate,
        observations: [],
      }
      environment.machineLoad.gates.push(gate)
      await waitForLoadGate({
        readLoad: loadavg,
        bypass: opts.skipLoadGate,
        onObservation(observation) {
          gate.observations.push({
            at: new Date().toISOString(),
            ...observation,
          })
          save('environment.json', environment)
          if (observation.status === 'wait')
            process.stderr.write(
              `Waiting for host load1 <= ${protocol.machineLoad.maxLoad1}: ${observation.loadavg[0]} (${Math.round(observation.elapsedMs / 1000)}s)\n`,
            )
        },
      })
      try {
        browser = await chromium.launch({
          headless: true,
          executablePath: process.env.CHROME_PATH || undefined,
          args: [
            `--remote-debugging-port=${port}`,
            '--ignore-certificate-errors',
          ],
        })
        environment.browser = await browser.version()
        await withAuthenticatedContext(
          {
            browser,
            puppeteer,
            browserURL: `http://127.0.0.1:${port}`,
            cookies: fixture.session.browserCookies(),
          },
          async (context, puppet) => {
            const httpMonitor = watchHttpFailures(context, opts.base)
            httpMonitors.push(httpMonitor)
            // Independently verify every served build asset before measuring, without filling the page cache.
            for (const asset of identity.assets) {
              const response = await context.request
                .get(`${opts.base}/${asset.name}`, {
                  headers: { 'Accept-Encoding': 'identity' },
                })
                .catch(() => {
                  throw new Error(httpFailure('GET', `/${asset.name}`))
                })
              const body = await response.body().catch(() => {
                throw new Error(
                  httpFailure('GET', `/${asset.name}`, response.status()),
                )
              })
              if (!response.ok())
                throw new Error(
                  httpFailure('GET', `/${asset.name}`, response.status(), body),
                )
              if (sha256(body) !== asset.sha256 || body.length !== asset.bytes)
                throw new Error(
                  `Served build mismatch: ${httpFailure('GET', `/${asset.name}`, response.status(), body)}`,
                )
              servedAssets.set(asset.name, {
                path: `/${asset.name}`,
                sha256: sha256(body),
                bytes: body.length,
              })
            }
            const newPage = async (variant = 'list') => {
              const page = await context.newPage()
              await page.setViewportSize(
                variant === 'desktop' ? protocol.desktop : protocol.mobile,
              )
              await page.addInitScript(installObservers, {
                stages: fixture.stages
                  .slice(0, variant === 'desktop' ? 3 : 1)
                  .map(({ id, name }) => ({ id, name })),
                variant,
              })
              const cdp = await context.newCDPSession(page)
              await cdp.send('Network.enable')
              await cdp.send('Network.setCacheDisabled', {
                cacheDisabled: true,
              })
              await cdp.send('Emulation.setCPUThrottlingRate', {
                rate: protocol.cpuSlowdown,
              })
              return { page, cdp }
            }
            const settle = async (page) => {
              await page.waitForLoadState('networkidle')
              await page.evaluate(
                () =>
                  new Promise((done) =>
                    requestAnimationFrame(() => requestAnimationFrame(done)),
                  ),
              )
              await httpMonitor.assertHealthy()
            }
            const repetitions = opts.diagnostic
              ? 1
              : protocol.warmups + protocol.samples
            if (selected.includes('load') && count === 100)
              await observeScope('load', count, async () => {
                const runs = []
                await measureLighthouseLoad(context, puppet, {
                  lighthouse,
                  base: opts.base,
                  routes: ['/projects', `/projects/${fixture.projects[0].id}`],
                  repetitions,
                  httpMonitor,
                  onSample(sample) {
                    runs.push(sample)
                    results.load = {
                      runs,
                      byRoute: Object.fromEntries(
                        [...new Set(runs.map((r) => r.route))].map((path) => [
                          path,
                          {
                            lcp: statistics(
                              runs.filter((r) => r.route === path),
                              'lcpMs',
                              2500,
                            ),
                            cls: statistics(
                              runs.filter((r) => r.route === path),
                              'cls',
                              0.1,
                            ),
                          },
                        ]),
                      ),
                    }
                    save('load.json', results.load)
                  },
                })
              })
            if (selected.includes('render'))
              await observeScope('render', count, async () => {
                const runs = []
                for (const variant of ['list', 'mobile', 'desktop'])
                  for (let i = 0; i < repetitions; i++)
                    await observeScope(
                      'render/sample',
                      count,
                      async (sampleLoad) => {
                        const { page, cdp } = await newPage(variant)
                        const stop = await diagnosticStart(
                          cdp,
                          `${count}-${variant}-${i}`,
                        )
                        await page.goto(
                          `${opts.base}/projects${variant === 'list' ? '?view=list' : ''}`,
                        )
                        const expected = variant === 'desktop' ? 3 : 1
                        await page.waitForFunction(
                          (n) =>
                            Object.values(
                              window.__projectPerformance.renders,
                            ).filter((r) => !r.pending).length === n,
                          expected,
                        )
                        const rendered = await page.evaluate(
                          () => window.__projectPerformance.renders,
                        )
                        await httpMonitor.assertHealthy()
                        await stop()
                        await page.close()
                        runs.push({
                          dataset: count,
                          variant,
                          iteration: i,
                          warmup: i < 5,
                          columns: rendered,
                          machineLoad: sampleLoad,
                        })
                        results.render ??= []
                        results.render = results.render.filter(
                          (r) => r.dataset !== count,
                        )
                        results.render.push({
                          dataset: count,
                          runs,
                          variants: Object.fromEntries(
                            ['list', 'mobile', 'desktop'].map((v) => [
                              v,
                              Object.fromEntries(
                                [
                                  ...new Set(
                                    runs
                                      .filter((r) => r.variant === v)
                                      .flatMap((r) => Object.keys(r.columns)),
                                  ),
                                ].map((id) => [
                                  id,
                                  statistics(
                                    runs
                                      .filter((r) => r.variant === v)
                                      .map((r) => ({
                                        warmup: r.warmup,
                                        renderMs: r.columns[id]?.renderMs,
                                      })),
                                    'renderMs',
                                    v === 'list' ? 150 : null,
                                  ),
                                ]),
                              ),
                            ]),
                          ),
                        })
                        save('render.json', results.render)
                      },
                      { variant, iteration: i, warmup: i < protocol.warmups },
                    )
              })
            if (selected.includes('interactions'))
              await observeScope('interactions', count, async () => {
                const runs = []
                for (const action of ['typing', 'filter', 'dialog', 'note'])
                  for (let i = 0; i < repetitions; i++)
                    await observeScope(
                      'interactions/sample',
                      count,
                      async (sampleLoad) => {
                        const { page, cdp } = await newPage('list')
                        await cdp.send(
                          'Network.emulateNetworkConditions',
                          protocol.network,
                        )
                        await page.goto(
                          `${opts.base}${action === 'note' ? `/projects/${fixture.projects[0].id}?section=notes` : '/projects?view=list'}`,
                        )
                        await settle(page)
                        if (action === 'filter') {
                          await page
                            .getByRole('button', {
                              name: 'Filtros',
                              exact: true,
                            })
                            .click()
                          await page
                            .getByLabel('Estado', { exact: true })
                            .focus()
                        }
                        if (action === 'note')
                          await page
                            .getByRole('textbox', { name: 'Nota', exact: true })
                            .fill('Nota sintética de interacción')
                        const stop = await diagnosticStart(
                          cdp,
                          `${count}-${action}-${i}`,
                        )
                        await page.evaluate((action) => {
                          const s = window.__projectPerformance
                          s.arm = {
                            action,
                            start: performance.now(),
                            previousValue: 'all',
                          }
                          s.feedback = []
                          s.events = []
                          s.pending = []
                        }, action)
                        if (action === 'typing')
                          await page
                            .getByRole('searchbox', {
                              name: 'Buscar por nombre, número o dirección',
                            })
                            .pressSequentially('sintético', { delay: 20 })
                        if (action === 'filter') {
                          // Native keyboard input produces Event Timing; selectOption dispatches synthetic events.
                          await typeOpenStateFilter(
                            page.getByLabel('Estado', { exact: true }),
                            { timeoutMs: 10000 },
                          )
                        }
                        if (action === 'dialog')
                          await page
                            .getByRole('button', { name: /^Cambiar etapa de/u })
                            .first()
                            .click()
                        if (action === 'note')
                          await page
                            .getByRole('button', {
                              name: 'Agregar nota',
                              exact: true,
                            })
                            .click()
                        if (action === 'note')
                          await page
                            .getByText('Agregaste la nota.', { exact: true })
                            .waitFor()
                        if (action === 'typing')
                          await page.waitForResponse(
                            (response) =>
                              new URL(response.url()).searchParams.get('q') ===
                                'sintético' && response.ok(),
                          )
                        await settle(page)
                        // Allow buffered Event Timing delivery; the measurement timestamps were captured in the page.
                        await page.waitForTimeout(250)
                        const observed = await page.evaluate(() => {
                          const s = window.__projectPerformance
                          return {
                            events: s.events,
                            feedback: s.feedback,
                            expectedFeedbackEvents: s.pending.length,
                            eventTimingSupported: s.eventTimingSupported,
                          }
                        })
                        const completeFeedback =
                          observed.feedback.length ===
                            observed.expectedFeedbackEvents &&
                          observed.feedback.length > 0
                        runs.push({
                          dataset: count,
                          action,
                          iteration: i,
                          warmup: i < 5,
                          ...observed,
                          machineLoad: sampleLoad,
                          inpMs: observed.events.length
                            ? Math.max(
                                ...observed.events.map((e) => e.duration),
                              )
                            : null,
                          feedbackMs: completeFeedback
                            ? Math.max(
                                ...observed.feedback.map((e) => e.feedbackMs),
                              )
                            : null,
                        })
                        await stop()
                        await page.close()
                        results.interactions ??= []
                        results.interactions = results.interactions.filter(
                          (r) => r.dataset !== count,
                        )
                        results.interactions.push({
                          dataset: count,
                          runs,
                          byAction: Object.fromEntries(
                            ['typing', 'filter', 'dialog', 'note'].map((a) => [
                              a,
                              {
                                eventTiming: interactionStatistics(
                                  runs.filter((r) => r.action === a),
                                  a,
                                  'eventTiming',
                                ),
                                feedback: interactionStatistics(
                                  runs.filter((r) => r.action === a),
                                  a,
                                  'feedback',
                                ),
                              },
                            ]),
                          ),
                        })
                        save('interactions.json', results.interactions)
                      },
                      { action, iteration: i, warmup: i < protocol.warmups },
                    )
              })
            if (selected.includes('requests'))
              await observeScope('requests', count, async () => {
                const runs = []
                const q = (fields = {}) =>
                  `/api/v1/projects?${new URLSearchParams({ limit: '20', offset: '0', ...fields })}`
                for (const scenario of [
                  'list',
                  'search',
                  'filter',
                  'page',
                  'mobile',
                  'desktop',
                  'column',
                  'detail',
                  'attachments',
                ]) {
                  const { page, cdp } = await newPage(
                    ['desktop', 'column'].includes(scenario)
                      ? 'desktop'
                      : scenario,
                  )
                  const requests = [],
                    tasks = []
                  page.on('request', (req) => {
                    if (new URL(req.url()).pathname.startsWith('/api/v1/'))
                      requests.push({
                        request: req,
                        method: req.method(),
                        url:
                          new URL(req.url()).pathname +
                          new URL(req.url()).search,
                        status: null,
                        bytes: null,
                      })
                  })
                  page.on('response', (response) => {
                    const row = requests.find(
                      (r) => r.request === response.request(),
                    )
                    if (row) {
                      row.status = response.status()
                      tasks.push(
                        response
                          .body()
                          .then((body) => {
                            row.bytes = body.length
                          })
                          .catch(() => {
                            row.bytes = null
                          }),
                      )
                    }
                  })
                  const stop = await diagnosticStart(
                    cdp,
                    `${count}-${scenario}`,
                  )
                  const detail = ['detail', 'attachments'].includes(scenario)
                  const board = ['mobile', 'desktop', 'column'].includes(
                    scenario,
                  )
                  await page.goto(
                    `${opts.base}${detail ? `/projects/${fixture.projects[0].id}${scenario === 'attachments' ? '?section=files' : ''}` : `/projects${board ? '' : '?view=list'}`}`,
                  )
                  await settle(page)
                  if (detail) {
                    await page
                      .getByRole('link', { name: 'Datos', exact: true })
                      .waitFor()
                    if (scenario === 'attachments')
                      await page
                        .getByRole('button', { name: /^Abrir /u })
                        .first()
                        .waitFor()
                  }
                  const expected = detail
                    ? []
                    : board
                      ? fixture.stages
                          .slice(0, scenario === 'mobile' ? 1 : 3)
                          .map((s) => q({ stage_id: s.id }))
                      : [q()]
                  if (scenario === 'search') {
                    await page
                      .getByRole('searchbox')
                      .pressSequentially('sintético', { delay: 20 })
                    await page.waitForResponse(
                      (r) =>
                        new URL(r.url()).searchParams.get('q') ===
                          'sintético' && r.ok(),
                    )
                    expected.push(q({ q: 'sintético' }))
                  }
                  if (scenario === 'filter') {
                    await page
                      .getByRole('button', { name: 'Filtros', exact: true })
                      .click()
                    const answered = page.waitForResponse(
                      (response) =>
                        new URL(response.url()).searchParams.get('status') ===
                          'open' && response.ok(),
                    )
                    await typeOpenStateFilter(
                      page.getByLabel('Estado', { exact: true }),
                      { timeoutMs: 10000 },
                    )
                    await answered
                    expected.push(q({ status: 'open' }))
                  }
                  if (scenario === 'page') {
                    await page
                      .getByRole('button', {
                        name: 'Ver más resultados',
                        exact: true,
                      })
                      .click()
                    expected.push(q({ offset: '20' }))
                  }
                  if (scenario === 'column') {
                    await page
                      .getByRole('button', {
                        name: `Cargar etapa ${fixture.stages[3].name}`,
                        exact: true,
                      })
                      .click()
                    expected.push(q({ stage_id: fixture.stages[3].id }))
                  }
                  await settle(page)
                  await Promise.all(tasks)
                  await stop()
                  const records = requests.map(({ request, ...r }) => {
                    void request
                    return r
                  })
                  runs.push({
                    dataset: count,
                    scenario,
                    requests: records,
                    result: verifyRequests(records, expected, {
                      detailId: detail ? fixture.projects[0].id : null,
                      attachments: scenario === 'attachments',
                    }),
                  })
                  await page.close()
                }
                results.requests ??= []
                results.requests.push({ dataset: count, runs })
                save('requests.json', results.requests)
              })
            await httpMonitor.assertHealthy()
          },
        )
      } finally {
        const currentBrowser = browser
        browser = undefined
        await currentBrowser?.close()
      }
    })
  }
} catch (error) {
  const httpErrors = (
    await Promise.all(httpMonitors.map((monitor) => monitor.failureMessage()))
  ).filter(Boolean)
  // Browser timeout messages can include protocol details; prefer the sanitized HTTP cause.
  failure = httpErrors.length ? httpErrors.join('\n') : error.message
  process.exitCode = 1
} finally {
  await browser?.close()
  environment.finished = new Date().toISOString()
  save('environment.json', environment)
  save('served-assets.json', {
    sourceSha,
    binarySha256: identity.binarySha256,
    assets: [...servedAssets.values()],
  })
  const verdict = measurementVerdict(results, selected)
  save('measurement-status.json', {
    runId,
    selectedBlocks: selected,
    diagnostic: opts.diagnostic,
    httpDiagnostics: (
      await Promise.all(httpMonitors.map((monitor) => monitor.message()))
    ).filter(Boolean),
    failure,
    physicalDevice: 'pending F603',
    diagnosticFiles,
    measured: !failure && !opts.diagnostic,
    verdict,
    instruction:
      'Only selected blocks are assessed; F604 remains pending until all blocks and build budgets are complete. Diagnostic runs never satisfy gates.',
  })
  if (!opts.diagnostic && !verdict.pass) process.exitCode = 1
  if (failure) process.stderr.write(`Measurement stopped: ${failure}\n`)
}
async function observeScope(block, dataset, measure, detail = {}) {
  const record = { block, dataset, ...detail }
  environment.machineLoad.scopes.push(record)
  return observeHostLoad(
    {
      record,
      snapshot: () => ({ at: new Date().toISOString(), loadavg: loadavg() }),
      onChange() {
        save('environment.json', environment)
        if (block.endsWith('/sample')) {
          const resultBlock = block.split('/')[0]
          if (results[resultBlock])
            save(`${resultBlock}.json`, results[resultBlock])
        }
      },
    },
    measure,
  )
}
async function diagnosticStart(cdp, label) {
  if (!opts.diagnostic) return async () => {}
  const dir = join(dirname(outputRoot), 'diagnostics', runId)
  mkdirSync(dir, { recursive: true })
  if (opts.diagnostic === 'profile') {
    await cdp.send('Profiler.enable')
    await cdp.send('Profiler.start')
    return async () => {
      const { profile } = await cdp.send('Profiler.stop')
      const path = join(dir, `${label}.cpuprofile`)
      writeFileSync(path, JSON.stringify(profile))
      diagnosticFiles.push(path)
    }
  }
  const events = []
  const listener = ({ value }) => {
    for (const event of value) {
      const { name, cat, ph, ts, dur, pid, tid } = event
      events.push({ name, cat, ph, ts, dur, pid, tid })
    }
  }
  cdp.on('Tracing.dataCollected', listener)
  await cdp.send('Tracing.start', {
    categories: 'devtools.timeline,v8.execute',
    transferMode: 'ReportEvents',
  })
  return async () => {
    const ended = new Promise((done) =>
      cdp.once('Tracing.tracingComplete', done),
    )
    await cdp.send('Tracing.end')
    await ended
    cdp.off('Tracing.dataCollected', listener)
    const path = join(dir, `${label}.trace.json`)
    writeFileSync(
      path,
      JSON.stringify({
        traceEvents: events,
        sanitation:
          'All args removed before persistence; no protocol log, headers or response bodies retained.',
      }),
    )
    diagnosticFiles.push(path)
  }
}
