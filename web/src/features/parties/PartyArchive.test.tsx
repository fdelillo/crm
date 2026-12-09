import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import type { Party } from '@/api/types'
import { base } from '@/test/company'
import { gate } from '@/test/gate'
import { server } from '@/test/msw/server'
import { renderApp } from '@/test/renderApp'
import {
  adminPartySession,
  buildParty,
  operatorPartySession,
} from '@/test/parties'

const partyId = '0199bada-0000-7000-8000-000000000001'
const partyUrl = `${base}/parties/${partyId}`

function prepareParty(
  options: {
    party?: Party
    operator?: boolean
    archiveStatus?: number
    restoreStatus?: number
    responseGate?: ReturnType<typeof gate>
  } = {},
) {
  const party = options.party ?? buildParty({ id: partyId })
  const writes: string[] = []
  let sessionReads = 0
  let current = party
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
    http.get(partyUrl, () =>
      options.archiveStatus === 404 && writes.includes('archive')
        ? HttpResponse.json(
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
        : HttpResponse.json(current),
    ),
    http.post(`${partyUrl}/archive`, async () => {
      writes.push('archive')
      if (options.responseGate) await options.responseGate.opened
      if (options.archiveStatus && options.archiveStatus !== 200)
        return HttpResponse.json(
          {
            type: '/problems/forbidden',
            status: options.archiveStatus,
            title: 'Forbidden',
            code: options.archiveStatus === 403 ? 'forbidden' : 'not_found',
          },
          {
            status: options.archiveStatus,
            headers: { 'Content-Type': 'application/problem+json' },
          },
        )
      current = { ...current, archived: true }
      return HttpResponse.json(current)
    }),
    http.post(`${partyUrl}/restore`, async () => {
      writes.push('restore')
      if (options.responseGate) await options.responseGate.opened
      if (options.restoreStatus && options.restoreStatus !== 200)
        return HttpResponse.json(
          {
            type: '/problems/forbidden',
            status: options.restoreStatus,
            title: 'Forbidden',
            code: options.restoreStatus === 403 ? 'forbidden' : 'not_found',
          },
          {
            status: options.restoreStatus,
            headers: { 'Content-Type': 'application/problem+json' },
          },
        )
      current = { ...current, archived: false }
      return HttpResponse.json(current)
    }),
  )
  return { writes, sessionReads: () => sessionReads }
}

// T-003-F501 (003/FR-006, BR-F6–BR-F8, BR-F21, INV-F9, INV-F10): visible archive controls follow the API result and permissions.
describe('archivo y restauración de terceros', () => {
  it('archives without confirmation, announces success and moves focus to Restore', async () => {
    const { writes } = prepareParty()
    const user = userEvent.setup()
    renderApp([`/parties/${partyId}`])

    const archive = await screen.findByRole('button', { name: 'Archivar' })
    await user.click(archive)
    expect(writes).toEqual(['archive'])
    expect(await screen.findByText('Está archivado')).toBeInTheDocument()
    expect(
      await screen.findByRole('button', { name: 'Restaurar' }),
    ).toHaveFocus()
    expect(
      await screen.findByText(
        'Archivaste a «Juan Pérez». Aparece en la agenda con «Incluir archivados».',
      ),
    ).toBeInTheDocument()
  })

  it('restores from the archived notice, announces success and moves focus to Archive', async () => {
    const { writes } = prepareParty({
      party: buildParty({ id: partyId, archived: true }),
    })
    const user = userEvent.setup()
    renderApp([`/parties/${partyId}`])
    const restore = await screen.findByRole('button', { name: 'Restaurar' })
    await user.click(restore)
    expect(writes).toEqual(['restore'])
    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'Archivar' })).toHaveFocus(),
    )
    expect(
      await screen.findByText('Restauraste a «Juan Pérez».'),
    ).toBeInTheDocument()
    expect(screen.queryByText('Está archivado')).not.toBeInTheDocument()
  })

  it('shows role guidance without offering archive to an operator who sees a supplier', async () => {
    prepareParty({
      operator: true,
      party: buildParty({
        id: partyId,
        roles: [
          { role: 'customer', reference_pay: null },
          { role: 'supplier', reference_pay: null },
        ],
      }),
    })
    renderApp([`/parties/${partyId}`])
    expect(
      await screen.findByText(
        'Solo un administrador puede archivar a un proveedor.',
      ),
    ).toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: 'Archivar' }),
    ).not.toBeInTheDocument()
  })

  it('shows the archive guidance to an administrator with one visible customer role', async () => {
    prepareParty({
      party: buildParty({
        id: partyId,
        roles: [{ role: 'customer', reference_pay: null }],
      }),
    })
    renderApp([`/parties/${partyId}`])
    expect(
      await screen.findByText('Para darlo de baja, archivalo.'),
    ).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Archivar' })).toBeInTheDocument()
  })

  it('shows administrator guidance for an operator whose only visible role is supplier', async () => {
    prepareParty({
      operator: true,
      party: buildParty({
        id: partyId,
        roles: [{ role: 'supplier', reference_pay: null }],
      }),
    })
    renderApp([`/parties/${partyId}`])
    expect(
      await screen.findByText(
        'Para darlo de baja, pedíselo a un administrador.',
      ),
    ).toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: 'Archivar' }),
    ).not.toBeInTheDocument()
  })

  // T-003-F501 (003/INV-F10, INV-F14): archive 403 stays inline without a toast and rereads /me.
  it('does not reveal a hidden role when the server rejects archive and focuses the replacement notice', async () => {
    const { sessionReads } = prepareParty({
      operator: true,
      archiveStatus: 403,
      party: buildParty({
        id: partyId,
        name: 'Rosa Medina',
        roles: [
          { role: 'customer', reference_pay: null },
          { role: 'employee', reference_pay: null },
        ],
      }),
    })
    server.use(
      http.get(partyUrl, () =>
        HttpResponse.json({
          ...buildParty({ id: partyId, name: 'Rosa Medina' }),
          roles: [{ role: 'customer', reference_pay: null }],
        }),
      ),
    )
    const user = userEvent.setup()
    renderApp([`/parties/${partyId}`])
    const archive = await screen.findByRole('button', { name: 'Archivar' })
    expect(
      screen.getByText(
        'Para darlo de baja, archivalo; si no te deja, pedíselo a un administrador.',
      ),
    ).toBeInTheDocument()
    await user.click(archive)
    const notice = await screen.findByText(
      'No podés archivar a esta persona o empresa.',
    )
    expect(notice.parentElement).toHaveTextContent(
      'Para darlo de baja, pedíselo a un administrador.',
    )
    expect(document.activeElement?.textContent).toContain(
      'No podés archivar a esta persona o empresa.',
    )
    expect(document.activeElement?.textContent).toContain(
      'Para darlo de baja, pedíselo a un administrador.',
    )
    expect(
      screen.queryByText(/empleado|socio|otro rol/i),
    ).not.toBeInTheDocument()
    expect(
      screen.queryByText('No tenés permiso para hacer esto.'),
    ).not.toBeInTheDocument()
    await waitFor(() => expect(sessionReads()).toBeGreaterThan(1))
  })

  // T-003-F501 (003/INV-F10, INV-F14): restore 403 stays inline without a toast and rereads /me.
  it('keeps a denied restore notice instead of exposing the hidden role', async () => {
    const { sessionReads } = prepareParty({
      operator: true,
      restoreStatus: 403,
      party: buildParty({ id: partyId, archived: true }),
    })
    server.use(
      http.get(partyUrl, () =>
        HttpResponse.json({
          ...buildParty({ id: partyId, archived: true }),
          roles: [{ role: 'customer', reference_pay: null }],
        }),
      ),
    )
    const user = userEvent.setup()
    renderApp([`/parties/${partyId}`])
    await user.click(await screen.findByRole('button', { name: 'Restaurar' }))
    const notice = await screen.findByText(
      'No podés restaurar a esta persona o empresa.',
    )
    expect(notice.parentElement).toHaveTextContent(
      'Pedíselo a un administrador.',
    )
    expect(document.activeElement?.textContent).toContain(
      'No podés restaurar a esta persona o empresa.',
    )
    expect(document.activeElement?.textContent).toContain(
      'Pedíselo a un administrador.',
    )
    expect(
      screen.queryByRole('button', { name: 'Restaurar' }),
    ).not.toBeInTheDocument()
    expect(
      screen.queryByText('No tenés permiso para hacer esto.'),
    ).not.toBeInTheDocument()
    await waitFor(() => expect(sessionReads()).toBeGreaterThan(1))
  })

  it('shows restore guidance when an operator sees an archived supplier', async () => {
    prepareParty({
      operator: true,
      party: buildParty({
        id: partyId,
        archived: true,
        roles: [{ role: 'supplier', reference_pay: null }],
      }),
    })
    renderApp([`/parties/${partyId}`])
    expect(
      await screen.findByText(
        'Solo un administrador puede restaurar a un proveedor.',
      ),
    ).toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: 'Restaurar' }),
    ).not.toBeInTheDocument()
  })

  it('offers archive again after leaving and reopening a ficha where archive was denied', async () => {
    prepareParty({
      operator: true,
      archiveStatus: 403,
      party: buildParty({
        id: partyId,
        name: 'Rosa Medina',
        roles: [
          { role: 'customer', reference_pay: null },
          { role: 'employee', reference_pay: null },
        ],
      }),
    })
    server.use(
      http.get(partyUrl, () =>
        HttpResponse.json({
          ...buildParty({ id: partyId, name: 'Rosa Medina' }),
          roles: [{ role: 'customer', reference_pay: null }],
        }),
      ),
    )
    const user = userEvent.setup()
    renderApp([`/parties/${partyId}`])
    await user.click(await screen.findByRole('button', { name: 'Archivar' }))
    await screen.findByText('No podés archivar a esta persona o empresa.')
    await user.click(screen.getByRole('link', { name: 'Editar' }))
    await user.click(await screen.findByRole('link', { name: '← Ficha' }))
    expect(
      await screen.findByRole('button', { name: 'Archivar' }),
    ).toBeInTheDocument()
  })

  it('keeps editing and role actions available for an archived party', async () => {
    prepareParty({ party: buildParty({ id: partyId, archived: true }) })
    renderApp([`/parties/${partyId}`])
    expect(await screen.findByRole('link', { name: 'Editar' })).toHaveAttribute(
      'href',
      `/parties/${partyId}/edit`,
    )
    expect(
      screen.getByRole('button', { name: 'Agregar rol' }),
    ).toBeInTheDocument()
  })

  it('keeps actions keyboard reachable while a write is pending and labels the pending action', async () => {
    const responseGate = gate()
    prepareParty({ responseGate })
    const user = userEvent.setup()
    renderApp([`/parties/${partyId}`])
    await user.click(await screen.findByRole('button', { name: 'Archivar' }))
    const pending = await screen.findByRole('button', { name: 'Archivando…' })
    expect(pending).toHaveAttribute('aria-disabled', 'true')
    expect(pending).toHaveFocus()
    expect(screen.getByRole('button', { name: 'Agregar rol' })).toHaveAttribute(
      'aria-disabled',
      'true',
    )
    responseGate.open()
    await screen.findByRole('button', { name: 'Restaurar' })
  })

  it('uses the not-found screen if archiving returns 404', async () => {
    prepareParty({ archiveStatus: 404 })
    const user = userEvent.setup()
    renderApp([`/parties/${partyId}`])
    await user.click(await screen.findByRole('button', { name: 'Archivar' }))
    expect(
      await screen.findByRole('heading', {
        name: 'No encontramos a esta persona o empresa',
      }),
    ).toBeInTheDocument()
  })
})
