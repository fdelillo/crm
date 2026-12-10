import type { StageType } from '@/api/types'

// T-004-F101 (004/INV-F11): stage types are fixed words, never the configurable names.
export const stageTypeLabels: Record<StageType, string> = {
  open: 'Abierta',
  won: 'Cerrado · Ganado',
  lost: 'Cerrado · Perdido',
}
