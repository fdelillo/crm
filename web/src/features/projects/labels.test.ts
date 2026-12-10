import { describe, expect, it } from 'vitest'
import { buildLabels, buildRenamedLabels } from '@/test/fixtures'
import { terminologyFrom } from '@/lib/terminology'
import { customerPickerTexts, projectLabels, stageTypeLabels } from './labels'

const defaults = projectLabels(terminologyFrom(buildLabels()))
const renamed = projectLabels(terminologyFrom(buildRenamedLabels()))

// T-004-F101 (004/INV-F11, ADR-030): every noun and its gender come from the company's own names.
describe('project labels', () => {
  it('speaks of projects and customers by default', () => {
    expect(defaults).toMatchObject({
      plural: 'Proyectos',
      newLabel: 'Nuevo proyecto',
      created: 'Creaste el proyecto.',
      notFound: 'No encontramos este proyecto.',
      emptyList: 'Todavía no hay proyectos.',
      backToList: 'Volver a proyectos',
      archivedBadge: 'Archivado',
      customer: 'Cliente',
      chooseCustomer: 'Elegí un cliente.',
      customerArchived: 'Cliente archivado',
      customerRoleRetired: 'Rol de cliente retirado',
      searchHelp: 'Para buscar por cliente, usá el filtro de cliente.',
      statusOpen: 'Abiertos',
      archiveOnly: 'Solo archivados',
    })
  })

  it('follows the gender of the configured names (Obra, Comitente)', () => {
    expect(renamed).toMatchObject({
      plural: 'Obras',
      newLabel: 'Nueva obra',
      created: 'Creaste la obra.',
      notFound: 'No encontramos esta obra.',
      emptyList: 'Todavía no hay obras.',
      backToList: 'Volver a obras',
      archivedBadge: 'Archivada',
      customer: 'Comitente',
      chooseCustomer: 'Elegí un comitente.',
      customerRoleRetired: 'Rol de comitente retirado',
      searchHelp: 'Para buscar por comitente, usá el filtro de comitente.',
      statusOpen: 'Abiertas',
      archiveOnly: 'Solo archivadas',
      searchAlsoArchived: 'Buscar también en archivadas',
    })
  })

  it('names the stage types in words, never by color or stage name', () => {
    expect(stageTypeLabels).toEqual({
      open: 'Abierta',
      won: 'Cerrado · Ganado',
      lost: 'Cerrado · Perdido',
    })
  })
})

describe('customer picker texts', () => {
  it('speaks of the configured customer name', () => {
    expect(customerPickerTexts(renamed)).toMatchObject({
      label: 'Comitente',
      change: 'Cambiar comitente',
      empty: 'No encontramos comitentes.',
      refresh: 'Actualizar comitentes',
      addInAgenda: 'Cargar comitente en Agenda (otra pestaña)',
    })
  })

  // T-004-F202 (004/§14.4, ADR-030): the rule about correcting customer and currency, by name and gender.
  it('words the identity rule and the currency notice with the configured names', () => {
    expect(defaults.identityHelp).toBe(
      'Se pueden corregir antes de comprometer el trabajo. Desde el primer presupuesto enviado, el cliente queda fijo. Los importes y planes guardados pueden impedir ambas correcciones.',
    )
    expect(renamed.identityHelp).toBe(
      'Se pueden corregir antes de comprometer el trabajo. Desde la primera cotización enviada, el comitente queda fijo. Los importes y planes guardados pueden impedir ambas correcciones.',
    )
    expect(defaults.currencyChangeNotice).toContain('emití otro presupuesto')
    expect(renamed.currencyChangeNotice).toContain(
      'las cotizaciones enviadas anteriores',
    )
    expect(renamed.currencyChangeNotice).toContain('emití otra cotización')
  })
})
