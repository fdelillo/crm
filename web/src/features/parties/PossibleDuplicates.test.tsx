import { act, fireEvent, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type {
  Party,
  PartyCreate,
  PossibleDuplicate,
  PossibleDuplicates,
  PossibleDuplicatesQuery,
} from '@/api/types'
import { base } from '@/test/company'
import { gate } from '@/test/gate'
import { server } from '@/test/msw/server'
import { renderApp } from '@/test/renderApp'
import {
  adminPartySession,
  buildParty,
  operatorPartySession,
  servePossibleDuplicates,
} from '@/test/parties'

const partyUrl = `${base}/parties`
const duplicatesUrl = `${partyUrl}/possible-duplicates`

function prepareDuplicates(
  options: {
    response?:
      | PossibleDuplicates
      | ((probe: PossibleDuplicatesQuery) => PossibleDuplicates)
    onCreate?: (body: PartyCreate) => Party
    duplicateGate?: ReturnType<typeof gate>
    operator?: boolean
  } = {},
) {
  const probes: PossibleDuplicatesQuery[] = []
  const finished: PossibleDuplicatesQuery[] = []
  const creates: PartyCreate[] = []
  let sessionReads = 0
  let created = buildParty()
  server.use(
    http.get(`${base}/me`, () => {
      sessionReads += 1
      return HttpResponse.json(
        options.operator ? operatorPartySession() : adminPartySession(),
      )
    }),
    http.get(`${base}/tenant`, () =>
      HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
    ),
    http.post(duplicatesUrl, async ({ request }) => {
      const probe = (await request.json()) as PossibleDuplicatesQuery
      probes.push(probe)
      if (options.duplicateGate) await options.duplicateGate.opened
      const response =
        typeof options.response === 'function'
          ? options.response(probe)
          : options.response
      finished.push(probe)
      return HttpResponse.json(
        response ?? { matches: [], hidden_match_count: 0 },
      )
    }),
    http.post(partyUrl, async ({ request }) => {
      const body = (await request.json()) as PartyCreate
      creates.push(body)
      created = options.onCreate?.(body) ?? buildParty({ name: body.name })
      return HttpResponse.json(created, { status: 201 })
    }),
    http.get(`${base}/parties/:partyId`, () => HttpResponse.json(created)),
  )
  return { probes, finished, creates, sessionReads: () => sessionReads }
}

// T-003-F301 (003/BR-F11, BR-F12, INV-F7, INV-F10, DD-F9): exercise C-06 through HTTP and accessible UI.
describe('aviso de posibles duplicados', () => {
  beforeEach(() => vi.useRealTimers())

  it('debounces comparable values, normalizes them, flushes on blur, and renders a visible match', async () => {
    const { probes } = prepareDuplicates({
      response: {
        matches: [
          {
            party: {
              id: '0199bada-0000-7000-8000-000000000001',
              name: 'Juan Pérez',
              kind: 'person',
              roles: ['customer'],
              primary_phone: {
                number: '11 4567-8901',
                label: 'Celular',
                whatsapp_number: '5491145678901',
              },
              email: 'juan@example.test',
              archived: false,
            },
            matched_on: ['phone'],
          },
        ],
        hidden_match_count: 0,
      },
    })
    renderApp(['/parties/new?role=customer'])
    const phone = await screen.findByRole('textbox', {
      name: 'Teléfono 1 · Principal',
    })
    vi.useFakeTimers()
    fireEvent.change(phone, { target: { value: '11 4567-8901' } })
    await act(async () => vi.advanceTimersByTime(599))
    expect(probes).toHaveLength(0)
    await act(async () => vi.advanceTimersByTime(1))
    vi.useRealTimers()
    expect(
      await screen.findByRole('heading', { name: 'Posibles duplicados' }),
    ).toBeInTheDocument()
    expect(probes).toEqual([{ phones: ['1145678901'] }])
    expect(screen.getByText('Juan Pérez')).toBeInTheDocument()
    expect(screen.getByText('Cliente · Mismo teléfono')).toBeInTheDocument()
    expect(screen.getByText('11 4567-8901')).toBeInTheDocument()
    const notice = screen.getByRole('region', { name: 'Posibles duplicados' })
    const save = screen.getByRole('button', { name: 'Guardar' })
    expect(
      notice.compareDocumentPosition(save) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy()
    expect(screen.getByRole('link', { name: 'Ver ficha' })).toHaveAttribute(
      'href',
      '/parties/0199bada-0000-7000-8000-000000000001',
    )
    const announcement =
      'Encontramos 1 posible duplicado antes del botón Guardar.'
    expect(
      screen
        .getAllByRole('status')
        .some((region) => region.textContent === announcement),
    ).toBe(true)
    expect(screen.getAllByText(announcement)).toHaveLength(1)
  })

  it('flushes on blur, avoids requests for the same normalized key, and reports hidden matches without revealing details', async () => {
    const { probes } = prepareDuplicates({
      operator: true,
      response: { matches: [], hidden_match_count: 1 },
    })
    renderApp(['/parties/new?role=customer'])
    const phone = await screen.findByRole('textbox', {
      name: 'Teléfono 1 · Principal',
    })
    fireEvent.change(phone, { target: { value: '11 4567-8901' } })
    fireEvent.blur(phone)
    await waitFor(() => expect(probes).toHaveLength(1))
    expect(probes).toEqual([{ phones: ['1145678901'] }])
    const hiddenMatchText =
      'Además, hay 1 coincidencia con alguien que no ves en tu agenda. Si creés que es la misma persona o empresa, consultá con un administrador.'
    expect(await screen.findAllByText(hiddenMatchText)).toHaveLength(2)
    expect(screen.getAllByText(hiddenMatchText)).toHaveLength(2)
    expect(
      screen
        .getAllByRole('status')
        .some((region) => region.textContent === hiddenMatchText),
    ).toBe(true)
    expect(screen.queryByText(/Empleado|Socio|Juan|Rosa/u)).toBeNull()
  })

  it('shows visible customer matches to an operator alongside the neutral hidden count', async () => {
    const response: PossibleDuplicates = {
      matches: [
        {
          party: {
            id: '0199bada-0000-7000-8000-000000000003',
            name: 'Cliente visible',
            kind: 'person',
            roles: ['customer', 'employee'],
            primary_phone: {
              number: '11 4567-8901',
              label: null,
              whatsapp_number: null,
            },
            email: null,
            archived: false,
          },
          matched_on: ['phone'],
        },
      ],
      hidden_match_count: 1,
    }
    prepareDuplicates({
      operator: true,
      response,
    })
    servePossibleDuplicates({ session: operatorPartySession(), response })
    renderApp(['/parties/new?role=customer'])
    fireEvent.change(
      await screen.findByRole('textbox', { name: 'Teléfono 1 · Principal' }),
      { target: { value: '11 4567-8901' } },
    )
    fireEvent.blur(
      screen.getByRole('textbox', { name: 'Teléfono 1 · Principal' }),
    )

    expect(await screen.findByText('Cliente visible')).toBeInTheDocument()
    expect(screen.getByText('Cliente · Mismo teléfono')).toBeInTheDocument()
    expect(
      screen.getAllByText(
        'Además, hay 1 coincidencia con alguien que no ves en tu agenda. Si creés que es la misma persona o empresa, consultá con un administrador.',
      ),
    ).toHaveLength(2)
    expect(screen.queryByText(/Empleado|Socio|Oculto/u)).toBeNull()
  })

  it('keeps the previous match while refreshing and ignores an older response that arrives last', async () => {
    const olderGate = gate()
    const newerGate = gate()
    let olderResponseFinished!: () => void
    const olderResponseFinishedPromise = new Promise<void>((resolve) => {
      olderResponseFinished = resolve
    })
    let newerResponseFinished!: () => void
    const newerResponseFinishedPromise = new Promise<void>((resolve) => {
      newerResponseFinished = resolve
    })
    const requestsStarted: Array<() => void> = []
    const started = [0, 1, 2].map(
      () =>
        new Promise<void>((resolve) => {
          requestsStarted.push(resolve)
        }),
    )
    let requestIndex = 0
    const oldMatch: PossibleDuplicate = {
      party: {
        id: '0199bada-0000-7000-8000-000000000011',
        name: 'Coincidencia anterior',
        kind: 'person',
        roles: ['customer'],
        primary_phone: {
          number: '11 1111-1111',
          label: null,
          whatsapp_number: null,
        },
        email: null,
        archived: false,
      },
      matched_on: ['phone'],
    }
    const newMatch: PossibleDuplicate = {
      ...oldMatch,
      party: {
        ...oldMatch.party,
        id: '0199bada-0000-7000-8000-000000000012',
        name: 'Coincidencia nueva',
      },
    }
    const staleMatch: PossibleDuplicate = {
      ...oldMatch,
      party: {
        ...oldMatch.party,
        id: '0199bada-0000-7000-8000-000000000013',
        name: 'Respuesta obsoleta',
      },
    }
    server.use(
      http.get(`${base}/me`, () => HttpResponse.json(adminPartySession())),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
      http.post(duplicatesUrl, async () => {
        const index = requestIndex++
        const requestStarted = requestsStarted[index]
        if (!requestStarted) throw new Error('Unexpected duplicate request')
        requestStarted()
        try {
          if (index === 1) await olderGate.opened
          if (index === 2) await newerGate.opened
          return HttpResponse.json({
            matches: [
              index === 1 ? staleMatch : index === 2 ? newMatch : oldMatch,
            ],
            hidden_match_count: 0,
          })
        } finally {
          if (index === 1) olderResponseFinished()
          if (index === 2) newerResponseFinished()
        }
      }),
    )

    try {
      renderApp(['/parties/new?role=customer'])
      const phone = await screen.findByRole('textbox', {
        name: 'Teléfono 1 · Principal',
      })
      fireEvent.change(phone, { target: { value: '11 1111-1111' } })
      await started[0]
      expect(
        await screen.findByText('Coincidencia anterior'),
      ).toBeInTheDocument()

      fireEvent.change(phone, { target: { value: '11 2222-2222' } })
      await started[1]
      const notice = screen.getByRole('region', { name: 'Posibles duplicados' })
      expect(notice).toHaveAttribute('aria-busy', 'true')
      expect(
        within(notice).getByText('Coincidencia anterior'),
      ).toBeInTheDocument()

      fireEvent.change(phone, { target: { value: '11 3333-3333' } })
      await started[2]
      newerGate.open()
      await newerResponseFinishedPromise
      expect(await screen.findByText('Coincidencia nueva')).toBeInTheDocument()
      await waitFor(() =>
        expect(notice).not.toHaveAttribute('aria-busy', 'true'),
      )

      olderGate.open()
      await olderResponseFinishedPromise
      expect(within(notice).getByText('Coincidencia nueva')).toBeInTheDocument()
      expect(within(notice).queryByText('Respuesta obsoleta')).toBeNull()
      expect(notice).not.toHaveAttribute('aria-busy', 'true')
    } finally {
      olderGate.open()
      newerGate.open()
      vi.useRealTimers()
    }
  })

  it('lets save proceed while duplicate lookup is pending and when it fails', async () => {
    const responseGate = gate()
    let requestStarted!: () => void
    const requestStartedPromise = new Promise<void>((resolve) => {
      requestStarted = resolve
    })
    let finishResponse!: () => void
    const responseFinished = new Promise<void>((resolve) => {
      finishResponse = resolve
    })
    const user = userEvent.setup()
    const { creates, probes } = prepareDuplicates({
      duplicateGate: responseGate,
    })
    server.use(
      http.post(duplicatesUrl, async ({ request }) => {
        await request.json()
        probes.push({ phones: ['1145678901'] })
        requestStarted()
        try {
          await responseGate.opened
          return HttpResponse.json({ matches: [], hidden_match_count: 0 })
        } finally {
          finishResponse()
        }
      }),
    )
    try {
      renderApp(['/parties/new?role=customer'])
      await user.type(
        await screen.findByRole('textbox', { name: 'Nombre o razón social' }),
        'Ana Ruiz',
      )
      const phone = screen.getByRole('textbox', {
        name: 'Teléfono 1 · Principal',
      })
      await user.type(phone, '11 4567-8901')
      await user.tab()
      await waitFor(() =>
        expect(screen.getByRole('button', { name: 'Guardar' })).toBeEnabled(),
      )
      await user.click(screen.getByRole('button', { name: 'Guardar' }))
      await waitFor(() => expect(creates).toHaveLength(1))
      expect(
        await screen.findByRole('heading', { name: 'Ana Ruiz' }),
      ).toBeInTheDocument()
    } finally {
      responseGate.open()
      if (probes.length > 0) {
        await requestStartedPromise
        await responseFinished
      }
    }
  })

  it('shows a retryable neutral error and still allows save', async () => {
    const user = userEvent.setup()
    const creates: PartyCreate[] = []
    server.use(
      http.get(`${base}/me`, () => HttpResponse.json(adminPartySession())),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
      http.post(duplicatesUrl, () => HttpResponse.json({}, { status: 503 })),
      http.post(partyUrl, async ({ request }) => {
        creates.push((await request.json()) as PartyCreate)
        return HttpResponse.json(buildParty(), { status: 201 })
      }),
      http.get(`${base}/parties/:partyId`, () =>
        HttpResponse.json(buildParty()),
      ),
    )
    renderApp(['/parties/new?role=customer'])
    await user.type(
      await screen.findByRole('textbox', { name: 'Nombre o razón social' }),
      'Ana Ruiz',
    )
    await user.type(
      screen.getByRole('textbox', { name: 'Teléfono 1 · Principal' }),
      '11 4567-8901',
    )
    await waitFor(() =>
      expect(
        screen.getByText('No pudimos comprobar si ya está en la agenda.'),
      ).toBeInTheDocument(),
    )
    await user.click(screen.getByRole('button', { name: 'Guardar' }))
    await waitFor(() => expect(creates).toHaveLength(1))
  })

  it('does not query each of five invalid criteria before or after the debounce, then queries valid email', async () => {
    const { probes, finished } = prepareDuplicates()
    renderApp(['/parties/new?role=customer'])
    const phone = await screen.findByRole('textbox', {
      name: 'Teléfono 1 · Principal',
    })
    await act(async () => vi.useFakeTimers())
    fireEvent.click(screen.getByRole('button', { name: 'Más datos' }))
    const email = screen.getByRole('textbox', { name: 'Email' })
    const taxId = screen.getByRole('textbox', { name: 'CUIT o DNI' })
    const invalidCases = [
      { field: phone, value: '11 45' },
      { field: phone, value: '12345' },
      { field: email, value: 'ana@' },
      { field: taxId, value: '123456' },
      { field: taxId, value: '12AB3456' },
    ]
    for (const { field, value } of invalidCases) {
      fireEvent.change(field, { target: { value } })
      await act(async () => vi.advanceTimersByTime(599))
      expect(probes).toHaveLength(0)
      await act(async () => vi.advanceTimersByTime(1))
      expect(probes).toHaveLength(0)
      fireEvent.change(field, { target: { value: '' } })
      await act(async () => vi.advanceTimersByTime(600))
      expect(probes).toHaveLength(0)
    }
    vi.useRealTimers()
    fireEvent.change(email, { target: { value: 'ana@example.test' } })
    await waitFor(() => expect(probes).toHaveLength(1))
    expect(probes).toEqual([{ email: 'ana@example.test' }])
    await waitFor(() => expect(finished).toHaveLength(1))
  })

  it('describes combined criteria, marks archived matches, and offers restore when permitted', async () => {
    const user = userEvent.setup()
    prepareDuplicates({
      response: {
        matches: [
          {
            party: {
              ...buildParty(),
              roles: ['customer'],
              primary_phone: null,
              archived: true,
            },
            matched_on: ['phone', 'email'],
          },
        ],
        hidden_match_count: 0,
      },
    })
    renderApp(['/parties/new?role=customer'])
    await user.type(
      await screen.findByRole('textbox', { name: 'Teléfono 1 · Principal' }),
      '11 4567-8901',
    )
    expect(
      await screen.findByRole('heading', { name: 'Posibles duplicados' }),
    ).toBeInTheDocument()
    expect(screen.getByText('Archivado')).toBeInTheDocument()
    expect(
      screen.getByText(/Cliente · Mismo teléfono y mismo email/u),
    ).toBeInTheDocument()
    expect(
      screen.getByRole('button', { name: 'Restaurar y abrir' }),
    ).toBeInTheDocument()
  })

  // T-003-F501 (003/BR-F13, DD-F20, INV-F9): restore and open replaces the form only after an explicit confirmation.
  it('confirms restoring an archived duplicate, then opens its saved ficha', async () => {
    const duplicateId = '0199bada-0000-7000-8000-000000000009'
    const restoredParty = buildParty({
      id: duplicateId,
      name: 'J. Perez',
      archived: false,
    })
    prepareDuplicates({
      response: {
        matches: [
          {
            party: {
              ...restoredParty,
              roles: ['customer'],
              archived: true,
              primary_phone: null,
            },
            matched_on: ['phone'],
          },
        ],
        hidden_match_count: 0,
      },
    })
    const restores: string[] = []
    server.use(
      http.post(`${base}/parties/:partyId/restore`, ({ params }) => {
        restores.push(String(params.partyId))
        return HttpResponse.json(restoredParty)
      }),
      http.get(`${base}/parties/:partyId`, () =>
        HttpResponse.json(restoredParty),
      ),
    )
    const user = userEvent.setup()
    const { router } = renderApp(['/parties', '/parties/new?role=customer'])
    const phone = await screen.findByRole('textbox', {
      name: 'Teléfono 1 · Principal',
    })
    await user.type(phone, '11 4567-8901')
    await user.click(
      await screen.findByRole('button', { name: 'Restaurar y abrir' }),
    )
    expect(
      await screen.findByRole('alertdialog', {
        name: '¿Restaurar a «J. Perez» y descartar lo que cargaste?',
      }),
    ).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Restaurar y abrir' }))
    expect(
      await screen.findByRole('heading', { name: 'J. Perez' }),
    ).toBeInTheDocument()
    expect(restores).toEqual([duplicateId])
    expect(router.state.location.pathname).toBe(`/parties/${duplicateId}`)
    expect(
      await screen.findByText('Restauraste a «J. Perez». Revisá sus datos.'),
    ).toBeInTheDocument()
    await router.navigate(-1)
    expect(router.state.location.pathname).toBe('/parties')
  })

  // T-003-F501 (003/BR-F13): each archived row must restore the party selected in that row.
  it('restores the archived duplicate from the selected row', async () => {
    const firstId = '0199bada-0000-7000-8000-000000000011'
    const secondId = '0199bada-0000-7000-8000-000000000012'
    const candidates = [
      { id: firstId, name: 'Primera archivada' },
      { id: secondId, name: 'Segunda archivada' },
    ]
    const restores: string[] = []
    prepareDuplicates({
      response: {
        matches: candidates.map(({ id, name }) => ({
          party: {
            ...buildParty({ id, name, archived: true }),
            roles: ['customer'],
            primary_phone: null,
          },
          matched_on: ['phone'],
        })),
        hidden_match_count: 0,
      },
    })
    server.use(
      http.post(`${base}/parties/:partyId/restore`, ({ params }) => {
        const partyId = String(params.partyId)
        restores.push(partyId)
        const candidate = candidates.find(({ id }) => id === partyId)!
        return HttpResponse.json(buildParty({ ...candidate, archived: false }))
      }),
      http.get(`${base}/parties/:partyId`, ({ params }) => {
        const candidate = candidates.find(
          ({ id }) => id === String(params.partyId),
        )!
        return HttpResponse.json(buildParty({ ...candidate, archived: false }))
      }),
    )
    const user = userEvent.setup()
    const { router } = renderApp(['/parties/new?role=customer'])
    await user.type(
      await screen.findByRole('textbox', { name: 'Teléfono 1 · Principal' }),
      '11 4567-8901',
    )
    const rows = await screen.findAllByRole('listitem')
    await user.click(
      within(rows[1]!).getByRole('button', { name: 'Restaurar y abrir' }),
    )
    expect(
      await screen.findByRole('alertdialog', {
        name: '¿Restaurar a «Segunda archivada» y descartar lo que cargaste?',
      }),
    ).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Restaurar y abrir' }))
    await screen.findByRole('heading', { name: 'Segunda archivada' })
    expect(restores).toEqual([secondId])
    expect(router.state.location.pathname).toBe(`/parties/${secondId}`)
  })

  // T-003-F501 (003/BR-F13, INV-F10): a hidden role denied by the backend stays neutral and preserves edits.
  it('keeps the form and moves focus to a neutral notice after a hidden-role restore is forbidden', async () => {
    const duplicateId = '0199bada-0000-7000-8000-000000000007'
    const match = {
      party: {
        id: duplicateId,
        name: 'Rosa Medina',
        kind: 'person' as const,
        roles: ['customer' as const],
        primary_phone: {
          number: '11 5550-0199',
          label: null,
          whatsapp_number: null,
        },
        email: 'rosa@example.test',
        archived: true,
      },
      matched_on: ['phone' as const],
    }
    const { probes, creates, sessionReads } = prepareDuplicates({
      operator: true,
      response: { matches: [match], hidden_match_count: 0 },
    })
    server.use(
      http.post(`${base}/parties/${duplicateId}/restore`, () =>
        HttpResponse.json(
          {
            type: '/problems/forbidden',
            status: 403,
            title: 'Forbidden',
            code: 'forbidden',
          },
          {
            status: 403,
            headers: { 'Content-Type': 'application/problem+json' },
          },
        ),
      ),
    )
    const user = userEvent.setup()
    renderApp(['/parties/new?role=customer'])
    await user.type(
      await screen.findByRole('textbox', { name: 'Nombre o razón social' }),
      'Rosa cargada',
    )
    const phone = await screen.findByRole('textbox', {
      name: 'Teléfono 1 · Principal',
    })
    await user.type(phone, '11 5550-0199')
    const email = await screen.findByRole('textbox', { name: 'Email' })
    await user.type(email, 'cargado@example.test')
    await user.click(screen.getByRole('button', { name: 'Más datos' }))
    const notes = await screen.findByRole('textbox', { name: 'Notas' })
    await user.type(notes, 'Dato adicional cargado')
    await user.click(
      await screen.findByRole('button', { name: 'Restaurar y abrir' }),
    )
    await user.click(screen.getByRole('button', { name: 'Restaurar y abrir' }))
    const notice = await screen.findByText(
      'No podés restaurar a esta persona o empresa.',
    )
    expect(document.activeElement?.textContent).toContain(
      'No podés restaurar a esta persona o empresa.',
    )
    expect(document.activeElement?.textContent).toContain(
      'Pedíselo a un administrador.',
    )
    expect(notice).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Ver ficha' })).toHaveAttribute(
      'href',
      `/parties/${duplicateId}`,
    )
    expect(
      screen.getByRole('textbox', { name: 'Nombre o razón social' }),
    ).toHaveValue('Rosa cargada')
    expect(phone).toHaveValue('11 5550-0199')
    expect(email).toHaveValue('cargado@example.test')
    expect(notes).toHaveValue('Dato adicional cargado')
    expect(screen.getByRole('button', { name: 'Guardar' })).toBeInTheDocument()
    expect(
      screen.queryByText(/empleado|socio|otro rol/i),
    ).not.toBeInTheDocument()
    await user.click(screen.getByRole('link', { name: 'Agenda' }))
    expect(
      await screen.findByRole('alertdialog', {
        name: 'Tenés cambios sin guardar. ¿Salir igual?',
      }),
    ).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Quedarme' }))
    expect(notes).toHaveValue('Dato adicional cargado')
    expect(phone).toHaveValue('11 5550-0199')
    expect(
      screen.queryByText('No tenés permiso para hacer esto.'),
    ).not.toBeInTheDocument()
    await waitFor(() => expect(sessionReads()).toBeGreaterThan(1))
    await user.clear(email)
    await user.type(email, 'otro@example.test')
    await waitFor(() => expect(probes).toHaveLength(2))
    expect(
      screen.queryByRole('button', { name: 'Restaurar y abrir' }),
    ).not.toBeInTheDocument()
    expect(
      screen.getByText('No podés restaurar a esta persona o empresa.'),
    ).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Guardar' }))
    await screen.findByRole('heading', { name: 'Rosa cargada' })
    expect(creates).toHaveLength(1)
  })

  // T-003-F501 (003/BR-F13, INV-F9): retryable restore failures preserve the form and return focus to the action.
  it('keeps the form and restore action available after a service error', async () => {
    const duplicateId = '0199bada-0000-7000-8000-000000000013'
    const { probes } = prepareDuplicates({
      response: () =>
        probes.length === 1
          ? {
              matches: [
                {
                  party: {
                    ...buildParty({
                      id: duplicateId,
                      name: 'J. Perez',
                      archived: true,
                    }),
                    roles: ['customer'],
                    primary_phone: null,
                  },
                  matched_on: ['phone'],
                },
              ],
              hidden_match_count: 0,
            }
          : { matches: [], hidden_match_count: 0 },
    })
    server.use(
      http.post(`${base}/parties/${duplicateId}/restore`, () =>
        HttpResponse.json(
          {
            type: '/problems/service-unavailable',
            status: 503,
            title: 'Service unavailable',
            code: 'service_unavailable',
          },
          {
            status: 503,
            headers: { 'Content-Type': 'application/problem+json' },
          },
        ),
      ),
    )
    const user = userEvent.setup()
    renderApp(['/parties/new?role=customer'])
    const name = await screen.findByRole('textbox', {
      name: 'Nombre o razón social',
    })
    await user.type(name, 'Rosa cargada')
    await user.type(
      screen.getByRole('textbox', { name: 'Teléfono 1 · Principal' }),
      '11 4567-8901',
    )
    const restore = await screen.findByRole('button', {
      name: 'Restaurar y abrir',
    })
    await user.click(restore)
    await user.click(screen.getByRole('button', { name: 'Restaurar y abrir' }))
    expect(
      await screen.findByText(
        'El servicio no está disponible en este momento.',
      ),
    ).toBeInTheDocument()
    expect(name).toHaveValue('Rosa cargada')
    expect(screen.getByRole('button', { name: 'Guardar' })).toBeInTheDocument()
    expect(
      screen.getByRole('button', { name: 'Restaurar y abrir' }),
    ).toHaveFocus()
    expect(probes).toHaveLength(1)
  })

  // T-003-F501 (003/BR-F13, INV-F9): a missing duplicate is rechecked without discarding form state.
  it('rechecks duplicates after restore returns 404 and focuses the section heading', async () => {
    const duplicateId = '0199bada-0000-7000-8000-000000000014'
    const { probes } = prepareDuplicates({
      response: {
        matches: [
          {
            party: {
              ...buildParty({
                id: duplicateId,
                name: 'J. Perez',
                archived: true,
              }),
              roles: ['customer'],
              primary_phone: null,
            },
            matched_on: ['phone'],
          },
        ],
        hidden_match_count: 0,
      },
    })
    server.use(
      http.post(`${base}/parties/${duplicateId}/restore`, () =>
        HttpResponse.json(
          {
            type: '/problems/not-found',
            status: 404,
            title: 'Not found',
            code: 'not_found',
          },
          {
            status: 404,
            headers: { 'Content-Type': 'application/problem+json' },
          },
        ),
      ),
    )
    const user = userEvent.setup()
    renderApp(['/parties/new?role=customer'])
    const name = await screen.findByRole('textbox', {
      name: 'Nombre o razón social',
    })
    await user.type(name, 'Rosa cargada')
    await user.type(
      screen.getByRole('textbox', { name: 'Teléfono 1 · Principal' }),
      '11 4567-8901',
    )
    await user.click(
      await screen.findByRole('button', { name: 'Restaurar y abrir' }),
    )
    await user.click(screen.getByRole('button', { name: 'Restaurar y abrir' }))
    expect(
      await screen.findByText('No encontramos a esta persona o empresa.'),
    ).toBeInTheDocument()
    expect(name).toHaveValue('Rosa cargada')
    expect(screen.getByRole('button', { name: 'Guardar' })).toBeInTheDocument()
    await waitFor(() => expect(probes).toHaveLength(2))
    expect(
      screen.getByRole('heading', { name: 'Posibles duplicados' }),
    ).toHaveFocus()
  })

  // T-003-F501 (003/BR-F13, INV-F9): focus Save when a 404 refetch removes every duplicate.
  it('focuses Guardar after a 404 recheck removes the duplicate section', async () => {
    const duplicateId = '0199bada-0000-7000-8000-000000000015'
    const { probes } = prepareDuplicates({
      response: () =>
        probes.length === 1
          ? {
              matches: [
                {
                  party: {
                    ...buildParty({
                      id: duplicateId,
                      name: 'J. Perez',
                      archived: true,
                    }),
                    roles: ['customer'],
                    primary_phone: null,
                  },
                  matched_on: ['phone'],
                },
              ],
              hidden_match_count: 0,
            }
          : { matches: [], hidden_match_count: 0 },
    })
    server.use(
      http.post(`${base}/parties/${duplicateId}/restore`, () =>
        HttpResponse.json(
          {
            type: '/problems/not-found',
            status: 404,
            title: 'Not found',
            code: 'not_found',
          },
          {
            status: 404,
            headers: { 'Content-Type': 'application/problem+json' },
          },
        ),
      ),
    )
    const user = userEvent.setup()
    renderApp(['/parties/new?role=customer'])
    const name = await screen.findByRole('textbox', {
      name: 'Nombre o razón social',
    })
    await user.type(name, 'Rosa cargada')
    await user.type(
      screen.getByRole('textbox', { name: 'Teléfono 1 · Principal' }),
      '11 4567-8901',
    )
    await user.click(
      await screen.findByRole('button', { name: 'Restaurar y abrir' }),
    )
    await user.click(screen.getByRole('button', { name: 'Restaurar y abrir' }))
    expect(
      await screen.findByText('No encontramos a esta persona o empresa.'),
    ).toBeInTheDocument()
    await waitFor(() => expect(probes).toHaveLength(2))
    expect(
      screen.queryByRole('heading', { name: 'Posibles duplicados' }),
    ).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Guardar' })).toHaveFocus()
    expect(name).toHaveValue('Rosa cargada')
    expect(screen.getByRole('button', { name: 'Guardar' })).toBeInTheDocument()
  })

  // T-003-F501 (003/P-1): an operator cannot restore a visible supplier from duplicate results.
  it('shows only Ver ficha for an archived supplier to an operator', async () => {
    const response: PossibleDuplicates = {
      matches: [
        {
          party: {
            id: '0199bada-0000-7000-8000-000000000008',
            name: 'Vidriería Norte',
            kind: 'company',
            roles: ['supplier'],
            primary_phone: null,
            email: null,
            archived: true,
          },
          matched_on: ['phone'],
        },
      ],
      hidden_match_count: 0,
    }
    prepareDuplicates({ operator: true, response })
    renderApp(['/parties/new?role=customer'])
    fireEvent.change(
      await screen.findByRole('textbox', { name: 'Teléfono 1 · Principal' }),
      {
        target: { value: '11 4567-8901' },
      },
    )
    fireEvent.blur(
      screen.getByRole('textbox', { name: 'Teléfono 1 · Principal' }),
    )
    await screen.findByText('Vidriería Norte')
    expect(
      screen.queryByRole('button', { name: 'Restaurar y abrir' }),
    ).not.toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Ver ficha' })).toHaveAttribute(
      'href',
      `/parties/0199bada-0000-7000-8000-000000000008`,
    )
  })

  it('keeps each visible match linked to its own party row', async () => {
    const user = userEvent.setup()
    prepareDuplicates({
      response: {
        matches: ['Primera', 'Segunda'].map((name, index) => ({
          party: {
            id: `0199bada-0000-7000-8000-${String(index + 1).padStart(12, '0')}`,
            name,
            kind: 'person',
            roles: ['customer'],
            primary_phone: null,
            email: null,
            archived: false,
          },
          matched_on: ['phone'],
        })),
        hidden_match_count: 0,
      },
    })
    renderApp(['/parties/new?role=customer'])
    await user.type(
      await screen.findByRole('textbox', { name: 'Teléfono 1 · Principal' }),
      '11 4567-8901',
    )
    await screen.findByText('Segunda')
    const rows = screen.getAllByRole('listitem')
    expect(rows).toHaveLength(2)
    expect(within(rows[0]!).getByText('Primera')).toBeInTheDocument()
    expect(
      within(rows[0]!).getByRole('link', { name: 'Ver ficha' }),
    ).toHaveAttribute('href', '/parties/0199bada-0000-7000-8000-000000000001')
    expect(within(rows[1]!).getByText('Segunda')).toBeInTheDocument()
    expect(
      within(rows[1]!).getByRole('link', { name: 'Ver ficha' }),
    ).toHaveAttribute('href', '/parties/0199bada-0000-7000-8000-000000000002')
  })

  it('keeps results in the normalized query cache and reuses them for punctuation-only edits', async () => {
    const user = userEvent.setup()
    const { probes } = prepareDuplicates({
      response: (probe) => ({
        matches: [
          {
            party: {
              id: '0199bada-0000-7000-8000-000000000001',
              name:
                probe.phones?.[0] === '1145678901'
                  ? 'Primera coincidencia'
                  : 'Segunda coincidencia',
              kind: 'person',
              roles: ['customer'],
              primary_phone: null,
              email: null,
              archived: false,
            },
            matched_on: ['phone'],
          },
        ],
        hidden_match_count: 0,
      }),
    })
    renderApp(['/parties/new?role=customer'], {
      configureQueryClient: (client) =>
        client.setDefaultOptions({
          queries: { gcTime: 300_000, retry: false },
        }),
    })
    const phone = await screen.findByRole('textbox', {
      name: 'Teléfono 1 · Principal',
    })
    await user.type(phone, '11 4567-8901')
    await waitFor(() => expect(probes).toHaveLength(1))
    expect(await screen.findByText('Primera coincidencia')).toBeInTheDocument()
    await user.clear(phone)
    await user.type(phone, '11 5555-0199')
    await waitFor(() => expect(probes).toHaveLength(2))
    expect(await screen.findByText('Segunda coincidencia')).toBeInTheDocument()
    await user.clear(phone)
    await user.type(phone, '11-5555-0199')
    await waitFor(() =>
      expect(screen.getByText('Segunda coincidencia')).toBeInTheDocument(),
    )
    expect(probes).toHaveLength(2)
  })

  it('asks before following Ver ficha when the form has unsaved changes', async () => {
    const user = userEvent.setup()
    const match: PossibleDuplicate = {
      party: {
        id: '0199bada-0000-7000-8000-000000000001',
        name: 'Juan Pérez',
        kind: 'person',
        roles: ['customer'],
        primary_phone: null,
        email: 'juan@example.test',
        archived: false,
      },
      matched_on: ['email'],
    }
    prepareDuplicates({ response: { matches: [match], hidden_match_count: 0 } })
    renderApp(['/parties/new?role=customer'])
    await user.type(
      await screen.findByRole('textbox', { name: 'Nombre o razón social' }),
      'Ana Ruiz',
    )
    await user.click(screen.getByRole('button', { name: 'Más datos' }))
    await user.type(
      screen.getByRole('textbox', { name: 'Email' }),
      'juan@example.test',
    )
    const link = await screen.findByRole('link', { name: 'Ver ficha' })
    expect(link).toHaveAttribute(
      'href',
      '/parties/0199bada-0000-7000-8000-000000000001',
    )
    await user.click(link)
    expect(
      await screen.findByRole('alertdialog', {
        name: 'Tenés cambios sin guardar. ¿Salir igual?',
      }),
    ).toBeInTheDocument()
    const stay = screen.getByRole('button', { name: 'Quedarme' })
    expect(stay).toHaveFocus()
    await user.click(stay)
    expect(link).toHaveFocus()
    await user.click(link)
    await user.click(screen.getByRole('button', { name: 'Salir' }))
    expect(
      await screen.findByRole('heading', { level: 1, name: 'Juan Pérez' }),
    ).toBeInTheDocument()
  })

  it('probes only changed edit fields and excludes the party being edited', async () => {
    const probes: PossibleDuplicatesQuery[] = []
    const finished: PossibleDuplicatesQuery[] = []
    const party = buildParty()
    server.use(
      http.get(`${base}/me`, () => HttpResponse.json(adminPartySession())),
      http.get(`${base}/tenant`, () =>
        HttpResponse.json({ name: 'Mi empresa', base_currency: 'ARS' }),
      ),
      http.get(`${partyUrl}/${party.id}`, () => HttpResponse.json(party)),
      http.post(duplicatesUrl, async ({ request }) => {
        const probe = (await request.json()) as PossibleDuplicatesQuery
        probes.push(probe)
        finished.push(probe)
        return HttpResponse.json({ matches: [], hidden_match_count: 0 })
      }),
    )
    const user = userEvent.setup()
    renderApp([`/parties/${party.id}/edit`])
    expect(probes).toHaveLength(0)
    await user.click(
      await screen.findByRole('button', { name: 'Agregar otro teléfono' }),
    )
    await user.type(
      screen.getByRole('textbox', { name: 'Teléfono 2' }),
      '4321-5678',
    )
    await waitFor(() => expect(probes).toHaveLength(1))
    expect(probes).toEqual([
      { phones: ['43215678'], exclude_party_id: party.id },
    ])
    await waitFor(() => expect(finished).toHaveLength(1))
  })

  it('wraps long C-06 match details while editing a party', async () => {
    const longName = 'M'.repeat(120)
    const longEmail = `${'e'.repeat(241)}@example.test`
    const match: PossibleDuplicate = {
      party: {
        id: '0199bada-0000-7000-8000-000000000099',
        name: longName,
        kind: 'company',
        roles: ['customer'],
        primary_phone: null,
        email: longEmail,
        archived: false,
      },
      matched_on: ['email'],
    }
    prepareDuplicates({ response: { matches: [match], hidden_match_count: 0 } })
    renderApp(['/parties/0199bada-0000-7000-8000-000000000001/edit'])

    const email = await screen.findByRole('textbox', { name: 'Email' })
    fireEvent.change(email, {
      target: { value: 'edited@example.test' },
    })
    fireEvent.blur(email)

    const heading = await screen.findByRole('heading', {
      name: 'Posibles duplicados',
    })
    const notice = screen.getByRole('region', { name: 'Posibles duplicados' })
    expect(heading).toBeInTheDocument()
    expect(notice).toHaveClass('min-w-0', '[overflow-wrap:anywhere]')
    expect(screen.getByText(longName)).toHaveClass(
      'min-w-0',
      '[overflow-wrap:anywhere]',
    )
    expect(screen.getByText(longEmail)).toHaveClass(
      'min-w-0',
      '[overflow-wrap:anywhere]',
    )
  })
})
