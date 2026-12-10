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

// T-004-F301 review (004/ui.md §3.1, INV-F11): every text with a marker, by default and with Obra (f.),
// Comitente (m.) and Cotización (f.); no fixed synonym of an entity ever shows.
describe('texts with the markers of the terminology', () => {
  it.each([
    ['name label', 'nameLabel', 'Nombre del proyecto', 'Nombre de la obra'],
    [
      'name required',
      'nameRequired',
      'Escribí el nombre del proyecto.',
      'Escribí el nombre de la obra.',
    ],
    [
      'refused note',
      'noteConflict',
      'Revisá el estado del proyecto antes de volver a intentar.',
      'Revisá el estado de la obra antes de volver a intentar.',
    ],
    [
      'empty column',
      'emptyColumn',
      'No hay proyectos en esta etapa.',
      'No hay obras en esta etapa.',
    ],
    [
      'reopening',
      'reopenNotice',
      'Vuelve a quedar abierto.',
      'Vuelve a quedar abierta.',
    ],
    ['origin', 'originOngoing', 'Cargado en curso', 'Cargada en curso'],
    [
      'sent quotes',
      'sentQuotesInvalidated',
      'Los presupuestos enviados anteriores ya no se pueden aprobar y sus enlaces se revocaron. Emití uno nuevo con sus propias fechas.',
      'Las cotizaciones enviadas anteriores ya no se pueden aprobar y sus enlaces se revocaron. Emití una nueva con sus propias fechas.',
    ],
  ] as const)(
    'words the %s by name and gender',
    (_what, key, byDefault, byName) => {
      expect(defaults[key]).toBe(byDefault)
      expect(renamed[key]).toBe(byName)
    },
  )

  it('says the creation of a project in its gender', () => {
    expect(defaults.createdIn('Presupuesto')).toBe('Creado en Presupuesto')
    expect(renamed.createdIn('Presupuesto')).toBe('Creada en Presupuesto')
  })

  it('keeps the gender of "rol" in the retired role, whatever the customer name', () => {
    const feminine = projectLabels(
      terminologyFrom(
        buildLabels({
          customer: {
            singular: 'Clienta',
            plural: 'Clientas',
            gender: 'feminine',
          },
        }),
      ),
    )
    expect(feminine.customerRoleRetired).toBe('Rol de clienta retirado')
    expect(feminine.customerArchived).toBe('Clienta archivada')
  })

  it('names no synonym of an entity in any text', () => {
    for (const labels of [defaults, renamed]) {
      for (const [key, value] of Object.entries(labels)) {
        if (typeof value !== 'string') continue
        expect(value, key).not.toMatch(/trabajo/iu)
      }
    }
    expect(defaults.identityHelp).not.toMatch(/comitente|cotizaci|obra/iu)
    expect(defaults.currencyChangeNotice).not.toMatch(
      /comitente|cotizaci|obra/iu,
    )
    expect(renamed.currencyChangeNotice).not.toMatch(
      /presupuesto|cliente|proyecto/iu,
    )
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
      'Se pueden corregir antes de comprometer el proyecto. Desde el primer presupuesto enviado, el cliente queda fijo. Los importes y planes guardados pueden impedir ambas correcciones.',
    )
    expect(renamed.identityHelp).toBe(
      'Se pueden corregir antes de comprometer la obra. Desde la primera cotización enviada, el comitente queda fijo. Los importes y planes guardados pueden impedir ambas correcciones.',
    )
    expect(defaults.currencyChangeNotice).toContain('emití otro presupuesto')
    expect(renamed.currencyChangeNotice).toContain(
      'las cotizaciones enviadas anteriores',
    )
    expect(renamed.currencyChangeNotice).toContain('emití otra cotización')
    expect(defaults.currencyChangeNotice).toContain('no los rehabilita')
    expect(renamed.currencyChangeNotice).toContain('no las rehabilita')
  })
})
