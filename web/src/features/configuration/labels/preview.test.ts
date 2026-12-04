import { describe, expect, it } from 'vitest'
import { buildLabels, buildRenamedLabels } from '@/test/fixtures'
import { labelPreview } from './preview'

// T-002-F502 (002/ui.md §14.6, §9): the "Así se va a ver" line, with the grammar of terminologyFrom.
describe('labelPreview', () => {
  it('shows the template names for the default company', () => {
    const labels = buildLabels()
    expect(labelPreview('project', labels.project)).toBe(
      'Así se va a ver: «Nuevo proyecto», «Los proyectos cerrados».',
    )
    expect(labelPreview('customer', labels.customer)).toBe(
      'Así se va a ver: «Nuevo cliente», «Clientes con saldo».',
    )
    expect(labelPreview('quote', labels.quote)).toBe(
      'Así se va a ver: «Nuevo presupuesto», «Los presupuestos vencidos».',
    )
  })

  it('agrees with the feminine gender', () => {
    const labels = buildRenamedLabels()
    expect(labelPreview('project', labels.project)).toBe(
      'Así se va a ver: «Nueva obra», «Las obras cerradas».',
    )
    expect(labelPreview('quote', labels.quote)).toBe(
      'Así se va a ver: «Nueva cotización», «Las cotizaciones vencidas».',
    )
  })

  it('keeps acronyms as written and writes the plural of the customer as typed', () => {
    expect(
      labelPreview('project', {
        singular: 'OT',
        plural: 'OTs',
        gender: 'feminine',
      }),
    ).toBe('Así se va a ver: «Nueva OT», «Las OTs cerradas».')
    expect(
      labelPreview('customer', {
        singular: 'Comitente',
        plural: 'Comitentes',
        gender: 'masculine',
      }),
    ).toBe('Así se va a ver: «Nuevo comitente», «Comitentes con saldo».')
  })

  it('ignores the spaces around what was typed', () => {
    expect(
      labelPreview('project', {
        singular: ' Obra ',
        plural: ' Obras ',
        gender: 'feminine',
      }),
    ).toBe('Así se va a ver: «Nueva obra», «Las obras cerradas».')
  })
})
