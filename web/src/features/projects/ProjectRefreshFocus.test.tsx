import { act, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { problemResponse } from '@/test/company'
import { gate } from '@/test/gate'
import { buildAttachment, serveAttachments } from '@/test/projectAttachments'
import { buildNote, buildProject, serveProjects } from '@/test/projects'
import { renderApp } from '@/test/renderApp'

const project = buildProject()
const file = buildAttachment()
const notice = 'No pudimos actualizar esta información.'
const emptyList = () => HttpResponse.json({ items: [], has_more: false })

type Answer = () => Promise<Response | undefined>

const record = {
  name: 'record',
  url: `/projects/${project.id}`,
  key: ['projects', 'detail', project.id],
  serve: (answer: Answer) => {
    serveProjects({ projects: [project], detailAnswer: answer })
  },
  loaded: () => screen.findByRole('heading', { level: 1 }),
  destination: () =>
    screen.getByRole('heading', { level: 1, name: /Cocina integral/u }),
}
const notes = {
  name: 'notes',
  url: `/projects/${project.id}?section=notes`,
  key: ['projects', project.id, 'notes'],
  serve: (answer: Answer) => {
    serveProjects({
      projects: [project],
      notes: { [project.id]: [buildNote({ body: 'Medidas tomadas.' })] },
      noteListAnswer: answer,
    })
  },
  loaded: () => screen.findByText('Medidas tomadas.'),
  destination: () => screen.getByRole('heading', { level: 2, name: 'Notas' }),
}
const files = {
  name: 'files',
  url: `/projects/${project.id}?section=files`,
  key: ['projects', project.id, 'attachments'],
  serve: (answer: Answer) => {
    serveAttachments(serveProjects({ projects: [project] }), {
      attachments: { [project.id]: [file] },
      listAnswer: answer,
    })
  },
  loaded: () => screen.findByText(file.download_name),
  destination: () =>
    screen.getByRole('heading', { level: 2, name: 'Archivos' }),
}

/** Opens the surface and fails its refresh, so that the notice is on screen with the previous data. */
async function withFailedRefresh(surface: typeof record) {
  let answer: Answer = () => Promise.resolve(undefined)
  surface.serve(() => answer())
  const { queryClient } = renderApp([surface.url])
  await surface.loaded()
  const refresh = () =>
    act(() => queryClient.invalidateQueries({ queryKey: surface.key }))
  answer = () => Promise.resolve(problemResponse('internal', 500))
  await refresh()
  const status = (await screen.findByText(notice)).closest('[role="status"]')
  const retry = within(status as HTMLElement).getByRole('button', {
    name: 'Reintentar',
  })
  return {
    retry,
    refresh,
    answerWith: (next: Answer) => {
      answer = next
    },
  }
}
const gone = (retry: HTMLElement) =>
  waitFor(() => expect(retry).not.toBeInTheDocument())

// T-004-F602 (004/INV-F9, DD-F22, ui.md §13.1): when the refresh recovers, its notice takes the retry away;
// the focus that was on it goes to the heading that stays, never to the body.
describe.each([record, notes, files])(
  'refresh notice of the $name',
  (surface) => {
    it.each(['keyboard', 'click'] as const)(
      'hands the focus to the heading after a retry by %s recovers',
      async (activation) => {
        const user = userEvent.setup()
        const { retry, answerWith } = await withFailedRefresh(surface)
        answerWith(() => Promise.resolve(undefined))
        if (activation === 'keyboard') {
          act(() => retry.focus())
          await user.keyboard('{Enter}')
        } else await user.click(retry)
        await gone(retry)
        expect(surface.destination()).toHaveFocus()
      },
    )

    it('keeps the focus on the retry while it fails again, and hands it over when a later read recovers', async () => {
      const user = userEvent.setup()
      const { retry, answerWith, refresh } = await withFailedRefresh(surface)
      const reading = gate()
      answerWith(async () => {
        await reading.opened
        return problemResponse('internal', 500)
      })
      await user.click(retry)
      reading.open()
      await act(() => new Promise((resolve) => setTimeout(resolve, 50)))
      expect(retry).toHaveFocus()
      answerWith(() => Promise.resolve(undefined))
      await refresh()
      await gone(retry)
      expect(surface.destination()).toHaveFocus()
    })

    it('hands the focus over when it left the retry for nothing during the read', async () => {
      const user = userEvent.setup()
      const { retry, answerWith } = await withFailedRefresh(surface)
      const reading = gate()
      answerWith(async () => {
        await reading.opened
        return undefined
      })
      await user.click(retry)
      act(() => retry.blur())
      expect(document.body).toHaveFocus()
      reading.open()
      await gone(retry)
      expect(surface.destination()).toHaveFocus()
    })

    it('leaves the focus where the person took it during the read, even if it ends on nothing', async () => {
      const user = userEvent.setup()
      const { retry, answerWith } = await withFailedRefresh(surface)
      const reading = gate()
      answerWith(async () => {
        await reading.opened
        return undefined
      })
      await user.click(retry)
      const elsewhere = screen.getByRole('link', { name: 'Datos' })
      act(() => elsewhere.focus())
      act(() => elsewhere.blur())
      reading.open()
      await gone(retry)
      expect(document.body).toHaveFocus()
    })

    it('does not take the focus when the retry failed and a background read recovers later', async () => {
      const user = userEvent.setup()
      const { retry, answerWith, refresh } = await withFailedRefresh(surface)
      const reading = gate()
      answerWith(async () => {
        await reading.opened
        return problemResponse('internal', 500)
      })
      await user.click(retry)
      act(() => retry.blur())
      reading.open()
      await act(() => new Promise((resolve) => setTimeout(resolve, 50)))
      expect(retry).toBeInTheDocument()
      answerWith(() => Promise.resolve(undefined))
      await refresh()
      await gone(retry)
      expect(document.body).toHaveFocus()
    })
  },
)

// The empty note and file lists have no heading of their own: the one of the section stays.
it.each([notes, files])(
  'hands the focus to the heading of the section when the $name come back empty',
  async (surface) => {
    const user = userEvent.setup()
    const { retry, answerWith } = await withFailedRefresh(surface)
    answerWith(() => Promise.resolve(emptyList()))
    await user.click(retry)
    await gone(retry)
    expect(
      screen.getByText(/^Todavía no hay (notas|archivos)\.$/u),
    ).toBeVisible()
    expect(surface.destination()).toHaveFocus()
  },
)
