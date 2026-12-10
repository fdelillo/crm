import { QueryClientProvider } from '@tanstack/react-query'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import { describe, expect, it } from 'vitest'
import { useProject } from '@/api/projects'
import { gate } from '@/test/gate'
import { createTestQueryClient } from '@/test/queryClient'
import {
  buildProject,
  projectResult,
  projectUuid,
  serveProjects,
} from '@/test/projects'
import {
  useMoveProjectStage,
  useProjectWritePending,
  useUpdateProject,
} from './api'
import { genericStages } from '@/test/configuration'

const first = buildProject({ id: projectUuid(1), name: 'Primero' })
const second = buildProject({
  id: projectUuid(2),
  number: 'P-0002',
  name: 'Segundo',
})

function Harness({ id, label }: { id: string; label: string }) {
  const detail = useProject(id)
  const update = useUpdateProject(id)
  const move = useMoveProjectStage(id)
  const pending = useProjectWritePending(id)
  const [outcome, setOutcome] = useState('sin resultado')
  return (
    <section aria-label={label}>
      <p>
        {detail.data
          ? `${detail.data.project.name} r${detail.data.project.revision}`
          : 'Cargando'}
      </p>
      <p>{pending ? 'Escritura en curso' : 'Sin escritura'}</p>
      <p>{outcome}</p>
      <button
        type="button"
        onClick={() =>
          move.mutate(
            { expected_revision: 1, stage_id: genericStages()[1]!.id },
            { onSuccess: () => setOutcome('movido') },
          )
        }
      >
        Mover {label}
      </button>
      <button
        type="button"
        onClick={() =>
          update.mutate(
            { expected_revision: 1, name: `Nuevo ${label}` },
            {
              onSuccess: () => setOutcome('guardado'),
              onError: (error) => setOutcome(`error ${error.code}`),
            },
          )
        }
      >
        Guardar {label}
      </button>
    </section>
  )
}

function renderHarness(ids: Array<[string, string]>) {
  const queryClient = createTestQueryClient()
  render(
    <QueryClientProvider client={queryClient}>
      {ids.map(([id, label]) => (
        <Harness key={id} id={id} label={label} />
      ))}
    </QueryClientProvider>,
  )
  return queryClient
}

// T-004-F202 (004/INV-F4, INV-F5, DD-F7): one serialized queue of writes per project, and a confirmed
// answer that no older read can undo.
describe('project writes', () => {
  it('sends the second write of a project only after the first answered, and keeps its stale revision', async () => {
    const user = userEvent.setup()
    const held = gate()
    const server_ = serveProjects({
      projects: [first],
      holdWrite: async () => {
        if (server_.updates.length === 1) await held.opened
      },
    })
    renderHarness([[first.id, 'A']])
    await screen.findByText('Primero r1')
    await user.click(screen.getByRole('button', { name: 'Guardar A' }))
    await waitFor(() => expect(server_.updates).toHaveLength(1))
    expect(screen.getByText('Escritura en curso')).toBeVisible()
    await user.click(screen.getByRole('button', { name: 'Guardar A' }))
    // Same revision twice: the second waits in the queue, it is not sent beside the first.
    await new Promise((resolve) => setTimeout(resolve, 50))
    expect(server_.updates).toHaveLength(1)
    held.open()
    await waitFor(() => expect(server_.updates).toHaveLength(2))
    expect(server_.updates.map(({ body }) => body.expected_revision)).toEqual([
      1, 1,
    ])
    await screen.findByText('error invalid_state')
    await waitFor(() => expect(screen.getByText('Sin escritura')).toBeVisible())
  })

  it('does not block another project while one write is pending', async () => {
    const user = userEvent.setup()
    const held = gate()
    const server_ = serveProjects({
      projects: [first, second],
      holdWrite: async (_kind, id) => {
        if (id === first.id) await held.opened
      },
    })
    renderHarness([
      [first.id, 'A'],
      [second.id, 'B'],
    ])
    await screen.findByText('Primero r1')
    await screen.findByText('Segundo r1')
    await user.click(screen.getByRole('button', { name: 'Guardar A' }))
    await waitFor(() => expect(server_.updates).toHaveLength(1))
    await user.click(screen.getByRole('button', { name: 'Guardar B' }))
    await screen.findByText('Nuevo B r2')
    expect(server_.updates.map(({ id }) => id)).toEqual([first.id, second.id])
    held.open()
    await screen.findByText('Nuevo A r2')
  })

  it('keeps the confirmed revision when an older read finishes after the write', async () => {
    const user = userEvent.setup()
    const slow = gate()
    let reads = 0
    serveProjects({
      projects: [first],
      detailAnswer: async () => {
        reads += 1
        if (reads === 2) {
          // The second read started before the write and answers after it, with the old record.
          await slow.opened
          return Response.json(projectResult(first))
        }
        return undefined
      },
    })
    const queryClient = renderHarness([[first.id, 'A']])
    await screen.findByText('Primero r1')
    await queryClient.invalidateQueries({
      queryKey: ['projects', 'detail', first.id],
      refetchType: 'none',
    })
    void queryClient.refetchQueries({
      queryKey: ['projects', 'detail', first.id],
    })
    await waitFor(() => expect(reads).toBe(2))
    await user.click(screen.getByRole('button', { name: 'Guardar A' }))
    await screen.findByText('Nuevo A r2')
    slow.open()
    await new Promise((resolve) => setTimeout(resolve, 50))
    expect(screen.getByText('Nuevo A r2')).toBeVisible()
    expect(screen.queryByText('Primero r1')).toBeNull()
  })

  // T-004-F203 (004/INV-F4): a stage move and an edit of the same project share one queue.
  it('does not send a stage move beside a pending edit of the same project', async () => {
    const user = userEvent.setup()
    const held = gate()
    const server_ = serveProjects({
      projects: [first],
      holdWrite: async (kind) => {
        if (kind === 'update') await held.opened
      },
    })
    renderHarness([[first.id, 'A']])
    await screen.findByText('Primero r1')
    await user.click(screen.getByRole('button', { name: 'Guardar A' }))
    await waitFor(() => expect(server_.updates).toHaveLength(1))
    await user.click(screen.getByRole('button', { name: 'Mover A' }))
    await new Promise((resolve) => setTimeout(resolve, 50))
    expect(server_.moves).toEqual([])
    held.open()
    await waitFor(() => expect(server_.moves).toHaveLength(1))
    // The move was queued with the revision it had; the server judged it, not the client.
    expect(server_.moves[0]?.body.expected_revision).toBe(1)
  })
})
