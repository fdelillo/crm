// T-004-F604: API-only, sequential synthetic fixtures; session and credentials stay in memory.
import { randomBytes, randomUUID } from 'node:crypto'
import { request as httpsRequest } from 'node:https'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { pathToFileURL } from 'node:url'
import { diagnosticSecrets, httpFailure, parseOptions } from './performance.mjs'
const delay = (ms) => new Promise((done) => setTimeout(done, ms))
export function createSession(
  base,
  { transport = httpsRequest, pause = delay } = {},
) {
  const cookies = new Map()
  const ledger = []
  const secrets = new Set()
  async function call(method, path, value, contentType = 'application/json') {
    for (const secret of diagnosticSecrets(value)) secrets.add(secret)
    if (method !== 'GET') await pause(50)
    const body =
      value === undefined
        ? null
        : Buffer.isBuffer(value)
          ? value
          : Buffer.from(JSON.stringify(value))
    const url = new URL(path, base)
    if (url.origin !== base)
      throw new Error('Cross-origin seed request refused')
    return new Promise((done, fail) => {
      const req = transport(
        url,
        {
          method,
          headers: {
            Origin: base,
            ...(body
              ? { 'Content-Type': contentType, 'Content-Length': body.length }
              : {}),
            ...(cookies.size
              ? {
                  Cookie: [...cookies]
                    .map(([key, v]) => `${key}=${v}`)
                    .join('; '),
                }
              : {}),
          },
        },
        (response) => {
          for (const raw of response.headers['set-cookie'] ?? []) {
            const pair = raw.split(';')[0],
              split = pair.indexOf('=')
            cookies.set(pair.slice(0, split), pair.slice(split + 1))
            secrets.add(pair.slice(split + 1))
          }
          const chunks = []
          response.on('data', (chunk) => chunks.push(chunk))
          response.on('error', () =>
            fail(
              new Error(
                `Seed response failed: ${httpFailure(method, path, response.statusCode)}. No automatic retries.`,
              ),
            ),
          )
          response.on('end', () => {
            const buffer = Buffer.concat(chunks)
            ledger.push({
              method,
              path: url.pathname,
              status: response.statusCode,
              bytes: buffer.length,
            })
            if (response.statusCode < 200 || response.statusCode >= 300) {
              const retry = response.headers['retry-after']
              fail(
                new Error(
                  `Seed stopped: ${httpFailure(method, path, response.statusCode, buffer, [...secrets])}${/^\d+$/.test(retry ?? '') ? `; Retry-After=${retry}` : ''}. No automatic retries.`,
                ),
              )
              return
            }
            try {
              done(buffer.length ? JSON.parse(buffer.toString()) : null)
            } catch {
              fail(
                new Error(
                  `Invalid JSON: ${httpFailure(method, path, response.statusCode, buffer, [...secrets])}. No automatic retries.`,
                ),
              )
            }
          })
        },
      )
      req.setTimeout(30000, () =>
        req.destroy(
          new Error('Seed request timeout; result may be uncertain; no retry'),
        ),
      )
      req.on('error', () =>
        fail(
          new Error(
            `Seed transport failed: ${httpFailure(method, path)}. No automatic retries.`,
          ),
        ),
      )
      if (body) req.write(body)
      req.end()
    })
  }
  return {
    call,
    ledger,
    browserCookies: () =>
      [...cookies].map(([name, value]) => ({
        name,
        value,
        url: base,
        httpOnly: true,
        secure: true,
        sameSite: 'Lax',
      })),
  }
}
export async function seedProjects(
  base,
  count,
  { session = createSession(base) } = {},
) {
  if (![100, 1000].includes(count))
    throw new Error('Only the approved 100 and 1000 datasets are supported')
  const start = Date.now()
  await session.call('POST', '/api/v1/auth/signup', {
    name: 'Persona sintética',
    email: `projects-${randomUUID()}@example.test`,
    password: `Synthetic ${randomBytes(24).toString('hex')}!`,
    company_name: `Performance ${count} ${randomUUID()}`,
    base_currency: 'ARS',
    industry_template_code: 'generic',
    timezone: 'America/Argentina/Buenos_Aires',
  })
  const stages = (await session.call('GET', '/api/v1/stages')).items.sort(
    (a, b) => a.position - b.position,
  )
  if (stages.length !== 5)
    throw new Error(
      'The generic fixture requires five stages: 100 projects must provide 20 rows per column',
    )
  const customers = []
  for (let index = 0; index < 10; index++)
    customers.push(
      await session.call('POST', '/api/v1/parties', {
        name: `Cliente sintético ${index}`,
        kind: 'person',
        roles: ['customer'],
        email: `customer-${index}@example.test`,
      }),
    )
  const projects = [],
    distribution = Object.fromEntries(stages.map((s) => [s.id, 0]))
  let noteCount = 0
  for (let index = 0; index < count; index++) {
    let { project } = await session.call('POST', '/api/v1/projects', {
      request_id: randomUUID(),
      name: `Proyecto sintético ${String(index).padStart(4, '0')}`,
      customer_id: customers[index % customers.length].id,
      currency: 'ARS',
      address: `Dirección sintética ${index}`,
      description: 'Datos ficticios para performance',
    })
    const stage = stages[index % stages.length]
    if (project.stage.id !== stage.id)
      ({ project } = await session.call(
        'PUT',
        `/api/v1/projects/${project.id}/stage`,
        { expected_revision: project.revision, stage_id: stage.id },
      ))
    distribution[stage.id]++
    if (index % 10 === 0) {
      await session.call('POST', `/api/v1/projects/${project.id}/notes`, {
        request_id: randomUUID(),
        body: 'Nota sintética para performance',
      })
      noteCount++
    }
    projects.push({ id: project.id, stageId: stage.id })
  }
  // One real uploaded fixture is enough to detect an unwanted automatic content download on mount.
  const boundary = `Synthetic${randomUUID()}`
  const image = readFileSync('web/e2e/fixtures/small-800x400.png')
  const multipart = Buffer.concat([
    Buffer.from(
      `--${boundary}\r\nContent-Disposition: form-data; name="request_id"\r\n\r\n${randomUUID()}\r\n--${boundary}\r\nContent-Disposition: form-data; name="file"; filename="attachment.png"\r\nContent-Type: image/png\r\n\r\n`,
    ),
    image,
    Buffer.from(`\r\n--${boundary}--\r\n`),
  ])
  await session.call(
    'POST',
    `/api/v1/projects/${projects[0].id}/attachments`,
    multipart,
    `multipart/form-data; boundary=${boundary}`,
  )
  let verified = 0
  for (let offset = 0; offset < count; offset += 100) {
    const result = await session.call(
      'GET',
      `/api/v1/projects?limit=100&offset=${offset}`,
    )
    verified += result.items.length
    if (result.has_more !== offset + 100 < count)
      throw new Error('Unexpected seed pagination')
  }
  if (verified !== count) throw new Error('Unexpected seed count')
  return {
    session,
    stages,
    projects,
    summary: {
      dataset: count,
      verifiedProjects: verified,
      customers: customers.length,
      notes: noteCount,
      attachments: 1,
      distribution,
      durationMs: Date.now() - start,
      requestCount: session.ledger.length,
      writeSpacingMs: 50,
      synthetic: true,
      sessionPersisted: false,
    },
  }
}
export function parseSeedOptions(args) {
  const counts = args.filter((arg) => arg.startsWith('--count='))
  if (
    counts.length > 1 ||
    (counts.length && !/^--count=(100|1000)$/.test(counts[0]))
  )
    throw new Error('Seed accepts one --count=100|1000')
  const rest = args.filter((arg) => !arg.startsWith('--count='))
  if (rest.some((arg) => arg.startsWith('--') && arg !== '--dry-run'))
    throw new Error(
      'Seed accepts only OUTPUT, origin, --count=100|1000 and --dry-run',
    )
  return {
    ...parseOptions(rest),
    counts: counts.length ? [Number(counts[0].split('=')[1])] : [100, 1000],
  }
}
if (
  process.argv[1] &&
  import.meta.url === pathToFileURL(resolve(process.argv[1])).href
) {
  const opts = parseSeedOptions(process.argv.slice(2))
  const writes = opts.counts.map((count) =>
    join(resolve(opts.directory), `seed-${count}.json`),
  )
  if (opts.dryRun)
    process.stdout.write(
      JSON.stringify(
        {
          dryRun: true,
          browserWillLaunch: false,
          accountsToCreate: opts.counts.length,
          datasets: opts.counts,
          filesToWrite: writes,
          minimumWriteSpacingMs: 50,
          rateLimit:
            'IP burst5 +1/12min; global30 +1/min; any429 stops; no batch API exists',
        },
        null,
        2,
      ) + '\n',
    )
  else
    for (const count of opts.counts) {
      const fixture = await seedProjects(opts.base, count)
      mkdirSync(resolve(opts.directory), { recursive: true })
      writeFileSync(
        join(resolve(opts.directory), `seed-${count}.json`),
        JSON.stringify(fixture.summary, null, 2) + '\n',
      )
    }
}
