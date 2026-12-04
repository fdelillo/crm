// T-002-F604: the issuer of the local server's certificate, as Chrome shows it in
// securityDetails.issuer (the common name of the issuer, e.g. "mkcert user@host (name)").
// Usage: node tls-issuer.mjs CERTIFICATE.pem   (prints it)
import { readFileSync } from 'node:fs'
import { X509Certificate } from 'node:crypto'
import { fileURLToPath } from 'node:url'

export function issuerOfCertificate(file) {
  const { issuer } = new X509Certificate(readFileSync(file))
  // X509Certificate.issuer is one "KEY=value" per line.
  const common = issuer.split('\n').find((line) => line.startsWith('CN='))
  if (!common) throw new Error(`The certificate ${file} has no issuer CN`)
  return common.slice(3)
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const [file] = process.argv.slice(2)
  if (!file) throw new Error('Usage: tls-issuer.mjs CERTIFICATE.pem')
  process.stdout.write(issuerOfCertificate(file) + '\n')
}
