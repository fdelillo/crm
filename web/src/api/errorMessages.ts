import type {
  FieldError as FormFieldError,
  FieldValues,
  Path,
  UseFormSetError,
} from 'react-hook-form'
import type { ErrorCode, FieldError, FieldErrorCode } from './types'
import { isApiError, type ApiError } from './errors'
import { formatRetryAt } from '@/lib/format'
export interface UserMessage {
  title: string
  description?: string
  retryable: boolean
  requestId?: string
}
export type ErrorContext =
  | 'signup'
  | 'login'
  | 'passwordReset'
  | 'resetConfirm'
  | 'verifyEmail'
  | 'invitationPreview'
  | 'invitationAccept'
  | 'users'
  | 'userAction'
  | 'invite'
  | 'tenant'
  | 'logo'
  | 'resendVerification'
  | 'stage'
  | 'category'
  | 'categoryRestore'
  | 'catalogItem'
  | 'configuration'
  | 'party'
  | 'partyRole'
  | 'partyArchive'
  | 'partyRestore'
  | 'partyDuplicates'
  | 'projectAttachment'
  | 'project'
  | 'projectCreate'
  | 'projectUpdate'
  | 'projectStage'
  | 'projectNote'
  | 'projectArchive'
  | 'generic'
export type LogoRejectReason =
  | 'svg'
  | 'unsupported_format'
  | 'unreadable'
  | 'too_large_to_process'
  | 'cannot_shrink'
function waitText(seconds: number | null) {
  return seconds === null
    ? 'unos minutos'
    : seconds < 60
      ? 'unos segundos'
      : seconds === 60
        ? '1 minuto'
        : `${Math.ceil(seconds / 60)} minutos`
}
export type ErrorMessageResolver = (
  error: ApiError | null,
  context: ErrorContext,
) => UserMessage
const malformed: ErrorMessageResolver = (error, context) => ({
  title:
    context === 'logo'
      ? 'No pudimos subir el logo.'
      : 'No pudimos procesar el pedido.',
  description: 'Recargá la página y probá de nuevo.',
  retryable: false,
  ...(error?.requestId ? { requestId: error.requestId } : {}),
})
// T-003-F101 (003/§13.1): the same neutral not-found message applies in every party context.
function isPartyContext(context: ErrorContext) {
  return ['party', 'partyRole', 'partyArchive', 'partyRestore'].includes(
    context,
  )
}
// T-004-F401/F402 (004/ui.md §13.1): what a refused file says. The server reads the content; the text
// only tells the person what to do next.
export const attachmentRefusals = {
  size: {
    title: 'El archivo supera 15 MiB. Elegí uno más chico.',
    retryable: false,
  },
  type: { title: 'Elegí una imagen JPEG o PNG, o un PDF.', retryable: false },
  // Local checks when choosing (004/ui.md §13.1): an empty file is refused; a declared type outside the
  // three only warns, because the server decides by content.
  empty: { title: 'El archivo está vacío. Elegí otro.', retryable: false },
  typeWarning: {
    title:
      'Este archivo no parece ser JPEG, PNG ni PDF; puede que no lo aceptemos.',
    retryable: false,
  },
  content: {
    title:
      'No pudimos aceptar este archivo. Revisá que sea válido y cumpla los límites indicados.',
    retryable: false,
  },
} satisfies Record<string, UserMessage>
function notFoundTitle(context: ErrorContext) {
  if (context === 'projectAttachment')
    return 'Este archivo ya no está disponible.'
  // T-004-F103 (004/§14.2): a create that names a customer the server does not accept says nothing more.
  if (context === 'projectCreate') return 'No pudimos guardar los datos.'
  if (isPartyContext(context)) return 'No encontramos a esta persona o empresa.'
  if (['users', 'userAction', 'invite'].includes(context))
    return 'Ese usuario ya no está en tu empresa. Actualizamos la lista.'
  if (context === 'stage')
    return 'Esa etapa ya no existe. Actualizamos la lista.'
  if (context === 'category' || context === 'categoryRestore')
    return 'Esa categoría ya no está. Actualizamos la lista.'
  if (context === 'catalogItem') return 'Ese ítem ya no está en el catálogo.'
  return 'No encontramos lo que buscás.'
}
// T-F102 (INV-F05): one resolver per contract code, so a new ErrorCode fails to compile.
export const errorMessages: Record<ErrorCode, ErrorMessageResolver> = {
  malformed_request: malformed,
  method_not_allowed: (error) => malformed(error, 'generic'),
  unsupported_media_type: (error, context) =>
    context === 'logo'
      ? {
          title: 'El logo tiene que ser una imagen PNG o JPG.',
          retryable: false,
        }
      : context === 'projectAttachment'
        ? attachmentRefusals.type
        : malformed(error, 'generic'),
  payload_too_large: (error, context) =>
    context === 'logo'
      ? {
          title:
            'La imagen sigue pesando más de lo permitido. Probá con otra imagen del logo.',
          retryable: false,
        }
      : context === 'projectAttachment'
        ? attachmentRefusals.size
        : malformed(error, 'generic'),
  validation_failed: (_error, context) =>
    context === 'projectAttachment'
      ? attachmentRefusals.content
      : {
          title: 'Revisá los datos marcados.',
          retryable: false,
        },
  unauthenticated: () => ({
    title: 'Tu sesión se cerró. Ingresá de nuevo para seguir.',
    description:
      'Las sesiones se cierran solas después de 24 horas sin uso o a los 7 días.',
    retryable: false,
  }),
  invalid_credentials: () => ({
    title: 'El email o la contraseña no son correctos.',
    retryable: false,
  }),
  account_disabled: () => ({
    title: 'Tu usuario está desactivado.',
    description: 'Pedile a un administrador de tu empresa que lo reactive.',
    retryable: false,
  }),
  forbidden: (_error, context) => {
    if (context === 'partyRole')
      return {
        title: 'No tenés permiso para cambiar ese rol.',
        description: 'Si hace falta, pedíselo a un administrador.',
        retryable: false,
      }
    if (context === 'partyArchive')
      return {
        title: 'No podés archivar a esta persona o empresa.',
        description: 'Para darlo de baja, pedíselo a un administrador.',
        retryable: false,
      }
    if (context === 'partyRestore')
      return {
        title: 'No podés restaurar a esta persona o empresa.',
        description: 'Pedíselo a un administrador.',
        retryable: false,
      }
    return {
      title: 'No tenés permiso para hacer esto.',
      description: 'Si lo necesitás, pedíselo a un administrador.',
      retryable: false,
    }
  },
  // T-002-F101 (002/§13.1): one text per configured context; 001 contexts unchanged.
  not_found: (_error, context) => ({
    title: notFoundTitle(context),
    ...(isPartyContext(context)
      ? {
          description:
            'Puede que ya no esté en tu agenda o que el enlace esté mal.',
        }
      : context === 'projectCreate'
        ? { description: 'Revisá la información y probá de nuevo.' }
        : {}),
    retryable: false,
  }),
  email_already_registered: () => ({
    title: 'Ya existe un usuario con ese email.',
    description: '¿Querés recuperar la contraseña?',
    retryable: false,
  }),
  email_taken: () => ({
    title: 'Ese email ya tiene un usuario en el sistema.',
    description: 'Usá otro email.',
    retryable: false,
  }),
  email_not_verified: () => ({
    title: 'Confirmá tu email para invitar a tu equipo.',
    description:
      'Te mandamos un enlace cuando te registraste. Si no lo encontrás, pedí uno nuevo.',
    retryable: false,
  }),
  last_admin: () => ({
    title: 'Tiene que quedar al menos un administrador activo.',
    description:
      'Nombrá a otra persona como administrador antes de hacer este cambio.',
    retryable: false,
  }),
  invalid_state: (_error, context) => {
    // T-004-F401 (004/ui.md §13.1, H-F1): a refused upload names no cause; the record is read again. The
    // second sentence names the project, so the screen adds it from ProjectLabels.attachmentConflict.
    if (context === 'projectAttachment')
      return {
        title: 'No pudimos agregar el archivo.',
        retryable: false,
      }
    // T-004-F101 (004/ui.md §13.1, H-F1): the code carries no reason, so the text claims none.
    // T-004-F202/F203 (004/ui.md §13.1): a 409 on an edit or a stage move names no cause (H-F1).
    if (context === 'projectUpdate')
      return {
        title: 'No pudimos guardar el cambio.',
        description:
          'El estado puede haber cambiado o esta corrección puede no estar permitida.',
        retryable: false,
      }
    if (context === 'projectStage')
      return {
        title: 'No pudimos cambiar la etapa.',
        description:
          'Revisá la etapa y el estado actual antes de volver a intentar.',
        retryable: false,
      }
    // T-004-F301 (004/ui.md §13.1 "409 nota"): the second sentence names the project, so the screen adds
    // it from ProjectLabels.noteConflict; this resolver carries no terminology.
    if (context === 'projectNote')
      return {
        title: 'No pudimos agregar la nota.',
        retryable: false,
      }
    // T-004-F501 (004/ui.md §13.1 "409 archivar/restaurar"): no cause is claimed (H-F2). The second
    // sentence names the project and the customer, so the screen adds it from ProjectLabels.archiveConflict.
    if (context === 'projectArchive')
      return {
        title: 'No pudimos completar esta acción.',
        retryable: false,
      }
    if (context === 'project' || context === 'projectCreate')
      return {
        title: 'No pudimos guardar los datos.',
        description: 'Revisá la información y probá de nuevo.',
        retryable: false,
      }
    if (context === 'partyRole')
      return {
        title: 'No se puede quitar el único rol.',
        description: 'Para darlo de baja, archivalo.',
        retryable: false,
      }
    if (context === 'stage')
      return {
        title: 'No pudimos hacer ese cambio en las etapas.',
        description:
          'La primera etapa tiene que ser abierta, tiene que quedar al menos una de cierre ganado y una etapa en uso no se puede eliminar ni cambiar de tipo. Puede que otra persona las haya cambiado: actualizamos la lista.',
        retryable: false,
      }
    if (context === 'category')
      return {
        title: 'Las categorías del sistema no se pueden archivar.',
        retryable: false,
      }
    return {
      title:
        'El estado de este usuario cambió mientras tanto. Actualizamos la lista.',
      retryable: false,
    }
  },
  name_taken: (_error, context) => {
    if (context === 'stage')
      return {
        title: 'Ya hay una etapa con ese nombre.',
        description: 'Elegí otro nombre.',
        retryable: false,
      }
    if (context === 'category')
      return {
        title: 'Ya hay otra categoría activa del mismo tipo con ese nombre.',
        description: 'Elegí otro nombre.',
        retryable: false,
      }
    if (context === 'categoryRestore')
      return {
        title:
          'No pudimos restaurarla: ya hay otra categoría activa del mismo tipo con ese nombre.',
        description: 'Renombrá una de las dos y probá de nuevo.',
        retryable: false,
      }
    return {
      title: 'Ese nombre ya está en uso.',
      description: 'Elegí otro nombre.',
      retryable: false,
    }
  },
  token_invalid: (_error, context) => {
    if (context === 'resetConfirm')
      return {
        title: 'Este enlace ya no sirve.',
        description: 'Vence a la hora o ya se usó. Pedí uno nuevo.',
        retryable: false,
      }
    if (context === 'verifyEmail')
      return {
        title: 'Este enlace de confirmación ya no sirve.',
        description: 'Vence a las 48 horas o ya se usó.',
        retryable: false,
      }
    if (context === 'invitationPreview' || context === 'invitationAccept')
      return {
        title: 'Esta invitación ya no es válida.',
        description: 'Venció, ya se usó o la reemplazó una más nueva.',
        retryable: false,
      }
    return {
      title: 'Este enlace ya no sirve.',
      description: 'Pedí uno nuevo.',
      retryable: false,
    }
  },
  login_locked: (error) => {
    const title = 'Por seguridad, pausamos el ingreso con este email.'
    const seconds = error?.retryAfterSeconds ?? null
    let when = 'en unos minutos'
    if (error && seconds !== null) {
      const { time, minutes } = formatRetryAt(
        seconds,
        new Date(error.receivedAt),
      )
      when = `a las ${time} (en ${minutes === 1 ? '1 minuto' : `${minutes} minutos`})`
    }
    return {
      title,
      description: `Hubo varios intentos fallidos. Podés volver a intentar ${when} o restablecer tu contraseña ahora.`,
      retryable: false,
    }
  },
  rate_limited: (error, context) => {
    const wait = `Esperá ${waitText(error?.retryAfterSeconds ?? null)} y probá de nuevo.`
    if (context === 'signup')
      return {
        title: 'Hubo muchos intentos de registro seguidos.',
        description:
          wait + ' No se creó nada: podés reintentar con los mismos datos.',
        retryable: false,
      }
    if (context === 'invite' || context === 'userAction')
      return {
        title: 'Por ahora no podemos enviar más invitaciones.',
        description:
          'Hay un límite de invitaciones y reactivaciones seguidas para cuidar el envío de emails. ' +
          wait,
        retryable: false,
      }
    return {
      title:
        context === 'resendVerification'
          ? 'Ya te lo mandamos hace poco.'
          : 'Hiciste muchos intentos seguidos.',
      description: wait,
      retryable: false,
    }
  },
  service_unavailable: (error, context) => ({
    title: 'El servicio no está disponible en este momento.',
    description:
      `Probá de nuevo en ${waitText(error?.retryAfterSeconds ?? null)}.` +
      (context === 'signup'
        ? ' No se creó nada: podés reintentar con los mismos datos.'
        : ''),
    retryable: true,
  }),
  internal: (error) => ({
    title: 'Algo salió mal de nuestro lado.',
    description: error?.requestId
      ? `Probá de nuevo. Si sigue pasando, avisanos con este código: ${error.requestId}.`
      : 'Probá de nuevo.',
    retryable: true,
    ...(error?.requestId ? { requestId: error.requestId } : {}),
  }),
}
export function messageForError(
  error: unknown,
  context: ErrorContext,
): UserMessage {
  if (isApiError(error) && error.kind === 'network')
    return {
      title: 'No hay conexión.',
      description: 'Revisá tu internet y probá de nuevo.',
      retryable: true,
    }
  const normalized = isApiError(error) ? error : null
  const code =
    normalized?.code ??
    (normalized?.status !== null &&
    normalized?.status !== undefined &&
    normalized.status >= 500
      ? 'service_unavailable'
      : 'internal')
  return errorMessages[code](normalized, context)
}
const maximums: Record<string, number> = {
  name: 120,
  company_name: 120,
  legal_name: 200,
  address: 300,
  phone: 50,
  email: 254,
  password: 128,
}
const knownFieldErrorCodes = {
  required: true,
  invalid_format: true,
  too_short: true,
  too_long: true,
  invalid_value: true,
  invalid_tax_id: true,
  same_as_email: true,
  unknown_template: true,
  invalid_timezone: true,
} satisfies Record<FieldErrorCode, true>
function isFieldErrorCode(value: string): value is FieldErrorCode {
  return Object.hasOwn(knownFieldErrorCodes, value)
}

// T-003-F101 (003/§13.2): party and reference-pay field maximums share the message table.
export type FieldScope =
  | 'stage'
  | 'category'
  | 'catalogItem'
  | 'labels'
  | 'quoteDefaults'
  | 'party'
  | 'referencePay'
  | 'project'
  | 'projectNote'
const scopeMaximums: Record<FieldScope, Record<string, number>> = {
  stage: { name: 60 },
  category: { name: 60 },
  catalogItem: { name: 120, description: 1000, unit_label: 20 },
  labels: { singular: 40, plural: 40 },
  quoteDefaults: { terms: 2000 },
  party: {
    name: 120,
    tax_id: 20,
    email: 254,
    address: 300,
    notes: 2000,
    'phones.number': 30,
    'phones.label': 30,
  },
  referencePay: {},
  project: {
    name: 120,
    address: 300,
    description: 2000,
    currency_change_reason: 2000,
  },
  projectNote: { body: 2000 },
}
/** The maximum length of a scoped field, from the same table as its message. */
export const fieldMaximum = (scope: FieldScope, field: string) =>
  scopeMaximums[scope][field]
const thousands = (value: number) =>
  String(value).replace(/\B(?=(\d{3})+$)/g, '.')
const tooLong = (max: number) =>
  `Es demasiado largo (máximo ${thousands(max)} caracteres).`
const reviewThis = 'Revisá este dato.'
const nameRequired = 'Escribí un nombre.'
const scopeVariants: Record<
  FieldScope,
  Record<string, Partial<Record<FieldErrorCode, string>>>
> = {
  stage: {
    name: { required: nameRequired, invalid_value: reviewThis },
    type: { invalid_value: 'Elegí un tipo.' },
    color: { invalid_value: 'Elegí un color.' },
  },
  category: { name: { required: nameRequired, invalid_value: reviewThis } },
  catalogItem: {
    name: { required: nameRequired, invalid_value: reviewThis },
    description: { invalid_value: reviewThis },
    unit_label: {
      required: 'Escribí el nombre de la unidad, por ejemplo «jornada».',
      invalid_value: reviewThis,
    },
    'reference_price.amount_cents': {
      invalid_value: 'El importe es demasiado grande.',
    },
    'reference_price.currency': {
      required: 'Elegí la moneda.',
      invalid_value: 'Elegí la moneda.',
    },
  },
  labels: {
    singular: { required: 'Escribí el nombre.', invalid_value: reviewThis },
    plural: { required: 'Escribí el nombre.', invalid_value: reviewThis },
    gender: { invalid_value: 'Elegí el género.' },
  },
  quoteDefaults: {
    validity_days: {
      required: 'Escribí la cantidad de días.',
      invalid_value: 'Tiene que ser un número de días entre 1 y 365.',
    },
    terms: { invalid_value: reviewThis },
  },
  party: {
    name: { required: 'Escribí el nombre.', invalid_value: reviewThis },
    kind: { invalid_value: 'Elegí persona o empresa.' },
    tax_id: {
      invalid_format: 'Escribí 7 u 8 números (DNI) u 11 (CUIT o CUIL).',
    },
    email: {
      invalid_format: 'Ingresá un email válido, por ejemplo nombre@empresa.com',
    },
    address: { invalid_value: reviewThis },
    notes: { invalid_value: reviewThis },
    phones: {
      required: 'Cargá al menos un teléfono o un email.',
      too_long: 'Podés cargar hasta 5 teléfonos.',
    },
    'phones.number': {
      required: 'Escribí el número o quitá esta fila.',
      invalid_format:
        'Escribí entre 6 y 15 números. Podés usar espacios, guiones, puntos, paréntesis y un + al principio.',
      invalid_value: 'Ese número ya está en la lista.',
    },
    'phones.label': { invalid_value: reviewThis },
    roles: { required: 'Elegí al menos un rol.' },
  },
  project: {
    name: {
      // The words that name the project come from ProjectLabels (004/ui.md §3.1); this is the neutral one.
      required: nameRequired,
      invalid_value: reviewThis,
    },
    customer_id: { invalid_value: reviewThis },
    currency: {
      required: 'Elegí la moneda.',
      invalid_value: 'Elegí la moneda.',
    },
    estimated_delivery_date: {
      invalid_format: 'Escribí una fecha válida.',
      invalid_value: 'Escribí una fecha válida.',
    },
    address: { invalid_value: reviewThis },
    description: { invalid_value: reviewThis },
    currency_change_reason: {
      required: 'Escribí el motivo del cambio de moneda.',
      invalid_value: 'Escribí el motivo del cambio de moneda.',
    },
  },
  projectNote: {
    body: {
      required: 'Escribí la nota.',
      invalid_value: reviewThis,
    },
  },
  referencePay: {
    amount: { required: 'Escribí el importe.' },
    'amount.amount_cents': {
      required: 'Escribí el importe.',
      invalid_value: 'El importe es demasiado grande.',
    },
    'amount.currency': {
      required: 'Elegí la moneda.',
      invalid_value: 'Elegí la moneda.',
    },
    period: {
      required: 'Elegí el período.',
      invalid_value: 'Elegí el período.',
    },
  },
}
// "project.singular" → "singular": the entity prefix does not change the text.
const scopedField = (scope: FieldScope, field: string) =>
  scope === 'labels'
    ? field.replace(/^(project|customer|quote)\./, '')
    : scope === 'party'
      ? field.replace(/^phones\.\d+\./, 'phones.')
      : scope === 'referencePay'
        ? field.replace(/^(employee_reference_pay|reference_pay)\./, '')
        : field
function scopedMessage(
  scope: FieldScope,
  field: string,
  code: FieldErrorCode,
): string | undefined {
  const key = scopedField(scope, field)
  const max = scopeMaximums[scope][key]
  if (code === 'too_long' && max !== undefined) return tooLong(max)
  return scopeVariants[scope][key]?.[code]
}

export function fieldErrorMessage(
  field: string,
  code: FieldErrorCode,
  scope?: FieldScope,
): string {
  const scoped = scope && scopedMessage(scope, field, code)
  if (scoped) return scoped
  const long = `Es demasiado largo (máximo ${maximums[field]} caracteres).`
  const defaults: Record<FieldErrorCode, string> = {
    required: 'Completá este campo.',
    invalid_format: 'El formato no es válido.',
    too_short: 'Es demasiado corto.',
    too_long: long,
    invalid_value: 'Revisá este dato.',
    invalid_tax_id: 'El CUIT no es válido. Revisá los números.',
    same_as_email: 'La contraseña no puede ser igual a tu email.',
    unknown_template: 'Elegí un rubro de la lista.',
    invalid_timezone: 'Elegí una zona horaria de la lista.',
  }
  const variants: Partial<Record<FieldErrorCode, Record<string, string>>> = {
    required: {
      industry_template_code: 'Elegí el rubro de tu empresa.',
      base_currency: 'Elegí la moneda base.',
      file: 'Elegí una imagen para el logo.',
    },
    invalid_format: {
      email: 'Ingresá un email válido, por ejemplo nombre@empresa.com',
      tax_id: 'El CUIT tiene 11 números (podés escribirlo con o sin guiones).',
    },
    too_short: {
      password: 'La contraseña tiene que tener al menos 10 caracteres.',
    },
    too_long: { password: 'La contraseña puede tener hasta 128 caracteres.' },
    invalid_value: {
      name: 'Tiene que tener entre 1 y 120 caracteres.',
      company_name: 'Tiene que tener entre 1 y 120 caracteres.',
      legal_name: long,
      address: long,
      phone: long,
      base_currency: 'Elegí la moneda base.',
      role: 'Elegí un rol.',
      password: 'Ingresá tu contraseña (hasta 128 caracteres).',
      file: 'No pudimos leer la imagen o mide más de 2000 × 2000 px. Probá con otra imagen del logo.',
    },
  }
  return variants[code]?.[field] ?? defaults[code]
}
export function fieldErrorText(
  field: string,
  error: FormFieldError | undefined,
): string | undefined {
  if (!error) return undefined
  if (error.type === 'server') return error.message
  const code =
    error.message && isFieldErrorCode(error.message)
      ? error.message
      : 'required'
  return fieldErrorMessage(field, code)
}
export function logoRejectMessage(reason: LogoRejectReason): string {
  return {
    svg: 'No podemos usar logos en SVG. Exportalo como PNG desde el programa donde lo tenés y subilo de nuevo.',
    unsupported_format: 'El logo tiene que ser una imagen PNG o JPG.',
    unreadable: 'No pudimos leer la imagen. Probá con otro archivo PNG o JPG.',
    too_large_to_process:
      'La imagen es demasiado grande para prepararla en este dispositivo. Probá con una captura de pantalla del logo o con una imagen más chica.',
    cannot_shrink:
      'No pudimos achicar la imagen lo suficiente. Probá con otra imagen del logo.',
  }[reason]
}
export function applyServerFieldErrors<T extends FieldValues>(
  setError: UseFormSetError<T>,
  fieldErrors: FieldError[],
  knownFields: ReadonlyArray<Path<T>>,
  scope?: FieldScope,
  // A screen's own text for a field error (the ones that name a configurable term); falls back to the table.
  override?: (field: string, code: FieldErrorCode) => string | undefined,
): FieldError[] {
  return fieldErrors.filter((error) => {
    const field = knownFields.find((field) => field === error.field)
    if (!field) return true
    setError(field, {
      type: 'server',
      message:
        override?.(error.field, error.code) ??
        fieldErrorMessage(error.field, error.code, scope),
    })
    return false
  })
}
