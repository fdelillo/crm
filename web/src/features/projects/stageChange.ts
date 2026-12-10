import type { Project, SignedMoney, Stage, StageType } from '@/api/types'
import { formatMoney } from '@/lib/money'
import { stageTypeLabels } from './labels'

// T-004-F203 (004/BR-F9, BR-F10, P-F4 A): what the person is told before a stage is saved. Pure text
// rules: the server decides every move and closing never changes the debt.
export type BalanceKnowledge =
  | { status: 'loading' }
  | { status: 'unknown' }
  | { status: 'known'; balance: SignedMoney }

const unverifiable =
  'Todavía no podemos verificar el saldo. Cerrar no cancela lo que quede pendiente.'

export interface ClosingNotice {
  title: string
  description?: string
}

export function closingNotice(
  target: StageType,
  knowledge: BalanceKnowledge,
): ClosingNotice | null {
  if (target === 'open') return null
  const lostNote =
    target === 'lost'
      ? { description: 'Pasar a perdido no anula la deuda ni los cobros.' }
      : {}
  if (knowledge.status === 'loading')
    return { title: 'Verificando el saldo…', ...lostNote }
  if (knowledge.status === 'unknown')
    return { title: unverifiable, ...lostNote }
  const { amount_cents, currency } = knowledge.balance
  const magnitude = formatMoney(Math.abs(amount_cents), currency)
  const title =
    amount_cents > 0
      ? `Cerrar no cancela el saldo pendiente de ${magnitude}.`
      : amount_cents < 0
        ? `Hay saldo a favor de ${magnitude}; el cierre no lo modifica.`
        : 'Cerrar no modifica los cobros ni la deuda.'
  return { title, ...lostNote }
}

/** Reopening needs an active customer: with an inactive one it is not offered, and nothing restores it. */
export function reopeningBlockedBy(
  project: Project,
  target: StageType,
): 'archived' | 'role' | null {
  if (!project.closed || target !== 'open') return null
  if (project.customer.archived) return 'archived'
  if (!project.customer.role_active) return 'role'
  return null
}

export function stageOptionLabel(stage: Stage, current: boolean): string {
  return `${stage.name} · ${stageTypeLabels[stage.type]}${current ? ' (actual)' : ''}`
}
