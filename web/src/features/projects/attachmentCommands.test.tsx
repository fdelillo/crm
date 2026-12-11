import { QueryClientProvider } from '@tanstack/react-query'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useProject } from '@/api/projects'
import { genericStages } from '@/test/configuration'
import { gate } from '@/test/gate'
import { nodeFile, useNodeMultipart } from '@/test/nodeFiles'
import {
  attachmentUuid,
  buildAttachment,
  serveAttachments,
} from '@/test/projectAttachments'
import { buildProject, serveProjects } from '@/test/projects'
import { createTestQueryClient } from '@/test/queryClient'
import {
  useMoveProjectStage,
  useRemoveProjectAttachment,
  useUpdateProject,
  useUploadProjectAttachment,
} from './api'

const project = buildProject()
const file = buildAttachment({ id: attachmentUuid(1) })

function Harness() {
  const detail = useProject(project.id)
  const update = useUpdateProject(project.id)
  const move = useMoveProjectStage(project.id)
  const upload = useUploadProjectAttachment(project.id)
  const remove = useRemoveProjectAttachment(project.id)
  const [outcomes, setOutcomes] = useState<string[]>([])
  const done = (what: string) => () => setOutcomes((all) => [...all, what])
  return (
    <section>
      <p>{detail.data ? `r${detail.data.project.revision}` : 'Cargando'}</p>
      <p>{outcomes.join(', ') || 'sin resultado'}</p>
      <button
        type="button"
        onClick={() =>
          update.mutate(
            { expected_revision: 1, name: 'Nuevo nombre' },
            { onSuccess: done('guardado'), onError: done('rechazado') },
          )
        }
      >
        Guardar
      </button>
      <button
        type="button"
        onClick={() =>
          move.mutate(
            { expected_revision: 1, stage_id: genericStages()[1]!.id },
            { onSuccess: done('movido'), onError: done('rechazado') },
          )
        }
      >
        Mover
      </button>
      <button
        type="button"
        onClick={() =>
          upload.mutate(
            {
              request_id: crypto.randomUUID(),
              file: nodeFile(
                new Uint8Array([0xff, 0xd8, 0xff]),
                'foto.jpg',
                'image/jpeg',
              ),
            },
            { onSuccess: done('subido') },
          )
        }
      >
        Subir
      </button>
      <button
        type="button"
        onClick={() =>
          remove.mutate(
            { attachmentId: file.id },
            { onSuccess: done('retirado') },
          )
        }
      >
        Retirar
      </button>
    </section>
  )
}

function renderHarness() {
  render(
    <QueryClientProvider client={createTestQueryClient()}>
      <Harness />
    </QueryClientProvider>,
  )
}
const settle = () => new Promise((resolve) => setTimeout(resolve, 50))

beforeEach(useNodeMultipart)
afterEach(() => vi.unstubAllGlobals())

// T-004-F401/F402 (004/INV-F4, DD-F7, BR-F13): an upload and a retirement share the queue of the other
// writes of the project. Each waits for the answer of the previous one, in both orders, and the queue
// never rewrites the revision a command was planned with.
describe('file commands in the queue of a project', () => {
  it('an upload waits for a pending edit', async () => {
    const user = userEvent.setup()
    const held = gate()
    const projects = serveProjects({
      projects: [project],
      holdWrite: (kind) => (kind === 'update' ? held.opened : undefined),
    })
    const files = serveAttachments(projects)
    renderHarness()
    await screen.findByText('r1')
    try {
      await user.click(screen.getByRole('button', { name: 'Guardar' }))
      await waitFor(() => expect(projects.updates).toHaveLength(1))
      await user.click(screen.getByRole('button', { name: 'Subir' }))
      await settle()
      expect(files.uploads).toEqual([])
    } finally {
      held.open()
    }
    await screen.findByText('guardado, subido')
    expect(files.uploads).toHaveLength(1)
  })

  it('an edit waits for a pending upload and keeps the revision it was planned with', async () => {
    const user = userEvent.setup()
    const held = gate()
    const projects = serveProjects({ projects: [project] })
    const files = serveAttachments(projects, { holdUpload: () => held.opened })
    renderHarness()
    await screen.findByText('r1')
    try {
      await user.click(screen.getByRole('button', { name: 'Subir' }))
      await waitFor(() => expect(files.uploads).toHaveLength(1))
      await user.click(screen.getByRole('button', { name: 'Guardar' }))
      await settle()
      expect(projects.updates).toEqual([])
    } finally {
      held.open()
    }
    // The upload moved the revision: the edit still travels with the one it had, and the server judges it.
    await screen.findByText('subido, rechazado')
    expect(projects.updates.map(({ body }) => body.expected_revision)).toEqual([
      1,
    ])
  })

  it('a retirement waits for a pending stage move', async () => {
    const user = userEvent.setup()
    const held = gate()
    const projects = serveProjects({
      projects: [project],
      holdWrite: (kind) => (kind === 'move' ? held.opened : undefined),
    })
    const files = serveAttachments(projects, {
      attachments: { [project.id]: [file] },
    })
    renderHarness()
    await screen.findByText('r1')
    try {
      await user.click(screen.getByRole('button', { name: 'Mover' }))
      await waitFor(() => expect(projects.moves).toHaveLength(1))
      await user.click(screen.getByRole('button', { name: 'Retirar' }))
      await settle()
      expect(files.removals).toEqual([])
    } finally {
      held.open()
    }
    await screen.findByText('movido, retirado')
    expect(files.removals).toEqual([file.id])
  })

  it('a stage move waits for a pending retirement', async () => {
    const user = userEvent.setup()
    const held = gate()
    const projects = serveProjects({ projects: [project] })
    const files = serveAttachments(projects, {
      attachments: { [project.id]: [file] },
      holdRemove: () => held.opened,
    })
    renderHarness()
    await screen.findByText('r1')
    try {
      await user.click(screen.getByRole('button', { name: 'Retirar' }))
      await waitFor(() => expect(files.removals).toHaveLength(1))
      await user.click(screen.getByRole('button', { name: 'Mover' }))
      await settle()
      expect(projects.moves).toEqual([])
    } finally {
      held.open()
    }
    await screen.findByText('retirado, movido')
    expect(projects.moves).toHaveLength(1)
  })
})
