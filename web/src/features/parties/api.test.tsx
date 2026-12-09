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
import { useAssignPartyRole, useParty, useRemovePartyRole } from './api'

const partyId = '0199bada-0000-7000-8000-000000000001'
const detailKey = queryKeys.parties.detail(partyId)
const partyPath = `${base}/parties/${partyId}`
const rolePath = `${partyPath}/roles/:role`

function RoleMutationHarness() {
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
      <button onClick={() => remove.mutate({ role: 'supplier' })}>
        Quitar Proveedor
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

// T-003-F401 (003/INV-F4, DD-F8): same-party role writes serialize and each confirmed response is reflected in the detail cache.
describe('cola de escrituras de roles', () => {
  it('waits to send PUT until DELETE settles and updates visible roles after each response', async () => {
    const initial = buildParty({
      id: partyId,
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
    server.use(
      http.get(`${base}/parties/:partyId`, async ({ request }) => {
        if (request.signal.aborted) return HttpResponse.error()
        const result = await Promise.race([
          detailRead.opened.then(() => 'released' as const),
          new Promise<'aborted'>((resolve) => {
            request.signal.addEventListener('abort', () => resolve('aborted'), {
              once: true,
            })
          }),
        ])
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
          ...initial,
          roles: [
            { role: 'customer', reference_pay: null },
            { role: 'partner', reference_pay: null },
          ],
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
      await user.click(screen.getByRole('button', { name: 'Quitar Proveedor' }))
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
      expect(
        client.getQueryData<Party>(detailKey)?.roles.map(({ role }) => role),
      ).toEqual(['customer', 'partner'])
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
      roles: [{ role: 'customer', reference_pay: null }],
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
      'customer',
    )
    await user.click(screen.getByRole('button', { name: 'Quitar Proveedor' }))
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
})
