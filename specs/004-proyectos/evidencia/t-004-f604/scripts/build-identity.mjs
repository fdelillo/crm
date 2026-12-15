// T-004-F604: generated evidence is excluded identically when recording and verifying a build.
import { createHash } from 'node:crypto'
import { execFileSync } from 'node:child_process'

export function trackedDiffIdentity(cwd = process.cwd()) {
  return createHash('sha256')
    .update(
      execFileSync(
        'git',
        [
          'diff',
          'HEAD',
          '--binary',
          '--',
          '.',
          ':(exclude)specs/004-proyectos/evidencia/t-004-f604/datos',
        ],
        { cwd },
      ),
    )
    .digest('hex')
}
