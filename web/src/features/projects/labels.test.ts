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
      'refused file',
      'attachmentConflict',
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

// T-004-F301 review 2 (004/ui.md §3.1, INV-F11): every text of ProjectLabels with its three forms, and a guard
// that a new text cannot be added without its expected words. The third naming has a feminine customer, so
// the agreement of "archivado/archivada", "fijo/fija" and "el/la" is exercised, and the fixed "rol retirado" is not.
describe('every text of the labels, in three namings', () => {
  const feminineCustomer = projectLabels(
    terminologyFrom(
      buildLabels({
        project: { singular: 'Obra', plural: 'Obras', gender: 'feminine' },
        customer: {
          singular: 'Clienta',
          plural: 'Clientas',
          gender: 'feminine',
        },
        quote: {
          singular: 'Cotización',
          plural: 'Cotizaciones',
          gender: 'feminine',
        },
      }),
    ),
  )
  const identity = (project: string, quote: string, customer: string) =>
    `Se pueden corregir antes de comprometer ${project}. Desde ${quote} enviad${quote.startsWith('el') ? 'o' : 'a'}, ${customer} queda ${customer.startsWith('el') ? 'fijo' : 'fija'}. Los importes y planes guardados pueden impedir ambas correcciones.`
  const currency = (quotes: string, those: string, other: string) =>
    `No convierte precios ni movimientos. Los borradores deben revisarse; ${quotes} anteriores dejan de poder aprobarse y sus enlaces se revocan. Volver a la moneda anterior no ${those} rehabilita. Si necesitás cotizar de nuevo, emití ${other} con fechas nuevas.`
  const notesHelp = (project: string) =>
    `La ven quienes trabajan en ${project}. Una vez guardada se corrige agregando otra nota.`
  const waiting = (project: string) =>
    `Hay otro cambio de ${project} en curso. Esperá a que termine.`
  const expected: Array<[string, typeof defaults, Record<string, string>]> = [
    [
      'default',
      defaults,
      {
        singular: 'Proyecto',
        plural: 'Proyectos',
        lowerSingular: 'proyecto',
        lowerPlural: 'proyectos',
        newLabel: 'Nuevo proyecto',
        created: 'Creaste el proyecto.',
        notFound: 'No encontramos este proyecto.',
        emptyList: 'Todavía no hay proyectos.',
        backToList: 'Volver a proyectos',
        archivedBadge: 'Archivado',
        customer: 'Cliente',
        customerLower: 'cliente',
        customerPlural: 'Clientes',
        chooseCustomer: 'Elegí un cliente.',
        customerArchived: 'Cliente archivado',
        customerRoleRetired: 'Rol de cliente retirado',
        searchHelp: 'Para buscar por cliente, usá el filtro de cliente.',
        statusAll: 'Todos',
        statusOpen: 'Abiertos',
        statusClosed: 'Cerrados',
        archiveExclude: 'Sin archivados',
        archiveInclude: 'Incluir archivados',
        archiveOnly: 'Solo archivados',
        searchAlsoArchived: 'Buscar también en archivados',
        sentQuotesInvalidated:
          'Los presupuestos enviados anteriores ya no se pueden aprobar y sus enlaces se revocaron. Emití uno nuevo con sus propias fechas.',
        identityHelp: identity(
          'el proyecto',
          'el primer presupuesto',
          'el cliente',
        ),
        customerThe: 'el',
        writeInProgress: waiting('este proyecto'),
        customerArchivedWord: 'esté archivado',
        currencyChangeNotice: currency(
          'los presupuestos enviados',
          'los',
          'otro presupuesto',
        ),
        notesHelp: notesHelp('este proyecto'),
        nameLabel: 'Nombre del proyecto',
        nameRequired: 'Escribí el nombre del proyecto.',
        noteConflict:
          'Revisá el estado del proyecto antes de volver a intentar.',
        attachmentConflict:
          'Revisá el estado del proyecto antes de volver a intentar.',
        archiveConflict: 'Revisá el estado del proyecto y de su cliente.',
        archiveTitle: '¿Archivar este proyecto?',
        archiveDescription:
          'Deja de aparecer en las listas habituales. Conserva su etapa, notas, archivos y operaciones. No cancela presupuestos ni deuda.',
        archivedNotice:
          'Archivado: solo consulta. Para agregar o editar, restauralo.',
        restoreNeedsCustomer:
          'Cliente archivado: para restaurar este proyecto, primero restauralo en Agenda.',
        restoreNeedsCustomerRole:
          'Rol de cliente retirado: para restaurar este proyecto, primero agregá ese rol en Agenda.',
        archivedToast: 'Archivaste el proyecto.',
        restoredToast: 'Restauraste el proyecto.',
        emptyColumn: 'No hay proyectos en esta etapa.',
        reopenNotice: 'Vuelve a quedar abierto.',
        originOngoing: 'Cargado en curso',
      },
    ],
    [
      'Obra, Comitente, Cotización',
      renamed,
      {
        singular: 'Obra',
        plural: 'Obras',
        lowerSingular: 'obra',
        lowerPlural: 'obras',
        newLabel: 'Nueva obra',
        created: 'Creaste la obra.',
        notFound: 'No encontramos esta obra.',
        emptyList: 'Todavía no hay obras.',
        backToList: 'Volver a obras',
        archivedBadge: 'Archivada',
        customer: 'Comitente',
        customerLower: 'comitente',
        customerPlural: 'Comitentes',
        chooseCustomer: 'Elegí un comitente.',
        customerArchived: 'Comitente archivado',
        customerRoleRetired: 'Rol de comitente retirado',
        searchHelp: 'Para buscar por comitente, usá el filtro de comitente.',
        statusAll: 'Todas',
        statusOpen: 'Abiertas',
        statusClosed: 'Cerradas',
        archiveExclude: 'Sin archivadas',
        archiveInclude: 'Incluir archivadas',
        archiveOnly: 'Solo archivadas',
        searchAlsoArchived: 'Buscar también en archivadas',
        sentQuotesInvalidated:
          'Las cotizaciones enviadas anteriores ya no se pueden aprobar y sus enlaces se revocaron. Emití una nueva con sus propias fechas.',
        identityHelp: identity(
          'la obra',
          'la primera cotización',
          'el comitente',
        ),
        customerThe: 'el',
        writeInProgress: waiting('esta obra'),
        customerArchivedWord: 'esté archivado',
        currencyChangeNotice: currency(
          'las cotizaciones enviadas',
          'las',
          'otra cotización',
        ),
        notesHelp: notesHelp('esta obra'),
        nameLabel: 'Nombre de la obra',
        nameRequired: 'Escribí el nombre de la obra.',
        noteConflict: 'Revisá el estado de la obra antes de volver a intentar.',
        attachmentConflict:
          'Revisá el estado de la obra antes de volver a intentar.',
        archiveConflict: 'Revisá el estado de la obra y de su comitente.',
        archiveTitle: '¿Archivar esta obra?',
        archiveDescription:
          'Deja de aparecer en las listas habituales. Conserva su etapa, notas, archivos y operaciones. No cancela cotizaciones ni deuda.',
        archivedNotice:
          'Archivada: solo consulta. Para agregar o editar, restaurala.',
        restoreNeedsCustomer:
          'Comitente archivado: para restaurar esta obra, primero restauralo en Agenda.',
        restoreNeedsCustomerRole:
          'Rol de comitente retirado: para restaurar esta obra, primero agregá ese rol en Agenda.',
        archivedToast: 'Archivaste la obra.',
        restoredToast: 'Restauraste la obra.',
        emptyColumn: 'No hay obras en esta etapa.',
        reopenNotice: 'Vuelve a quedar abierta.',
        originOngoing: 'Cargada en curso',
      },
    ],
    [
      'Obra, Clienta, Cotización',
      feminineCustomer,
      {
        singular: 'Obra',
        plural: 'Obras',
        lowerSingular: 'obra',
        lowerPlural: 'obras',
        newLabel: 'Nueva obra',
        created: 'Creaste la obra.',
        notFound: 'No encontramos esta obra.',
        emptyList: 'Todavía no hay obras.',
        backToList: 'Volver a obras',
        archivedBadge: 'Archivada',
        customer: 'Clienta',
        customerLower: 'clienta',
        customerPlural: 'Clientas',
        chooseCustomer: 'Elegí una clienta.',
        customerArchived: 'Clienta archivada',
        customerRoleRetired: 'Rol de clienta retirado',
        searchHelp: 'Para buscar por clienta, usá el filtro de clienta.',
        statusAll: 'Todas',
        statusOpen: 'Abiertas',
        statusClosed: 'Cerradas',
        archiveExclude: 'Sin archivadas',
        archiveInclude: 'Incluir archivadas',
        archiveOnly: 'Solo archivadas',
        searchAlsoArchived: 'Buscar también en archivadas',
        sentQuotesInvalidated:
          'Las cotizaciones enviadas anteriores ya no se pueden aprobar y sus enlaces se revocaron. Emití una nueva con sus propias fechas.',
        identityHelp: identity(
          'la obra',
          'la primera cotización',
          'la clienta',
        ),
        customerThe: 'la',
        writeInProgress: waiting('esta obra'),
        customerArchivedWord: 'esté archivada',
        currencyChangeNotice: currency(
          'las cotizaciones enviadas',
          'las',
          'otra cotización',
        ),
        notesHelp: notesHelp('esta obra'),
        nameLabel: 'Nombre de la obra',
        nameRequired: 'Escribí el nombre de la obra.',
        noteConflict: 'Revisá el estado de la obra antes de volver a intentar.',
        attachmentConflict:
          'Revisá el estado de la obra antes de volver a intentar.',
        archiveConflict: 'Revisá el estado de la obra y de su clienta.',
        archiveTitle: '¿Archivar esta obra?',
        archiveDescription:
          'Deja de aparecer en las listas habituales. Conserva su etapa, notas, archivos y operaciones. No cancela cotizaciones ni deuda.',
        archivedNotice:
          'Archivada: solo consulta. Para agregar o editar, restaurala.',
        restoreNeedsCustomer:
          'Clienta archivada: para restaurar esta obra, primero restaurala en Agenda.',
        restoreNeedsCustomerRole:
          'Rol de clienta retirado: para restaurar esta obra, primero agregá ese rol en Agenda.',
        archivedToast: 'Archivaste la obra.',
        restoredToast: 'Restauraste la obra.',
        emptyColumn: 'No hay obras en esta etapa.',
        reopenNotice: 'Vuelve a quedar abierta.',
        originOngoing: 'Cargada en curso',
      },
    ],
  ]

  it.each(expected)('words each text for %s', (_name, labels, words) => {
    const texts = Object.fromEntries(
      Object.entries(labels).filter(([, value]) => typeof value === 'string'),
    )
    expect(texts).toEqual(words)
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
