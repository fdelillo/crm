// T-004-F604: shared, side-effect-free protocol for chunks, samples and HTTP evidence.
import { posix } from 'node:path'

// Problem bodies contain only contract diagnostics; never persist arbitrary server text or headers.
export function diagnosticSecrets(value) {
  if (!value || typeof value !== 'object') return []
  return Object.entries(value).flatMap(([key, item]) => {
    if (
      typeof item === 'string' &&
      /password|cookie|token|authorization/i.test(key)
    )
      return [
        item,
        ...item
          .split(';')
          .map((part) => part.slice(part.indexOf('=') + 1).trim()),
        item.replace(/^Bearer\s+/i, ''),
      ].filter(Boolean)
    return diagnosticSecrets(item)
  })
}
export function httpFailure(method, path, status, body, secrets = []) {
  const url = new URL(path, 'https://localhost:8443')
  const route = /^https?:$/.test(url.protocol)
    ? url.pathname
    : `${url.protocol}[non-http URL]`
  let problem
  if (body === undefined || body === null) problem = 'unavailable'
  else {
    const raw = Buffer.isBuffer(body) ? body.toString('utf8') : String(body)
    try {
      const parsed = JSON.parse(raw)
      const hidden = [...secrets, ...diagnosticSecrets(parsed)].filter(Boolean)
      const text = (value) => {
        if (typeof value !== 'string') return null
        for (const secret of hidden)
          value = value.replaceAll(secret, '[redacted]')
        return value.replace(
          /\b(?:Bearer\s+\S+|(?:password|token|cookie|authorization)\s*[:=]\s*\S+)/gi,
          '[redacted]',
        )
      }
      problem = JSON.stringify({
        code: text(parsed?.code),
        title: text(parsed?.title),
        errors: Array.isArray(parsed?.errors)
          ? parsed.errors.map((error) => ({
              field: text(error?.field),
              code: text(error?.code),
            }))
          : [],
      })
    } catch {
      problem = JSON.stringify({
        format: 'non-json',
        bytes: Buffer.byteLength(raw),
      })
    }
  }
  return `${method} ${route}: ${status === undefined || status === null ? 'status=unavailable' : `HTTP ${status}`}; body=${problem}`
}

// Catch HTTP failures even when a later UI wait fails before the response is inspected.
export function watchHttpFailures(source, base) {
  const measured = new URL(base)
  if (!/^https?:$/.test(measured.protocol))
    throw new Error('HTTP monitoring requires an HTTP(S) origin')
  const isMeasured = (value) => {
    try {
      const url = new URL(value)
      return (
        url.protocol === measured.protocol && url.origin === measured.origin
      )
    } catch {
      return false
    }
  }
  const failures = [],
    diagnostics = [],
    pending = []
  source.on('response', (response) => {
    if (!isMeasured(response.url()) || response.status() < 400) return
    const request = response.request()
    pending.push(
      (async () => {
        const [body, headers] = await Promise.all([
          response.body().catch(() => undefined),
          request.allHeaders().catch(() => ({})),
        ])
        failures.push(
          httpFailure(
            request.method(),
            response.url(),
            response.status(),
            body,
            diagnosticSecrets(headers),
          ),
        )
      })(),
    )
  })
  source.on('requestfailed', (request) => {
    if (!isMeasured(request.url())) return
    const errorText = request.failure()?.errorText
    const resourceType = request.resourceType()
    // Browser free text may contain credentials or URLs; retain only technical enum values.
    const safeError =
      typeof errorText !== 'string'
        ? 'unavailable'
        : /^net::ERR_[A-Z0-9_]+$/.test(errorText)
          ? errorText
          : '[redacted]'
    const safeType =
      /^(?:document|stylesheet|image|media|font|script|texttrack|xhr|fetch|eventsource|websocket|manifest|other)$/.test(
        resourceType,
      )
        ? resourceType
        : '[redacted]'
    const message = `${httpFailure(request.method(), request.url())}; errorText=${safeError}; resourceType=${safeType}`
    // Replaced document navigations can be cancelled; every other origin failure is fatal.
    if (
      resourceType === 'document' &&
      request.isNavigationRequest() === true &&
      errorText === 'net::ERR_ABORTED'
    )
      diagnostics.push(`non-fatal navigation cancellation: ${message}`)
    else failures.push(message)
  })
  return {
    async message() {
      await Promise.all(pending)
      return [...failures, ...diagnostics].join('\n')
    },
    async failureMessage() {
      await Promise.all(pending)
      return failures.join('\n')
    },
    async assertHealthy() {
      const message = await this.failureMessage()
      if (message) throw new Error(message)
    },
  }
}
export const blocks = ['load', 'render', 'interactions', 'requests']
export const protocol = {
  warmups: 5,
  samples: 20,
  percentile: 'nearest rank ceil(.75 * 20) = position 15/20',
  cpuSlowdown: 4,
  searchText: 'sintético',
  typingDelayMs: 20,
  machineLoad: { maxLoad1: 3, maxWaitMs: 300000, pollMs: 5000 },
  mobile: { width: 412, height: 915 },
  desktop: { width: 1440, height: 1000 },
  network: {
    offline: false,
    latency: 165,
    downloadThroughput: 1012500,
    uploadThroughput: 168750,
    connectionType: 'cellular4g',
  },
  budgets: {
    lcpMs: 2500,
    cls: 0.1,
    renderMs: 150,
    feedbackMs: 100,
    inpMs: 200,
  },
}

// T-004-F604: Puppeteer snapshots existing contexts when it connects.
export async function withAuthenticatedContext(
  { browser, puppeteer, browserURL, cookies },
  measure,
) {
  const context = await browser.newContext({
    viewport: protocol.mobile,
    ignoreHTTPSErrors: true,
    serviceWorkers: 'block',
  })
  let puppet
  try {
    await context.addCookies(cookies)
    puppet = await puppeteer.connect({ browserURL, defaultViewport: null })
    return await measure(context, puppet)
  } finally {
    try {
      await puppet?.disconnect()
    } finally {
      await context.close()
    }
  }
}

export async function measureLighthouseLoad(
  context,
  puppet,
  { lighthouse, base, routes, repetitions, httpMonitor, onSample },
) {
  const probe = await context.newPage()
  let cdp, page
  let visitedLogin = false
  const watchNavigation = (frame) => {
    if (
      frame === page.mainFrame() &&
      /^\/login\/?$/.test(new URL(frame.url()).pathname)
    )
      visitedLogin = true
  }
  try {
    cdp = await context.newCDPSession(probe)
    const { targetInfo } = await cdp.send('Target.getTargetInfo')
    const puppetContext = puppet
      .browserContexts()
      .find(
        (candidate) =>
          targetInfo.browserContextId &&
          candidate.id === targetInfo.browserContextId,
      )
    if (!puppetContext)
      throw new Error(
        'Cannot connect Lighthouse to the authenticated in-memory context',
      )
    page = await puppetContext.newPage()
    page.on('framenavigated', watchNavigation)
    for (const route of routes)
      for (let iteration = 0; iteration < repetitions; iteration++) {
        const url = `${base}${route}`
        visitedLogin = false
        // Lighthouse alone owns CPU/network emulation here; no doubled CDP throttling.
        const result = await lighthouse(
          url,
          {
            onlyCategories: ['performance'],
            logLevel: 'error',
            disableStorageReset: false,
            throttlingMethod: 'devtools',
            throttling: {
              requestLatencyMs: protocol.network.latency,
              downloadThroughputKbps:
                (protocol.network.downloadThroughput * 8) / 1024,
              uploadThroughputKbps:
                (protocol.network.uploadThroughput * 8) / 1024,
              cpuSlowdownMultiplier: protocol.cpuSlowdown,
            },
            screenEmulation: {
              mobile: true,
              ...protocol.mobile,
              deviceScaleFactor: 1,
              disabled: false,
            },
            formFactor: 'mobile',
            maxWaitForLoad: 60000,
          },
          undefined,
          page,
        )
        await httpMonitor.assertHealthy()
        if (!result?.lhr) throw new Error('Lighthouse returned no report')
        const { lhr } = result
        if (lhr.runtimeError)
          throw new Error(`Lighthouse failed: ${lhr.runtimeError.code}`)
        if (
          visitedLogin ||
          [lhr.finalDisplayedUrl, lhr.finalUrl, page.url()].some(
            (actual) => !actual || new URL(actual).href !== new URL(url).href,
          )
        )
          throw new Error('Lighthouse navigation was redirected')
        await onSample({
          route,
          iteration,
          warmup: iteration < protocol.warmups,
          lcpMs: lhr.audits['largest-contentful-paint'].numericValue,
          cls: lhr.audits['cumulative-layout-shift'].numericValue,
          configSettings: lhr.configSettings,
          lighthouseEnvironment: lhr.environment,
          runWarnings: lhr.runWarnings,
        })
      }
  } finally {
    page?.off('framenavigated', watchNavigation)
    try {
      await page?.close()
    } finally {
      try {
        await cdp?.detach()
      } finally {
        await probe.close()
      }
    }
  }
}
export function nearestRank(values) {
  if (!values.length || values.some((v) => !Number.isFinite(v) || v < 0))
    throw new Error('Finite nonnegative samples required')
  return [...values].sort((a, b) => a - b)[Math.ceil(0.75 * values.length) - 1]
}
export function statistics(runs, field, budget) {
  const values = runs.filter((r) => !r.warmup).map((r) => r[field])
  const complete =
    values.length === 20 && values.every((v) => Number.isFinite(v) && v >= 0)
  const warmupCount = runs.filter((r) => r.warmup).length
  const protocolComplete = complete && warmupCount === protocol.warmups
  return {
    samples: values,
    sampleCount: values.length,
    warmupCount,
    p75: protocolComplete ? nearestRank(values) : null,
    budget,
    pass:
      protocolComplete && budget !== null
        ? nearestRank(values) <= budget
        : null,
    complete: protocolComplete,
    method: protocol.percentile,
  }
}
// DD-F24 accepts only the measured modal-opening feedback, without altering the threshold.
export function interactionStatistics(runs, action, metric) {
  const result = statistics(
    runs,
    metric === 'eventTiming' ? 'inpMs' : 'feedbackMs',
    metric === 'eventTiming'
      ? protocol.budgets.inpMs
      : protocol.budgets.feedbackMs,
  )
  if (action === 'dialog' && metric === 'feedback' && result.pass === false)
    result.acceptedException = 'DD-F24'
  return result
}

// CDP keyDown carries Unicode text itself; insertText alone has no originating keydown.
export async function typeSearchTerm(
  cdp,
  search,
  { sleep = (ms) => new Promise((done) => setTimeout(done, ms)) } = {},
) {
  await search.focus()
  for (const character of protocol.searchText) {
    await cdp.send('Input.dispatchKeyEvent', {
      type: 'keyDown',
      key: character,
      text: character,
      unmodifiedText: character,
    })
    try {
      await sleep(protocol.typingDelayMs)
    } finally {
      await cdp.send('Input.dispatchKeyEvent', {
        type: 'keyUp',
        key: character,
      })
    }
  }
}
// Expectations come from the protocol, never from pending or the sequence actually observed.
export function measureInteractionFeedback(action, observed) {
  if (!['typing', 'filter', 'dialog', 'note'].includes(action))
    throw new Error('Unknown feedback action')
  const expectedKeys =
    action === 'typing' ? Array.from(protocol.searchText) : null
  const expectedFeedbackEvents = expectedKeys?.length ?? 1
  const feedbackComplete =
    observed.observedFeedbackEvents === expectedFeedbackEvents &&
    observed.feedback.length === expectedFeedbackEvents &&
    observed.originatingKeys.length === expectedFeedbackEvents &&
    (!expectedKeys ||
      observed.originatingKeys.every(
        (key, index) => key === expectedKeys[index],
      )) &&
    observed.feedback.every(
      (entry) => Number.isFinite(entry.feedbackMs) && entry.feedbackMs >= 0,
    )
  return {
    expectedFeedbackEvents,
    feedbackComplete,
    feedbackMs: feedbackComplete
      ? Math.max(...observed.feedback.map((entry) => entry.feedbackMs))
      : null,
  }
}

export function loadGateStatus(load, elapsedMs, bypass = false) {
  if (bypass) return 'bypass'
  if (!Number.isFinite(load[0]) || load[0] < 0) return 'stop'
  if (load[0] <= protocol.machineLoad.maxLoad1) return 'proceed'
  return elapsedMs >= protocol.machineLoad.maxWaitMs ? 'stop' : 'wait'
}
export async function waitForLoadGate({
  readLoad,
  bypass = false,
  now = () => performance.now(),
  sleep = (ms) => new Promise((done) => setTimeout(done, ms)),
  onObservation = () => {},
}) {
  const started = now()
  for (;;) {
    const elapsedMs = now() - started
    const load = readLoad()
    const status = loadGateStatus(load, elapsedMs, bypass)
    await onObservation({ elapsedMs, loadavg: load, status })
    if (status === 'stop')
      throw new Error(
        `Host load precondition failed: load1=${load[0]} must be <=${protocol.machineLoad.maxLoad1}; maximum wait ${protocol.machineLoad.maxWaitMs} ms. Browser not launched; --skip-load-gate explicitly bypasses this gate and is recorded.`,
      )
    if (status !== 'wait') return status
    await sleep(
      Math.min(
        protocol.machineLoad.pollMs,
        protocol.machineLoad.maxWaitMs - elapsedMs,
      ),
    )
  }
}
export async function observeHostLoad({ record, snapshot, onChange }, measure) {
  record.start = snapshot()
  await onChange(record)
  try {
    return await measure(record)
  } finally {
    record.end = snapshot()
    await onChange(record)
  }
}
export const requestScenarios = [
  'list',
  'search',
  'filter',
  'page',
  'mobile',
  'desktop',
  'column',
  'detail',
  'attachments',
]
export function datasetsForBlocks(selected) {
  return selected.length === 1 && selected[0] === 'load' ? [100] : [100, 1000]
}
export function measurementVerdict(results, selected, { failure = null } = {}) {
  const missingBlocks = selected.filter((block) => !results[block])
  const missingCells = []
  const requireCell = (condition, path) => {
    if (!condition) missingCells.push(path)
  }
  const statistic = (value) =>
    value &&
    typeof value === 'object' &&
    value.complete === true &&
    (value.pass === true ||
      value.pass === false ||
      (value.pass === null && value.budget === null))
  const datasetRows = (block) => {
    const rows = Array.isArray(results[block]) ? results[block] : []
    requireCell(
      rows.length === 2 &&
        [100, 1000].every(
          (count) => rows.filter((row) => row.dataset === count).length === 1,
        ),
      `${block}.datasets[100,1000]`,
    )
    return rows
  }
  for (const block of selected) {
    if (block === 'load') {
      const load = results.load,
        routes = Object.entries(load?.byRoute ?? {})
      requireCell(load?.dataset === 100, 'load.dataset100')
      requireCell(
        routes.length === 2 &&
          routes.some(([route]) => route === '/projects') &&
          routes.filter(([route]) => /^\/projects\/[^/?]+$/.test(route))
            .length === 1,
        'load.routes[/projects,/projects/:id]',
      )
      for (const [route, metrics] of routes)
        for (const metric of ['lcp', 'cls'])
          requireCell(statistic(metrics?.[metric]), `load.${route}.${metric}`)
    } else if (block === 'render') {
      for (const row of datasetRows(block))
        for (const [variant, count] of [
          ['list', 1],
          ['mobile', 1],
          ['desktop', 3],
        ]) {
          const columns = Object.entries(row.variants?.[variant] ?? {})
          requireCell(
            columns.length === count &&
              (variant !== 'list' || columns[0]?.[0] === 'list'),
            `render.${row.dataset}.${variant}.columns${count}`,
          )
          for (const [column, value] of columns)
            requireCell(
              statistic(value),
              `render.${row.dataset}.${variant}.${column}`,
            )
        }
    } else if (block === 'interactions') {
      for (const row of datasetRows(block))
        for (const action of ['typing', 'filter', 'dialog', 'note'])
          for (const metric of ['eventTiming', 'feedback'])
            requireCell(
              statistic(row.byAction?.[action]?.[metric]),
              `interactions.${row.dataset}.${action}.${metric}`,
            )
    } else if (block === 'requests') {
      for (const row of datasetRows(block)) {
        const runs = Array.isArray(row.runs) ? row.runs : []
        requireCell(
          runs.length === requestScenarios.length,
          `requests.${row.dataset}.scenarios9`,
        )
        for (const scenario of requestScenarios) {
          const matches = runs.filter((run) => run.scenario === scenario)
          requireCell(
            matches.length === 1 &&
              typeof matches[0]?.result?.pass === 'boolean',
            `requests.${row.dataset}.${scenario}`,
          )
        }
      }
    } else requireCell(false, `unknown block ${block}`)
  }
  let incomplete = 0,
    failed = 0
  const acceptedExceptions = []
  const visit = (value, path = []) => {
    if (!value || typeof value !== 'object') return
    if ('complete' in value && !value.complete) incomplete++
    if (value.pass === false) {
      if (
        /^interactions\.\d+\.byAction\.dialog\.feedback$/.test(
          path.join('.'),
        ) &&
        value.complete === true &&
        value.budget === protocol.budgets.feedbackMs &&
        value.acceptedException === 'DD-F24'
      )
        acceptedExceptions.push({
          decision: 'DD-F24',
          path: path.join('.'),
          p75: value.p75,
          budget: value.budget,
        })
      else failed++
    }
    for (const [key, child] of Object.entries(value))
      visit(child, [...path, key])
  }
  for (const block of selected) visit(results[block], [block])
  const partial = blocks.some((block) => !selected.includes(block))
  return {
    pass:
      selected.length > 0 &&
      !failure &&
      !missingBlocks.length &&
      !missingCells.length &&
      !incomplete &&
      !failed,
    partial,
    approvesF604: false,
    missingBlocks,
    missingCells,
    incompleteStatistics: incomplete,
    failedBudgetsOrRequests: failed,
    acceptedExceptions,
  }
}
// Own request accounting makes each settle require a new, continuous 500 ms silence interval.
export function watchNetworkSilence(
  source,
  {
    now = () => performance.now(),
    sleep = (ms) => new Promise((done) => setTimeout(done, ms)),
    pollMs = 25,
  } = {},
) {
  const inFlight = new Set()
  let lastEvent = now()
  const started = (request) => {
    inFlight.add(request)
    lastEvent = now()
  }
  const finished = (request) => {
    inFlight.delete(request)
    lastEvent = now()
  }
  source.on('request', started)
  source.on('requestfinished', finished)
  source.on('requestfailed', finished)
  return {
    async wait({ timeoutMs = 30000, silenceMs = 500 } = {}) {
      const start = now()
      for (;;) {
        const elapsed = now() - start
        if (!inFlight.size && now() - Math.max(start, lastEvent) >= silenceMs)
          return
        if (elapsed >= timeoutMs)
          throw new Error(
            `Network silence timed out after ${timeoutMs} ms; in-flight=${inFlight.size}`,
          )
        await sleep(Math.min(pollMs, timeoutMs - elapsed))
      }
    },
    dispose() {
      source.off('request', started)
      source.off('requestfinished', finished)
      source.off('requestfailed', finished)
    },
  }
}
// Status construction is shared with pure tests; no runtime failure can preserve a passing verdict.
export function measurementStatus({
  results,
  selectedBlocks,
  diagnostic = null,
  skipLoadGate = false,
  failure = null,
}) {
  const verdict = measurementVerdict(results, selectedBlocks, { failure })
  return {
    selectedBlocks,
    diagnostic,
    skipLoadGate,
    failure,
    partial: verdict.partial,
    approvesF604: false,
    measured: !failure && !diagnostic,
    verdict,
  }
}
export async function waitForActionResponse(
  page,
  { url, method = 'GET', action, settle },
) {
  const answered = page.waitForResponse(
    (response) =>
      response.request().method() === method &&
      queryKey(response.url()) === queryKey(url),
    { timeout: 30000 },
  )
  const [response] = await Promise.all([answered, action()])
  await settle()
  return response
}
export function parseOptions(args) {
  const [directory, ...rest] = args
  if (!directory || directory.startsWith('--'))
    throw new Error(
      'Usage: SCRIPT OUTPUT [https://localhost:8443] [--dry-run] [--skip-load-gate] [--from=load|render|interactions|requests] [--trace=BLOCK|--profile=BLOCK]',
    )
  const bases = rest.filter((s) => !s.startsWith('--'))
  if (bases.length > 1) throw new Error('One origin allowed')
  const base = bases[0] ?? 'https://localhost:8443'
  if (base !== 'https://localhost:8443')
    throw new Error('The protocol requires https://localhost:8443')
  const options = rest.filter((s) => s.startsWith('--'))
  if (
    options.some(
      (s) =>
        s !== '--dry-run' &&
        s !== '--skip-load-gate' &&
        !/^--(?:from|only|trace|profile)=(?:load|render|interactions|requests)$/.test(
          s,
        ),
    )
  )
    throw new Error('Invalid option')
  for (const name of ['from', 'only', 'trace', 'profile'])
    if (options.filter((s) => s.startsWith(`--${name}=`)).length > 1)
      throw new Error(`Repeated --${name}`)
  const get = (name) =>
    options.find((s) => s.startsWith(`--${name}=`))?.split('=')[1]
  if (
    (get('trace') && get('profile')) ||
    (get('from') && (get('trace') || get('profile')))
  )
    throw new Error('Diagnostics are separate runs; do not combine with --from')
  if (get('only') && (get('from') || get('trace') || get('profile')))
    throw new Error('--only cannot be combined with --from or diagnostics')
  if (get('trace') === 'load' || get('profile') === 'load')
    throw new Error(
      'Load diagnostics are not supported; use --trace=render or --profile=render',
    )
  return {
    directory,
    base,
    dryRun: options.includes('--dry-run'),
    skipLoadGate: options.includes('--skip-load-gate'),
    from: get('from') ?? 'load',
    only: get('only') ?? null,
    diagnostic: get('trace') ? 'trace' : get('profile') ? 'profile' : null,
    diagnosticBlock: get('trace') ?? get('profile'),
  }
}
export function chunkBudgets(
  assets,
  publicRoots,
  panelRoots,
  operationalRoots,
) {
  const byName = new Map(assets.map((a) => [a.name, a]))
  const closure = (roots, seen = new Set()) => {
    for (const root of roots) {
      if (seen.has(root)) continue
      const asset = byName.get(root)
      if (!asset || !Number.isFinite(asset.gzipBytes))
        throw new Error(`Missing chunk ${root}`)
      seen.add(root)
      closure(asset.imports ?? [], seen)
    }
    return seen
  }
  const publicSet = closure(publicRoots)
  const panelSet = closure([...publicRoots, ...panelRoots])
  const operationalSet = closure(operationalRoots)
  const increment = [...operationalSet].filter((name) => !panelSet.has(name))
  const sum = (names) =>
    [...names].reduce((n, name) => n + byName.get(name).gzipBytes, 0)
  const exclusive = operationalRoots.map((name) => ({
    name,
    gzipBytes: byName.get(name).gzipBytes,
    budget: 40000,
    pass: byName.get(name).gzipBytes <= 40000,
  }))
  return {
    publicGzipBytes: sum(publicSet),
    publicBudget: 200000,
    publicPass: sum(publicSet) <= 200000,
    panelGzipBytes: sum(panelSet),
    panelBudget: 250000,
    panelPass: sum(panelSet) <= 250000,
    operationalGzipBytes: sum(increment),
    operationalBudget: 80000,
    operationalPass: sum(increment) <= 80000,
    increment: increment.sort(),
    publicChunks: [...publicSet].sort(),
    panelChunks: [...panelSet].sort(),
    exclusive,
  }
}
export function queryKey(value) {
  const url = new URL(value, 'https://localhost:8443')
  const entries = [...url.searchParams].sort(([a], [b]) => a.localeCompare(b))
  return `${url.pathname}?${new URLSearchParams(entries)}`
}
// T-004-F604: exact GET inventory, confirmed against historical requests and the application hooks.
export function expectedRequestQueries(scenario, fixture) {
  if (!requestScenarios.includes(scenario))
    throw new Error('Unknown request scenario')
  const common = ['/api/v1/me', '/api/v1/tenant', '/api/v1/settings/labels']
  const id = fixture.projects[0].id
  if (['detail', 'attachments'].includes(scenario))
    return [
      ...common,
      `/api/v1/projects/${id}`,
      ...(scenario === 'attachments'
        ? [`/api/v1/projects/${id}/attachments?limit=20&offset=0`]
        : []),
    ]
  const q = (fields = {}) =>
    `/api/v1/projects?${new URLSearchParams({ limit: '20', offset: '0', ...fields })}`
  const board = ['mobile', 'desktop', 'column'].includes(scenario)
  const queries = board
    ? fixture.stages
        .slice(0, scenario === 'mobile' ? 1 : scenario === 'column' ? 4 : 3)
        .map((stage) => q({ stage_id: stage.id }))
    : [q()]
  if (scenario === 'search') queries.push(q({ q: protocol.searchText }))
  if (scenario === 'filter') queries.push(q({ status: 'open' }))
  if (scenario === 'page') queries.push(q({ offset: '20' }))
  return [
    ...common,
    '/api/v1/stages',
    '/api/v1/parties?role=customer&limit=20&offset=0',
    ...queries,
  ]
}
export function verifyRequests(requests, expectedQueries) {
  const queries = requests.filter(
    (r) =>
      r.method === 'GET' &&
      new URL(r.url, 'https://localhost:8443').pathname.startsWith('/api/v1/'),
  )
  const expected = expectedQueries.map(queryKey).sort()
  const actual = queries.map((r) => queryKey(r.url)).sort()
  const counts = new Map()
  for (const key of actual) counts.set(key, (counts.get(key) ?? 0) + 1)
  const duplicateReads = [...counts].filter(([, count]) => count > 1)
  const unexpectedReads = actual.filter((key) => !expected.includes(key))
  const missingReads = expected.filter((key) => counts.get(key) !== 1)
  const content = requests.filter((r) =>
    /\/attachments\/[^/]+\/content(?:\?|$)/.test(r.url),
  )
  const failed = requests.filter((r) => r.status === null || r.status >= 400)
  return {
    pass:
      JSON.stringify(actual) === JSON.stringify(expected) &&
      !content.length &&
      !failed.length &&
      !duplicateReads.length,
    expected,
    actual,
    unexpectedReads,
    duplicateReads,
    missingReads,
    contentRequests: content.length,
    contentBytes: content.reduce((n, r) => n + (r.bytes ?? 0), 0),
    failed,
    responseBytes: requests.reduce((n, r) => n + (r.bytes ?? 0), 0),
  }
}

// T-004-F604: explicit user-approved exception; any dependency update needs a new decision.
const knownDynamicImportExceptions = [
  {
    chunk: /^assets\/lib-[^/]+\.js$/,
    expression: 'e.module',
    reason:
      'React Router SSR loadRouteModule does not load application chunks in this SPA',
    origin: {
      package: 'react-router',
      version: '8.5.3',
      file: 'dist/production/lib/dom/ssr/routeModules.js',
      function: 'loadRouteModule',
      line: 12,
    },
  },
]
export function validateChunkDependencies({ reactRouterVersion }) {
  if (reactRouterVersion !== knownDynamicImportExceptions[0].origin.version)
    throw new Error(
      `Unsupported react-router version for chunk inventory: ${reactRouterVersion}`,
    )
}
export function emittedImports(ts, name, text, dependencies = {}) {
  const imports = [],
    dynamicImports = [],
    dynamicImportExceptions = []
  const source = ts.createSourceFile(
    name,
    text,
    ts.ScriptTarget.Latest,
    true,
    ts.ScriptKind.JS,
  )
  if (source.parseDiagnostics.length)
    throw new Error(`Unparseable JavaScript: ${name}`)
  const add = (list, path) => {
    if (!path.startsWith('.'))
      throw new Error(`Unexpected external import ${path}`)
    const target = posix.normalize(posix.join(posix.dirname(name), path))
    if (!target.endsWith('.js')) return
    list.push(target)
  }
  const isLiteral = (node) =>
    node &&
    (ts.isStringLiteral(node) || ts.isNoSubstitutionTemplateLiteral(node))
  const visit = (node) => {
    if (
      (ts.isImportDeclaration(node) || ts.isExportDeclaration(node)) &&
      node.moduleSpecifier &&
      isLiteral(node.moduleSpecifier)
    )
      add(imports, node.moduleSpecifier.text)
    if (
      ts.isCallExpression(node) &&
      node.expression.kind === ts.SyntaxKind.ImportKeyword
    ) {
      const argument = node.arguments[0]
      if (isLiteral(argument)) add(dynamicImports, argument.text)
      else {
        const exception = knownDynamicImportExceptions.find(
          (rule) =>
            rule.chunk.test(name) &&
            node.arguments.length === 1 &&
            argument &&
            ts.isPropertyAccessExpression(argument) &&
            !argument.questionDotToken &&
            ts.isIdentifier(argument.expression) &&
            argument.expression.text === 'e' &&
            argument.name.text === 'module',
        )
        if (!exception) throw new Error(`Nonliteral dynamic import in ${name}`)
        validateChunkDependencies(dependencies)
        const offset = node.getStart(source)
        const { line, character } = source.getLineAndCharacterOfPosition(offset)
        dynamicImportExceptions.push({
          chunk: name,
          position: { offset, line: line + 1, column: character + 1 },
          expression: exception.expression,
          reason: exception.reason,
          origin: exception.origin,
        })
      }
    }
    ts.forEachChild(node, visit)
  }
  visit(source)
  return {
    imports: [...new Set(imports)],
    dynamicImports: [...new Set(dynamicImports)],
    dynamicImportExceptions,
  }
}

// T-004-F604: arrow keys do not change a closed native select on macOS; typeahead does everywhere.
export function filterTypeaheadKey(options) {
  const first = (label) =>
    Array.from(String(label ?? '').trim())[0]?.toLocaleLowerCase('es-AR')
  const index = options.findIndex((option) => option.value === 'open')
  if (
    index < 0 ||
    options.filter((option) => option.value === 'open').length !== 1
  )
    throw new Error(
      'Estado filter must contain exactly one option with value="open"',
    )
  const key = first(options[index].label)
  if (!key || !/[\p{L}\p{N}]/u.test(key) || /\p{N}/u.test(key))
    throw new Error(
      `Estado filter option "open" has no usable initial letter: ${JSON.stringify(options[index].label)}`,
    )
  const earlier = options.slice(0, index).find((o) => first(o.label) === key)
  if (earlier)
    throw new Error(
      `Estado filter key="${key}" would select an earlier option ("${earlier.value}", ${JSON.stringify(earlier.label)}) instead of "open"`,
    )
  return key
}

export async function typeOpenStateFilter(select, { timeoutMs = 10000 } = {}) {
  const handle = await select.elementHandle()
  const read = (el) => ({
    value: el.value,
    options: Array.from(el.options, (o) => ({
      value: o.value,
      label: o.label,
    })),
  })
  let key = '?'
  let failure = null
  try {
    await select.focus()
    key = filterTypeaheadKey((await select.evaluate(read)).options)
    await select.press(key)
    await select.page().waitForFunction((el) => el.value === 'open', handle, {
      timeout: timeoutMs,
    })
  } catch (error) {
    failure = error
  }
  try {
    if (failure) {
      const observed = await select.evaluate(read).then((s) => s.value)
      throw new Error(
        `Estado filter did not change after pressing key="${key}": observed="${observed}" expected="open" timeoutMs=${timeoutMs}` +
          (failure.message?.includes('Estado') ? ` (${failure.message})` : ''),
      )
    }
  } finally {
    await handle.dispose()
  }
}
