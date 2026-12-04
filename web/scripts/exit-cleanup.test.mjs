// @vitest-environment node
// T-002-F604: the cleanup of the signed-in Chrome and its profile runs once, whatever fails and
// whatever ends the process.
import { spawn } from 'node:child_process'
import { EventEmitter } from 'node:events'
import { existsSync, mkdtempSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'
import { setTimeout as sleep } from 'node:timers/promises'
import { fileURLToPath } from 'node:url'
import { afterEach, describe, expect, it } from 'vitest'
import {
  createCleanup,
  exitOnSignals,
  terminateChild,
} from './exit-cleanup.mjs'

const here = dirname(fileURLToPath(import.meta.url))
const folders = []
afterEach(() => {
  for (const folder of folders.splice(0)) {
    rmSync(folder, { recursive: true, force: true })
  }
})

describe('createCleanup', () => {
  it('runs every step once, in order, however many times it is called', async () => {
    const calls = []
    const cleanup = createCleanup([
      () => calls.push('chrome'),
      async () => calls.push('profile'),
    ])
    await Promise.all([cleanup(), cleanup()])
    await cleanup()
    expect(calls).toEqual(['chrome', 'profile'])
  })

  it('runs the later steps when an earlier one fails, and then reports the failure', async () => {
    const calls = []
    const cleanup = createCleanup([
      () => {
        throw new Error('chrome did not exit')
      },
      () => calls.push('profile'),
    ])
    await expect(cleanup()).rejects.toThrow('chrome did not exit')
    expect(calls).toEqual(['profile'])
    // Idempotent also after a failure: the second call does not run the steps again.
    await expect(cleanup()).rejects.toThrow('chrome did not exit')
    expect(calls).toEqual(['profile'])
  })
})

describe('exitOnSignals', () => {
  it.each([
    ['SIGINT', 130],
    ['SIGTERM', 143],
  ])(
    'cleans up and exits with 128 + the signal on %s',
    async (signal, code) => {
      const handlers = new Map()
      const exits = []
      const calls = []
      exitOnSignals(createCleanup([() => calls.push('cleanup')]), {
        once: (name, handler) => handlers.set(name, handler),
        exit: (status) => exits.push(status),
      })
      await handlers.get(signal)()
      expect(calls).toEqual(['cleanup'])
      expect(exits).toEqual([code])
    },
  )

  it('removes a real directory when a real process gets SIGTERM', async () => {
    const directory = mkdtempSync(join(tmpdir(), 'exit-cleanup-'))
    folders.push(directory)
    const child = spawn(
      process.execPath,
      [
        '--input-type=module',
        '-e',
        `import { rmSync } from 'node:fs'
         import { createCleanup, exitOnSignals } from ${JSON.stringify(join(here, 'exit-cleanup.mjs'))}
         exitOnSignals(createCleanup([() => rmSync(${JSON.stringify(directory)}, { recursive: true })]))
         console.log('ready')
         setInterval(() => {}, 1000)`,
      ],
      { stdio: ['ignore', 'pipe', 'inherit'] },
    )
    await new Promise((ready) => child.stdout.once('data', ready))
    const exited = new Promise((done) =>
      child.once('exit', (status) => done(status)),
    )
    child.kill('SIGTERM')
    expect(await exited).toBe(143)
    await sleep(50)
    expect(existsSync(directory)).toBe(false)
  })
})

describe('terminateChild', () => {
  const sleeper = () =>
    spawn(process.execPath, ['-e', 'setTimeout(() => {}, 60000)'], {
      stdio: 'ignore',
    })

  it('kills a running process and waits for it', async () => {
    const child = sleeper()
    await terminateChild(child)
    expect(child.signalCode).toBe('SIGTERM')
  })

  it('returns at once for a process that already ended by a signal, and the profile is removed', async () => {
    const directory = mkdtempSync(join(tmpdir(), 'exit-cleanup-'))
    folders.push(directory)
    const child = sleeper()
    const ended = new Promise((done) => child.once('exit', done))
    child.kill('SIGKILL')
    await ended
    // exitCode stays null and signalCode is set: the "exit" event is already gone.
    expect(child.exitCode).toBeNull()
    expect(child.signalCode).toBe('SIGKILL')
    const cleanup = createCleanup([
      () => terminateChild(child),
      () => rmSync(directory, { recursive: true }),
    ])
    await cleanup()
    expect(existsSync(directory)).toBe(false)
  }, 3000)

  it('returns at once for a process that could not start', async () => {
    const child = spawn(join(tmpdir(), 'no-such-chrome'), [], {
      stdio: 'ignore',
    })
    child.once('error', () => {})
    await terminateChild(child)
  }, 3000)

  it('escalates to SIGKILL when the process ignores SIGTERM', async () => {
    const child = spawn(
      process.execPath,
      [
        '-e',
        "process.on('SIGTERM', () => {}); console.log('ready'); setInterval(() => {}, 1000)",
      ],
      { stdio: ['ignore', 'pipe', 'ignore'] },
    )
    await new Promise((ready) => child.stdout.once('data', ready))
    const started = Date.now()
    await terminateChild(child, { terminateMs: 200, killMs: 2000 })
    expect(Date.now() - started).toBeLessThan(1500)
    expect(child.signalCode).toBe('SIGKILL')
    expect(() => process.kill(child.pid, 0)).toThrow(/ESRCH/)
  }, 5000)

  it('throws, and the cleanup reports it and still removes the profile, when the process survives SIGKILL', async () => {
    const directory = mkdtempSync(join(tmpdir(), 'exit-cleanup-'))
    folders.push(directory)
    const signals = []
    // A fake child that never emits "exit": kill() has no effect.
    const stuck = Object.assign(new EventEmitter(), {
      pid: 1,
      exitCode: null,
      signalCode: null,
      kill: (signal) => signals.push(signal),
    })
    const cleanup = createCleanup([
      () => terminateChild(stuck, { terminateMs: 50, killMs: 50 }),
      () => rmSync(directory, { recursive: true }),
    ])
    await expect(cleanup()).rejects.toThrow(/did not exit after SIGKILL/)
    expect(signals).toEqual(['SIGTERM', 'SIGKILL'])
    expect(existsSync(directory)).toBe(false)
  }, 3000)
})
