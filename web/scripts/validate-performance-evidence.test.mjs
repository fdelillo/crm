// @vitest-environment node
// T-002-F604: the validator fails closed on the signed-in runs (no traces, no protocol logs, no real
// email addresses) and keeps every rule of T-F704.
import { spawnSync } from 'node:child_process'
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { afterEach, describe, expect, it } from 'vitest'

const script = join(
  dirname(fileURLToPath(import.meta.url)),
  'validate-performance-evidence.mjs',
)
const folders = []

function run(files) {
  const directory = mkdtempSync(join(tmpdir(), 'evidence-'))
  folders.push(directory)
  for (const [name, contents] of Object.entries(files)) {
    mkdirSync(dirname(join(directory, name)), { recursive: true })
    writeFileSync(
      join(directory, name),
      typeof contents === 'string' ? contents : JSON.stringify(contents),
    )
  }
  const result = spawnSync(process.execPath, [script, directory], {
    encoding: 'utf8',
  })
  return { status: result.status, output: result.stdout + result.stderr }
}

const anonymousReport = {
  'simulate-01-root.report.json': {
    lighthouseVersion: '13.5.0',
    audits: { 'network-requests': { details: { items: [] } } },
  },
}

afterEach(() => {
  for (const folder of folders.splice(0)) {
    rmSync(folder, { recursive: true, force: true })
  }
})

describe('validate-performance-evidence', () => {
  it('accepts anonymous evidence', () => {
    const result = run(anonymousReport)
    expect(result.status).toBe(0)
    expect(result.output).toContain('Safe to upload')
  })

  it.each([
    'simulate-01-root-session-0.trace.json',
    'simulate-01-root-session-0.devtoolslog.json',
    'warmup-00-root-session-0.trace.json',
  ])('rejects %s even when it is clean', (name) => {
    const result = run({ ...anonymousReport, [name]: [] })
    expect(result.status).not.toBe(0)
    expect(result.output).toMatch(/signed-in run/i)
  })

  it('rejects an email address that is not from example.test', () => {
    const result = run({
      'simulate-01-root-session.report.json': {
        audits: {
          'largest-contentful-paint-element': {
            snippet: '<h1>Hola, maria.gomez@gmail.com</h1>',
          },
        },
      },
    })
    expect(result.status).not.toBe(0)
    expect(result.output).toMatch(/email address/i)
  })

  it('accepts the generated example.test address of the test account', () => {
    const result = run({
      'simulate-01-root-session.report.json': {
        snippet:
          '<p>perf-0c2f4a1e-7b1d-4b8e-9d51-3f2a6c9e8b10@example.test</p>',
      },
    })
    expect(result.status).toBe(0)
  })

  it('does not take package or file paths with @ for email addresses', () => {
    const result = run({
      'simulate-01-root.report.json': {
        url: 'https://localhost:8443/node_modules/@tanstack/query-core/build/index.js',
        icon: 'https://localhost:8443/assets/icono@2x.png',
        source: 'node_modules/react-router@8.5.3/dist/index.js',
      },
    })
    expect(result.status).toBe(0)
  })

  it('accepts the placeholder the login form shows', () => {
    const result = run({
      'simulate-01-login.report.json': {
        snippet: '<input placeholder="nombre@empresa.com">',
      },
    })
    expect(result.status).toBe(0)
  })

  it('accepts the mkcert issuer of the local certificate in securityDetails', () => {
    const result = run({
      'simulate-01-login-0.devtoolslog.json': [
        {
          params: {
            response: {
              securityDetails: {
                issuer: 'mkcert runner@build-host.local (Runner)',
              },
            },
          },
        },
      ],
    })
    expect(result.status).toBe(0)
  })

  it.each([
    [
      'a real address after mkcert, in a text field',
      { text: 'mkcert ana@empresa.com' },
    ],
    [
      'a real address in the issuer of securityDetails',
      { securityDetails: { issuer: 'mkcert ana@empresa.com (Ana)' } },
    ],
    [
      'an mkcert issuer outside securityDetails',
      { other: { issuer: 'mkcert runner@build-host.local (Runner)' } },
    ],
    [
      'something else in the issuer of securityDetails',
      { securityDetails: { issuer: 'ana@empresa.com' } },
    ],
  ])('rejects %s', (_, report) => {
    const result = run({ 'simulate-01-login.report.json': report })
    expect(result.status).not.toBe(0)
    expect(result.output).toMatch(/email address/i)
  })

  it('rejects an mkcert issuer in a text file', () => {
    const result = run({
      'simulate-01-login.log':
        'issuer: mkcert runner@build-host.local (Runner)',
    })
    expect(result.status).not.toBe(0)
  })

  it.each([
    ['dictionary', { headers: { Cookie: 'sid=abc' } }],
    [
      'name/value pairs',
      { headers: [{ name: 'Set-Cookie', value: 'sid=abc' }] },
    ],
    ['associatedCookies', { associatedCookies: [{ cookie: { name: 'sid' } }] }],
  ])('rejects a cookie in %s form', (_, report) => {
    const result = run({ 'simulate-01-root.report.json': report })
    expect(result.status).not.toBe(0)
  })
})
