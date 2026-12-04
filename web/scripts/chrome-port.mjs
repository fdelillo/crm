// T-002-F604: wait for a Chrome started with --remote-debugging-port=0 to write its port.
import { existsSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { setTimeout as sleep } from 'node:timers/promises'

/** Resolves with the port; rejects if the process cannot start or ends first (so the caller cleans up). */
export async function waitForDebuggingPort(child, profileDir, attempts = 100) {
  let failure
  child.once('error', (error) => (failure = error))
  const portFile = join(profileDir, 'DevToolsActivePort')
  for (let attempt = 0; !existsSync(portFile); attempt++) {
    if (failure) throw failure
    if (child.exitCode !== null || child.signalCode !== null)
      throw new Error('The signed-in Chrome ended before opening its port')
    if (attempt >= attempts)
      throw new Error('The signed-in Chrome did not start')
    await sleep(100)
  }
  return Number(readFileSync(portFile, 'utf8').split('\n')[0])
}
