import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { beforeAll, describe, expect, it } from 'vitest'
import { base, problemResponse } from '@/test/company'
import { genericStages } from '@/test/configuration'
import {
  buildCurrentUser,
  buildRenamedLabels,
  buildSessionInfo,
  buildTenant,
} from '@/test/fixtures'
import { gate } from '@/test/gate'
import { server } from '@/test/msw/server'
import { buildParty, generatedParties, juan, laura } from '@/test/parties'
import {
  adminProjectSession,
  buildProject,
  projectUuid,
  operatorProjectSession,
  serveProjects,
} from '@/test/projects'
import { renderApp } from '@/test/renderApp'

// The screens that follow a save are lazy routes: load them before the test clock starts.
beforeAll(async () => {
  await Promise.all([import('./ProjectPage'), import('./ProjectsPage')])
})

const form = () => screen.getByRole('form', { name: 'Nuevo proyecto' })
const nameField = () =>
  screen.findByRole('textbox', { name: 'Nombre del proyecto' })
const customerGroup = () => screen.getByRole('group', { name: 'Cliente' })
const save = () => screen.getByRole('button', { name: 'Guardar' })

async function chooseCustomer(
  user: ReturnType<typeof userEvent.setup>,
  name = 'Juan Pérez',
) {
  const group = await screen.findByRole('group', { name: 'Cliente' })
  await user.click(
    await within(group).findByRole('button', {
      name: new RegExp(name, 'u'),
    }),
  )
}

async function fill(
  user: ReturnType<typeof userEvent.setup>,
  name = 'Cocina integral',
) {
  await user.type(await nameField(), name)
  await chooseCustomer(user)
}

// T-004-F103 (004/S-25, C-17, FR-001, BR-F3): the plain create form, with the customer chosen in place.
describe('new project', () => {
  // T-004-F602: jsdom cannot measure reflow; keep the wrapping rules for the configured picker
  // actions, while projects-accessibility.spec.ts verifies the actual document width at 320 px.
  it('lets customer actions wrap with a long configured plural before and after selection', async () => {
    const user = userEvent.setup()
    serveProjects({
      projects: [],
      customers: [juan(), ...generatedParties(21)],
    })
    const labels = buildRenamedLabels()
    labels.project.plural = 'Obras de remodelación integral'
    labels.customer.plural = 'Comitentes de remodelación'
    server.use(
      http.get(`${base}/settings/labels`, () => HttpResponse.json(labels)),
    )
    renderApp(['/projects/new'])
    const group = await screen.findByRole('group', { name: 'Comitente' })
    for (const name of [
      'Actualizar comitentes de remodelación',
      'Ver más comitentes de remodelación',
    ]) {
      expect(await within(group).findByRole('button', { name })).toHaveClass(
        'h-auto',
        'min-h-11',
        'min-w-0',
        'max-w-full',
        'whitespace-normal',
        '[overflow-wrap:anywhere]',
      )
    }
    await user.click(within(group).getByRole('button', { name: /Juan Pérez/u }))
    const change = within(group).getByRole('button', {
      name: 'Cambiar comitente',
    })
    expect(change).toHaveFocus()
    expect(change).toHaveClass(
      'h-auto',
      'min-h-11',
      'min-w-0',
      'max-w-full',
      'whitespace-normal',
      '[overflow-wrap:anywhere]',
    )
  })

  it('opens with the name focused, an informative first stage and no stage to choose', async () => {
    serveProjects({ projects: [] })
    renderApp(['/projects/new'])
    expect(await nameField()).toHaveFocus()
    expect(
      screen.getByRole('heading', { level: 1, name: 'Nuevo proyecto' }),
    ).toBeVisible()
    expect(form()).toBeVisible()
    expect(
      await screen.findByText(
        'Comienza en «Presupuesto». El número se asigna al guardar.',
      ),
    ).toBeVisible()
    expect(screen.queryByRole('combobox', { name: /etapa/iu })).toBeNull()
    expect(screen.getByRole('radio', { name: 'ARS' })).toBeChecked()
    expect(screen.getByLabelText(/^Entrega estimada/u)).toHaveAttribute(
      'type',
      'date',
    )
    expect(document.title).toBe('Nuevo proyecto · Empresa de prueba')
  })

  it('takes the base currency of the company as the default', async () => {
    serveProjects({
      projects: [],
      session: buildSessionInfo({
        ...adminProjectSession(),
        tenant: { ...adminProjectSession().tenant, base_currency: 'USD' },
      }),
    })
    renderApp(['/projects/new'])
    await nameField()
    expect(screen.getByRole('radio', { name: 'USD' })).toBeChecked()
  })

  it.each([
    ['administrator', adminProjectSession],
    ['operator', operatorProjectSession],
  ])(
    'creates with one POST for the %s, opens the confirmed record and refreshes the list',
    async (_role, session) => {
      const user = userEvent.setup()
      const server_ = serveProjects({ session: session(), projects: [] })
      // The test client forgets a query that nobody observes at once; the app keeps it five minutes,
      // which is what lets the seeded record wait for its screen to load.
      const { router } = renderApp(['/projects?view=list'], {
        configureQueryClient: (client) =>
          client.setDefaultOptions({
            ...client.getDefaultOptions(),
            queries: { ...client.getDefaultOptions().queries, gcTime: 60_000 },
          }),
      })
      await screen.findByText('Todavía no hay proyectos.')
      await user.click(screen.getByRole('link', { name: '+ Nuevo proyecto' }))
      await fill(user)
      await user.click(screen.getByRole('radio', { name: 'USD' }))
      await user.type(screen.getByLabelText(/^Entrega estimada/u), '2020-01-15')
      await user.click(screen.getByRole('button', { name: 'Más datos' }))
      await user.type(screen.getByLabelText(/^Dirección/u), 'Calle Falsa 123')
      await user.type(
        screen.getByLabelText(/^Descripción/u),
        'Con isla central',
      )
      await user.click(save())
      expect(
        await screen.findByRole('heading', {
          level: 1,
          name: 'P-0001 · Cocina integral',
        }),
      ).toBeVisible()
      expect(server_.creates).toHaveLength(1)
      const [body] = server_.creates
      expect(body).toEqual({
        request_id: expect.stringMatching(/^[0-9a-f-]{36}$/u),
        name: 'Cocina integral',
        customer_id: juan().id,
        currency: 'USD',
        address: 'Calle Falsa 123',
        estimated_delivery_date: '2020-01-15',
        description: 'Con isla central',
      })
      expect(await screen.findByText('Creaste el proyecto.')).toBeVisible()
      // The 201 seeds the record: the screen opens without asking for it again.
      expect(server_.detailRequests).toEqual([])
      expect(router.state.location.pathname).toBe(
        `/projects/${server_.projects[0]!.id}`,
      )
      // The form is replaced in the history: back goes to the list, not to the filled form.
      await router.navigate(-1)
      expect(
        await screen.findByRole('link', { name: /Cocina integral/u }),
      ).toBeVisible()
    },
  )

  it('sends only what was filled: no empty strings, no amounts, no stage', async () => {
    const user = userEvent.setup()
    const server_ = serveProjects({ projects: [] })
    renderApp(['/projects/new'])
    await fill(user, '  Baño  ')
    await user.click(save())
    await screen.findByRole('heading', { level: 1, name: /Baño/u })
    expect(server_.creates[0]).toEqual({
      request_id: expect.any(String),
      name: 'Baño',
      customer_id: juan().id,
      currency: 'ARS',
      address: null,
      estimated_delivery_date: null,
      description: null,
    })
  })

  describe('validation', () => {
    it.each([
      ['empty', ''],
      ['only spaces', '   '],
    ])(
      'rejects a name that is %s without sending anything',
      async (_label, value) => {
        const user = userEvent.setup()
        const server_ = serveProjects({ projects: [] })
        renderApp(['/projects/new'])
        await chooseCustomer(user)
        if (value) await user.type(await nameField(), value)
        await user.click(save())
        expect(
          await screen.findByText('Escribí el nombre del proyecto.'),
        ).toBeVisible()
        expect(await nameField()).toHaveAttribute('aria-invalid', 'true')
        await waitFor(() => expect(nameField()).resolves.toHaveFocus())
        expect(server_.creates).toEqual([])
      },
    )

    it('counts code points, not UTF-16 units: 120 emoji fit, 121 do not', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [] })
      renderApp(['/projects/new'])
      await chooseCustomer(user)
      const name = await nameField()
      await user.click(name)
      await user.paste('🏠'.repeat(121))
      await user.click(save())
      expect(
        await screen.findByText('Es demasiado largo (máximo 120 caracteres).'),
      ).toBeVisible()
      expect(server_.creates).toEqual([])
      await user.clear(name)
      await user.click(name)
      await user.paste('🏠'.repeat(120))
      await user.click(save())
      await screen.findByRole('heading', { level: 1, name: /P-0001/u })
      expect(Array.from(server_.creates[0]!.name)).toHaveLength(120)
    })

    it('reveals the hidden fields when the address or description is too long', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [] })
      renderApp(['/projects/new'])
      await fill(user)
      await user.click(screen.getByRole('button', { name: 'Más datos' }))
      await user.click(screen.getByLabelText(/^Dirección/u))
      await user.paste('d'.repeat(301))
      await user.click(screen.getByLabelText(/^Descripción/u))
      await user.paste('x'.repeat(2001))
      await user.click(screen.getByRole('button', { name: 'Más datos' }))
      expect(screen.queryByLabelText(/^Dirección/u)).toBeNull()
      await user.click(save())
      expect(
        await screen.findByText('Es demasiado largo (máximo 300 caracteres).'),
      ).toBeVisible()
      expect(
        screen.getByText('Es demasiado largo (máximo 2.000 caracteres).'),
      ).toBeVisible()
      expect(screen.getByLabelText(/^Dirección/u)).toHaveAttribute(
        'aria-invalid',
        'true',
      )
      expect(server_.creates).toEqual([])
    })

    it('accepts exactly 300 and 2000 characters', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [] })
      renderApp(['/projects/new'])
      await fill(user)
      await user.click(screen.getByRole('button', { name: 'Más datos' }))
      await user.click(screen.getByLabelText(/^Dirección/u))
      await user.paste('d'.repeat(300))
      await user.click(screen.getByLabelText(/^Descripción/u))
      await user.paste('x'.repeat(2000))
      await user.click(save())
      await screen.findByRole('heading', { level: 1, name: /P-0001/u })
      expect(server_.creates[0]!.address).toHaveLength(300)
      expect(server_.creates[0]!.description).toHaveLength(2000)
    })

    // T-004-F301 review (004/ui.md §3.1, INV-F11): the name field and its message speak of the configured project.
    it('asks for the name of the configured project, in its gender', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [] })
      server.use(
        http.get(`${base}/settings/labels`, () =>
          HttpResponse.json(buildRenamedLabels()),
        ),
      )
      renderApp(['/projects/new'])
      await screen.findByRole('textbox', { name: 'Nombre de la obra' })
      await user.click(screen.getByRole('button', { name: 'Guardar' }))
      expect(
        await screen.findByText('Escribí el nombre de la obra.'),
      ).toBeVisible()
      expect(server_.creates).toEqual([])
    })

    it('asks to choose a customer, with the configured name', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [] })
      server.use(
        http.get(`${base}/settings/labels`, () =>
          HttpResponse.json(buildRenamedLabels()),
        ),
      )
      renderApp(['/projects/new'])
      await user.type(
        await screen.findByRole('textbox', { name: 'Nombre de la obra' }),
        'Casa',
      )
      await user.click(screen.getByRole('button', { name: 'Guardar' }))
      expect(await screen.findByText('Elegí un comitente.')).toBeVisible()
      expect(
        screen.getByRole('heading', { level: 1, name: 'Nueva obra' }),
      ).toBeVisible()
      expect(server_.creates).toEqual([])
    })

    it('allows a past delivery date', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({ projects: [] })
      renderApp(['/projects/new'])
      await fill(user)
      await user.type(screen.getByLabelText(/^Entrega estimada/u), '2001-03-04')
      await user.click(save())
      await screen.findByRole('heading', { level: 1, name: /P-0001/u })
      expect(server_.creates[0]!.estimated_delivery_date).toBe('2001-03-04')
    })
  })

  describe('rejections keep the draft', () => {
    it('shows server field errors next to the field and keeps everything typed', async () => {
      const user = userEvent.setup()
      serveProjects({
        projects: [],
        createAnswer: () =>
          problemResponse('validation_failed', 422, {
            errors: [{ field: 'name', code: 'too_long' }],
          }),
      })
      renderApp(['/projects/new'])
      await fill(user, 'Mi cocina')
      await user.click(screen.getByRole('radio', { name: 'USD' }))
      await user.click(save())
      expect(
        await screen.findByText('Es demasiado largo (máximo 120 caracteres).'),
      ).toBeVisible()
      expect(await nameField()).toHaveValue('Mi cocina')
      expect(screen.getByRole('radio', { name: 'USD' })).toBeChecked()
      expect(within(customerGroup()).getByText('Juan Pérez')).toBeVisible()
      expect(save()).toBeEnabled()
    })

    it('words a server rejection of the name with the configured project, in its gender', async () => {
      const user = userEvent.setup()
      serveProjects({
        projects: [],
        createAnswer: () =>
          problemResponse('validation_failed', 422, {
            errors: [{ field: 'name', code: 'required' }],
          }),
      })
      server.use(
        http.get(`${base}/settings/labels`, () =>
          HttpResponse.json(buildRenamedLabels()),
        ),
      )
      renderApp(['/projects/new'])
      await user.type(
        await screen.findByRole('textbox', { name: 'Nombre de la obra' }),
        'Casa',
      )
      const group = await screen.findByRole('group', { name: 'Comitente' })
      await user.click(
        await within(group).findByRole('button', { name: /Juan Pérez/u }),
      )
      await user.click(save())
      expect(
        await screen.findByText('Escribí el nombre de la obra.'),
      ).toBeVisible()
    })

    it('asks to choose the customer again when the server refuses the reference, without saying why', async () => {
      const user = userEvent.setup()
      serveProjects({
        projects: [],
        createAnswer: () =>
          problemResponse('validation_failed', 422, {
            errors: [{ field: 'customer_id', code: 'invalid_value' }],
          }),
      })
      renderApp(['/projects/new'])
      await fill(user, 'Mi cocina')
      await user.click(save())
      expect(await screen.findByText('Revisá este dato.')).toBeVisible()
      expect(await nameField()).toHaveValue('Mi cocina')
      expect(
        within(customerGroup()).getByRole('searchbox', {
          name: 'Buscar cliente',
        }),
      ).toBeVisible()
    })

    it.each([
      ['not found', problemResponse('not_found', 404)],
      ['invalid state', problemResponse('invalid_state', 409)],
    ])(
      'shows a neutral message for a %s reference and keeps the form',
      async (_label, answer) => {
        const user = userEvent.setup()
        serveProjects({ projects: [], createAnswer: () => answer })
        renderApp(['/projects/new'])
        await fill(user, 'Mi cocina')
        await user.click(save())
        expect(
          await screen.findByText('No pudimos guardar los datos.'),
        ).toBeVisible()
        expect(await nameField()).toHaveValue('Mi cocina')
        expect(screen.queryByText(/otra empresa|rol|tenant/iu)).toBeNull()
      },
    )

    it('sends a new request id after a known rejection', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({
        projects: [],
        createAnswer: (_body, attempt) =>
          attempt === 1 ? problemResponse('invalid_state', 409) : undefined,
      })
      renderApp(['/projects/new'])
      await fill(user)
      await user.click(save())
      await screen.findByText('No pudimos guardar los datos.')
      await user.click(save())
      await screen.findByRole('heading', { level: 1, name: /P-0001/u })
      expect(server_.creates[0]!.request_id).not.toBe(
        server_.creates[1]!.request_id,
      )
    })
  })

  describe('while saving and after an uncertain answer', () => {
    it('sends one request on a double click and blocks the controls', async () => {
      const held = gate()
      const user = userEvent.setup()
      const server_ = serveProjects({
        projects: [],
        createAnswer: async () => {
          await held.opened
          return undefined
        },
      })
      renderApp(['/projects/new'])
      await fill(user)
      await user.dblClick(save())
      expect(
        await screen.findByRole('button', { name: 'Guardando…' }),
      ).toBeDisabled()
      expect(await nameField()).toHaveAttribute('readonly')
      expect(server_.creates).toHaveLength(1)
      held.open()
      await screen.findByRole('heading', { level: 1, name: /P-0001/u })
      expect(server_.creates).toHaveLength(1)
    })

    it('keeps the same request and body when the answer was lost and the same send is retried', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({
        projects: [],
        createAnswer: (_body, attempt) =>
          attempt === 1 ? HttpResponse.error() : undefined,
      })
      renderApp(['/projects/new'])
      await fill(user, 'Mi cocina')
      await user.click(save())
      expect(
        await screen.findByText('No pudimos confirmar si se guardó.'),
      ).toBeVisible()
      // Nothing can be edited into a new alta behind the person's back.
      expect(screen.queryByRole('button', { name: 'Guardar' })).toBeNull()
      await user.click(
        screen.getByRole('button', { name: 'Reintentar el mismo envío' }),
      )
      await screen.findByRole('heading', {
        level: 1,
        name: 'P-0001 · Mi cocina',
      })
      expect(server_.creates).toHaveLength(2)
      expect(server_.creates[1]).toEqual(server_.creates[0])
      expect(server_.projects).toHaveLength(1)
    })

    it('treats a 503 as uncertain too, and lets the person discard the attempt knowing the risk', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({
        projects: [],
        createAnswer: (_body, attempt) =>
          attempt === 1
            ? problemResponse('service_unavailable', 503)
            : undefined,
      })
      renderApp(['/projects/new'])
      await fill(user)
      await user.click(save())
      expect(
        await screen.findByText('No pudimos confirmar si se guardó.'),
      ).toBeVisible()
      expect(
        screen.getByText(
          /Si lo editás y guardás de nuevo, puede quedar duplicado/u,
        ),
      ).toBeVisible()
      await user.click(
        screen.getByRole('button', { name: 'Editar este envío' }),
      )
      await user.type(await nameField(), ' 2')
      await user.click(save())
      await screen.findByRole('heading', {
        level: 1,
        name: /Cocina integral 2/u,
      })
      expect(server_.creates[1]!.request_id).not.toBe(
        server_.creates[0]!.request_id,
      )
    })
  })

  describe('the way back to the list', () => {
    const existing = [
      buildProject({ id: projectUuid(1), number: 'P-0001', name: 'Cocina' }),
    ]
    const searched = async (user: ReturnType<typeof userEvent.setup>) => {
      serveProjects({ projects: existing })
      const { router } = renderApp(['/projects?status=open'], {
        configureQueryClient: (client) =>
          client.setDefaultOptions({
            ...client.getDefaultOptions(),
            queries: { ...client.getDefaultOptions().queries, gcTime: 60_000 },
          }),
      })
      await screen.findByRole('link', { name: /Cocina/u })
      await user.type(
        screen.getByRole('searchbox', {
          name: 'Buscar por nombre, número o dirección',
        }),
        'coc{Enter}',
      )
      await screen.findByRole('link', { name: /Cocina/u })
      await user.click(screen.getByRole('link', { name: '+ Nuevo proyecto' }))
      return router
    }
    const backBox = () =>
      screen.findByRole('searchbox', {
        name: 'Buscar por nombre, número o dirección',
      })

    it('comes back with the search and filters after creating and opening the record', async () => {
      const user = userEvent.setup()
      const router = await searched(user)
      await fill(user, 'Cocina nueva')
      await user.click(save())
      await screen.findByRole('heading', { level: 1, name: /Cocina nueva/u })
      await user.click(screen.getByRole('link', { name: '← Proyectos' }))
      expect(await backBox()).toHaveValue('coc')
      expect(router.state.location.search).toBe('?status=open')
    })

    it.each(['← Proyectos', 'Cancelar'])(
      'comes back with the search and filters through "%s" from the form',
      async (name) => {
        const user = userEvent.setup()
        const router = await searched(user)
        await screen.findByRole('form', { name: 'Nuevo proyecto' })
        await user.click(screen.getByRole('link', { name }))
        expect(await backBox()).toHaveValue('coc')
        expect(router.state.location.search).toBe('?status=open')
      },
    )
  })

  describe('leaving', () => {
    it('asks before leaving with changes and keeps them when staying', async () => {
      const user = userEvent.setup()
      serveProjects({ projects: [] })
      const { router } = renderApp(['/projects/new'])
      await user.type(await nameField(), 'Algo')
      await user.click(screen.getByRole('link', { name: '← Proyectos' }))
      expect(
        await screen.findByRole('alertdialog', {
          name: /cambios sin guardar/u,
        }),
      ).toBeVisible()
      await user.click(screen.getByRole('button', { name: 'Quedarme' }))
      expect(await nameField()).toHaveValue('Algo')
      expect(router.state.location.pathname).toBe('/projects/new')
      await user.click(screen.getByRole('link', { name: '← Proyectos' }))
      await user.click(await screen.findByRole('button', { name: 'Salir' }))
      expect(
        await screen.findByRole('heading', { level: 1, name: 'Proyectos' }),
      ).toBeVisible()
    })

    it('leaves without asking when nothing changed, and Cancelar returns to the list', async () => {
      const user = userEvent.setup()
      serveProjects({ projects: [] })
      const { router } = renderApp(['/projects/new'])
      await nameField()
      await user.click(screen.getByRole('link', { name: 'Cancelar' }))
      expect(
        await screen.findByRole('heading', { level: 1, name: 'Proyectos' }),
      ).toBeVisible()
      expect(router.state.location.pathname).toBe('/projects')
    })

    it('never writes the draft to the browser storage', async () => {
      const user = userEvent.setup()
      serveProjects({ projects: [] })
      renderApp(['/projects/new'])
      await user.type(await nameField(), 'Secreta')
      await chooseCustomer(user)
      const everything = JSON.stringify([
        { ...localStorage },
        { ...sessionStorage },
      ])
      expect(everything).not.toContain('Secreta')
      expect(everything).not.toContain('Juan')
    })

    it('goes to the login on a 401 even with changes in the form, and does not resend', async () => {
      const user = userEvent.setup()
      const server_ = serveProjects({
        projects: [],
        createAnswer: () => problemResponse('unauthenticated', 401),
      })
      const { router } = renderApp(['/projects/new'])
      await fill(user)
      await user.click(save())
      await waitFor(() => expect(router.state.location.pathname).toBe('/login'))
      expect(server_.creates).toHaveLength(1)
      expect(screen.queryByRole('alertdialog')).toBeNull()
    })
  })

  describe('the customer', () => {
    it('preselects a valid active customer from the link, read again by id', async () => {
      serveProjects({ projects: [] })
      renderApp([`/projects/new?customer_id=${laura().id}`])
      await nameField()
      expect(
        await within(customerGroup()).findByText('Laura Díaz'),
      ).toBeVisible()
      expect(
        within(customerGroup()).getByRole('button', {
          name: 'Cambiar cliente',
        }),
      ).toBeVisible()
    })

    it.each([
      ['archived', buildParty({ id: juan().id, archived: true })],
      [
        'without the customer role',
        buildParty({
          id: juan().id,
          roles: [{ role: 'supplier', reference_pay: null }],
        }),
      ],
    ])(
      'does not keep a %s customer as the selection',
      async (_label, party) => {
        serveProjects({ projects: [], customers: [party] })
        server.use(
          http.get(`${base}/parties/${party.id}`, () =>
            HttpResponse.json(party),
          ),
        )
        renderApp([`/projects/new?customer_id=${party.id}`])
        await nameField()
        await waitFor(() =>
          expect(
            within(customerGroup()).getByRole('searchbox', {
              name: 'Buscar cliente',
            }),
          ).toBeVisible(),
        )
        expect(
          within(customerGroup()).queryByText(party.name, { selector: 'p' }),
        ).toBeNull()
      },
    )

    it('searches with the settled term and shows contact hints to tell people apart', async () => {
      const user = userEvent.setup()
      serveProjects({ projects: [], customers: [juan(), laura()] })
      renderApp(['/projects/new'])
      await nameField()
      const group = customerGroup()
      expect(await within(group).findByText('11 4567-8901')).toBeVisible()
      await user.type(
        within(group).getByRole('searchbox', { name: 'Buscar cliente' }),
        'laura{Enter}',
      )
      await waitFor(() =>
        expect(
          within(group).queryByRole('button', { name: /Juan Pérez/u }),
        ).toBeNull(),
      )
      await user.click(
        await within(group).findByRole('button', { name: /Laura Díaz/u }),
      )
      expect(within(group).getByText('Laura Díaz')).toBeVisible()
      expect(
        within(group).getByRole('button', { name: 'Cambiar cliente' }),
      ).toHaveFocus()
    })

    it('says there are none and points to Agenda in another tab, without personal data in the link', async () => {
      serveProjects({ projects: [], customers: [] })
      renderApp(['/projects/new'])
      await nameField()
      expect(
        await within(customerGroup()).findByText('No encontramos clientes.'),
      ).toBeVisible()
      const link = within(customerGroup()).getByRole('link', {
        name: 'Cargar cliente en Agenda (otra pestaña)',
      })
      expect(link).toHaveAttribute('href', '/parties/new?role=customer')
      expect(link).toHaveAttribute('target', '_blank')
      expect(link).toHaveAttribute('rel', 'noopener noreferrer')
      expect(
        screen.getByRole('button', { name: 'Actualizar clientes' }),
      ).toBeVisible()
    })

    it('reloads customers on demand and keeps what was typed in the project', async () => {
      const user = userEvent.setup()
      const customers = [juan()]
      serveProjects({ projects: [], customers })
      renderApp(['/projects/new'])
      await user.type(await nameField(), 'Casa nueva')
      await within(customerGroup()).findByRole('button', {
        name: /Juan Pérez/u,
      })
      customers.push(laura())
      await user.click(
        screen.getByRole('button', { name: 'Actualizar clientes' }),
      )
      expect(
        await within(customerGroup()).findByRole('button', {
          name: /Laura Díaz/u,
        }),
      ).toBeVisible()
      expect(await nameField()).toHaveValue('Casa nueva')
    })

    it('limits the customer search to 100 code points', async () => {
      const user = userEvent.setup()
      const requests: string[] = []
      serveProjects({ projects: [] })
      server.use(
        http.get(`${base}/parties`, ({ request }) => {
          requests.push(new URL(request.url).searchParams.get('q') ?? '')
          return undefined
        }),
      )
      renderApp(['/projects/new'])
      await nameField()
      const box = await within(customerGroup()).findByRole('searchbox')
      await user.click(box)
      await user.paste('🏠'.repeat(100))
      expect(Array.from((box as HTMLInputElement).value)).toHaveLength(100)
      await user.paste('🏠')
      expect(Array.from((box as HTMLInputElement).value)).toHaveLength(100)
      await user.clear(box)
      await user.paste('ñ'.repeat(130))
      await waitFor(() =>
        expect(requests.some((q) => Array.from(q).length === 100)).toBe(true),
      )
      expect(requests.every((q) => Array.from(q).length <= 100)).toBe(true)
    })

    describe('more customers after a failed page', () => {
      const failFirst = (empty: boolean) => {
        let failed = false
        return ({ request }: { request: Request }) => {
          if (new URL(request.url).searchParams.get('offset') !== '20')
            return undefined
          if (!failed) {
            failed = true
            return problemResponse('internal', 503)
          }
          return empty
            ? HttpResponse.json({ items: [], has_more: false })
            : undefined
        }
      }

      it.each([
        ['brings customers', false, 25],
        ['brings nothing new', true, 21],
      ])(
        'keeps the focus inside the picker when the retry %s',
        async (_l, empty, total) => {
          const user = userEvent.setup()
          serveProjects({ projects: [], customers: generatedParties(total) })
          server.use(http.get(`${base}/parties`, failFirst(empty)))
          renderApp(['/projects/new'])
          await nameField()
          await user.click(
            await within(customerGroup()).findByRole('button', {
              name: 'Ver más clientes',
            }),
          )
          await user.click(
            await within(customerGroup()).findByRole('button', {
              name: 'Reintentar',
            }),
          )
          await waitFor(() =>
            expect(customerGroup().contains(document.activeElement)).toBe(true),
          )
          expect(document.body).not.toHaveFocus()
        },
      )
    })

    it('shows a retry of its own when customers cannot be read, without losing the form', async () => {
      const user = userEvent.setup()
      serveProjects({ projects: [] })
      let failing = true
      server.use(
        http.get(`${base}/parties`, () =>
          failing
            ? problemResponse('internal', 500)
            : HttpResponse.json({ items: [], has_more: false }),
        ),
      )
      renderApp(['/projects/new'])
      await user.type(await nameField(), 'Casa')
      expect(
        await within(customerGroup()).findByText(
          'Algo salió mal de nuestro lado.',
        ),
      ).toBeVisible()
      failing = false
      await user.click(
        within(customerGroup()).getByRole('button', { name: 'Reintentar' }),
      )
      expect(
        await within(customerGroup()).findByText('No encontramos clientes.'),
      ).toBeVisible()
      expect(await nameField()).toHaveValue('Casa')
    })
  })

  it('still lets the person save when the stage list cannot be read', async () => {
    const user = userEvent.setup()
    const server_ = serveProjects({ projects: [] })
    server.use(
      http.get(`${base}/stages`, () => problemResponse('internal', 500)),
    )
    renderApp(['/projects/new'])
    expect(
      await screen.findByText('La etapa inicial se asigna al guardar.'),
    ).toBeVisible()
    await fill(user)
    await user.click(save())
    await screen.findByRole('heading', { level: 1, name: /P-0001/u })
    expect(server_.creates).toHaveLength(1)
  })

  it('names the first stage by position, whatever its name', async () => {
    const stages = genericStages().map((stage, index) => ({
      ...stage,
      name: index === 0 ? 'Ganado' : stage.name,
    }))
    serveProjects({ projects: [], stages })
    renderApp(['/projects/new'])
    expect(
      await screen.findByText(
        'Comienza en «Ganado». El número se asigna al guardar.',
      ),
    ).toBeVisible()
  })

  it('shows the forbidden state when the server refuses and the session no longer has the permission', async () => {
    const user = userEvent.setup()
    const session = buildSessionInfo({
      user: buildCurrentUser({ role: 'operator', email_verified: true }),
      permissions: ['customers.manage'],
    })
    serveProjects({
      session,
      projects: [buildProject()],
      createAnswer: () => problemResponse('forbidden', 403),
    })
    server.use(
      http.get(`${base}/tenant`, () => HttpResponse.json(buildTenant())),
    )
    renderApp(['/projects/new'])
    await fill(user)
    await user.click(save())
    expect(
      await screen.findByRole('heading', {
        name: 'No tenés acceso a esta sección',
      }),
    ).toBeVisible()
  })
})
