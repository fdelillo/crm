import { useQueryClient } from '@tanstack/react-query'
import { QueryClientProvider } from '@tanstack/react-query'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import type { Party } from '@/api/types'
import { queryKeys } from '@/api/queryKeys'
import { base } from '@/test/company'
import { gate } from '@/test/gate'
import { createTestQueryClient } from '@/test/queryClient'
import { server } from '@/test/msw/server'
import { buildParty } from '@/test/parties'
import {
  useArchiveParty,
  useAssignPartyRole,
  useParty,
  useRemovePartyRole,
  useRestoreParty,
} from './api'

const partyId = '0199bada-0000-7000-8000-000000000001'
const detailKey = queryKeys.parties.detail(partyId)
const partyPath = `${base}/parties/${partyId}`
const rolePath = `${partyPath}/roles/:role`

async function waitForGateOrAbort(
  request: Request,
  responseGate: ReturnType<typeof gate>,
) {
  let handleAbort!: () => void
  const aborted = new Promise<'aborted'>((resolve) => {
    handleAbort = () => resolve('aborted')
    request.signal.addEventListener('abort', handleAbort, { once: true })
  })
  try {
    return await Promise.race([
      responseGate.opened.then(() => 'released' as const),
      aborted,
    ])
  } finally {
    request.signal.removeEventListener('abort', handleAbort)
  }
}

function RoleMutationHarness({
  removeRole = 'supplier',
}: {
  removeRole?: 'customer' | 'supplier'
}) {
  const client = useQueryClient()
  const partyQuery = useParty(partyId)
  const remove = useRemovePartyRole(partyId)
  const assign = useAssignPartyRole(partyId)
  const [acceptedPut, setAcceptedPut] = useState(false)
  const roles =
    partyQuery.data?.roles.map(({ role }) => role).join(', ') ?? 'Cargando'
  if (partyQuery.error?.code === 'not_found')
    return <p>No encontramos a esta persona o empresa</p>
  return (
    <section>
      <p aria-label="Roles guardados">{roles}</p>
      <button onClick={() => remove.mutate({ role: removeRole })}>
        Quitar {removeRole}
      </button>
      <button
        onClick={() =>
          assign.mutate(
            { role: 'partner', body: {} },
            { onSuccess: () => setAcceptedPut(true) },
          )
        }
      >
        Agregar Socio
      </button>
      <button
        onClick={() => void client.invalidateQueries({ queryKey: detailKey })}
      >
        Actualizar ficha
      </button>
      {acceptedPut && <p>Respuesta del PUT aplicada</p>}
    </section>
  )
}

function PartyArchiveMutationHarness() {
  const party = useParty(partyId)
  const archive = useArchiveParty(partyId)
  const restore = useRestoreParty(partyId)
  const assign = useAssignPartyRole(partyId)
  return (
    <section>
      <p aria-label="Estado guardado">
        {party.data?.archived ? 'Archivado' : 'Activo'} ·{' '}
        {party.data?.roles.map(({ role }) => role).join(', ')}
      </p>
      <button onClick={() => archive.mutate(undefined)}>Archivar</button>
      <button onClick={() => restore.mutate(undefined)}>Restaurar</button>
      <button onClick={() => assign.mutate({ role: 'partner', body: {} })}>
        Agregar Socio
      </button>
    </section>
  )
}

// T-003-F401 (003/INV-F4, DD-F8): same-party role writes serialize and each confirmed response is reflected in the detail cache.
describe('cola de escrituras de roles', () => {
  it('waits to send PUT until DELETE settles and updates visible roles after each response', async () => {
    const initial = buildParty({
      id: partyId,
      notes: 'Notas originales',
      roles: [
        { role: 'customer', reference_pay: null },
        { role: 'supplier', reference_pay: null },
      ],
    })
    const deleted = gate()
    const assigned = gate()
    const deleteArrived = gate()
    const putArrived = gate()
    const requests: string[] = []
    const detailRead = gate()
    const listKey = queryKeys.parties.list({
      q: '',
      role: null,
      includeArchived: false,
    })
    const deletedParty = {
      ...initial,
      roles: [{ role: 'customer' as const, reference_pay: null }],
    }
    const assignedParty = {
      ...initial,
      notes: 'Notas originales',
      roles: [
        { role: 'customer' as const, reference_pay: null },
        { role: 'partner' as const, reference_pay: null },
      ],
    }
    server.use(
      http.get(`${base}/parties/:partyId`, async ({ request }) => {
        const result = await waitForGateOrAbort(request, detailRead)
        if (result === 'aborted' || request.signal.aborted)
          return HttpResponse.error()
        return HttpResponse.json(initial)
      }),
      http.delete(rolePath, async () => {
        requests.push('DELETE')
        deleteArrived.open()
        await deleted.opened
        return new HttpResponse(null, { status: 204 })
      }),
      http.put(rolePath, async ({ request }) => {
        requests.push('PUT')
        putArrived.open()
        expect(await request.json()).toEqual({})
        await assigned.opened
        return HttpResponse.json({
          ...assignedParty,
        })
      }),
    )
    const client = createTestQueryClient()
    client.setDefaultOptions({
      ...client.getDefaultOptions(),
      queries: {
        ...client.getDefaultOptions().queries,
        gcTime: 300_000,
        staleTime: 30_000,
      },
    })
    client.setQueryData(detailKey, initial)
    client.setQueryData(listKey, {
      items: [],
      has_more: false,
      hidden_match_count: 0,
    })
    const user = userEvent.setup()
    render(
      <QueryClientProvider client={client}>
        <RoleMutationHarness />
      </QueryClientProvider>,
    )
    expect(screen.getByLabelText('Roles guardados')).toHaveTextContent(
      'customer, supplier',
    )
    try {
      await user.click(screen.getByRole('button', { name: 'Quitar supplier' }))
      await deleteArrived.opened
      await user.click(screen.getByRole('button', { name: 'Agregar Socio' }))
      expect(requests).toEqual(['DELETE'])
      expect(screen.getByLabelText('Roles guardados')).toHaveTextContent(
        'customer, supplier',
      )

      deleted.open()
      await putArrived.opened
      await waitFor(() =>
        expect(screen.getByLabelText('Roles guardados')).toHaveTextContent(
          'customer',
        ),
      )
      expect(screen.getByLabelText('Roles guardados')).not.toHaveTextContent(
        'supplier',
      )
      expect(requests).toEqual(['DELETE', 'PUT'])
      await waitFor(() =>
        expect(client.getQueryData<Party>(detailKey)).toEqual(deletedParty),
      )
      expect(client.getQueryState(listKey)?.isInvalidated).toBe(true)

      client.setQueryData(listKey, {
        items: [],
        has_more: false,
        hidden_match_count: 0,
      })
      assigned.open()
      expect(
        await screen.findByText('Respuesta del PUT aplicada'),
      ).toBeInTheDocument()
      await waitFor(() =>
        expect(screen.getByLabelText('Roles guardados')).toHaveTextContent(
          'customer, partner',
        ),
      )
      expect(screen.getByLabelText('Roles guardados')).not.toHaveTextContent(
        'supplier',
      )
      expect(client.getQueryData<Party>(detailKey)).toEqual(assignedParty)
      expect(client.getQueryState(listKey)?.isInvalidated).toBe(true)
    } finally {
      deleted.open()
      assigned.open()
      detailRead.open()
      client.clear()
    }
  })

  it('keeps the last cached role until the forced DELETE refetch returns 404', async () => {
    const initial = buildParty({
      id: partyId,
      roles: [{ role: 'supplier', reference_pay: null }],
    })
    let detailReads = 0
    server.use(
      http.delete(rolePath, () => new HttpResponse(null, { status: 204 })),
      http.get(`${base}/parties/:partyId`, () => {
        detailReads += 1
        return HttpResponse.json(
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
        )
      }),
    )
    const client = createTestQueryClient()
    client.setDefaultOptions({
      ...client.getDefaultOptions(),
      queries: { ...client.getDefaultOptions().queries, gcTime: 300_000 },
    })
    client.setQueryData(detailKey, initial)
    const user = userEvent.setup()
    render(
      <QueryClientProvider client={client}>
        <RoleMutationHarness />
      </QueryClientProvider>,
    )
    expect(screen.getByLabelText('Roles guardados')).toHaveTextContent(
      'supplier',
    )
    await user.click(screen.getByRole('button', { name: 'Quitar supplier' }))
    expect(
      await screen.findByText('No encontramos a esta persona o empresa'),
    ).toBeInTheDocument()
    expect(detailReads).toBeGreaterThan(0)
    expect(client.getQueryData<Party>(detailKey)).toEqual(initial)
    await waitFor(() =>
      expect(client.isFetching({ queryKey: detailKey })).toBe(0),
    )
    client.clear()
  })

  // T-003-F401 (003/INV-F4, DD-F8): deleting the sole cached role must invalidate, not write an empty-role Party.
  it('does not write the detail cache when DELETE targets its only cached role', async () => {
    const initial = buildParty({
      id: partyId,
      notes: 'Debe conservarse hasta que responda la relectura',
      roles: [{ role: 'supplier', reference_pay: null }],
    })
    const refetched = gate()
    const readArrived = gate()
    let detailReads = 0
    server.use(
      http.delete(rolePath, () => new HttpResponse(null, { status: 204 })),
      http.get(`${base}/parties/:partyId`, async ({ request }) => {
        detailReads += 1
        readArrived.open()
        const result = await waitForGateOrAbort(request, refetched)
        if (result === 'aborted' || request.signal.aborted)
          return HttpResponse.error()
        return HttpResponse.json({ ...initial, notes: 'Respuesta nueva' })
      }),
    )
    const client = createTestQueryClient()
    client.setDefaultOptions({
      ...client.getDefaultOptions(),
      queries: { ...client.getDefaultOptions().queries, gcTime: 300_000 },
    })
    client.setQueryData(detailKey, initial)
    const user = userEvent.setup()
    render(
      <QueryClientProvider client={client}>
        <RoleMutationHarness />
      </QueryClientProvider>,
    )
    try {
      await user.click(screen.getByRole('button', { name: 'Quitar supplier' }))
      await readArrived.opened
      expect(client.getQueryData<Party>(detailKey)).toEqual(initial)
      refetched.open()
      await waitFor(() =>
        expect(client.getQueryData<Party>(detailKey)?.notes).toBe(
          'Respuesta nueva',
        ),
      )
      expect(detailReads).toBeGreaterThan(0)
    } finally {
      refetched.open()
      await waitFor(() =>
        expect(client.isFetching({ queryKey: detailKey })).toBe(0),
      )
      client.clear()
    }
  })
})

// T-003-F501 (003/INV-F4): archiving and restoring serialize with every other write for the party.
describe('cola de archivo y restauración', () => {
  it.each([
    { action: 'archive' as const, archived: false },
    { action: 'restore' as const, archived: true },
  ])(
    'waits for the $action response before sending PUT and caches each response',
    async ({ action, archived }) => {
      const initial = buildParty({
        id: partyId,
        archived,
        roles: [{ role: 'customer', reference_pay: null }],
      })
      const changedState = { ...initial, archived: !archived }
      const assignedState = {
        ...changedState,
        roles: [
          ...changedState.roles,
          { role: 'partner' as const, reference_pay: null },
        ],
      }
      const firstGate = gate()
      const secondGate = gate()
      const firstArrived = gate()
      const secondArrived = gate()
      const requests: string[] = []
      const listKey = queryKeys.parties.list({
        q: '',
        role: null,
        includeArchived: false,
      })
      server.use(
        http.post(`${partyPath}/${action}`, async () => {
          requests.push(action)
          firstArrived.open()
          await firstGate.opened
          return HttpResponse.json(changedState)
        }),
        http.put(rolePath, async () => {
          requests.push('PUT')
          secondArrived.open()
          await secondGate.opened
          return HttpResponse.json(assignedState)
        }),
      )
      const client = createTestQueryClient()
      client.setDefaultOptions({
        ...client.getDefaultOptions(),
        queries: {
          ...client.getDefaultOptions().queries,
          gcTime: 300_000,
          staleTime: 30_000,
        },
      })
      client.setQueryData(detailKey, initial)
      client.setQueryData(listKey, {
        items: [],
        has_more: false,
        hidden_match_count: 0,
      })
      const user = userEvent.setup()
      render(
        <QueryClientProvider client={client}>
          <PartyArchiveMutationHarness />
        </QueryClientProvider>,
      )
      try {
        await user.click(
          screen.getByRole('button', {
            name: action === 'archive' ? 'Archivar' : 'Restaurar',
          }),
        )
        await firstArrived.opened
        await user.click(screen.getByRole('button', { name: 'Agregar Socio' }))
        expect(requests).toEqual([action])
        firstGate.open()
        await secondArrived.opened
        await waitFor(() =>
          expect(client.getQueryData<Party>(detailKey)).toEqual(changedState),
        )
        expect(client.getQueryState(listKey)?.isInvalidated).toBe(true)
        expect(requests).toEqual([action, 'PUT'])
        secondGate.open()
        await waitFor(() =>
          expect(client.getQueryData<Party>(detailKey)).toEqual(assignedState),
        )
      } finally {
        firstGate.open()
        secondGate.open()
        client.clear()
      }
    },
  )
})
