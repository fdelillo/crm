import { http, HttpResponse } from 'msw'
import type {
  Party,
  Project,
  ProjectCreate,
  ProjectResult,
  ProjectWarning,
  SessionInfo,
  Stage,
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
}

export interface ProjectServer {
  projects: Project[]
  listRequests: URL[]
  detailRequests: string[]
  creates: ProjectCreate[]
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
    forbiddenRequests: [],
  }
  const customers = options.customers ?? [juan(), laura()]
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
