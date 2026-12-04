// @vitest-environment node
// T-002-F604: the TLS issuer the validator may ignore is read from the certificate of the local
// server, in the form Chrome shows it in securityDetails.issuer: the CN of the issuer.
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { afterEach, describe, expect, it } from 'vitest'
import { issuerOfCertificate } from './tls-issuer.mjs'

// A throwaway self-signed certificate (no key kept), made only for this test.
const certificate = `-----BEGIN CERTIFICATE-----
MIID8TCCAtmgAwIBAgIUae+5xdzjzrwCJNoZRdQSrf+cYcswDQYJKoZIhvcNAQEL
BQAwgYcxHjAcBgNVBAoMFW1rY2VydCBkZXZlbG9wbWVudCBDQTEuMCwGA1UECwwl
cnVubmVyQHJ1bm5lcnZtLmV4YW1wbGUgKFRlc3QgUnVubmVyKTE1MDMGA1UEAwws
bWtjZXJ0IHJ1bm5lckBydW5uZXJ2bS5leGFtcGxlIChUZXN0IFJ1bm5lcikwHhcN
MjYxMjA0MTQwOTQ0WhcNMzYxMjAxMTQwOTQ0WjCBhzEeMBwGA1UECgwVbWtjZXJ0
IGRldmVsb3BtZW50IENBMS4wLAYDVQQLDCVydW5uZXJAcnVubmVydm0uZXhhbXBs
ZSAoVGVzdCBSdW5uZXIpMTUwMwYDVQQDDCxta2NlcnQgcnVubmVyQHJ1bm5lcnZt
LmV4YW1wbGUgKFRlc3QgUnVubmVyKTCCASIwDQYJKoZIhvcNAQEBBQADggEPADCC
AQoCggEBAIf4sCyjIBQs6fQ/8voSIithFG6fwf1jEtsZadbglBTv1a44x9lk6LNO
mKMi9Av5RmLMMU6bMRRcV2nJDPC+lyJ17z7JdzopbfWIoswvcQPsXV9LevfCZpGC
yOLxvu04AcSLUxxtdWFdyAee+tTp5yj/6VCTpGSwh7izrBcRKPkPfKvmouup5rTO
UTybB22gFp4mLIgyVCEkhxUe6TjJpWjd3Ae4J6nnONYRSQqvVHfLP9/poXOrPSrt
tHxdAbJHP2GIzqWuJf/0KTvs/f1Hugdy/DJF0D1NQpYci9QTkwm9g7LHbI4rZFe+
iqlrZSEiO8dpoqfJ3Uj8nL7AMUhkpokCAwEAAaNTMFEwHQYDVR0OBBYEFEvAOm7h
xJTEC2ciCTig7CYuGVPbMB8GA1UdIwQYMBaAFEvAOm7hxJTEC2ciCTig7CYuGVPb
MA8GA1UdEwEB/wQFMAMBAf8wDQYJKoZIhvcNAQELBQADggEBADSEUQxvYqoznAw6
w7Gk2bjw04QPG8PvOoN2BdMzi2Get49kc05ecEvW8Y+qAdJBh5VRxnwWb1OEvxK5
IIalTC8o5HYU6RQi6gycOP16uRgpGV3FSEkiz3JQcL7Fm7nubnUcTRModvyxsvUO
VwApRK2uXQbu24eMo6pKr1ZJoFPqMW6ZNBSzJh0kDdHhiroBcwW8sWy9eyVkYSxD
AX0MFfQttkBaZXWyaijbcOs+YZdKruI3tABq8dWtNO+EnafBq6t3A6GVNl1MR+j8
kIhzq1773GXazmjGZBV0Mgfzm43+LSk1KebDjx+cUM4BCdsNggMZIPyfjgDPKM/6
6GgMzmU=
-----END CERTIFICATE-----
`
const folders = []
afterEach(() => {
  for (const folder of folders.splice(0)) {
    rmSync(folder, { recursive: true, force: true })
  }
})

describe('issuerOfCertificate', () => {
  it('returns the common name of the issuer, as Chrome shows it', () => {
    const folder = mkdtempSync(join(tmpdir(), 'tls-issuer-'))
    folders.push(folder)
    const file = join(folder, 'localhost.pem')
    writeFileSync(file, certificate)
    expect(issuerOfCertificate(file)).toBe(
      'mkcert runner@runnervm.example (Test Runner)',
    )
  })

  it('fails when the file is not a certificate', () => {
    const folder = mkdtempSync(join(tmpdir(), 'tls-issuer-'))
    folders.push(folder)
    const file = join(folder, 'nothing.pem')
    writeFileSync(file, 'not a certificate')
    expect(() => issuerOfCertificate(file)).toThrow()
  })
})
