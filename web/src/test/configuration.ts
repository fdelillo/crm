import { http, HttpResponse } from 'msw'
import type {
  CatalogItem,
  CatalogItemCreate,
  CatalogItemUpdate,
  Category,
  CategoryCreate,
  Labels,
  QuoteDefaults,
  SessionInfo,
  Stage,
  StageColor,
  StageCreate,
  StageType,
  StageUpdate,
} from '@/api/types'
import { base, problemResponse } from '@/test/company'
import {
  buildCurrentUser,
  buildLabels,
  buildSessionInfo,
  buildTenant,
} from '@/test/fixtures'
import { server } from '@/test/msw/server'

// T-002-F201 (002/ui.md §16.4): fixtures of the configuration screens, with made-up data.
const stageIdPrefix = '0199bada-0000-7000-8000-0000000002'

export function buildStage(overrides: Partial<Stage> = {}): Stage {
  return {
    id: `${stageIdPrefix}00`,
    name: 'Etapa de prueba',
    type: 'open',
    color: 'blue',
    position: 1,
    ...overrides,
  }
}

function stageList(
  rows: ReadonlyArray<readonly [string, StageType, StageColor]>,
): Stage[] {
  return rows.map(([name, type, color], index) =>
    buildStage({
      id: `${stageIdPrefix}${String(index + 1).padStart(2, '0')}`,
      name,
      type,
      color,
      position: index + 1,
    }),
  )
}

/** The pipeline of the "Genérico" company: Presupuesto, Aprobado, En curso, Finalizado, Perdido. */
export function genericStages(): Stage[] {
  return stageList([
    ['Presupuesto', 'open', 'blue'],
    ['Aprobado', 'open', 'teal'],
    ['En curso', 'open', 'yellow'],
    ['Finalizado', 'won', 'green'],
    ['Perdido', 'lost', 'gray'],
  ])
}

/** The "cuatro etapas" variant, without Perdido. */
export function fourStages(): Stage[] {
  return genericStages().slice(0, 4)
}

// T-002-F301: categories. Ids are consecutive per process, so two categories never share one.
let nextCategoryId = 0
export function buildCategory(overrides: Partial<Category> = {}): Category {
  nextCategoryId += 1
  return {
    id: `00000000-0000-4000-8000-${String(nextCategoryId).padStart(12, '0')}`,
    name: `Categoría ${nextCategoryId}`,
    type: 'expense',
    system: false,
    system_key: null,
    archived: false,
    ...overrides,
  }
}

/** The five system categories of the "Genérico" company, in the order the server lists them. */
export function systemCategories(): Category[] {
  const system = (
    name: string,
    type: Category['type'],
    key: NonNullable<Category['system_key']>,
  ) => buildCategory({ name, type, system: true, system_key: key })
  return [
    system('Cobros de clientes', 'income', 'customer_receipts'),
    system('Aportes de socios', 'income', 'partner_contributions'),
    system('Pagos a proveedores', 'expense', 'supplier_payments'),
    system('Pagos a empleados', 'expense', 'employee_payments'),
    system('Retiros de socios', 'expense', 'partner_withdrawals'),
  ]
}

// T-002-F401: catalog items. Ids are consecutive per process, so two items never share one.
let nextCatalogItemId = 0
export function buildCatalogItem(
  overrides: Partial<CatalogItem> = {},
): CatalogItem {
  nextCatalogItemId += 1
  return {
    id: `00000000-0000-4000-9000-${String(nextCatalogItemId).padStart(12, '0')}`,
    name: `Ítem ${nextCatalogItemId}`,
    description: null,
    unit: 'unit',
    unit_label: null,
    reference_price: null,
    archived: false,
    created_at: '2026-01-01T10:00:00Z',
    updated_at: '2026-01-01T10:00:00Z',
    ...overrides,
  }
}

// T-002-F202: the session of each role and an in-memory /stages server, so the screens run against
// the real hooks with the network answered at the HTTP edge (MSW).
export function adminSession() {
  return buildSessionInfo({
    user: buildCurrentUser({ role: 'admin', email_verified: true }),
    permissions: ['settings.manage'],
  })
}

export function operatorSession() {
  return buildSessionInfo({
    user: buildCurrentUser({ role: 'operator', email_verified: true }),
    permissions: [],
  })
}

/** The two requests every screen inside the shell makes: /me and /tenant. */
export function serveSession(session: SessionInfo = adminSession()) {
  server.use(
    http.get(`${base}/me`, () => HttpResponse.json(session)),
    http.get(`${base}/tenant`, () => HttpResponse.json(buildTenant())),
  )
}

export interface StagesServer {
  /** The list the server holds now (always in position order). */
  stages: Stage[]
  /** Writes in the order they ARRIVED, as "METHOD /path" plus their JSON body when they have one. */
  writes: Array<{ call: string; body: unknown }>
  /** How many `GET /stages` arrived. */
  reads: number
  /** Free-form markers the test adds, in the same order as the writes (see `mark`). */
  timeline: string[]
  mark: (event: string) => void
  /** While true, `GET /stages` answers 503 (a failed reload). The test flips it between steps. */
  failReads: boolean
  /** Holds the response of the NEXT `GET /stages` only; the 503 decision is taken after the hold. */
  holdNextRead?: Promise<void>
}

export interface StagesServerOptions {
  session?: SessionInfo
  stages?: Stage[]
  /** Holds the RESPONSE of `POST /stages/{id}/move` (the server already applied the move). */
  holdMoveResponse?: Promise<void>
  /** Holds the RESPONSE of `GET /stages` (it already took its snapshot of the list). */
  holdReadResponse?: Promise<void>
}

const renumbered = (stages: Stage[]) =>
  stages.map((stage, index) => ({ ...stage, position: index + 1 }))

/** /me, /tenant and the five /stages routes, with the rules of the real server for the cases we test. */
export function serveStages(options: StagesServerOptions = {}): StagesServer {
  let created = 0
  const server_: StagesServer = {
    stages: renumbered(options.stages ?? genericStages()),
    writes: [],
    reads: 0,
    timeline: [],
    failReads: false,
    mark(event) {
      server_.timeline.push(event)
    },
  }
  const record = (call: string, body?: unknown) => {
    server_.writes.push({ call, body })
    server_.timeline.push(call)
  }
  const notFound = () => problemResponse('not_found', 404)
  serveSession(options.session ?? adminSession())
  server.use(
    http.get(`${base}/stages`, async () => {
      server_.reads += 1
      const snapshot = server_.stages
      if (options.holdReadResponse && server_.reads > 1)
        await options.holdReadResponse
      const hold = server_.holdNextRead
      server_.holdNextRead = undefined
      if (hold) await hold
      if (server_.failReads) return problemResponse('service_unavailable', 503)
      return HttpResponse.json({ items: hold ? server_.stages : snapshot })
    }),
    http.post(`${base}/stages`, async ({ request }) => {
      const body = (await request.json()) as StageCreate
      record('POST /stages', body)
      const taken = server_.stages.some(
        (stage) => stage.name.toLowerCase() === body.name.toLowerCase(),
      )
      if (taken) return problemResponse('name_taken', 409)
      created += 1
      const stage: Stage = {
        id: `${stageIdPrefix}9${created}`,
        name: body.name,
        type: body.type,
        color: body.color,
        position: 0,
      }
      const index = (body.position ?? server_.stages.length + 1) - 1
      const next = [...server_.stages]
      next.splice(index, 0, stage)
      server_.stages = renumbered(next)
      return HttpResponse.json(
        server_.stages.find((item) => item.id === stage.id),
        { status: 201 },
      )
    }),
    http.patch(`${base}/stages/:stageId`, async ({ request, params }) => {
      const body = (await request.json()) as StageUpdate
      record(`PATCH /stages/${String(params.stageId)}`, body)
      const current = server_.stages.find((item) => item.id === params.stageId)
      if (!current) return notFound()
      const changed = { ...current, ...body }
      server_.stages = server_.stages.map((item) =>
        item.id === current.id ? changed : item,
      )
      return HttpResponse.json(changed)
    }),
    http.delete(`${base}/stages/:stageId`, ({ params }) => {
      record(`DELETE /stages/${String(params.stageId)}`)
      if (!server_.stages.some((item) => item.id === params.stageId))
        return notFound()
      server_.stages = renumbered(
        server_.stages.filter((item) => item.id !== params.stageId),
      )
      return new HttpResponse(null, { status: 204 })
    }),
    http.post(`${base}/stages/:stageId/move`, async ({ request, params }) => {
      const body = (await request.json()) as { position: number }
      record(`POST /stages/${String(params.stageId)}/move`, body)
      const moving = server_.stages.find((item) => item.id === params.stageId)
      if (!moving) return notFound()
      const rest = server_.stages.filter((item) => item.id !== moving.id)
      rest.splice(body.position - 1, 0, moving)
      server_.stages = renumbered(rest)
      const answer = { items: server_.stages }
      if (options.holdMoveResponse) await options.holdMoveResponse
      server_.mark('move answered')
      return HttpResponse.json(answer)
    }),
  )
  return server_
}

export const stageId = (name: string, stages: Stage[] = genericStages()) => {
  const found = stages.find((stage) => stage.name === name)
  if (!found) throw new Error(`No stage called ${name}`)
  return found.id
}

/** The "categorías de prueba" fixture: Egresos with «Alquiler», «Combustible» and «Materiales», «Peajes» archived. */
export function screenCategories(): Category[] {
  return [
    ...systemCategories(),
    buildCategory({ name: 'Otros ingresos', type: 'income' }),
    buildCategory({ name: 'Alquiler', type: 'expense' }),
    buildCategory({ name: 'Combustible', type: 'expense' }),
    buildCategory({ name: 'Materiales', type: 'expense' }),
    buildCategory({ name: 'Peajes', type: 'expense', archived: true }),
  ]
}

/** The "Genérico" company with «Alquiler» archived. */
export function genericCategories(): Category[] {
  return [
    ...systemCategories(),
    buildCategory({ name: 'Alquiler', type: 'expense', archived: true }),
  ]
}

export interface CategoriesServer {
  /** The list the server holds now, in the order it lists them (type, system first, name). */
  categories: Category[]
  /** Writes in the order they ARRIVED. */
  writes: Array<{ call: string; body: unknown }>
  /** The URL of every `GET /categories` that arrived. */
  reads: string[]
  /** While true, `GET /categories` answers 503 (a failed reload). The test flips it between steps. */
  failReads: boolean
}

export interface CategoriesServerOptions {
  session?: SessionInfo
  categories?: Category[]
  /** Holds the RESPONSE of the archive POST (the server already applied it). */
  holdArchive?: Promise<void>
  /** Holds the RESPONSE of the `GET` that follows the first write (it already took its snapshot). */
  holdReadAfterWrite?: Promise<void>
}

const byServerOrder = (a: Category, b: Category) =>
  Number(b.type === 'income') - Number(a.type === 'income') ||
  Number(b.system) - Number(a.system) ||
  a.name.localeCompare(b.name, 'es')

/** /me, /tenant and the five /categories routes, with the rules of the real server for the cases we test. */
export function serveCategories(
  options: CategoriesServerOptions = {},
): CategoriesServer {
  let created = 0
  const state: CategoriesServer = {
    categories: [...(options.categories ?? screenCategories())].sort(
      byServerOrder,
    ),
    writes: [],
    reads: [],
    failReads: false,
  }
  let writesSeen = 0
  const record = (call: string, body?: unknown) => {
    state.writes.push({ call, body })
    writesSeen += 1
  }
  const taken = (name: string, type: string, exceptId?: string) =>
    state.categories.some(
      (item) =>
        !item.archived &&
        item.type === type &&
        item.id !== exceptId &&
        item.name.toLowerCase() === name.toLowerCase(),
    )
  const replace = (id: string, changes: Partial<Category>) => {
    const next = state.categories.map((item) =>
      item.id === id ? { ...item, ...changes } : item,
    )
    state.categories = next.sort(byServerOrder)
    return next.find((item) => item.id === id)
  }
  const find = (id: unknown) => state.categories.find((item) => item.id === id)
  const notFound = () => problemResponse('not_found', 404)
  serveSession(options.session ?? adminSession())
  server.use(
    http.get(`${base}/categories`, async ({ request }) => {
      state.reads.push(request.url)
      const snapshot = state.categories
      if (options.holdReadAfterWrite && writesSeen > 0)
        await options.holdReadAfterWrite
      if (state.failReads) return problemResponse('service_unavailable', 503)
      return HttpResponse.json({ items: snapshot })
    }),
    http.post(`${base}/categories`, async ({ request }) => {
      const body = (await request.json()) as CategoryCreate
      record('POST /categories', body)
      if (taken(body.name, body.type)) return problemResponse('name_taken', 409)
      created += 1
      const category = buildCategory({
        id: `0199bada-0000-7000-8000-00000000c0${created}`,
        name: body.name,
        type: body.type,
      })
      state.categories = [...state.categories, category].sort(byServerOrder)
      return HttpResponse.json(category, { status: 201 })
    }),
    http.patch(
      `${base}/categories/:categoryId`,
      async ({ request, params }) => {
        const body = (await request.json()) as { name: string }
        record(`PATCH /categories/${String(params.categoryId)}`, body)
        const current = find(params.categoryId)
        if (!current) return notFound()
        if (!current.archived && taken(body.name, current.type, current.id))
          return problemResponse('name_taken', 409)
        return HttpResponse.json(replace(current.id, { name: body.name }))
      },
    ),
    http.post(`${base}/categories/:categoryId/archive`, async ({ params }) => {
      record(`POST /categories/${String(params.categoryId)}/archive`)
      const current = find(params.categoryId)
      if (!current) return notFound()
      if (current.system) return problemResponse('invalid_state', 409)
      const answer = replace(current.id, { archived: true })
      if (options.holdArchive) await options.holdArchive
      return HttpResponse.json(answer)
    }),
    http.post(`${base}/categories/:categoryId/restore`, ({ params }) => {
      record(`POST /categories/${String(params.categoryId)}/restore`)
      const current = find(params.categoryId)
      if (!current) return notFound()
      if (taken(current.name, current.type, current.id))
        return problemResponse('name_taken', 409)
      return HttpResponse.json(replace(current.id, { archived: false }))
    }),
  )
  return state
}

export const categoryId = (name: string, list: Category[]) => {
  const found = list.find((category) => category.name === name)
  if (!found) throw new Error(`No category called ${name}`)
  return found.id
}

export const catalogItemId = (name: string, list: CatalogItem[]) => {
  const found = list.find((item) => item.name === name)
  if (!found) throw new Error(`No catalog item called ${name}`)
  return found.id
}

/** The "catálogo de prueba" fixture: three active items (one with no price) and five archived ones. */
export function screenCatalog(): CatalogItem[] {
  const archived = (name: string) => buildCatalogItem({ name, archived: true })
  return [
    buildCatalogItem({
      name: 'Portón corredizo',
      description: 'Portón de hierro con motor.',
      unit: 'unit',
      reference_price: { amount_cents: 450000, currency: 'USD' },
    }),
    buildCatalogItem({
      name: 'Soldadura',
      unit: 'other',
      unit_label: 'jornada',
      reference_price: { amount_cents: 2500000, currency: 'ARS' },
    }),
    buildCatalogItem({ name: 'Ventana corrediza', unit: 'square_meter' }),
    archived('Andamio'),
    archived('Escalera'),
    archived('Pintura'),
    archived('Rodillo'),
    archived('Zócalo'),
  ]
}

/** The variant with a single archived item: «Pintura». */
export function screenCatalogOneArchived(): CatalogItem[] {
  return screenCatalog().filter(
    (item) => !item.archived || item.name === 'Pintura',
  )
}

export interface CatalogServer {
  /** The items the server holds now, in the order it lists them (by name). */
  items: CatalogItem[]
  /** Writes in the order they ARRIVED, as "METHOD /path" plus their JSON body when they have one. */
  writes: Array<{ call: string; body: unknown }>
  /** The URL of every `GET /catalog-items` (the list) that arrived. */
  reads: string[]
  /** The id of every `GET /catalog-items/{id}` that arrived. */
  itemReads: string[]
  /** While true, `GET /catalog-items` answers 503 (a failed reload). The test flips it between steps. */
  failReads: boolean
  /** While true, the restore and archive POSTs answer 503 without applying anything (after their hold, if any). */
  failWrites: boolean
  /** Holds the RESPONSE of the NEXT restore POST only (the server already applied it). */
  holdNextRestore?: Promise<void>
  /** Holds the RESPONSE of the NEXT archive POST only (the server already applied it). */
  holdNextArchive?: Promise<void>
  /** Holds the RESPONSE of the NEXT `GET /catalog-items` only (it already took its snapshot). */
  holdNextRead?: Promise<void>
}

export interface CatalogServerOptions {
  session?: SessionInfo
  items?: CatalogItem[]
}

const byName = (a: CatalogItem, b: CatalogItem) =>
  a.name.localeCompare(b.name, 'es')

/** /me, /tenant and the six /catalog-items routes, with the rules of the real server for the cases we test. */
export function serveCatalog(
  options: CatalogServerOptions = {},
): CatalogServer {
  let created = 0
  const state: CatalogServer = {
    items: [...(options.items ?? screenCatalog())].sort(byName),
    writes: [],
    reads: [],
    itemReads: [],
    failReads: false,
    failWrites: false,
  }
  const record = (call: string, body?: unknown) =>
    state.writes.push({ call, body })
  const find = (id: unknown) => state.items.find((item) => item.id === id)
  const replace = (id: string, changes: Partial<CatalogItem>) => {
    const current = state.items.find((item) => item.id === id)
    if (!current) return undefined
    const next = { ...current, ...changes, updated_at: '2026-12-02T10:00:00Z' }
    state.items = state.items.map((item) => (item.id === id ? next : item))
    state.items.sort(byName)
    return next
  }
  const notFound = () => problemResponse('not_found', 404)
  serveSession(options.session ?? adminSession())
  server.use(
    http.get(`${base}/catalog-items`, async ({ request }) => {
      state.reads.push(request.url)
      const snapshot = state.items
      const hold = state.holdNextRead
      state.holdNextRead = undefined
      if (hold) await hold
      if (state.failReads) return problemResponse('service_unavailable', 503)
      return HttpResponse.json({ items: snapshot })
    }),
    http.post(`${base}/catalog-items`, async ({ request }) => {
      const body = (await request.json()) as CatalogItemCreate
      record('POST /catalog-items', body)
      created += 1
      const item = buildCatalogItem({
        id: `0199bada-0000-7000-9000-00000000c0${created}`,
        name: body.name,
        description: body.description ?? null,
        unit: body.unit,
        unit_label: body.unit === 'other' ? (body.unit_label ?? null) : null,
        reference_price: body.reference_price ?? null,
      })
      state.items = [...state.items, item].sort(byName)
      return HttpResponse.json(item, { status: 201 })
    }),
    http.get(`${base}/catalog-items/:catalogItemId`, ({ params }) => {
      state.itemReads.push(String(params.catalogItemId))
      return find(params.catalogItemId)
        ? HttpResponse.json(find(params.catalogItemId))
        : notFound()
    }),
    http.patch(
      `${base}/catalog-items/:catalogItemId`,
      async ({ request, params }) => {
        const body = (await request.json()) as CatalogItemUpdate
        record(`PATCH /catalog-items/${String(params.catalogItemId)}`, body)
        const current = find(params.catalogItemId)
        if (!current) return notFound()
        const unit = body.unit ?? current.unit
        return HttpResponse.json(
          replace(current.id, {
            ...body,
            // The server drops the unit name when the unit is not "Otra" (BR-F10).
            unit_label:
              unit === 'other' ? (body.unit_label ?? current.unit_label) : null,
          }),
        )
      },
    ),
    http.post(
      `${base}/catalog-items/:catalogItemId/archive`,
      async ({ params }) => {
        record(`POST /catalog-items/${String(params.catalogItemId)}/archive`)
        const current = find(params.catalogItemId)
        if (!current) return notFound()
        // A 503 is decided on arrival and answered after the hold: nothing was applied.
        const failing = state.failWrites
        const answer = failing
          ? undefined
          : replace(current.id, { archived: true })
        const hold = state.holdNextArchive
        state.holdNextArchive = undefined
        if (hold) await hold
        return failing
          ? problemResponse('service_unavailable', 503)
          : HttpResponse.json(answer)
      },
    ),
    http.post(
      `${base}/catalog-items/:catalogItemId/restore`,
      async ({ params }) => {
        record(`POST /catalog-items/${String(params.catalogItemId)}/restore`)
        const current = find(params.catalogItemId)
        if (!current) return notFound()
        const failing = state.failWrites
        const answer = failing
          ? undefined
          : replace(current.id, { archived: false })
        const hold = state.holdNextRestore
        state.holdNextRestore = undefined
        if (hold) await hold
        return failing
          ? problemResponse('service_unavailable', 503)
          : HttpResponse.json(answer)
      },
    ),
  )
  return state
}

// T-002-F502: the names and the quote defaults, in memory. `writes` holds the PUT bodies in arrival order.
export interface LabelsServer {
  labels: Labels
  writes: Labels[]
}

/** /me, /tenant and GET + PUT /settings/labels, answering what the server holds. */
export function serveLabels(
  options: { session?: SessionInfo; labels?: Labels } = {},
): LabelsServer {
  const state: LabelsServer = {
    labels: options.labels ?? buildLabels(),
    writes: [],
  }
  serveSession(options.session ?? adminSession())
  server.use(
    http.get(`${base}/settings/labels`, () => HttpResponse.json(state.labels)),
    http.put(`${base}/settings/labels`, async ({ request }) => {
      const body = (await request.json()) as Labels
      state.writes.push(body)
      state.labels = body
      return HttpResponse.json(body)
    }),
  )
  return state
}

export function buildQuoteDefaults(
  overrides: Partial<QuoteDefaults> = {},
): QuoteDefaults {
  return { validity_days: 15, terms: null, ...overrides }
}

export interface QuoteDefaultsServer {
  defaults: QuoteDefaults
  writes: QuoteDefaults[]
}

/** /me, /tenant and GET + PUT /settings/quote-defaults, answering what the server holds. */
export function serveQuoteDefaults(
  options: { session?: SessionInfo; defaults?: QuoteDefaults } = {},
): QuoteDefaultsServer {
  const state: QuoteDefaultsServer = {
    defaults: options.defaults ?? buildQuoteDefaults(),
    writes: [],
  }
  serveSession(options.session ?? adminSession())
  server.use(
    http.get(`${base}/settings/quote-defaults`, () =>
      HttpResponse.json(state.defaults),
    ),
    http.put(`${base}/settings/quote-defaults`, async ({ request }) => {
      const body = (await request.json()) as QuoteDefaults
      state.writes.push(body)
      state.defaults = body
      return HttpResponse.json(body)
    }),
  )
  return state
}
