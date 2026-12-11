import type { CustomerPickerTexts } from '@/components/CustomerPicker'
import { byGender, type Terminology } from '@/lib/terminology'

export { stageTypeLabels } from '@/lib/stageTypeLabels'

// T-004-F203 (004/ui.md C-21): textos de los warnings que la ficha muestra tras un cambio de etapa
// confirmado, aprobados por el usuario el 2026-12-10 (registro de aprobación de ui.md).
export const closingWarningTexts = {
  pending_balance: 'Cerrar no cancela el saldo pendiente.',
  financial_unavailable:
    'Todavía no podemos verificar el saldo. Cerrar no cancela lo que quede pendiente.',
} as const

export interface ProjectLabels {
  singular: string
  plural: string
  lowerSingular: string
  lowerPlural: string
  newLabel: string
  created: string
  notFound: string
  emptyList: string
  backToList: string
  archivedBadge: string
  customer: string
  customerLower: string
  customerPlural: string
  chooseCustomer: string
  customerArchived: string
  customerRoleRetired: string
  searchHelp: string
  statusAll: string
  statusOpen: string
  statusClosed: string
  archiveExclude: string
  archiveInclude: string
  archiveOnly: string
  searchAlsoArchived: string
  sentQuotesInvalidated: string
  identityHelp: string
  customerThe: string
  writeInProgress: string
  customerArchivedWord: string
  currencyChangeNotice: string
  notesHelp: string
  nameLabel: string
  nameRequired: string
  // The second sentence of a refused note (004/ui.md §13.1, "409 nota").
  noteConflict: string
  // The second sentence of a refused new file (004/ui.md §13.1, "409 archivo nuevo").
  attachmentConflict: string
  // The second sentence of a refused archive or restore (004/ui.md §13.1, "409 archivar/restaurar").
  archiveConflict: string
  archiveTitle: string
  archiveDescription: string
  // "Archivado: solo consulta. Para agregar o editar, restauralo." (004/ui.md §14.7)
  archivedNotice: string
  // Next to "Restaurar" when the customer is known to be inactive (004/ui.md §14.7), by cause.
  restoreNeedsCustomer: string
  restoreNeedsCustomerRole: string
  // Toasts after a confirmed archive or restore (004/ui.md §14.7).
  archivedToast: string
  restoredToast: string
  emptyColumn: string
  reopenNotice: string
  originOngoing: string
  createdIn: (stageName: string) => string
  // The text of a server field error that names the project or the customer; undefined for the others.
  fieldText: (field: string, code: string) => string | undefined
}

export function projectLabels(t: Terminology): ProjectLabels {
  const { project, customer, quote } = t
  const customerGender = customer.gender
  const quoteEnding = byGender(quote.gender, { masculine: 'o', feminine: 'a' })
  const quoteThe = `${quote.article.theP.charAt(0).toUpperCase()}${quote.article.theP.slice(1)}`
  const firstQuote = byGender(quote.gender, {
    masculine: 'el primer',
    feminine: 'la primera',
  })
  const thisProject = `${byGender(project.gender, { masculine: 'este', feminine: 'esta' })} ${project.lower.singular}`
  const ofProject = `${project.article.ofThe} ${project.lower.singular}`
  const nameRequired = `Escribí el nombre ${ofProject}.`
  const chooseCustomer = `Elegí ${customer.article.a} ${customer.lower.singular}.`
  const fixed = byGender(customer.gender, {
    masculine: 'fijo',
    feminine: 'fija',
  })
  return {
    nameLabel: `Nombre ${ofProject}`,
    nameRequired,
    noteConflict: `Revisá el estado ${ofProject} antes de volver a intentar.`,
    attachmentConflict: `Revisá el estado ${ofProject} antes de volver a intentar.`,
    archiveConflict: `Revisá el estado ${ofProject} y de su ${customer.lower.singular}.`,
    archiveTitle: `¿Archivar ${thisProject}?`,
    archiveDescription: `Deja de aparecer en las listas habituales. Conserva su etapa, notas, archivos y operaciones. No cancela ${quote.lower.plural} ni deuda.`,
    archivedNotice: `${byGender(project.gender, { masculine: 'Archivado', feminine: 'Archivada' })}: solo consulta. Para agregar o editar, ${byGender(project.gender, { masculine: 'restauralo', feminine: 'restaurala' })}.`,
    restoreNeedsCustomer: `${customer.singular} ${byGender(customerGender, { masculine: 'archivado', feminine: 'archivada' })}: para restaurar ${thisProject}, primero ${byGender(customerGender, { masculine: 'restauralo', feminine: 'restaurala' })} en Agenda.`,
    restoreNeedsCustomerRole: `Rol de ${customer.lower.singular} retirado: para restaurar ${thisProject}, primero agregá ese rol en Agenda.`,
    archivedToast: `Archivaste ${project.article.the} ${project.lower.singular}.`,
    restoredToast: `Restauraste ${project.article.the} ${project.lower.singular}.`,
    emptyColumn: `No hay ${project.lower.plural} en esta etapa.`,
    reopenNotice: `Vuelve a quedar ${byGender(project.gender, { masculine: 'abierto', feminine: 'abierta' })}.`,
    originOngoing: `${byGender(project.gender, { masculine: 'Cargado', feminine: 'Cargada' })} en curso`,
    createdIn: (stageName) =>
      `${byGender(project.gender, { masculine: 'Creado', feminine: 'Creada' })} en ${stageName}`,
    fieldText: (field, code) =>
      code !== 'required'
        ? undefined
        : field === 'name'
          ? nameRequired
          : field === 'customer_id'
            ? chooseCustomer
            : undefined,
    notesHelp: `La ven quienes trabajan en ${byGender(project.gender, { masculine: 'este', feminine: 'esta' })} ${project.lower.singular}. Una vez guardada se corrige agregando otra nota.`,
    customerThe: customer.article.the,
    writeInProgress: `Hay otro cambio de ${byGender(project.gender, { masculine: 'este', feminine: 'esta' })} ${project.lower.singular} en curso. Esperá a que termine.`,
    customerArchivedWord: `esté ${byGender(customerGender, { masculine: 'archivado', feminine: 'archivada' })}`,
    identityHelp: `Se pueden corregir antes de comprometer ${project.article.the} ${project.lower.singular}. Desde ${firstQuote} ${quote.lower.singular} enviad${quoteEnding}, ${customer.article.the} ${customer.lower.singular} queda ${fixed}. Los importes y planes guardados pueden impedir ambas correcciones.`,
    currencyChangeNotice: `No convierte precios ni movimientos. Los borradores deben revisarse; ${quote.article.theP} ${quote.lower.plural} enviad${quoteEnding}s anteriores dejan de poder aprobarse y sus enlaces se revocan. Volver a la moneda anterior no ${byGender(quote.gender, { masculine: 'los', feminine: 'las' })} rehabilita. Si necesitás cotizar de nuevo, emití ${byGender(quote.gender, { masculine: 'otro', feminine: 'otra' })} ${quote.lower.singular} con fechas nuevas.`,
    sentQuotesInvalidated: `${quoteThe} ${quote.lower.plural} enviad${quoteEnding}s anteriores ya no se pueden aprobar y sus enlaces se revocaron. Emití ${byGender(quote.gender, { masculine: 'uno nuevo', feminine: 'una nueva' })} con sus propias fechas.`,
    singular: project.singular,
    plural: project.plural,
    lowerSingular: project.lower.singular,
    lowerPlural: project.lower.plural,
    newLabel: `${byGender(project.gender, { masculine: 'Nuevo', feminine: 'Nueva' })} ${project.lower.singular}`,
    created: `Creaste ${project.article.the} ${project.lower.singular}.`,
    notFound: `No encontramos ${thisProject}.`,
    emptyList: `Todavía no hay ${project.lower.plural}.`,
    backToList: `Volver a ${project.lower.plural}`,
    archivedBadge: byGender(project.gender, {
      masculine: 'Archivado',
      feminine: 'Archivada',
    }),
    customer: customer.singular,
    customerLower: customer.lower.singular,
    customerPlural: customer.plural,
    chooseCustomer,
    customerArchived: `${customer.singular} ${byGender(customerGender, { masculine: 'archivado', feminine: 'archivada' })}`,
    customerRoleRetired: `Rol de ${customer.lower.singular} retirado`,
    searchHelp: `Para buscar por ${customer.lower.singular}, usá el filtro de ${customer.lower.singular}.`,
    statusAll: byGender(project.gender, {
      masculine: 'Todos',
      feminine: 'Todas',
    }),
    statusOpen: byGender(project.gender, {
      masculine: 'Abiertos',
      feminine: 'Abiertas',
    }),
    statusClosed: byGender(project.gender, {
      masculine: 'Cerrados',
      feminine: 'Cerradas',
    }),
    archiveExclude: byGender(project.gender, {
      masculine: 'Sin archivados',
      feminine: 'Sin archivadas',
    }),
    archiveInclude: byGender(project.gender, {
      masculine: 'Incluir archivados',
      feminine: 'Incluir archivadas',
    }),
    archiveOnly: byGender(project.gender, {
      masculine: 'Solo archivados',
      feminine: 'Solo archivadas',
    }),
    searchAlsoArchived: byGender(project.gender, {
      masculine: 'Buscar también en archivados',
      feminine: 'Buscar también en archivadas',
    }),
  }
}

export function customerPickerTexts(
  labels: ProjectLabels,
  label = labels.customer,
): CustomerPickerTexts {
  return {
    label,
    searchLabel: `Buscar ${labels.customerLower}`,
    change: `Cambiar ${labels.customerLower}`,
    loading: `Cargando ${labels.customerPlural.toLowerCase()}`,
    empty: `No encontramos ${labels.customerPlural.toLowerCase()}.`,
    resultsLabel: `Resultados de ${labels.customerPlural.toLowerCase()}`,
    more: `Ver más ${labels.customerPlural.toLowerCase()}`,
    moreLoading: 'Cargando más…',
    refresh: `Actualizar ${labels.customerPlural.toLowerCase()}`,
    addInAgenda: `Cargar ${labels.customerLower} en Agenda (otra pestaña)`,
  }
}
