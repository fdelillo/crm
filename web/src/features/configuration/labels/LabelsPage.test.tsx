import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { beforeAll, describe, expect, it } from 'vitest'
import type { Labels } from '@/api/types'
import { base, problemResponse } from '@/test/company'
import { operatorSession, serveLabels, serveStages } from '@/test/configuration'
import { buildLabels, buildRenamedLabels } from '@/test/fixtures'
import { gate } from '@/test/gate'
import { preloadLabelsModules } from '@/test/labelsScreen'
import { server } from '@/test/msw/server'
import { renderApp } from '@/test/renderApp'

const title = 'Nombres personalizados'

async function renderLabels(options?: Parameters<typeof serveLabels>[0]) {
  const labels = serveLabels(options)
  const view = renderApp(['/settings/labels'])
  await screen.findByRole('heading', { level: 1, name: title })
  return { ...view, labels, user: userEvent.setup() }
}

const group = (name: 'Proyecto' | 'Cliente' | 'Presupuesto') =>
  screen.getByRole('group', { name })
const singular = (name: 'Proyecto' | 'Cliente' | 'Presupuesto') =>
  within(group(name)).getByRole('textbox', { name: 'Singular' })
const plural = (name: 'Proyecto' | 'Cliente' | 'Presupuesto') =>
  within(group(name)).getByRole('textbox', { name: 'Plural' })
const save = () => screen.getByRole('button', { name: 'Guardar nombres' })

async function replaceText(
  user: ReturnType<typeof userEvent.setup>,
  field: HTMLElement,
  text: string,
) {
  await user.clear(field)
  await user.type(field, text)
}

/** The project renamed to Obra / Obras / Femenino, like the example of the screen. */
async function renameProject(user: ReturnType<typeof userEvent.setup>) {
  await replaceText(user, singular('Proyecto'), 'Obra')
  await replaceText(user, plural('Proyecto'), 'Obras')
  await user.click(
    within(group('Proyecto')).getByRole('radio', {
      name: 'Femenino (la, nueva)',
    }),
  )
}

async function unsavedPrompt() {
  return screen.findByRole('alertdialog', {
    name: 'Tenés cambios sin guardar. ¿Salir igual?',
  })
}

// T-002-F502 (Historia 2, FR-002, FR-008, P-F4, BR-F1, BR-F11, BR-F13, INV-F8, DD-F11, ui.md §14.6, §15.3)
describe('LabelsPage', () => {
  beforeAll(preloadLabelsModules)

  describe('administrator', () => {
    it('shows the three concepts with singular, plural and gender, and what will be seen', async () => {
      await renderLabels()
      for (const name of ['Proyecto', 'Cliente', 'Presupuesto'] as const) {
        const fieldset = within(group(name))
        expect(fieldset.getByRole('textbox', { name: 'Singular' })).toHaveValue(
          name,
        )
        expect(fieldset.getByRole('textbox', { name: 'Plural' })).toHaveValue(
          `${name}s`,
        )
        expect(
          fieldset.getByRole('radio', { name: 'Masculino (el, nuevo)' }),
        ).toBeChecked()
        expect(
          fieldset.getByRole('radio', { name: 'Femenino (la, nueva)' }),
        ).not.toBeChecked()
      }
      expect(
        within(group('Proyecto')).getByText(
          'Así se va a ver: «Nuevo proyecto», «Los proyectos cerrados».',
        ),
      ).toBeVisible()
      expect(
        screen.getByText(
          'Los nombres de etapas y categorías que ya tenés (por ejemplo «Cobros de clientes») no cambian: si querés, renombralos en su pantalla.',
        ),
      ).toBeVisible()
      expect(
        screen.queryByText(
          'Solo un administrador puede cambiar los nombres personalizados.',
        ),
      ).toBeNull()
    })

    it('updates the preview as the names are typed without sending anything', async () => {
      const { user, labels } = await renderLabels()
      await renameProject(user)
      expect(
        within(group('Proyecto')).getByText(
          'Así se va a ver: «Nueva obra», «Las obras cerradas».',
        ),
      ).toBeVisible()
      expect(labels.writes).toEqual([])
    })

    it('saves the three entities, says so, and renames the rest of the app without reloading', async () => {
      serveStages()
      const { user, labels } = await renderLabels()
      await renameProject(user)
      await user.click(save())
      await screen.findByText('Guardamos los nombres.')
      expect(labels.writes).toEqual([
        {
          project: { singular: 'Obra', plural: 'Obras', gender: 'feminine' },
          customer: buildLabels().customer,
          quote: buildLabels().quote,
        },
      ])
      await user.click(screen.getByRole('link', { name: '← Ajustes' }))
      await user.click(
        await screen.findByRole('link', { name: 'Etapas de las obras' }),
      )
      expect(
        await screen.findByRole('heading', {
          level: 1,
          name: 'Etapas de las obras',
        }),
      ).toBeVisible()
      // The seeded stage keeps its name: the data is not renamed by itself (P-F4, BR-F11).
      expect(await screen.findByText('Presupuesto')).toBeVisible()
    })

    it('does not ask before leaving once the changes are saved', async () => {
      const { user, router } = await renderLabels()
      await renameProject(user)
      await user.click(save())
      await screen.findByText('Guardamos los nombres.')
      await user.click(screen.getByRole('link', { name: '← Ajustes' }))
      await screen.findByRole('heading', { level: 1, name: 'Ajustes' })
      expect(router.state.location.pathname).toBe('/settings')
    })

    it('sends a name of 40 characters without the space that follows it', async () => {
      const { user, labels } = await renderLabels()
      const name = 'a'.repeat(40)
      await user.clear(singular('Proyecto'))
      await user.click(singular('Proyecto'))
      await user.paste(`${name} `)
      await user.click(save())
      await screen.findByText('Guardamos los nombres.')
      expect(labels.writes).toHaveLength(1)
      expect(labels.writes[0]?.project.singular).toBe(name)
    })

    it('counts an emoji as one character', async () => {
      const { user, labels } = await renderLabels()
      await user.clear(plural('Cliente'))
      await user.click(plural('Cliente'))
      await user.paste('😀'.repeat(40))
      await user.click(save())
      await screen.findByText('Guardamos los nombres.')
      expect(labels.writes[0]?.customer.plural).toBe('😀'.repeat(40))
    })

    it('asks for a name and sends nothing when one is empty or only spaces', async () => {
      const { user, labels } = await renderLabels()
      await user.clear(singular('Cliente'))
      await replaceText(user, plural('Presupuesto'), '   ')
      await user.click(save())
      expect(await screen.findAllByText('Escribí el nombre.')).toHaveLength(2)
      expect(singular('Cliente')).toHaveAttribute('aria-invalid', 'true')
      expect(singular('Cliente')).toHaveFocus()
      expect(labels.writes).toEqual([])
    })

    it('rejects 41 characters on the client without sending', async () => {
      const { user, labels } = await renderLabels()
      await user.clear(singular('Proyecto'))
      await user.click(singular('Proyecto'))
      await user.paste('a'.repeat(41))
      await user.click(save())
      expect(
        await screen.findByText('Es demasiado largo (máximo 40 caracteres).'),
      ).toBeVisible()
      expect(labels.writes).toEqual([])
    })

    it('puts the 422 of the singular of Proyecto in that field with the focus there', async () => {
      const { user } = await renderLabels()
      server.use(
        http.put(`${base}/settings/labels`, () =>
          problemResponse('validation_failed', 422, {
            errors: [{ field: 'project.singular', code: 'too_long' }],
          }),
        ),
      )
      await replaceText(user, plural('Cliente'), 'Comitentes')
      await user.click(save())
      const message = await screen.findByText(
        'Es demasiado largo (máximo 40 caracteres).',
      )
      expect(
        within(group('Proyecto')).getByText(message.textContent ?? ''),
      ).toBe(message)
      expect(singular('Proyecto')).toHaveFocus()
      expect(singular('Proyecto')).toHaveAccessibleDescription(
        'Es demasiado largo (máximo 40 caracteres).',
      )
      expect(plural('Cliente')).toHaveValue('Comitentes')
    })

    it('shows "Reintentar" on a server error, keeps what was typed and sends again', async () => {
      const { user, labels } = await renderLabels()
      let attempts = 0
      server.use(
        http.put(`${base}/settings/labels`, async ({ request }) => {
          attempts += 1
          if (attempts === 1) return problemResponse('service_unavailable', 503)
          const body = (await request.json()) as Labels
          labels.writes.push(body)
          return HttpResponse.json(body)
        }),
      )
      await renameProject(user)
      await user.click(save())
      const retry = await screen.findByRole('button', { name: 'Reintentar' })
      expect(singular('Proyecto')).toHaveValue('Obra')
      await user.click(retry)
      await screen.findByText('Guardamos los nombres.')
      expect(labels.writes).toHaveLength(1)
      expect(screen.queryByRole('button', { name: 'Reintentar' })).toBeNull()
    })

    it('says "Guardando…" and blocks the button while the answer is on its way', async () => {
      const { user, labels } = await renderLabels()
      const held = gate()
      server.use(
        http.put(`${base}/settings/labels`, async ({ request }) => {
          const body = (await request.json()) as Labels
          labels.writes.push(body)
          await held.opened
          return HttpResponse.json(body)
        }),
      )
      await renameProject(user)
      await user.click(save())
      try {
        expect(
          await screen.findByRole('button', { name: 'Guardando…' }),
        ).toBeDisabled()
      } finally {
        held.open()
      }
      await screen.findByText('Guardamos los nombres.')
      expect(labels.writes).toHaveLength(1)
    })

    it('asks before leaving with changes, with the focus on "Quedarme", and leaves on "Salir" (BR-F13)', async () => {
      const { user, router } = await renderLabels()
      await replaceText(user, singular('Proyecto'), 'Obra')
      await user.click(screen.getByRole('link', { name: '← Ajustes' }))
      const prompt = await unsavedPrompt()
      expect(
        within(prompt).getByRole('button', { name: 'Quedarme' }),
      ).toHaveFocus()
      await user.click(within(prompt).getByRole('button', { name: 'Quedarme' }))
      expect(router.state.location.pathname).toBe('/settings/labels')
      expect(singular('Proyecto')).toHaveValue('Obra')
      await user.click(screen.getByRole('link', { name: '← Ajustes' }))
      await user.click(
        within(await unsavedPrompt()).getByRole('button', { name: 'Salir' }),
      )
      await screen.findByRole('heading', { level: 1, name: 'Ajustes' })
    })

    it('does not ask when nothing changed', async () => {
      const { user } = await renderLabels()
      await user.click(screen.getByRole('link', { name: '← Ajustes' }))
      await screen.findByRole('heading', { level: 1, name: 'Ajustes' })
    })
  })

  describe('operator', () => {
    it('reads the names as text with the read-only notice and no controls (INV-F8)', async () => {
      await renderLabels({
        session: operatorSession(),
        labels: buildRenamedLabels(),
      })
      expect(screen.getByText('Obra / Obras, femenino')).toBeVisible()
      expect(
        screen.getByText('Comitente / Comitentes, masculino'),
      ).toBeVisible()
      expect(
        screen.getByText('Cotización / Cotizaciones, femenino'),
      ).toBeVisible()
      expect(
        screen.getByText(
          'Solo un administrador puede cambiar los nombres personalizados.',
        ),
      ).toBeVisible()
      expect(screen.queryByRole('textbox')).toBeNull()
      expect(
        screen.queryByRole('button', { name: 'Guardar nombres' }),
      ).toBeNull()
      expect(screen.queryByText('No tenés acceso a esta sección')).toBeNull()
    })
  })

  describe('reading', () => {
    it('offers to retry when the names cannot be read, and shows the form once they can', async () => {
      const labels = serveLabels()
      let failing = true
      server.use(
        http.get(`${base}/settings/labels`, () =>
          failing
            ? problemResponse('service_unavailable', 503)
            : HttpResponse.json(labels.labels),
        ),
      )
      renderApp(['/settings/labels'])
      const user = userEvent.setup()
      expect(
        await screen.findByText(
          'No pudimos cargar los nombres personalizados.',
        ),
      ).toBeVisible()
      expect(screen.queryByRole('textbox')).toBeNull()
      failing = false
      await user.click(screen.getByRole('button', { name: 'Reintentar' }))
      await waitFor(() => expect(singular('Proyecto')).toHaveValue('Proyecto'))
    })
  })
})
