// T-002-F604: idempotent cleanup for the signed-in Chrome and its profile (they hold a session cookie).

/**
 * Runs `steps` once, in order, no matter how many times the returned function is called. A step that
 * fails does not stop the next ones; the first failure is reported at the end, on every call.
 */
export function createCleanup(steps) {
  let running
  return () => {
    running ??= (async () => {
      let failure
      for (const step of steps) {
        try {
          await step()
        } catch (error) {
          failure ??= error
        }
      }
      if (failure) throw failure
    })()
    return running
  }
}

const exitCodes = { SIGINT: 130, SIGTERM: 143 }

/** On SIGINT or SIGTERM: clean up, then exit with 128 + the signal number. */
export function exitOnSignals(cleanup, target = process) {
  for (const [signal, code] of Object.entries(exitCodes)) {
    target.once(signal, async () => {
      try {
        await cleanup()
      } catch (error) {
        process.stderr.write(`Cleanup failed: ${error?.message ?? error}\n`)
      }
      target.exit(code)
    })
  }
}

const hasEnded = (child) => child.exitCode !== null || child.signalCode !== null

/** Resolves at once if `child` already ended (by exit or by a signal); else waits for "exit", up to `timeoutMs`. */
export function waitForExit(child, timeoutMs = 10000) {
  if (hasEnded(child)) return Promise.resolve()
  return new Promise((done) => {
    const timer = setTimeout(done, timeoutMs)
    child.once('exit', () => {
      clearTimeout(timer)
      done()
    })
  })
}

/** Kills `child` if it is alive and waits for it to be gone. A process that never started has no pid. */
export async function terminateChild(child) {
  if (!child?.pid || hasEnded(child)) return
  const exited = waitForExit(child)
  child.kill()
  await exited
}
