// T-004-F604: pure checks; never launch a browser or contact the application.
import assert from 'node:assert/strict'
import test from 'node:test'
import { createRequire } from 'node:module'
import { resolve, join } from 'node:path'
import { execFileSync } from 'node:child_process'
import {
  cpSync,
  mkdtempSync,
  readFileSync,
  writeFileSync,
  rmSync,
  symlinkSync,
} from 'node:fs'
import { tmpdir } from 'node:os'
import { runInNewContext } from 'node:vm'
import { installObservers } from './browser-observers.mjs'
import { trackedDiffIdentity } from './build-identity.mjs'
import { EventEmitter } from 'node:events'
import * as seeding from './seed-projects.mjs'
import * as performance from './performance.mjs'
import {
  chunkBudgets,
  emittedImports,
  measurementVerdict,
  nearestRank,
  statistics,
  verifyRequests,
  parseOptions,
  validateChunkDependencies,
} from './performance.mjs'

// T-004-F604 / DD-F24: preserve the failed measurement and accept only modal feedback.
test('modal feedback exception preserves its budget and cannot excuse other failures', () => {
  const runs = Array.from({ length: 25 }, (_, i) => ({
    warmup: i < 5,
    feedbackMs: 175,
  }))
  const feedback = performance.interactionStatistics(runs, 'dialog', 'feedback')
  assert.equal(feedback.budget, 100)
  assert.equal(feedback.p75, 175)
  assert.equal(feedback.pass, false)
  assert.equal(feedback.acceptedException, 'DD-F24')
  const results = completeResults()
  results.interactions[0].byAction.dialog.feedback = feedback
  const verdict = measurementVerdict(results, ['interactions'])
  assert.equal(verdict.pass, true)
  assert.deepEqual(verdict.acceptedExceptions, [
    {
      decision: 'DD-F24',
      path: 'interactions.0.byAction.dialog.feedback',
      p75: 175,
      budget: 100,
    },
  ])
  for (const [action, metric, field] of [
    ['dialog', 'eventTiming', 'inpMs'],
    ['note', 'feedback', 'feedbackMs'],
    ['filter', 'feedback', 'feedbackMs'],
    ['typing', 'feedback', 'feedbackMs'],
  ]) {
    const failed = performance.interactionStatistics(
      runs.map((r) => ({ ...r, [field]: 250 })),
      action,
      metric,
    )
    assert.equal(failed.acceptedException, undefined)
    assert.equal(
      measurementVerdict(
        { interactions: [{ byAction: { [action]: { [metric]: failed } } }] },
        ['interactions'],
      ).pass,
      false,
    )
  }
  // An exception marker elsewhere, an altered budget or an incomplete series cannot bypass gates.
  assert.equal(
    measurementVerdict({ render: { feedback } }, ['render']).pass,
    false,
  )
  for (const altered of [
    { ...feedback, budget: 200 },
    { ...feedback, complete: false },
  ])
    assert.equal(
      measurementVerdict(
        { interactions: [{ byAction: { dialog: { feedback: altered } } }] },
        ['interactions'],
      ).pass,
      false,
    )
  const incomplete = performance.interactionStatistics(
    runs.slice(1),
    'dialog',
    'feedback',
  )
  assert.equal(incomplete.acceptedException, undefined)
})

// T-004-F604: predeclared host gate, tested with a clock and readings, never a real wait.
test('host load gate admits the exact boundary, waits and stops at five minutes', async () => {
  assert.equal(performance.loadGateStatus([3, 8, 8], 0), 'proceed')
  assert.equal(performance.loadGateStatus([3.01, 0, 0], 0), 'wait')
  assert.equal(performance.loadGateStatus([4, 0, 0], 300000), 'stop')
  assert.equal(performance.loadGateStatus([3, 0, 0], 300000), 'proceed')
  for (const reading of [[], [NaN], [-1], [Infinity]])
    assert.equal(performance.loadGateStatus(reading, 0), 'stop')
  assert.equal(performance.loadGateStatus([8, 0, 0], 0, true), 'bypass')
  let elapsed = 0
  const waits = [],
    observations = []
  const result = await performance.waitForLoadGate({
    readLoad: () => [elapsed < 10000 ? 4 : 3, 4, 4],
    now: () => elapsed,
    sleep: async (ms) => {
      waits.push(ms)
      elapsed += ms
    },
    onObservation: (entry) => observations.push(entry),
  })
  assert.equal(result, 'proceed')
  assert.deepEqual(waits, [5000, 5000])
  assert.deepEqual(
    observations.map((o) => o.status),
    ['wait', 'wait', 'proceed'],
  )
  elapsed = 0
  await assert.rejects(
    performance.waitForLoadGate({
      readLoad: () => [4, 4, 4],
      now: () => elapsed,
      sleep: async (ms) => {
        elapsed += ms
      },
    }),
    /load1.*3.*300000/,
  )
  assert.equal(elapsed, 300000)
  assert.equal(
    await performance.waitForLoadGate({
      bypass: true,
      readLoad: () => [9, 9, 9],
      sleep: async () => assert.fail('bypass waits'),
    }),
    'bypass',
  )
  assert.equal(parseOptions(['out', '--skip-load-gate']).skipLoadGate, true)
  assert.equal(parseOptions(['out']).skipLoadGate, false)
})

test('host load scope persists start and end readings even when measurement fails', async () => {
  const readings = [],
    records = []
  let tick = 0
  await assert.rejects(
    performance.observeHostLoad(
      {
        record: { block: 'render', dataset: 100 },
        snapshot: () => ({ at: ++tick, loadavg: [tick, 2, 3] }),
        onChange: (record) => {
          records.push(structuredClone(record))
          readings.push(record)
        },
      },
      async (record) => {
        assert.equal(record.start.at, 1)
        throw new Error('measurement failed')
      },
    ),
    /measurement failed/,
  )
  assert.equal(records.length, 2)
  assert.equal(records[0].end, undefined)
  assert.equal(records[1].end.at, 2)
  assert.equal(readings[0], readings[1])
})

// T-004-F604: native select typeahead must survive configurable terminology and macOS.
test('filter key comes from the displayed open label regardless of terminology or gender', () => {
  for (const label of ['Abiertos', 'Abiertas', '  En curso  ', 'Vigentes']) {
    const options = [
      { value: 'all', label: 'Todos' },
      { value: 'open', label },
      { value: 'closed', label: 'Cerrados' },
    ]
    assert.equal(
      performance.filterTypeaheadKey(options),
      Array.from(label.trim())[0].toLocaleLowerCase('es-AR'),
    )
  }
  assert.equal(
    performance.filterTypeaheadKey([
      { value: 'open', label: 'Abiertas' },
      { value: 'closed', label: 'Anteriores' },
    ]),
    'a',
  )
})

test('filter typeahead rejects earlier case-insensitive collisions and unusable labels', () => {
  for (const label of [
    'Absolutamente todos',
    'absolutamente todas',
    ' ABIERTOS ',
  ])
    assert.throws(
      () =>
        performance.filterTypeaheadKey([
          { value: 'all', label },
          { value: 'open', label: 'Abiertas' },
        ]),
      /Estado.*key="a".*earlier option.*"all"/,
    )
  for (const options of [
    [{ value: 'all', label: 'Todos' }],
    [{ value: 'open', label: '  ' }],
    [{ value: 'open', label: '123' }],
    [
      { value: 'open', label: 'Abiertos' },
      { value: 'open', label: 'Abiertas' },
    ],
  ])
    assert.throws(() => performance.filterTypeaheadKey(options), /Estado/)
})

function fakeStateFilter({ changes = true, pressFails = false } = {}) {
  const calls = []
  const element = {
    value: 'all',
    options: [
      { value: 'all', label: 'Todos' },
      { value: 'open', label: 'En curso' },
      { value: 'closed', label: 'Cerrados' },
    ],
  }
  const handle = {
    evaluate: async (read) => read(element),
    dispose: async () => calls.push('dispose'),
  }
  const select = {
    evaluate: async (read) => read(element),
    elementHandle: async () => handle,
    focus: async () => calls.push('focus'),
    press: async (key) => {
      calls.push(['press', key])
      if (pressFails) throw new Error('Generic Playwright keyboard error')
      if (changes) element.value = 'open'
    },
    page: () => ({
      waitForFunction: async (matches, target, options) => {
        calls.push(['wait', options])
        assert.equal(target, handle)
        // An unrelated select with open would not satisfy this predicate.
        if (!matches(element)) throw new Error('Generic Playwright timeout')
      },
    }),
  }
  return { select, calls }
}

test('filter focuses before real typing and waits on that select with an explicit timeout', async () => {
  const { select, calls } = fakeStateFilter()
  await performance.typeOpenStateFilter(select, { timeoutMs: 1234 })
  assert.deepEqual(calls, [
    'focus',
    ['press', 'e'],
    ['wait', { timeout: 1234 }],
    'dispose',
  ])
})

test('filter failure reports its key and observed value without a generic browser error', async () => {
  for (const options of [{ changes: false }, { pressFails: true }]) {
    const { select, calls } = fakeStateFilter(options)
    await assert.rejects(
      performance.typeOpenStateFilter(select, { timeoutMs: 1234 }),
      (error) => {
        assert.match(error.message, /Estado.*key="e".*observed="all"/)
        assert.match(error.message, /expected="open".*timeoutMs=1234/)
        assert.doesNotMatch(error.message, /Playwright/)
        return true
      },
    )
    assert.equal(calls.at(-1), 'dispose')
  }
})

test('nearest rank chooses observation 15 of 20 without mutating samples', () => {
  const samples = Array.from({ length: 20 }, (_, i) => 20 - i)
  assert.equal(nearestRank(samples), 15)
  assert.equal(samples[0], 20)
  assert.throws(() => nearestRank([]))
  assert.throws(() => nearestRank([NaN]))
})
test('shared operational chunks count once and prior entry chunks stay outside increment', () => {
  const assets = [
    { name: 'entry', imports: [], gzipBytes: 100 },
    { name: 'panel', imports: ['entry'], gzipBytes: 200 },
    { name: 'shared', imports: ['entry'], gzipBytes: 300 },
    { name: 'list', imports: ['shared'], gzipBytes: 400 },
    { name: 'detail', imports: ['shared'], gzipBytes: 500 },
  ]
  const result = chunkBudgets(assets, ['entry'], ['panel'], ['list', 'detail'])
  assert.equal(result.operationalGzipBytes, 1200)
  assert.equal(result.panelGzipBytes, 300)
  assert.equal(
    result.exclusive.every((chunk) => chunk.gzipBytes <= 40000),
    true,
  )
  assert.throws(() => chunkBudgets(assets, ['missing'], ['panel'], ['list']))
  assert.equal(
    chunkBudgets(assets, ['entry'], ['panel', 'shared'], ['list', 'detail'])
      .operationalGzipBytes,
    900,
  )
})
test('a budget needs five excluded warmups and twenty valid samples', () => {
  const runs = Array.from({ length: 25 }, (_, index) => ({
    warmup: index < 5,
    time: index < 5 ? 9999 : index - 4,
  }))
  assert.equal(statistics(runs, 'time', 15).p75, 15)
  assert.equal(statistics(runs, 'time', 15).pass, true)
  assert.equal(statistics(runs, 'time', 14).pass, false)
  assert.equal(statistics(runs.slice(1), 'time', 15).complete, false)
  assert.equal(statistics(runs.slice(0, -1), 'time', 15).pass, null)
  assert.equal(
    statistics(
      [...runs.slice(0, -1), { warmup: false, time: null }],
      'time',
      15,
    ).complete,
    false,
  )
  assert.equal(statistics(runs, 'time', null).pass, null)
})
test('a partial or failing block cannot produce an approved measurement', () => {
  assert.equal(measurementVerdict({}, ['load']).pass, false)
  assert.equal(
    measurementVerdict({ load: { complete: false, pass: null } }, ['load'])
      .pass,
    false,
  )
  assert.equal(
    measurementVerdict({ requests: [{ result: { pass: false } }] }, [
      'requests',
    ]).pass,
    false,
  )
  assert.equal(
    measurementVerdict({ render: [{ complete: true, pass: null }] }, ['render'])
      .pass,
    false,
  )
})
test('requests allow one query per requested column and reject duplicates, per-card reads and content', () => {
  const list = '/api/v1/projects?limit=20&offset=0&stage_id=a'
  const other = '/api/v1/projects?stage_id=b&offset=0&limit=20'
  const req = (url) => ({ method: 'GET', url, status: 200, bytes: 100 })
  assert.equal(
    verifyRequests([req(list), req(other)], [list, other]).pass,
    true,
  )
  assert.equal(verifyRequests([req(list), req(list)], [list]).pass, false)
  assert.equal(verifyRequests([req(list)], [list, other]).pass, false)
  assert.equal(
    verifyRequests([req(list), req('/api/v1/parties/a')], [list]).pass,
    false,
  )
  assert.equal(
    verifyRequests([req('/api/v1/projects/a/attachments/b/content')], []).pass,
    false,
  )
  assert.equal(
    verifyRequests([{ ...req(list), status: 503 }], [list]).pass,
    false,
  )
  assert.equal(
    verifyRequests(
      [req(list), req('/api/v1/stages'), req('/api/v1/stages')],
      [list],
    ).pass,
    false,
  )
  assert.equal(verifyRequests([], ['/api/v1/projects/a']).pass, false)
  const detail = req('/api/v1/projects/a')
  assert.equal(verifyRequests([detail, detail], [detail.url]).pass, false)
  assert.equal(
    verifyRequests(
      [detail],
      [detail.url, '/api/v1/projects/a/attachments?limit=20&offset=0'],
    ).pass,
    false,
  )
  const metadata = req('/api/v1/projects/a/attachments?offset=0&limit=20')
  assert.equal(
    verifyRequests([detail, metadata], [detail.url, metadata.url]).pass,
    true,
  )
})
test('dry run validates independent blocks, target origin and diagnostic options', () => {
  assert.equal(parseOptions(['out', '--dry-run', '--from=render']).dryRun, true)
  assert.equal(parseOptions(['out', '--only=render']).only, 'render')
  assert.throws(() => parseOptions(['out', '--only=render', '--from=load']))
  assert.throws(() => parseOptions(['out', '--samples=1']))
  assert.throws(() => parseOptions(['out', 'http://localhost:8443']))
  assert.throws(() => parseOptions(['out', '--trace=wat']))
  assert.throws(() =>
    parseOptions(['out', '--trace=render', '--profile=render']),
  )
})

// T-004-F604: Vite emits literal dynamic imports with backticks in production.
test('emitted imports accept quoted and template literals without evaluating expressions', () => {
  const require = createRequire(resolve('web/package.json'))
  const ts = require('typescript')
  assert.deepEqual(
    emittedImports(
      ts,
      'assets/entry.js',
      [
        'import "./static-HASH.js";',
        'import value from `./static-template-HASH.js`;',
        'export { value } from "./reexport-HASH.js";',
        'export * from `./reexport-template-HASH.js`;',
        'import("./quoted-HASH.js");',
        'import(`./template-HASH.js`);',
        'import(`./template-HASH.js`);',
      ].join('\n'),
    ),
    {
      imports: [
        'assets/static-HASH.js',
        'assets/static-template-HASH.js',
        'assets/reexport-HASH.js',
        'assets/reexport-template-HASH.js',
      ],
      dynamicImports: ['assets/quoted-HASH.js', 'assets/template-HASH.js'],
      dynamicImportExceptions: [],
    },
  )
  for (const source of [
    'import(`./${name}-HASH.js`)',
    'import("./" + name + ".js")',
    'import(name)',
    'import(e.module)',
    'import()',
  ])
    assert.throws(
      () => emittedImports(ts, 'assets/entry.js', source),
      /Nonliteral dynamic import/,
    )
})

// T-004-F604: orchestration's methodological decision excludes this SSR runtime import.
test('known React Router SSR import is excluded from the SPA graph and recorded', () => {
  const require = createRequire(resolve('web/package.json'))
  const ts = require('typescript')
  const source = 'const before = true;\nimport(e.module);'
  assert.deepEqual(
    emittedImports(ts, 'assets/lib-HASH.js', source, {
      reactRouterVersion: '8.5.3',
    }),
    {
      imports: [],
      dynamicImports: [],
      dynamicImportExceptions: [
        {
          chunk: 'assets/lib-HASH.js',
          position: { offset: 21, line: 2, column: 1 },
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
      ],
    },
  )
})

test('dynamic import exception rejects changed versions, expressions and chunks', () => {
  const require = createRequire(resolve('web/package.json'))
  const ts = require('typescript')
  assert.doesNotThrow(() =>
    validateChunkDependencies({ reactRouterVersion: '8.5.3' }),
  )
  for (const reactRouterVersion of ['8.5.4', '9.0.0', undefined]) {
    assert.throws(
      () => validateChunkDependencies({ reactRouterVersion }),
      /Unsupported react-router version/,
    )
    assert.throws(() =>
      emittedImports(ts, 'assets/lib-HASH.js', 'import(e.module)', {
        reactRouterVersion,
      }),
    )
  }
  for (const source of [
    'import(x)',
    'import(e.other)',
    'import(other.module)',
    'import(e["module"])',
    'import(e?.module)',
    'import(e.module, {})',
    'import(`./${name}.js`)',
    'import()',
  ])
    assert.throws(
      () =>
        emittedImports(ts, 'assets/lib-HASH.js', source, {
          reactRouterVersion: '8.5.3',
        }),
      /Nonliteral dynamic import/,
    )
  for (const name of ['assets/entry-HASH.js', 'lib-HASH.js', 'assets/lib.js'])
    assert.throws(
      () =>
        emittedImports(ts, name, 'import(e.module)', {
          reactRouterVersion: '8.5.3',
        }),
      /Nonliteral dynamic import/,
    )
})

// T-004-F604: exercise the actual seed commands without HTTP, accounts or a browser.
test('synthetic seed supplies contact and contract fields for every write', async () => {
  const stages = Array.from({ length: 5 }, (_, index) => ({
    id: `00000000-0000-4000-8000-${String(index + 1).padStart(12, '0')}`,
    position: index,
  }))
  const commands = [],
    projects = [],
    requestIds = new Set()
  const uuid =
    /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/
  const keys = (value, expected) =>
    assert.deepEqual(Object.keys(value).sort(), expected.sort())
  const commandId = (id) => {
    assert.match(id, uuid)
    assert.equal(requestIds.has(id), false)
    requestIds.add(id)
  }
  const session = {
    ledger: commands,
    async call(method, path, value, contentType) {
      commands.push({ method, path })
      if (path === '/api/v1/auth/signup') {
        keys(value, [
          'name',
          'email',
          'password',
          'company_name',
          'base_currency',
          'industry_template_code',
          'timezone',
        ])
        assert.match(value.email, /^projects-.+@example\.test$/)
        assert.ok(value.password.length >= 12 && value.password.length <= 128)
        assert.ok(value.name.length && value.name.length <= 120)
        assert.ok(value.company_name.length && value.company_name.length <= 120)
        assert.equal(value.base_currency, 'ARS')
        assert.equal(value.industry_template_code, 'generic')
        assert.equal(value.timezone, 'America/Argentina/Buenos_Aires')
        return {}
      }
      if (path === '/api/v1/stages') return { items: [...stages].reverse() }
      if (path === '/api/v1/parties') {
        keys(value, ['name', 'kind', 'roles', 'email'])
        assert.equal(value.kind, 'person')
        assert.deepEqual(value.roles, ['customer'])
        assert.match(value.email, /^customer-\d+@example\.test$/)
        assert.ok(value.name.length <= 120)
        return {
          id: `00000000-0000-4000-8000-${String(commands.length).padStart(12, '0')}`,
        }
      }
      if (method === 'POST' && path === '/api/v1/projects') {
        keys(value, [
          'request_id',
          'name',
          'customer_id',
          'currency',
          'address',
          'description',
        ])
        commandId(value.request_id)
        assert.match(value.customer_id, uuid)
        assert.equal(value.currency, 'ARS')
        assert.ok(
          value.name.length <= 120 &&
            value.address.length <= 300 &&
            value.description.length <= 2000,
        )
        const project = {
          id: `00000000-0000-4000-8000-${String(1000 + projects.length).padStart(12, '0')}`,
          revision: 1,
          stage: stages[0],
        }
        projects.push(project)
        return { project }
      }
      if (path.endsWith('/stage')) {
        keys(value, ['expected_revision', 'stage_id'])
        assert.equal(value.expected_revision, 1)
        assert.ok(stages.some((stage) => stage.id === value.stage_id))
        return {
          project: {
            ...projects.at(-1),
            revision: 2,
            stage: { id: value.stage_id },
          },
        }
      }
      if (path.endsWith('/notes')) {
        keys(value, ['request_id', 'body'])
        commandId(value.request_id)
        assert.ok(value.body.length && value.body.length <= 2000)
        return {}
      }
      if (path.endsWith('/attachments')) {
        assert.ok(Buffer.isBuffer(value))
        const boundary = contentType.split('boundary=')[1]
        const parts = value.toString('latin1').split(`--${boundary}`)
        assert.equal(parts.length, 4)
        const idPart = parts[1].split('\r\n\r\n')
        assert.match(idPart[0], /name="request_id"/)
        commandId(idPart[1].trim())
        assert.match(
          parts[2],
          /name="file"; filename="attachment.png"\r\nContent-Type: image\/png/,
        )
        const start = value.indexOf(Buffer.from('\x89PNG', 'latin1'))
        assert.ok(start > 0)
        const bytes = value.subarray(
          start,
          value.length - Buffer.byteLength(`\r\n--${boundary}--\r\n`),
        )
        assert.ok(bytes.length > 0 && bytes.length <= 15728640)
        assert.equal(bytes.readUInt32BE(16), 800)
        assert.equal(bytes.readUInt32BE(20), 400)
        return {}
      }
      assert.equal(method, 'GET')
      assert.equal(path, '/api/v1/projects?limit=100&offset=0')
      return { items: projects, has_more: false }
    },
  }
  const { summary } = await seeding.seedProjects(
    'https://localhost:8443',
    100,
    { session },
  )
  assert.equal(summary.verifiedProjects, 100)
  assert.equal(summary.customers, 10)
  assert.equal(summary.notes, 10)
  assert.equal(summary.attachments, 1)
  assert.deepEqual(Object.values(summary.distribution), [20, 20, 20, 20, 20])
  assert.equal(summary.requestCount, 204)
  assert.equal(
    commands.filter((c) => c.path === '/api/v1/auth/signup').length,
    1,
  )
})

test('seed CLI selects one dataset explicitly and preserves the default pair', () => {
  assert.deepEqual(seeding.parseSeedOptions(['out']).counts, [100, 1000])
  assert.deepEqual(
    seeding.parseSeedOptions(['out', '--count=100']).counts,
    [100],
  )
  assert.deepEqual(
    seeding.parseSeedOptions(['out', '--count=1000', '--dry-run']).counts,
    [1000],
  )
  for (const option of [
    '--count=1',
    '--only=load',
    '--from=render',
    '--trace=render',
  ])
    assert.throws(() => seeding.parseSeedOptions(['out', option]))
  assert.throws(() =>
    seeding.parseSeedOptions(['out', '--count=100', '--count=100']),
  )
})

const fakeTransport =
  (status, payload, headers = {}) =>
  (_url, _options, receive) => {
    const req = new EventEmitter()
    req.setTimeout = () => req
    req.write = () => {}
    req.end = () =>
      queueMicrotask(() => {
        const response = new EventEmitter()
        response.statusCode = status
        response.headers = headers
        receive(response)
        response.emit('data', Buffer.from(payload))
        response.emit('end')
      })
    return req
  }

test('HTTP seed failure includes problem fields and never credentials or cookies', async () => {
  const secret = 'Synthetic password canary!'
  const cookie = 'opaque-session-canary'
  const payload = JSON.stringify({
    code: 'validation_failed',
    title: `Datos inválidos ${secret} ${cookie}`,
    errors: [{ field: 'phones', code: 'required', token: 'hidden-token' }],
    password: secret,
    token: 'hidden-token',
    cookies: cookie,
    detail: 'hidden-detail',
  })
  let calls = 0
  const transport = (...args) => {
    calls++
    return fakeTransport(422, payload, {
      'set-cookie': [`session=${cookie}; Secure`],
      'retry-after': '60',
    })(...args)
  }
  const session = seeding.createSession('https://localhost:8443', {
    transport,
    pause: async () => {},
  })
  await assert.rejects(
    session.call('POST', '/api/v1/parties?token=hidden-query', {
      password: secret,
    }),
    (error) => {
      assert.match(error.message, /POST \/api\/v1\/parties: HTTP 422/)
      assert.match(error.message, /"code":"validation_failed"/)
      assert.match(error.message, /"field":"phones","code":"required"/)
      assert.match(error.message, /"title":"Datos inválidos/)
      assert.match(error.message, /Retry-After=60/)
      for (const value of [
        secret,
        cookie,
        'hidden-token',
        'hidden-detail',
        'hidden-query',
      ])
        assert.equal(error.message.includes(value), false)
      return true
    },
  )
  assert.equal(calls, 1)
})

test('HTTP diagnostics omit raw non-JSON, nested secrets and URL credentials', () => {
  const message = performance.httpFailure(
    'GET',
    'https://name:secret@localhost:8443/assets/missing.js?token=canary',
    503,
    '<html>password=hidden</html>',
  )
  assert.match(message, /GET \/assets\/missing.js: HTTP 503/)
  for (const value of ['secret', 'canary', 'hidden'])
    assert.equal(message.includes(value), false)
  assert.match(message, /non-json/)
  const structured = performance.httpFailure(
    'POST',
    '/api/v1/auth/signup',
    422,
    JSON.stringify({
      code: 'validation_failed',
      title: 'Error',
      errors: [{ field: 'password', code: 'required', value: 'hidden' }],
      token: 'hidden',
    }),
  )
  assert.match(structured, /"field":"password","code":"required"/)
  assert.equal(structured.includes('hidden'), false)
  assert.match(
    performance.httpFailure('GET', '/api/v1/projects'),
    /status=unavailable; body=unavailable/,
  )
})

test('transport failure has explicit unavailable status/body and never retries', async () => {
  let calls = 0
  const transport = () => {
    calls++
    const req = new EventEmitter()
    req.setTimeout = () => req
    req.end = () =>
      queueMicrotask(() => req.emit('error', new Error('token=hidden')))
    return req
  }
  const session = seeding.createSession('https://localhost:8443', {
    transport,
    pause: async () => {},
  })
  await assert.rejects(
    session.call('GET', '/api/v1/stages'),
    /GET \/api\/v1\/stages: status=unavailable; body=unavailable/,
  )
  assert.equal(calls, 1)
})

test('browser diagnostics keep failed uploads and downloads visible when UI waits fail', async () => {
  const source = new EventEmitter()
  const monitor = performance.watchHttpFailures(
    source,
    'https://localhost:8443',
  )
  const request = {
    method: () => 'POST',
    allHeaders: async () => ({
      cookie: 'session=opaque-canary',
      authorization: 'Bearer bearer-canary',
    }),
  }
  source.emit('response', {
    status: () => 503,
    request: () => request,
    url: () => 'https://localhost:8443/api/v1/projects/synthetic/attachments',
    body: async () =>
      Buffer.from(
        JSON.stringify({
          code: 'service_unavailable',
          title: 'Error opaque-canary bearer-canary',
          errors: [
            { field: 'file', code: 'invalid_value', message: 'hidden-canary' },
          ],
        }),
      ),
  })
  source.emit('requestfailed', {
    method: () => 'GET',
    url: () =>
      'https://localhost:8443/api/v1/projects/synthetic/attachments/synthetic/content?token=hidden-query',
    failure: () => ({ errorText: 'net::ERR_CONNECTION_RESET' }),
    resourceType: () => 'fetch',
    isNavigationRequest: () => false,
  })
  await assert.rejects(monitor.assertHealthy(), (error) => {
    assert.match(
      error.message,
      /POST \/api\/v1\/projects\/synthetic\/attachments: HTTP 503/,
    )
    assert.match(error.message, /"code":"service_unavailable"/)
    assert.match(
      error.message,
      /GET .+\/content: status=unavailable; body=unavailable/,
    )
    assert.match(error.message, /errorText=net::ERR_CONNECTION_RESET/)
    assert.match(error.message, /resourceType=fetch/)
    for (const value of [
      'opaque-canary',
      'bearer-canary',
      'hidden-canary',
      'hidden-query',
    ])
      assert.equal(error.message.includes(value), false)
    return true
  })
})

test('an unreadable browser body retains HTTP status and an explicit unavailable body', async () => {
  const source = new EventEmitter()
  const monitor = performance.watchHttpFailures(
    source,
    'https://localhost:8443',
  )
  source.emit('response', {
    status: () => 500,
    request: () => ({ method: () => 'GET', allHeaders: async () => ({}) }),
    url: () => 'https://localhost:8443/assets/missing.js',
    body: async () => {
      throw new Error('private transport detail')
    },
  })
  assert.equal(
    await monitor.message(),
    'GET /assets/missing.js: HTTP 500; body=unavailable',
  )
})

// T-004-F604: browser-internal traffic cannot fail the measured HTTPS origin.
test('HTTP monitor ignores other origins and schemes before inspecting diagnostics', async () => {
  const source = new EventEmitter()
  const monitor = performance.watchHttpFailures(
    source,
    'https://localhost:8443',
  )
  for (const url of [
    'chrome://terms/',
    'about:blank',
    'devtools://devtools/bundled/inspector.html',
    'chrome-extension://synthetic/background.js',
    'moz-extension://synthetic/background.js',
    'blob:https://localhost:8443/synthetic',
    'data:text/plain,synthetic',
    'http://localhost:8443/projects',
    'https://localhost:9443/projects',
    'https://example.test/projects',
    'not a URL',
  ]) {
    const unexpected = () => {
      assert.fail('An ignored URL must not be inspected')
    }
    source.emit('requestfailed', {
      url: () => url,
      method: unexpected,
      failure: unexpected,
      resourceType: unexpected,
    })
    source.emit('response', {
      url: () => url,
      status: () => 503,
      request: unexpected,
      body: unexpected,
    })
  }
  assert.equal(await monitor.message(), '')
  assert.equal(await monitor.failureMessage(), '')
  await monitor.assertHealthy()
})

test('HTTP monitor preserves all measured-origin 4xx and 5xx failures', async () => {
  for (const status of [400, 401, 404, 429, 500, 503]) {
    const source = new EventEmitter()
    const monitor = performance.watchHttpFailures(
      source,
      'https://localhost:8443',
    )
    source.emit('response', {
      url: () => 'https://localhost:8443/api/v1/projects?token=hidden-query',
      status: () => status,
      request: () => ({ method: () => 'GET', allHeaders: async () => ({}) }),
      body: async () => undefined,
    })
    const expected = `GET /api/v1/projects: HTTP ${status}; body=unavailable`
    assert.equal(await monitor.message(), expected)
    assert.equal(await monitor.failureMessage(), expected)
    await assert.rejects(monitor.assertHealthy(), { message: expected })
  }
  const source = new EventEmitter()
  const monitor = performance.watchHttpFailures(
    source,
    'https://localhost:8443',
  )
  for (const status of [200, 204, 302, 304])
    source.emit('response', {
      url: () => 'https://localhost:8443/projects',
      status: () => status,
    })
  assert.equal(await monitor.message(), '')
  await monitor.assertHealthy()
})

test('HTTP monitor uses the supplied base origin rather than a hardcoded default', async () => {
  const source = new EventEmitter()
  const monitor = performance.watchHttpFailures(source, 'https://example.test')
  source.emit('requestfailed', {
    url: () => 'https://localhost:8443/projects',
  })
  source.emit('requestfailed', {
    url: () => 'https://example.test/projects',
    method: () => 'GET',
    failure: () => ({ errorText: 'net::ERR_FAILED' }),
    resourceType: () => 'fetch',
    isNavigationRequest: () => false,
  })
  assert.match(await monitor.failureMessage(), /errorText=net::ERR_FAILED/)
  await assert.rejects(monitor.assertHealthy())
})

test('navigation document ERR_ABORTED is diagnostic and never masks a later failure', async () => {
  const source = new EventEmitter()
  const monitor = performance.watchHttpFailures(
    source,
    'https://localhost:8443',
  )
  source.emit('requestfailed', {
    url: () =>
      'https://localhost:8443/projects?token=hidden-query#hidden-fragment',
    method: () => 'GET',
    failure: () => ({ errorText: 'net::ERR_ABORTED' }),
    resourceType: () => 'document',
    isNavigationRequest: () => true,
  })
  const diagnostic = await monitor.message()
  assert.match(diagnostic, /non-fatal navigation cancellation/)
  assert.match(
    diagnostic,
    /GET \/projects: status=unavailable; body=unavailable/,
  )
  assert.match(diagnostic, /errorText=net::ERR_ABORTED; resourceType=document/)
  assert.equal(diagnostic.includes('hidden-'), false)
  assert.equal(await monitor.failureMessage(), '')
  await monitor.assertHealthy()
  source.emit('requestfailed', {
    url: () => 'https://localhost:8443/api/v1/projects',
    method: () => 'GET',
    failure: () => ({ errorText: 'net::ERR_CONNECTION_REFUSED' }),
    resourceType: () => 'fetch',
    isNavigationRequest: () => false,
  })
  const failures = await monitor.failureMessage()
  assert.match(failures, /ERR_CONNECTION_REFUSED; resourceType=fetch/)
  assert.equal(failures.includes('ERR_ABORTED'), false)
  await assert.rejects(monitor.assertHealthy(), { message: failures })
  assert.match(await monitor.message(), /ERR_ABORTED/)
  assert.match(await monitor.message(), /ERR_CONNECTION_REFUSED/)
})

test('navigation cancellation exception requires every condition exactly', async () => {
  for (const [resourceType, navigation, errorText] of [
    ['fetch', true, 'net::ERR_ABORTED'],
    ['xhr', false, 'net::ERR_ABORTED'],
    ['document', false, 'net::ERR_ABORTED'],
    ['document', undefined, 'net::ERR_ABORTED'],
    ['document', true, 'net::ERR_FAILED'],
    ['document', true, 'net::ERR_CONNECTION_RESET'],
    ['document', true, 'net::ERR_ABORTED extra private text'],
    ['document', true, undefined],
  ]) {
    const source = new EventEmitter()
    const monitor = performance.watchHttpFailures(
      source,
      'https://localhost:8443',
    )
    source.emit('requestfailed', {
      url: () => 'https://localhost:8443/projects',
      method: () => 'GET',
      failure: () => (errorText ? { errorText } : null),
      resourceType: () => resourceType,
      isNavigationRequest: () => navigation,
    })
    assert.notEqual(await monitor.failureMessage(), '')
    await assert.rejects(monitor.assertHealthy())
  }
})

test('transport diagnostics preserve network code and omit credentials, query and fragment', async () => {
  const source = new EventEmitter()
  const monitor = performance.watchHttpFailures(
    source,
    'https://localhost:8443',
  )
  source.emit('requestfailed', {
    url: () =>
      'https://hidden-user:hidden-password@localhost:8443/projects?token=hidden-query#hidden-fragment',
    method: () => 'GET',
    failure: () => ({ errorText: 'net::ERR_CONNECTION_CLOSED' }),
    resourceType: () => 'document',
    isNavigationRequest: () => true,
  })
  const message = await monitor.failureMessage()
  assert.match(message, /GET \/projects: status=unavailable; body=unavailable/)
  assert.match(
    message,
    /errorText=net::ERR_CONNECTION_CLOSED; resourceType=document/,
  )
  assert.equal(message.includes('hidden-'), false)
  await assert.rejects(monitor.assertHealthy(), { message })
})

test('free-text transport errors and unexpected resource types cannot disclose secrets', async () => {
  const source = new EventEmitter()
  const monitor = performance.watchHttpFailures(
    source,
    'https://localhost:8443',
  )
  source.emit('requestfailed', {
    url: () => 'https://localhost:8443/projects',
    method: () => 'GET',
    failure: () => ({
      errorText:
        'net::ERR_FAILED https://hidden-user:hidden-password@localhost:8443/?token=hidden-query#hidden-fragment Cookie: session=hidden-cookie Authorization: Bearer hidden-bearer',
    }),
    resourceType: () => 'hidden-resource',
    isNavigationRequest: () => true,
  })
  const message = await monitor.failureMessage()
  assert.match(message, /errorText=\[redacted\]; resourceType=\[redacted\]/)
  assert.equal(message.includes('hidden-'), false)
  await assert.rejects(monitor.assertHealthy(), { message })
})

test('non-HTTP diagnostics identify the scheme without presenting an origin path', () => {
  for (const url of [
    'chrome://terms/?token=hidden-query#hidden-fragment',
    'about:hidden-private',
    'data:text/plain,hidden-private',
  ]) {
    const message = performance.httpFailure('GET', url)
    assert.match(message, new RegExp(`GET ${new URL(url).protocol}`))
    assert.equal(message.includes('hidden-'), false)
    assert.equal(message.startsWith('GET /'), false)
  }
})

// T-004-F604: authenticated browser lifetimes and Lighthouse use doubles only.
test('each authenticated context exists with seed cookies before its own Puppeteer connection', async () => {
  const events = []
  for (const count of [100, 1000]) {
    const cookies = [{ name: 'session', value: `synthetic-${count}` }]
    const context = {
      async addCookies(value) {
        assert.equal(value, cookies)
        events.push(`${count}:cookies`)
      },
      async close() {
        events.push(`${count}:close`)
      },
    }
    const puppet = {
      async disconnect() {
        events.push(`${count}:disconnect`)
      },
    }
    const returned = await performance.withAuthenticatedContext(
      {
        browser: {
          async newContext(options) {
            assert.equal(options.serviceWorkers, 'block')
            events.push(`${count}:context`)
            return context
          },
        },
        puppeteer: {
          async connect(options) {
            assert.deepEqual(options, {
              browserURL: 'http://127.0.0.1:9222',
              defaultViewport: null,
            })
            events.push(`${count}:connect`)
            return puppet
          },
        },
        browserURL: 'http://127.0.0.1:9222',
        cookies,
      },
      async (actualContext, actualPuppet) => {
        assert.equal(actualContext, context)
        assert.equal(actualPuppet, puppet)
        events.push(`${count}:measure`)
        return count
      },
    )
    assert.equal(returned, count)
  }
  assert.deepEqual(
    events,
    [100, 1000].flatMap((count) =>
      ['context', 'cookies', 'connect', 'measure', 'disconnect', 'close'].map(
        (event) => `${count}:${event}`,
      ),
    ),
  )
})

test('authentication, connection, measurement and disconnect failures still close their context', async () => {
  for (const failAt of ['cookies', 'connect', 'measure', 'disconnect']) {
    const events = []
    const step = async (name) => {
      events.push(name)
      if (name === failAt) throw new Error(`failed ${name}`)
    }
    await assert.rejects(
      performance.withAuthenticatedContext(
        {
          browser: {
            async newContext() {
              return {
                addCookies: () => step('cookies'),
                close: () => step('close'),
              }
            },
          },
          puppeteer: {
            async connect() {
              await step('connect')
              return { disconnect: () => step('disconnect') }
            },
          },
          browserURL: 'http://127.0.0.1:9222',
          cookies: [],
        },
        () => step('measure'),
      ),
      new RegExp(`failed ${failAt}`),
    )
    assert.equal(events.at(-1), 'close')
    assert.equal(
      events.includes('disconnect'),
      ['measure', 'disconnect'].includes(failAt),
    )
  }
})

function lighthouseDoubles({
  missingContext = false,
  closeFails = false,
} = {}) {
  const events = [],
    samples = []
  const page = new EventEmitter()
  let url = 'about:blank'
  const frame = { url: () => url }
  page.mainFrame = () => frame
  page.url = () => url
  page.navigate = (value) => {
    url = value
    page.emit('framenavigated', frame)
  }
  page.close = async () => {
    events.push('lighthouse:close')
    if (closeFails) throw new Error('page close failed')
  }
  const context = {
    async newPage() {
      events.push('probe:open')
      return {
        async close() {
          events.push('probe:close')
        },
      }
    },
    async newCDPSession() {
      return {
        async send(method) {
          assert.equal(method, 'Target.getTargetInfo')
          return { targetInfo: { browserContextId: 'authenticated' } }
        },
        async detach() {
          events.push('probe:detach')
        },
      }
    },
  }
  const puppet = {
    browserContexts: () => [
      {
        id: undefined,
        async newPage() {
          assert.fail('default context must not be measured')
        },
      },
      {
        id: 'other',
        async newPage() {
          assert.fail('another context must not be measured')
        },
      },
      ...(missingContext
        ? []
        : [
            {
              id: 'authenticated',
              async newPage() {
                events.push('lighthouse:open')
                return page
              },
            },
          ]),
    ],
  }
  return {
    context,
    puppet,
    page,
    events,
    samples,
    options: {
      base: 'https://localhost:8443',
      routes: ['/projects', '/projects/synthetic'],
      repetitions: 2,
      httpMonitor: {
        async assertHealthy() {
          events.push('http:healthy')
        },
      },
      onSample(sample) {
        samples.push(sample)
      },
    },
  }
}

const lighthouseResult = (url) => ({
  lhr: {
    finalDisplayedUrl: url,
    finalUrl: url,
    audits: {
      'largest-contentful-paint': { numericValue: 1000 },
      'cumulative-layout-shift': { numericValue: 0 },
    },
  },
})

test('Lighthouse receives the authenticated page as fourth argument and protocol throttling once per sample', async () => {
  const doubles = lighthouseDoubles()
  const calls = []
  await performance.measureLighthouseLoad(doubles.context, doubles.puppet, {
    ...doubles.options,
    async lighthouse(url, flags, config, page) {
      assert.equal(page, doubles.page)
      assert.equal(config, undefined)
      assert.equal(flags.disableStorageReset, false)
      assert.equal(flags.throttlingMethod, 'devtools')
      assert.deepEqual(flags.throttling, {
        requestLatencyMs: performance.protocol.network.latency,
        downloadThroughputKbps:
          (performance.protocol.network.downloadThroughput * 8) / 1024,
        uploadThroughputKbps:
          (performance.protocol.network.uploadThroughput * 8) / 1024,
        cpuSlowdownMultiplier: performance.protocol.cpuSlowdown,
      })
      assert.deepEqual(flags.screenEmulation, {
        mobile: true,
        ...performance.protocol.mobile,
        deviceScaleFactor: 1,
        disabled: false,
      })
      page.navigate(url)
      calls.push(url)
      return lighthouseResult(url)
    },
  })
  assert.deepEqual(
    calls,
    doubles.options.routes.flatMap((route) =>
      Array(2).fill(doubles.options.base + route),
    ),
  )
  assert.deepEqual(
    doubles.samples.map(({ route, iteration }) => [route, iteration]),
    [
      ['/projects', 0],
      ['/projects', 1],
      ['/projects/synthetic', 0],
      ['/projects/synthetic', 1],
    ],
  )
  assert.deepEqual(doubles.events.slice(-3), [
    'lighthouse:close',
    'probe:detach',
    'probe:close',
  ])
  assert.equal(doubles.page.listenerCount('framenavigated'), 0)
})

test('Lighthouse rejects login, transient login, changed origin, wrong final URL and absent reports without recording samples', async () => {
  for (const scenario of [
    'login',
    'transient-login',
    'origin',
    'displayed-url',
    'final-url',
    'page-url',
    'runtime-error',
    'missing-report',
  ]) {
    const doubles = lighthouseDoubles()
    await assert.rejects(
      performance.measureLighthouseLoad(doubles.context, doubles.puppet, {
        ...doubles.options,
        async lighthouse(url, _flags, _config, page) {
          page.navigate(url)
          const result = lighthouseResult(url)
          if (scenario === 'login' || scenario === 'transient-login')
            page.navigate(`${doubles.options.base}/login?next=%2Fprojects`)
          if (scenario === 'transient-login') page.navigate(url)
          if (scenario === 'origin')
            result.lhr.finalDisplayedUrl = 'https://other.example.test/projects'
          if (scenario === 'displayed-url')
            result.lhr.finalDisplayedUrl = `${doubles.options.base}/login`
          if (scenario === 'final-url')
            result.lhr.finalUrl = `${doubles.options.base}/login`
          if (scenario === 'page-url')
            page.navigate(`${doubles.options.base}/other`)
          if (scenario === 'runtime-error')
            result.lhr.runtimeError = { code: 'FAILED_DOCUMENT_REQUEST' }
          return scenario === 'missing-report' ? undefined : result
        },
      }),
      /Lighthouse (navigation was redirected|failed|returned no report)/,
    )
    assert.equal(doubles.samples.length, 0, scenario)
    assert.deepEqual(doubles.events.slice(-3), [
      'lighthouse:close',
      'probe:detach',
      'probe:close',
    ])
    assert.equal(doubles.page.listenerCount('framenavigated'), 0)
  }
})

test('Lighthouse context lookup, audit and page close failures clean up all acquired resources', async () => {
  for (const scenario of ['context', 'audit', 'page-close']) {
    const doubles = lighthouseDoubles({
      missingContext: scenario === 'context',
      closeFails: scenario === 'page-close',
    })
    await assert.rejects(
      performance.measureLighthouseLoad(doubles.context, doubles.puppet, {
        ...doubles.options,
        async lighthouse(url, _flags, _config, page) {
          if (scenario === 'audit') throw new Error('audit failed')
          page.navigate(url)
          return lighthouseResult(url)
        },
      }),
      /authenticated in-memory context|audit failed|page close failed/,
    )
    assert.deepEqual(doubles.events.slice(-2), ['probe:detach', 'probe:close'])
    assert.equal(doubles.page.listenerCount('framenavigated'), 0)
  }
})

// T-004-F604: every planned cell is necessary, including unbudgeted column statistics.
function completeResults() {
  const statistic = (budget = 100) => ({
    complete: true,
    pass: budget === null ? null : true,
    budget,
    p75: 1,
  })
  return {
    load: {
      dataset: 100,
      byRoute: {
        '/projects': { lcp: statistic(2500), cls: statistic(0.1) },
        '/projects/synthetic': { lcp: statistic(2500), cls: statistic(0.1) },
      },
    },
    render: [100, 1000].map((dataset) => ({
      dataset,
      variants: {
        list: { list: statistic(150) },
        mobile: { a: statistic(null) },
        desktop: { a: statistic(null), b: statistic(null), c: statistic(null) },
      },
    })),
    interactions: [100, 1000].map((dataset) => ({
      dataset,
      byAction: Object.fromEntries(
        ['typing', 'filter', 'dialog', 'note'].map((action) => [
          action,
          { eventTiming: statistic(200), feedback: statistic() },
        ]),
      ),
    })),
    requests: [100, 1000].map((dataset) => ({
      dataset,
      runs: performance.requestScenarios.map((scenario) => ({
        scenario,
        result: { pass: true },
      })),
    })),
  }
}
test('verdict requires the explicit selected matrix, failure-free execution and labels partial runs', () => {
  assert.equal(
    measurementVerdict(completeResults(), performance.blocks).pass,
    true,
  )
  for (const remove of [
    (r) => delete r.load.byRoute['/projects/synthetic'],
    (r) => delete r.load.byRoute['/projects'].cls,
    (r) => (r.load.dataset = 1000),
    (r) => r.render.pop(),
    (r) => delete r.render[0].variants.mobile.a,
    (r) => delete r.render[1].variants.desktop.c,
    (r) => delete r.interactions[0].byAction.note,
    (r) => delete r.interactions[1].byAction.filter.eventTiming,
    (r) => r.requests[0].runs.pop(),
    (r) => r.requests.pop(),
    (r) => {
      r.requests[0].runs[8] = structuredClone(r.requests[0].runs[0])
    },
    (r) => {
      r.render[1] = structuredClone(r.render[0])
    },
    (r) => {
      r.interactions[1] = structuredClone(r.interactions[0])
    },
  ]) {
    const results = completeResults()
    remove(results)
    assert.equal(measurementVerdict(results, performance.blocks).pass, false)
  }
  for (const block of performance.blocks) {
    for (const empty of [{}, []])
      assert.equal(measurementVerdict({ [block]: empty }, [block]).pass, false)
    const verdict = measurementVerdict(completeResults(), [block])
    assert.equal(verdict.pass, true)
    assert.equal(verdict.partial, true)
    assert.equal(verdict.approvesF604, false)
  }
  assert.equal(
    measurementVerdict(completeResults(), performance.blocks, {
      failure: 'stopped after samples',
    }).pass,
    false,
  )
})
test('exact API GET inventory rejects every unplanned endpoint and query including per-card variants', () => {
  const fixture = {
    projects: [{ id: 'detail' }],
    stages: ['a', 'b', 'c', 'd'].map((id) => ({ id })),
  }
  for (const scenario of performance.requestScenarios) {
    const expected = performance.expectedRequestQueries(scenario, fixture)
    const requests = expected.map((url) => ({
      method: 'GET',
      url,
      status: 200,
      bytes: 1,
    }))
    assert.equal(verifyRequests(requests, expected).pass, true, scenario)
    for (const endpoint of [
      (id) => `/api/v1/projects/${id}/notes?limit=20&offset=0`,
      (id) => `/api/v1/projects/${id}/attachments?limit=20&offset=0`,
      (id) => `/api/v1/parties/${id}/projects?limit=20&offset=0`,
      (id) => `/api/v1/parties?id=${id}`,
    ]) {
      const extras = Array.from({ length: 20 }, (_, id) => ({
        method: 'GET',
        url: endpoint(id),
        status: 200,
      }))
      assert.equal(
        verifyRequests([...requests, ...extras], expected).pass,
        false,
        scenario,
      )
    }
    for (const extra of ['/api/v1/settings/labels?extra=1', '/api/v1/unknown'])
      assert.equal(
        verifyRequests(
          [...requests, { method: 'GET', url: extra, status: 200 }],
          expected,
        ).pass,
        false,
      )
    for (let index = 0; index < requests.length; index++)
      assert.equal(
        verifyRequests(
          requests.filter((_, i) => i !== index),
          expected,
        ).pass,
        false,
      )
  }
})
test('network silence starts at the last finish and restarts on every request even after an idle page', async () => {
  let tick = 0
  const source = new EventEmitter(),
    request = {},
    waits = []
  const monitor = performance.watchNetworkSilence(source, {
    now: () => tick,
    sleep: async (ms) => {
      waits.push(ms)
      tick += ms
      if (tick === 300) source.emit('request', request)
      if (tick === 700) source.emit('requestfinished', request)
    },
    pollMs: 100,
  })
  await monitor.wait()
  assert.equal(tick, 1200)
  tick += 1000
  source.emit('request', request)
  source.emit('requestfailed', request)
  await monitor.wait()
  assert.equal(tick, 2700)
  source.emit('request', {})
  await assert.rejects(
    monitor.wait({ timeoutMs: 300 }),
    /Network silence timed out/,
  )
  monitor.dispose()
  assert.equal(source.listenerCount('request'), 0)
  assert.equal(waits.length > 0, true)
})
test('load-only plans seed and gate just 100 projects; all other plans retain both datasets', () => {
  assert.deepEqual(performance.datasetsForBlocks(['load']), [100])
  for (const selected of [
    performance.blocks,
    ['render'],
    ['interactions'],
    ['requests'],
  ])
    assert.deepEqual(performance.datasetsForBlocks(selected), [100, 1000])
})
test('feedback starts on the originating keydown before input or change handlers', () => {
  const listeners = new Map(),
    frames = []
  class Element {
    getClientRects() {
      return [1]
    }
  }
  class HTMLInputElement extends Element {
    type = 'search'
  }
  class HTMLSelectElement extends Element {
    value = 'all'
  }
  const search = new HTMLInputElement(),
    select = new HTMLSelectElement()
  let indicator = false
  const document = {
    querySelectorAll: (selector) =>
      selector === 'span' && indicator
        ? [Object.assign(new Element(), { textContent: 'Buscando…' })]
        : [],
    addEventListener: (name, handler) => listeners.set(name, handler),
  }
  Object.setPrototypeOf(document, Element.prototype)
  const window = {}
  class Observer {
    observe() {}
    static supportedEntryTypes = []
  }
  runInNewContext(
    `(${installObservers.toString()})({ stages: [], variant: 'list' })`,
    {
      window,
      document,
      Element,
      HTMLInputElement,
      HTMLSelectElement,
      MutationObserver: Observer,
      PerformanceObserver: Observer,
      performance: { now: () => 100, getEntriesByType: () => [] },
      requestAnimationFrame: (done) => frames.push(done),
      queueMicrotask: (done) => done(),
    },
  )
  const state = window.__projectPerformance
  for (const [action, target, eventType] of [
    ['typing', search, 'input'],
    ['filter', select, 'change'],
  ]) {
    state.arm = { action, start: 0, previousValue: 'all' }
    state.pending = []
    state.feedback = []
    frames.length = 0
    indicator = false
    select.value = 'all'
    listeners.get('keydown')({ target, key: 'a', timeStamp: 10 })
    if (action === 'typing') indicator = true
    else select.value = 'open'
    listeners.get(eventType)({ target, timeStamp: 90 })
    while (frames.length) frames.shift()()
    assert.equal(state.pending.length, 1)
    assert.equal(state.feedback[0].eventStartMs, 10)
    assert.equal(state.feedback[0].feedbackMs, 90)
  }
})
test('tracked inventory output never invalidates its own git identity, and real inventory runs in an isolated clone', () => {
  const temporary = mkdtempSync(join(tmpdir(), 'project-inventory-'))
  const clone = join(temporary, 'repo')
  try {
    execFileSync('git', [
      'clone',
      '--quiet',
      '--no-hardlinks',
      '--no-local',
      resolve('.'),
      clone,
    ])
    const scripts = 'specs/004-proyectos/evidencia/t-004-f604/scripts'
    cpSync(resolve(scripts), join(clone, scripts), { recursive: true })
    cpSync(resolve('web/dist'), join(clone, 'web/dist'), { recursive: true })
    cpSync(resolve('bin/crm'), join(clone, 'bin/crm'))
    symlinkSync(
      resolve('web/node_modules'),
      join(clone, 'web/node_modules'),
      'dir',
    )
    const output = 'specs/004-proyectos/evidencia/t-004-f604/datos/build'
    assert.notEqual(
      execFileSync('git', ['ls-files', output], {
        cwd: clone,
        encoding: 'utf8',
      }).trim(),
      '',
    )
    writeFileSync(
      join(clone, output, 'build-identity.json'),
      '{\"syntheticOldInventory\":true}\n',
    )
    const before = trackedDiffIdentity(clone)
    execFileSync(
      process.execPath,
      [join(clone, scripts, 'medir-chunks.mjs'), output],
      { cwd: clone },
    )
    const inventory = JSON.parse(
      readFileSync(join(clone, output, 'build-identity.json')),
    )
    assert.equal(inventory.trackedDiffSha256, before)
    assert.equal(trackedDiffIdentity(clone), before)
    writeFileSync(
      join(clone, 'CLAUDE.md'),
      readFileSync(join(clone, 'CLAUDE.md'), 'utf8') +
        '\nSynthetic identity change\n',
    )
    assert.notEqual(trackedDiffIdentity(clone), before)
  } finally {
    rmSync(temporary, { recursive: true, force: true })
  }
})

test('measurement status persists the explicit load-gate bypass and failures cannot pass', () => {
  for (const skipLoadGate of [true, false]) {
    const status = performance.measurementStatus({
      results: completeResults(),
      selectedBlocks: performance.blocks,
      skipLoadGate,
    })
    assert.equal(status.skipLoadGate, skipLoadGate)
    assert.equal(status.verdict.pass, true)
    assert.equal(status.approvesF604, false)
  }
  const status = performance.measurementStatus({
    results: completeResults(),
    selectedBlocks: performance.blocks,
    failure: 'cleanup failed',
    skipLoadGate: false,
  })
  assert.equal(status.verdict.pass, false)
  assert.equal(status.measured, false)
})
test('response waiting is armed before a fast action and settles only after its answer', async () => {
  const calls = []
  let answer
  const page = {
    waitForResponse: (matches, options) => {
      calls.push('arm')
      assert.equal(options.timeout, 30000)
      answer = () => {
        const response = {
          request: () => ({ method: () => 'GET' }),
          url: () =>
            'https://localhost:8443/api/v1/projects?offset=20&limit=20',
        }
        assert.equal(matches(response), true)
        return response
      }
      return new Promise((resolve) => {
        page.resolve = resolve
      })
    },
  }
  await performance.waitForActionResponse(page, {
    url: '/api/v1/projects?limit=20&offset=20',
    action: async () => {
      calls.push('action')
      page.resolve(answer())
    },
    settle: async () => calls.push('silence'),
  })
  assert.deepEqual(calls, ['arm', 'action', 'silence'])
})

// Historical requests are an independent positive fixture for every exact scenario inventory.
test('exact request inventories agree with the preserved historical fixtures', () => {
  const root = resolve('specs/004-proyectos/evidencia/t-004-f604/datos')
  let checked = 0
  const historicalRuns = [
    '2026-12-15T01-40-47.060Z-091af2d3',
    '2026-12-15T12-48-22.454Z-d1ec25c2',
    '2026-12-15T13-20-03.745Z-024aabd5',
  ]
  for (const runId of historicalRuns) {
    const directory = join(root, runId)
    const datasets = JSON.parse(readFileSync(join(directory, 'requests.json')))
    const seeds = JSON.parse(readFileSync(join(directory, 'seed-summary.json')))
    for (const dataset of datasets) {
      const seed = seeds.find((seed) => seed.dataset === dataset.dataset)
      const detail = dataset.runs
        .find((run) => run.scenario === 'detail')
        .requests.find((request) =>
          /^\/api\/v1\/projects\/[^/?]+$/.test(request.url),
        )
      const fixture = {
        projects: [{ id: detail.url.split('/').at(-1) }],
        stages: Object.keys(seed.distribution).map((id) => ({ id })),
      }
      for (const run of dataset.runs) {
        assert.equal(
          verifyRequests(
            run.requests,
            performance.expectedRequestQueries(run.scenario, fixture),
          ).pass,
          true,
          `${runId}/${dataset.dataset}/${run.scenario}`,
        )
        checked++
      }
    }
  }
  assert.equal(checked, 54)
})

// T-004-F604: every code point in the real term needs a keydown origin, including é.
function searchObserverDouble({ missingKey = null } = {}) {
  const listeners = new Map(),
    frames = []
  let clock = 0,
    indicator = false,
    value = ''
  class Element {
    getClientRects() {
      return [1]
    }
  }
  class HTMLInputElement extends Element {
    type = 'search'
  }
  class HTMLSelectElement extends Element {}
  class Observer {
    observe() {}
    static supportedEntryTypes = []
  }
  const target = new HTMLInputElement(),
    window = {}
  const document = {
    querySelectorAll: (selector) =>
      selector === 'span' && indicator
        ? [Object.assign(new Element(), { textContent: 'Buscando…' })]
        : [],
    addEventListener: (type, listener) => listeners.set(type, listener),
  }
  runInNewContext(
    `(${installObservers.toString()})({ stages: [], variant: 'list' })`,
    {
      window,
      document,
      Element,
      HTMLInputElement,
      HTMLSelectElement,
      MutationObserver: Observer,
      PerformanceObserver: Observer,
      performance: { now: () => clock, getEntriesByType: () => [] },
      requestAnimationFrame: (done) => frames.push(done),
      queueMicrotask: (done) => done(),
    },
  )
  window.__projectPerformance.arm = { action: 'typing', start: 0 }
  const dispatch = (character) => {
    indicator = false
    clock += 20
    if (character !== missingKey)
      listeners.get('keydown')({ target, key: character, timeStamp: clock })
    clock += character === 'é' ? 250 : 5
    value += character
    indicator = true
    listeners.get('input')({ target, timeStamp: clock })
    while (frames.length) frames.shift()()
  }
  return {
    target,
    dispatch,
    value: () => value,
    observed() {
      const state = window.__projectPerformance
      return {
        feedback: state.feedback,
        observedFeedbackEvents: state.pending.length,
        originatingKeys: state.pending.map((pending) => pending.key),
      }
    },
  }
}
test('Unicode search emits a keydown carrying text and a keyup for each planned character', async () => {
  const observer = searchObserverDouble(),
    calls = [],
    sleeps = []
  await performance.typeSearchTerm(
    {
      send: async (method, event) => {
        calls.push([method, event])
        assert.equal(method, 'Input.dispatchKeyEvent')
        if (event.type === 'keyDown') {
          assert.equal(event.key, event.text)
          assert.equal(event.key, event.unmodifiedText)
          observer.dispatch(event.text)
        } else assert.equal(event.type, 'keyUp')
      },
    },
    { focus: async () => calls.push(['focus']) },
    { sleep: async (ms) => sleeps.push(ms) },
  )
  assert.equal(observer.value(), 'sintético')
  assert.equal(calls[0][0], 'focus')
  assert.deepEqual(
    calls.slice(1).map(([, event]) => [event.type, event.key]),
    Array.from('sintético').flatMap((key) => [
      ['keyDown', key],
      ['keyUp', key],
    ]),
  )
  assert.deepEqual(sleeps, Array(9).fill(20))
  const measured = performance.measureInteractionFeedback(
    'typing',
    observer.observed(),
  )
  assert.equal(measured.expectedFeedbackEvents, 9)
  assert.equal(measured.feedbackComplete, true)
  assert.equal(measured.feedbackMs, 250)
})
test('a Unicode character without keydown cannot silently complete eight of nine feedback events', () => {
  const observer = searchObserverDouble({ missingKey: 'é' })
  for (const character of 'sintético') observer.dispatch(character)
  const observed = observer.observed()
  assert.equal(observer.value(), 'sintético')
  assert.equal(observed.feedback.length, 8)
  assert.equal(observed.observedFeedbackEvents, 8)
  const measured = performance.measureInteractionFeedback('typing', observed)
  assert.equal(measured.expectedFeedbackEvents, 9)
  assert.equal(measured.feedbackComplete, false)
  assert.equal(measured.feedbackMs, null)
  assert.equal(
    statistics(
      Array.from({ length: 25 }, (_, i) => ({
        warmup: i < 5,
        feedbackMs: measured.feedbackMs,
      })),
      'feedbackMs',
      100,
    ).complete,
    false,
  )
})
test('feedback completeness requires the planned character sequence and one event for other actions', () => {
  const observer = searchObserverDouble()
  for (const character of 'sintetico') observer.dispatch(character)
  assert.equal(
    performance.measureInteractionFeedback('typing', observer.observed())
      .feedbackComplete,
    false,
  )
  for (const action of ['filter', 'dialog', 'note']) {
    assert.equal(
      performance.measureInteractionFeedback(action, {
        feedback: [],
        observedFeedbackEvents: 0,
        originatingKeys: [],
      }).feedbackComplete,
      false,
    )
    assert.equal(
      performance.measureInteractionFeedback(action, {
        feedback: [{ feedbackMs: 250 }],
        observedFeedbackEvents: 1,
        originatingKeys: ['a'],
      }).feedbackMs,
      250,
    )
  }
})
