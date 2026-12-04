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

/**
 * Resolves true at once if `child` already ended (by exit or by a signal), true when it emits "exit"
 * within `timeoutMs`, and false when the time runs out.
 */
export function waitForExit(child, timeoutMs = 10000) {
  if (hasEnded(child)) return Promise.resolve(true)
  return new Promise((done) => {
    const timer = setTimeout(() => done(false), timeoutMs)
    child.once('exit', () => {
      clearTimeout(timer)
      done(true)
    })
  })
}

/**
 * Kills `child` if it is alive: SIGTERM, then SIGKILL after `terminateMs`, then a short wait of
 * `killMs`. Throws if it is still alive after SIGKILL, so the cleanup reports it. A process that
 * never started has no pid.
 */
export async function terminateChild(
  child,
  { terminateMs = 10000, killMs = 2000 } = {},
) {
  if (!child?.pid || hasEnded(child)) return
  const terminated = waitForExit(child, terminateMs)
  child.kill('SIGTERM')
  if (await terminated) return
  const killed = waitForExit(child, killMs)
  child.kill('SIGKILL')
  if (!(await killed))
    throw new Error(`Process did not exit after SIGKILL (pid ${child.pid})`)
}
