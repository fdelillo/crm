// @vitest-environment node
// T-002-F604: starting the signed-in Chrome fails, instead of hanging, when the process cannot start
// or ends before it opens its debugging port.
import { spawn } from 'node:child_process'
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { afterEach, describe, expect, it } from 'vitest'
import { waitForDebuggingPort } from './chrome-port.mjs'

const folders = []
const profile = () => {
  const folder = mkdtempSync(join(tmpdir(), 'chrome-port-'))
  folders.push(folder)
  return folder
}
afterEach(() => {
  for (const folder of folders.splice(0)) {
    rmSync(folder, { recursive: true, force: true })
  }
})

describe('waitForDebuggingPort', () => {
  it('rejects with the spawn error when the executable does not exist', async () => {
    const child = spawn(join(tmpdir(), 'no-such-chrome'), [], {
      stdio: 'ignore',
    })
    await expect(waitForDebuggingPort(child, profile())).rejects.toThrow(
      /ENOENT/,
    )
  })

  it('rejects when the process ends before writing the port', async () => {
    const child = spawn(process.execPath, ['-e', ''], { stdio: 'ignore' })
    await expect(waitForDebuggingPort(child, profile())).rejects.toThrow(
      /ended before/,
    )
  })

  it('returns the port once the file exists', async () => {
    const folder = profile()
    const child = spawn(
      process.execPath,
      ['-e', 'setTimeout(() => {}, 3000)'],
      {
        stdio: 'ignore',
      },
    )
    try {
      setTimeout(
        () =>
          writeFileSync(join(folder, 'DevToolsActivePort'), '9333\n/devtools'),
        150,
      )
      await expect(waitForDebuggingPort(child, folder)).resolves.toBe(9333)
    } finally {
      child.kill()
    }
  })
})
