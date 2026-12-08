import { describe, expect, it } from 'vitest'
import type { Labels } from '@/api/types'
import { DEFAULT_LABELS, terminologyFrom } from '@/lib/terminology'
import {
  describeMatch,
  matchFieldLabels,
  partyKindLabels,
  partyRoleLabels,
  payPeriodLabels,
} from './labels'

// T-003-F101 (003/§12.2): UI labels exhaustively map contract enums.
describe('partyRoleLabels', () => {
  it('uses configured customer terminology and fixed labels for other roles', () => {
    expect(partyRoleLabels(terminologyFrom(DEFAULT_LABELS))).toEqual({
      customer: {
        singular: 'Cliente',
        plural: 'Clientes',
        lower: 'cliente',
      },
      supplier: {
        singular: 'Proveedor',
        plural: 'Proveedores',
        lower: 'proveedor',
      },
      employee: {
        singular: 'Empleado',
        plural: 'Empleados',
        lower: 'empleado',
      },
      partner: { singular: 'Socio', plural: 'Socios', lower: 'socio' },
    })
  })

  it('uses the configured customer term in lower and title case', () => {
    const configuredLabels: Labels = {
      ...DEFAULT_LABELS,
      customer: {
        singular: 'Comitente',
        plural: 'Comitentes',
        gender: 'masculine',
      },
    }
    const labels = partyRoleLabels(terminologyFrom(configuredLabels))
    expect(labels.customer).toEqual({
      singular: 'Comitente',
      plural: 'Comitentes',
      lower: 'comitente',
    })
    expect(labels.supplier).toEqual({
      singular: 'Proveedor',
      plural: 'Proveedores',
      lower: 'proveedor',
    })
  })
})

describe('party labels', () => {
  it('maps kind, period and match enums', () => {
    expect(partyKindLabels).toEqual({ person: 'Persona', company: 'Empresa' })
    expect(payPeriodLabels.hour).toEqual({
      option: 'Por hora',
      per: 'por hora',
    })
    expect(matchFieldLabels).toEqual({
      phone: 'teléfono',
      email: 'email',
      tax_id: 'documento',
    })
  })

  it('describes the matched fields in the contract order', () => {
    expect(describeMatch(['phone'])).toBe('Mismo teléfono')
    expect(describeMatch(['phone', 'email'])).toBe(
      'Mismo teléfono y mismo email',
    )
    expect(describeMatch(['phone', 'email', 'tax_id'])).toBe(
      'Mismo teléfono, mismo email y mismo documento',
    )
  })
})
