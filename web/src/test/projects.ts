import { http, HttpResponse } from 'msw'
import type {
  CurrencyChange,
  FinanceSummary,
  Note,
  NoteCreate,
  Party,
  Project,
  ProjectCreate,
  ProjectResult,
  ProjectUpdate,
  ProjectWarning,
  RevisionRequest,
  SessionInfo,
  Stage,
  StageChange,
  StageMove,
  StageReference,
} from '@/api/types'
import { base, problemResponse } from '@/test/company'
import { buildStage, genericStages } from '@/test/configuration'
import { buildCurrentUser, buildSessionInfo } from '@/test/fixtures'
import { server } from '@/test/msw/server'
import { juan, laura, servePartyDetails, serveParties } from '@/test/parties'

// T-004-F101 (004/tasks "Estado, flujo y convenciones"): synthetic fixtures typed by the generated 004
// contract, answered at the HTTP edge. Capabilities are false unless a test says otherwise.
const timestamp = '2026-11-02T12:00:00Z'
export const projectUuid = (n: number) =>
  `0199bada-0000-7000-8000-${String(n + 5_000).padStart(12, '0')}`

export function stageReference(stage: Stage): StageReference {
  return { ...stage, active: true }
}

export function buildProject(overrides: Partial<Project> = {}): Project {
  const first = genericStages()[0] ?? buildStage()
  return {
    id: projectUuid(1),
    number: 'P-0001',
    name: 'Cocina integral',
    customer: {
      id: juan().id,
      name: juan().name,
      archived: false,
      role_active: true,
    },
    stage: stageReference(first),
    currency: 'ARS',
    address: null,
    estimated_delivery_date: null,
    description: null,
    origin: 'normal',
    revision: 1,
    archived: false,
    closed: false,
    delivery_overdue: false,
    capabilities: {
      financial_summary: false,
      adjustment_history: false,
      adjustments: false,
      payment_schedule: false,
      costs: false,
    },
    created_at: timestamp,
    updated_at: timestamp,
    ...overrides,
  }
}

export function projectResult(
  project: Project,
  warnings: ProjectWarning[] = [],
): ProjectResult {
  return { project, warnings }
}

/** `count` projects P-0001..P-nnnn, the newest number last in the array. */
export function generatedProjects(count: number): Project[] {
  return Array.from({ length: count }, (_, index) =>
    buildProject({
      id: projectUuid(index + 100),
      number: `P-${String(index + 1).padStart(4, '0')}`,
      name: `Trabajo ${String(index + 1).padStart(3, '0')}`,
    }),
  )
}

const operationalPermissions = ['projects.manage', 'customers.manage'] as const

export function adminProjectSession(
  overrides: Partial<SessionInfo> = {},
): SessionInfo {
  return buildSessionInfo({
    user: buildCurrentUser({ role: 'admin', email_verified: true }),
    permissions: [
      ...operationalPermissions,
      'balances.view',
      'project_costs.view',
      'settings.manage',
    ],
    ...overrides,
  })
}

export function operatorProjectSession(
  overrides: Partial<SessionInfo> = {},
): SessionInfo {
  return buildSessionInfo({
    user: buildCurrentUser({ role: 'operator', email_verified: true }),
    permissions: [...operationalPermissions, 'balances.view'],
    ...overrides,
  })
}

export function buildFinance(
  project: Project,
  balanceCents: number,
): FinanceSummary {
  return {
    project_id: project.id,
    currency: project.currency,
    source: 'ongoing',
    source_operation_id: null,
    amount: { amount_cents: 100_000, currency: project.currency },
    collected: {
      amount_cents: 100_000 - balanceCents,
      currency: project.currency,
    },
    balance: { amount_cents: balanceCents, currency: project.currency },
    collected_basis_points: 5_000,
    reference_amount: null,
    as_of: timestamp,
  }
}

export function buildStageChange(
  overrides: Partial<StageChange> = {},
): StageChange {
  const first = genericStages()[0] ?? buildStage()
  return {
    id: projectUuid(900),
    from: null,
    to: { id: first.id, name: first.name, type: first.type },
    author: { id: '0199bada-0000-7000-8000-000000000a01', name: 'Ana Gómez' },
    created_at: timestamp,
    ...overrides,
  }
}

export function buildCurrencyChange(
  overrides: Partial<CurrencyChange> = {},
): CurrencyChange {
  return {
    id: projectUuid(950),
    project_id: projectUuid(1),
    project_revision: 2,
    from_currency: 'ARS',
    to_currency: 'USD',
    reason: 'El cliente paga en dólares',
    author: { id: '0199bada-0000-7000-8000-000000000a01', name: 'Ana Gómez' },
    created_at: timestamp,
    ...overrides,
  }
}

// T-004-F301 (004/ui.md §14.5): a note as the server returns it, newest first in the list.
export function buildNote(overrides: Partial<Note> = {}): Note {
  return {
    id: projectUuid(700),
    body: 'Se acordó el color de la mesada.',
    author: { id: '0199bada-0000-7000-8000-000000000a01', name: 'Ana Gómez' },
    created_at: timestamp,
    ...overrides,
  }
}

export type ArchiveOperation = 'archive' | 'restore'

export interface ProjectServerOptions {
  session?: SessionInfo
  projects?: Project[]
  customers?: Party[]
  stages?: Stage[]
  pageSize?: number
  /** Holds each GET /projects response until it resolves (the request already counted). */
  holdList?: (url: URL) => Promise<void> | void
  /** Replaces the answer of POST /projects (an error, a lost response...). */
  createAnswer?: (
    body: ProjectCreate,
    attempt: number,
  ) => Response | Promise<Response | undefined> | undefined
  /** Replaces the answer of GET /projects/:id before the stored project is used. */
  detailAnswer?: (
    id: string,
  ) => Response | Promise<Response | undefined> | undefined
  /** Replaces the answer of GET /projects before the stored projects are used. */
  listAnswer?: (
    url: URL,
  ) => Response | Promise<Response | undefined> | undefined
  warnings?: ProjectWarning[]
  /** Warnings that a confirmed PATCH / stage move answers with. */
  updateWarnings?: ProjectWarning[]
  moveWarnings?: ProjectWarning[]
  /** Holds PATCH and PUT stage (the request already counted) until it resolves. */
  holdWrite?: (
    kind: 'update' | 'move' | ArchiveOperation,
    id: string,
  ) => Promise<void> | void
  /** Replaces the answer of PATCH /projects/:id / PUT /projects/:id/stage. */
  updateAnswer?: (
    id: string,
    body: ProjectUpdate,
    attempt: number,
  ) => Response | Promise<Response | undefined> | undefined
  moveAnswer?: (
    id: string,
    body: StageMove,
    attempt: number,
  ) => Response | Promise<Response | undefined> | undefined
  /** Replaces the answer of PUT / DELETE /projects/:id/archive before the stored project is used. */
  archiveAnswer?: (
    id: string,
    operation: ArchiveOperation,
    body: RevisionRequest,
    attempt: number,
  ) => Response | Promise<Response | undefined> | undefined
  /** Histories by project id, newest first, as the server returns them. */
  stageChanges?: Record<string, StageChange[]>
  currencyChanges?: Record<string, CurrencyChange[]>
  holdHistory?: (kind: 'stage' | 'currency', url: URL) => Promise<void> | void
  historyAnswer?: (
    kind: 'stage' | 'currency',
    url: URL,
  ) => Response | Promise<Response | undefined> | undefined
  /** The balance of a project, in cents (GET /finance); without it the route is not served. */
  balanceCents?: (project: Project) => number | Response
  /** Notes by project id, newest first, as the server returns them. */
  notes?: Record<string, Note[]>
  /** Holds GET /notes or POST /notes (the request already counted) until it resolves. */
  holdNotes?: (kind: 'list' | 'create', id: string) => Promise<void> | void
  /** Replaces the answer of GET /notes before the stored notes are used. */
  noteListAnswer?: (
    url: URL,
  ) => Response | Promise<Response | undefined> | undefined
  /** Replaces the answer of POST /notes before anything is stored (a rejection, a server error). */
  noteAnswer?: (
    id: string,
    body: NoteCreate,
    attempt: number,
  ) => Response | Promise<Response | undefined> | undefined
  /** Replaces the answer of POST /notes after the note was stored: the answer that gets lost. */
  noteAnswerAfterStoring?: (
    id: string,
    body: NoteCreate,
    attempt: number,
  ) => Response | undefined
}

export interface ProjectServer {
  projects: Project[]
  listRequests: URL[]
  detailRequests: string[]
  creates: ProjectCreate[]
  updates: Array<{ id: string; body: ProjectUpdate }>
  moves: Array<{ id: string; body: StageMove }>
  archives: Array<{
    id: string
    operation: ArchiveOperation
    body: RevisionRequest
  }>
  historyRequests: string[]
  financeRequests: string[]
  stageChanges: Record<string, StageChange[]>
  currencyChanges: Record<string, CurrencyChange[]>
  notes: Record<string, Note[]>
  noteListRequests: URL[]
  noteCreates: Array<{ id: string; body: NoteCreate }>
  /** Every request that is not about the operative core (finance, costs, receipts...). */
  forbiddenRequests: string[]
}

function matches(project: Project, url: URL): boolean {
  const q = (url.searchParams.get('q') ?? '').toLocaleLowerCase()
  const customer = url.searchParams.get('customer_id')
  const stage = url.searchParams.get('stage_id')
  const status = url.searchParams.get('status') ?? 'all'
  const archived = url.searchParams.get('archived') ?? 'exclude'
  const overdue = url.searchParams.get('overdue') === 'true'
  if (customer && project.customer.id !== customer) return false
  if (stage && project.stage.id !== stage) return false
  if (status === 'open' && project.closed) return false
  if (status === 'closed' && !project.closed) return false
  if (archived === 'exclude' && project.archived) return false
  if (archived === 'only' && !project.archived) return false
  if (overdue && !project.delivery_overdue) return false
  if (q) {
    const text =
      `${project.number} ${project.name} ${project.address ?? ''}`.toLocaleLowerCase()
    if (!text.includes(q)) return false
  }
  return true
}

/** /me, /tenant, /stages, customers and the 004 operative routes, with the rules the contract states. */
export function serveProjects(
  options: ProjectServerOptions = {},
): ProjectServer {
  const session = options.session ?? adminProjectSession()
  const stages = options.stages ?? genericStages()
  const state: ProjectServer = {
    projects: [...(options.projects ?? [])],
    listRequests: [],
    detailRequests: [],
    creates: [],
    updates: [],
    moves: [],
    archives: [],
    historyRequests: [],
    financeRequests: [],
    stageChanges: { ...options.stageChanges },
    currencyChanges: { ...options.currencyChanges },
    notes: { ...options.notes },
    noteListRequests: [],
    noteCreates: [],
    forbiddenRequests: [],
  }
  const customers = options.customers ?? [juan(), laura()]
  // The request ids the note route already answered, by project: a repeat gets the same note back.
  const noteRequests = new Map<string, Note>()
  serveParties({ session, parties: customers })
  servePartyDetails({ session, parties: customers })
  let attempt = 0
  server.use(
    http.get(`${base}/stages`, () => HttpResponse.json({ items: stages })),
    http.get(`${base}/projects`, async ({ request }) => {
      const url = new URL(request.url)
      state.listRequests.push(url)
      await options.holdList?.(url)
      const answer = await options.listAnswer?.(url)
      if (answer) return answer
      const limit = Number(url.searchParams.get('limit') ?? 20)
      const offset = Number(url.searchParams.get('offset') ?? 0)
      const visible = state.projects
        .filter((project) => matches(project, url))
        .sort((a, b) => b.number.localeCompare(a.number))
      return HttpResponse.json({
        items: visible.slice(offset, offset + limit),
        has_more: visible.length > offset + limit,
      })
    }),
    http.get(`${base}/projects/:projectId`, async ({ params }) => {
      const id = String(params.projectId)
      state.detailRequests.push(id)
      const answer = await options.detailAnswer?.(id)
      if (answer) return answer
      const project = state.projects.find((item) => item.id === id)
      return project
        ? HttpResponse.json(projectResult(project, options.warnings ?? []))
        : problemResponse('not_found', 404)
    }),
    http.post(`${base}/projects`, async ({ request }) => {
      const body = (await request.json()) as ProjectCreate
      state.creates.push(body)
      attempt += 1
      const answer = await options.createAnswer?.(body, attempt)
      if (answer) return answer
      const previous = state.projects.find(
        (project) =>
          (project as Project & { requestId?: string }).requestId ===
          body.request_id,
      )
      if (previous)
        return HttpResponse.json(projectResult(previous), { status: 201 })
      const customer = customers.find((party) => party.id === body.customer_id)
      const first = stages[0] ?? buildStage()
      const created: Project & { requestId: string } = {
        ...buildProject({
          id: projectUuid(state.projects.length + 1),
          number: `P-${String(state.projects.length + 1).padStart(4, '0')}`,
          name: body.name,
          customer: {
            id: body.customer_id,
            name: customer?.name ?? 'Cliente',
            archived: false,
            role_active: true,
          },
          stage: stageReference(first),
          currency: body.currency,
          address: body.address ?? null,
          estimated_delivery_date: body.estimated_delivery_date ?? null,
          description: body.description ?? null,
        }),
        requestId: body.request_id,
      }
      state.projects.push(created)
      return HttpResponse.json(projectResult(created), { status: 201 })
    }),
    http.patch(`${base}/projects/:projectId`, async ({ params, request }) => {
      const id = String(params.projectId)
      const body = (await request.json()) as ProjectUpdate
      state.updates.push({ id, body })
      await options.holdWrite?.('update', id)
      const answer = await options.updateAnswer?.(
        id,
        body,
        state.updates.length,
      )
      if (answer) return answer
      const index = state.projects.findIndex((item) => item.id === id)
      const current = state.projects[index]
      if (!current) return problemResponse('not_found', 404)
      if (body.expected_revision !== current.revision)
        return problemResponse('invalid_state', 409)
      const currencyChanges =
        body.currency && body.currency !== current.currency
      if (currencyChanges && !body.currency_change_reason)
        return problemResponse('validation_failed', 422, {
          errors: [{ field: 'currency_change_reason', code: 'required' }],
        })
      if (body.currency_change_reason && !currencyChanges)
        return problemResponse('validation_failed', 422, {
          errors: [{ field: 'currency_change_reason', code: 'invalid_value' }],
        })
      const customer = body.customer_id
        ? customers.find((party) => party.id === body.customer_id)
        : undefined
      const next: Project = {
        ...current,
        ...(body.name !== undefined ? { name: body.name } : {}),
        ...(body.currency !== undefined ? { currency: body.currency } : {}),
        ...(body.address !== undefined ? { address: body.address } : {}),
        ...(body.estimated_delivery_date !== undefined
          ? { estimated_delivery_date: body.estimated_delivery_date }
          : {}),
        ...(body.description !== undefined
          ? { description: body.description }
          : {}),
        ...(body.customer_id
          ? {
              customer: {
                id: body.customer_id,
                name: customer?.name ?? 'Cliente',
                archived: false,
                role_active: true,
              },
            }
          : {}),
        revision: current.revision + 1,
        updated_at: '2026-11-03T12:00:00Z',
      }
      if (currencyChanges && body.currency_change_reason)
        state.currencyChanges[id] = [
          buildCurrencyChange({
            id: projectUuid(960 + state.updates.length),
            project_id: id,
            project_revision: next.revision,
            from_currency: current.currency,
            to_currency: next.currency,
            reason: body.currency_change_reason,
          }),
          ...(state.currencyChanges[id] ?? []),
        ]
      state.projects[index] = next
      return HttpResponse.json(
        projectResult(next, options.updateWarnings ?? []),
      )
    }),
    http.put(
      `${base}/projects/:projectId/stage`,
      async ({ params, request }) => {
        const id = String(params.projectId)
        const body = (await request.json()) as StageMove
        state.moves.push({ id, body })
        await options.holdWrite?.('move', id)
        const answer = await options.moveAnswer?.(id, body, state.moves.length)
        if (answer) return answer
        const index = state.projects.findIndex((item) => item.id === id)
        const current = state.projects[index]
        if (!current) return problemResponse('not_found', 404)
        const target = stages.find((stage) => stage.id === body.stage_id)
        if (body.expected_revision !== current.revision || !target)
          return problemResponse('invalid_state', 409)
        if (target.id === current.stage.id)
          return HttpResponse.json(projectResult(current))
        if (
          current.closed &&
          target.type === 'open' &&
          (current.customer.archived || !current.customer.role_active)
        )
          return problemResponse('invalid_state', 409)
        const next: Project = {
          ...current,
          stage: stageReference(target),
          closed: target.type !== 'open',
          revision: current.revision + 1,
          updated_at: '2026-11-03T12:00:00Z',
        }
        state.stageChanges[id] = [
          buildStageChange({
            id: projectUuid(980 + state.moves.length),
            from: {
              id: current.stage.id,
              name: current.stage.name,
              type: current.stage.type,
            },
            to: { id: target.id, name: target.name, type: target.type },
          }),
          ...(state.stageChanges[id] ?? []),
        ]
        state.projects[index] = next
        return HttpResponse.json(
          projectResult(next, options.moveWarnings ?? []),
        )
      },
    ),
    // The rules of the real route, in its order: a project that is not there, a state already reached
    // (answered as it is, whatever the revision), the revision and, to restore, an active customer.
    ...(
      [
        ['PUT', 'archive'],
        ['DELETE', 'restore'],
      ] as const
    ).map(([method, operation]) =>
      http[method === 'PUT' ? 'put' : 'delete'](
        `${base}/projects/:projectId/archive`,
        async ({ params, request }) => {
          const id = String(params.projectId)
          const body = (await request.json()) as RevisionRequest
          state.archives.push({ id, operation, body })
          await options.holdWrite?.(operation, id)
          const answer = await options.archiveAnswer?.(
            id,
            operation,
            body,
            state.archives.length,
          )
          if (answer) return answer
          const index = state.projects.findIndex((item) => item.id === id)
          const current = state.projects[index]
          if (!current) return problemResponse('not_found', 404)
          if (current.archived === (operation === 'archive'))
            return HttpResponse.json(projectResult(current))
          if (body.expected_revision !== current.revision)
            return problemResponse('invalid_state', 409)
          if (
            operation === 'restore' &&
            (current.customer.archived || !current.customer.role_active)
          )
            return problemResponse('invalid_state', 409)
          const next: Project = {
            ...current,
            archived: operation === 'archive',
            revision: current.revision + 1,
            updated_at: '2026-11-03T12:00:00Z',
          }
          state.projects[index] = next
          return HttpResponse.json(projectResult(next))
        },
      ),
    ),
    ...(['stage', 'currency'] as const).map((kind) =>
      http.get(
        `${base}/projects/:projectId/${kind}-history`,
        async ({ params, request }) => {
          const url = new URL(request.url)
          state.historyRequests.push(`${kind} ${url.search}`)
          await options.holdHistory?.(kind, url)
          const answer = await options.historyAnswer?.(kind, url)
          if (answer) return answer
          const id = String(params.projectId)
          const rows: unknown[] =
            (kind === 'stage'
              ? state.stageChanges[id]
              : state.currencyChanges[id]) ?? []
          const limit = Number(url.searchParams.get('limit') ?? 20)
          const offset = Number(url.searchParams.get('offset') ?? 0)
          return HttpResponse.json({
            items: rows.slice(offset, offset + limit),
            has_more: rows.length > offset + limit,
          })
        },
      ),
    ),
    http.get(
      `${base}/projects/:projectId/notes`,
      async ({ params, request }) => {
        const url = new URL(request.url)
        state.noteListRequests.push(url)
        const id = String(params.projectId)
        await options.holdNotes?.('list', id)
        const answer = await options.noteListAnswer?.(url)
        if (answer) return answer
        if (!state.projects.some((item) => item.id === id))
          return problemResponse('not_found', 404)
        const rows = state.notes[id] ?? []
        const limit = Number(url.searchParams.get('limit') ?? 20)
        const offset = Number(url.searchParams.get('offset') ?? 0)
        return HttpResponse.json({
          items: rows.slice(offset, offset + limit),
          has_more: rows.length > offset + limit,
        })
      },
    ),
    // The rules of the real route, in its order: a project that is not there, then the text, then a
    // request id already answered (its note again, with the revision of now), then an archived project.
    // Every other call adds one note and one revision.
    http.post(
      `${base}/projects/:projectId/notes`,
      async ({ params, request }) => {
        const id = String(params.projectId)
        const body = (await request.json()) as NoteCreate
        state.noteCreates.push({ id, body })
        const attempt = state.noteCreates.length
        await options.holdNotes?.('create', id)
        const answer = await options.noteAnswer?.(id, body, attempt)
        if (answer) return answer
        const index = state.projects.findIndex((item) => item.id === id)
        const current = state.projects[index]
        if (!current) return problemResponse('not_found', 404)
        const text = body.body.trim()
        if (text === '' || Array.from(body.body).length > 2000)
          return problemResponse('validation_failed', 422, {
            errors: [
              {
                field: 'body',
                code: text === '' ? 'required' : 'too_long',
              },
            ],
          })
        const rows = state.notes[id] ?? []
        const replay = noteRequests.get(`${id}:${body.request_id}`)
        if (replay)
          return HttpResponse.json(
            { note: replay, project_revision: current.revision },
            { status: 201 },
          )
        if (current.archived) return problemResponse('invalid_state', 409)
        const created = buildNote({
          id: projectUuid(710 + state.noteCreates.length),
          body: text,
          author: { id: session.user.id, name: session.user.name },
          created_at: '2026-11-03T12:00:00Z',
        })
        noteRequests.set(`${id}:${body.request_id}`, created)
        state.notes[id] = [created, ...rows]
        state.projects[index] = {
          ...current,
          revision: current.revision + 1,
          updated_at: '2026-11-03T12:00:00Z',
        }
        const lost = options.noteAnswerAfterStoring?.(id, body, attempt)
        if (lost) return lost
        return HttpResponse.json(
          { note: created, project_revision: current.revision + 1 },
          { status: 201 },
        )
      },
    ),
    ...(options.balanceCents
      ? [
          http.get(`${base}/projects/:projectId/finance`, ({ params }) => {
            const id = String(params.projectId)
            state.financeRequests.push(id)
            const project = state.projects.find((item) => item.id === id)
            if (!project) return problemResponse('not_found', 404)
            const balance = options.balanceCents!(project)
            return balance instanceof Response
              ? balance
              : HttpResponse.json(buildFinance(project, balance))
          }),
        ]
      : []),
    // Anything beyond the operative core must never be asked in this phase.
    http.all(
      new RegExp(
        `${base}/projects/[^/]+/(finance|receipts|adjustments|costs|payment-schedule|margin-query|opening)`,
      ),
      ({ request }) => {
        state.forbiddenRequests.push(`${request.method} ${request.url}`)
        return problemResponse('invalid_state', 409)
      },
    ),
  )
  return state
}
