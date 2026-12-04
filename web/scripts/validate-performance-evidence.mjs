// T-F704: fail closed before uploading anonymous performance evidence; never redact metrics.
import { lstatSync, readFileSync, readdirSync } from 'node:fs'
import { extname, join, resolve } from 'node:path'

const argv = process.argv.slice(2)
const [directory] = argv.filter((argument) => !argument.startsWith('--'))
if (!directory)
  throw new Error(
    'Usage: validate-performance-evidence.mjs DIRECTORY [--allowed-tls-issuer=TEXT]',
  )
// The one text allowed to look like an address in securityDetails.issuer: the exact issuer of the
// local server's certificate (tls-issuer.mjs), given by the caller. Without it there is no exception.
const allowedTlsIssuer =
  argv
    .find((argument) => argument.startsWith('--allowed-tls-issuer='))
    ?.slice('--allowed-tls-issuer='.length) || process.env.ALLOWED_TLS_ISSUER
const sensitiveHeader =
  /^(?:cookie|set-cookie|authorization|proxy-authorization)$/i
const sensitiveParameter =
  /^(?:token|code|password|secret|access_token|refresh_token|invite|session)$/i
const checkUrls = (text, file) => {
  for (const match of text.matchAll(/https?:\/\/[^\s"<>\\]+/g)) {
    let url
    try {
      url = new URL(match[0])
    } catch {
      continue
    }
    if (url.username || url.password)
      throw new Error(`URL credentials in ${file}`)
    for (const [key, value] of url.searchParams) {
      if (sensitiveParameter.test(key) && value) {
        throw new Error(`Sensitive URL parameter ${key} in ${file}`)
      }
    }
  }
}
// T-002-F604: a string shaped like an email address (local part, an @, a domain with at least one
// dot and an alphabetic last label) must be the reserved example.test of the generated test account.
const emailShape =
  /[A-Za-z0-9._%+-]+@([A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)*\.([A-Za-z]{2,}))\b/g
// Literal exceptions, never patterns: file names like icono@2x.png end in an asset extension.
const assetExtensions = new Set([
  'png',
  'jpg',
  'jpeg',
  'webp',
  'gif',
  'svg',
  'avif',
  'ico',
  'js',
  'mjs',
  'css',
  'map',
  'json',
  'woff',
  'woff2',
])
// The placeholder of the email field on the login and signup screens appears in every report.
const publicExamples = new Set(['nombre@empresa.com'])
const checkEmails = (text, file) => {
  for (const match of text.matchAll(emailShape)) {
    const [address, domain, tld] = match
    if (publicExamples.has(address)) continue
    if (domain.toLowerCase() === 'example.test') continue
    if (assetExtensions.has(tld.toLowerCase())) continue
    throw new Error(`Email address that is not from example.test in ${file}`)
  }
}
const isAllowedTlsIssuer = (path, value) =>
  allowedTlsIssuer !== undefined &&
  path.at(-1) === 'issuer' &&
  path.at(-2) === 'securityDetails' &&
  value === allowedTlsIssuer
const checkObject = (value, file, path = []) => {
  if (typeof value === 'string') {
    checkUrls(value, file)
    if (!isAllowedTlsIssuer(path, value)) checkEmails(value, file)
    if (
      /(?:^|[\r\n])(?:Cookie|Set-Cookie|Authorization|Proxy-Authorization)\s*:\s*\S/i.test(
        value,
      )
    ) {
      throw new Error(`Sensitive raw HTTP header in ${file}`)
    }
    return
  }
  if (!value || typeof value !== 'object') return
  // CDP can encode headers as either a dictionary or {name, value} pairs.
  if (sensitiveHeader.test(value.name ?? '') && value.value) {
    throw new Error(`Sensitive HTTP header in ${file}`)
  }
  for (const [key, entry] of Object.entries(value)) {
    if (sensitiveHeader.test(key) && entry && JSON.stringify(entry) !== '[]') {
      throw new Error(`Sensitive HTTP header ${key} in ${file}`)
    }
    checkObject(entry, file, [...path, key])
  }
}
let count = 0
const inspect = (path) => {
  const stat = lstatSync(path)
  if (stat.isSymbolicLink()) throw new Error(`Symlink in evidence: ${path}`)
  if (stat.isDirectory()) {
    for (const name of readdirSync(path)) inspect(join(path, name))
    return
  }
  if (!['.json', '.html', '.txt', '.log', '.png'].includes(extname(path))) {
    throw new Error(`Unexpected evidence file: ${path}`)
  }
  // A signed-in run's trace or protocol log would carry the session cookie in its request headers.
  if (/root-session.*\.(?:trace|devtoolslog)\.json$/.test(path)) {
    throw new Error(`Trace or protocol log of a signed-in run: ${path}`)
  }
  count++
  if (extname(path) === '.png') return
  const contents = readFileSync(path, 'utf8')
  if (/-----BEGIN (?:[A-Z ]*PRIVATE KEY|CERTIFICATE)-----/.test(contents)) {
    throw new Error(`Certificate or private key in ${path}`)
  }
  if (extname(path) === '.json') checkObject(JSON.parse(contents), path)
  else {
    checkUrls(contents, path)
    checkEmails(contents, path)
  }
  // The CLI help contains a fictitious Cookie example; it is documentation, not a request.
  if (!path.endsWith('lighthouse-help.txt') && extname(path) === '.log') {
    if (
      /\b(?:Cookie|Set-Cookie|Authorization|Proxy-Authorization)\s*:\s*\S/i.test(
        contents,
      )
    ) {
      throw new Error(`Sensitive HTTP header in ${path}`)
    }
  }
}
inspect(resolve(directory))
if (count === 0) throw new Error('No performance evidence to inspect')
process.stdout.write(
  `Safe to upload: ${count} evidence files; no credentials, session/link tokens, signed-in traces or non-example.test emails found.\n`,
)
