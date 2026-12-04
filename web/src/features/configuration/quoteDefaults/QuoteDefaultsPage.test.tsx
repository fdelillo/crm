import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { beforeAll, describe, expect, it } from 'vitest'
import type { QuoteDefaults } from '@/api/types'
import { base, problemResponse } from '@/test/company'
import {
  buildQuoteDefaults,
  operatorSession,
  serveLabels,
  serveQuoteDefaults,
} from '@/test/configuration'
import { buildRenamedLabels } from '@/test/fixtures'
import { gate } from '@/test/gate'
import { server } from '@/test/msw/server'
import { preloadQuoteDefaultsModules } from '@/test/quoteDefaultsScreen'
import { renderApp } from '@/test/renderApp'

const title = 'Condiciones de los presupuestos'
const invalidDays = 'Tiene que ser un número de días entre 1 y 365.'

async function renderDefaults(
  options?: Parameters<typeof serveQuoteDefaults>[0],
) {
  const defaults = serveQuoteDefaults(options)
  const view = renderApp(['/settings/quote-defaults'])
  await screen.findByRole('heading', { level: 1, name: title })
  // The header paints before the values arrive: wait for the form or the read-only view.
  await waitFor(() =>
    expect(
      screen.queryByRole('region', { name: 'Cargando las condiciones' }),
    ).not.toBeInTheDocument(),
  )
  return { ...view, defaults, user: userEvent.setup() }
}

const days = () => screen.getByRole('textbox', { name: /^Validez/ })
const terms = () =>
  screen.getByRole('textbox', { name: 'Condiciones comerciales' })
const save = () => screen.getByRole('button', { name: 'Guardar condiciones' })

async function replaceText(
  user: ReturnType<typeof userEvent.setup>,
  field: HTMLElement,
  text: string,
) {
  await user.clear(field)
  await user.type(field, text)
}

async function paste(
  user: ReturnType<typeof userEvent.setup>,
  field: HTMLElement,
  text: string,
) {
  await user.clear(field)
  await user.click(field)
  await user.paste(text)
}

async function unsavedPrompt() {
  return screen.findByRole('alertdialog', {
    name: 'Tenés cambios sin guardar. ¿Salir igual?',
  })
}

// T-002-F502 (Historia 6, FR-007, FR-008, P-10, BR-F1, BR-F13, INV-F8, INV-F10, ui.md §14.7)
describe('QuoteDefaultsPage', () => {
  beforeAll(preloadQuoteDefaultsModules)

  describe('administrator', () => {
    it('shows 15 days and empty terms with the counter at zero', async () => {
      await renderDefaults()
      expect(days()).toHaveValue('15')
      expect(days()).toHaveAttribute('inputmode', 'numeric')
      expect(days()).toHaveAccessibleDescription('Entre 1 y 365 días.')
      expect(terms()).toHaveValue('')
      expect(terms()).toHaveAccessibleDescription(
        'Texto libre, hasta 2.000 caracteres. 0 de 2.000.',
      )
      expect(terms()).not.toHaveAttribute('maxlength')
    })

    it('counts what is typed in the help', async () => {
      const { user } = await renderDefaults({
        defaults: buildQuoteDefaults({ terms: 'Pago contado' }),
      })
      expect(terms()).toHaveAccessibleDescription(/12 de 2\.000\.$/)
      await user.type(terms(), ' 😀')
      expect(terms()).toHaveAccessibleDescription(/14 de 2\.000\.$/)
    })

    it.each(['0', '366', 'abc'])(
      'rejects "%s" days without sending anything',
      async (value) => {
        const { user, defaults } = await renderDefaults()
        await replaceText(user, days(), value)
        await user.click(save())
        expect(await screen.findByText(invalidDays)).toBeVisible()
        expect(days()).toHaveAttribute('aria-invalid', 'true')
        expect(days()).toHaveFocus()
        expect(defaults.writes).toEqual([])
      },
    )

    it('asks for the days when the field is empty', async () => {
      const { user, defaults } = await renderDefaults()
      await user.clear(days())
      await user.click(save())
      expect(
        await screen.findByText('Escribí la cantidad de días.'),
      ).toBeVisible()
      expect(defaults.writes).toEqual([])
    })

    it('saves 30 days and says so', async () => {
      const { user, defaults } = await renderDefaults()
      await replaceText(user, days(), '30')
      await user.click(save())
      await screen.findByText('Guardamos las condiciones.')
      expect(defaults.writes).toEqual([{ validity_days: 30, terms: null }])
      expect(screen.queryByText(invalidDays)).toBeNull()
    })

    it('keeps everything pasted in the terms and rejects 2001 characters when saving, without sending', async () => {
      const { user, defaults } = await renderDefaults()
      const text = 'a'.repeat(2001)
      await paste(user, terms(), text)
      expect(terms()).toHaveValue(text)
      expect(terms()).toHaveAccessibleDescription(/2\.001 de 2\.000\.$/)
      await user.click(save())
      expect(
        await screen.findByText(
          'Es demasiado largo (máximo 2.000 caracteres).',
        ),
      ).toBeVisible()
      expect(terms()).toHaveFocus()
      expect(terms()).toHaveValue(text)
      expect(defaults.writes).toEqual([])
    })

    it('accepts 2000 emoji and sends them: the limit is in characters, not in code units', async () => {
      const { user, defaults } = await renderDefaults()
      const text = '😀'.repeat(2000)
      await paste(user, terms(), text)
      await user.click(save())
      await screen.findByText('Guardamos las condiciones.')
      expect(defaults.writes).toEqual([{ validity_days: 15, terms: text }])
    })

    it('sends the terms without the spaces around them', async () => {
      const { user, defaults } = await renderDefaults()
      await paste(user, terms(), `\n ${'a'.repeat(2000)} \u0085`)
      await user.click(save())
      await screen.findByText('Guardamos las condiciones.')
      expect(defaults.writes).toEqual([
        { validity_days: 15, terms: 'a'.repeat(2000) },
      ])
    })

    it('sends null for terms that are only spaces', async () => {
      const { user, defaults } = await renderDefaults({
        defaults: buildQuoteDefaults({ terms: 'Pago contado' }),
      })
      await replaceText(user, terms(), '   ')
      await user.click(save())
      await screen.findByText('Guardamos las condiciones.')
      expect(defaults.writes).toEqual([{ validity_days: 15, terms: null }])
      expect(terms()).toHaveValue('')
    })

    it('puts the 422 of the days in that field with the focus there and keeps what was typed', async () => {
      const { user } = await renderDefaults()
      server.use(
        http.put(`${base}/settings/quote-defaults`, () =>
          problemResponse('validation_failed', 422, {
            errors: [{ field: 'validity_days', code: 'invalid_value' }],
          }),
        ),
      )
      await replaceText(user, terms(), 'Pago contado')
      await user.click(save())
      expect(await screen.findByText(invalidDays)).toBeVisible()
      expect(days()).toHaveFocus()
      expect(terms()).toHaveValue('Pago contado')
    })

    it('shows "Reintentar" on a server error, keeps what was typed and sends again', async () => {
      const { user, defaults } = await renderDefaults()
      let attempts = 0
      server.use(
        http.put(`${base}/settings/quote-defaults`, async ({ request }) => {
          attempts += 1
          if (attempts === 1) return problemResponse('service_unavailable', 503)
          const body = (await request.json()) as QuoteDefaults
          defaults.writes.push(body)
          return HttpResponse.json(body)
        }),
      )
      await replaceText(user, days(), '45')
      await replaceText(user, terms(), 'Pago contado')
      await user.click(save())
      const retry = await screen.findByRole('button', { name: 'Reintentar' })
      expect(days()).toHaveValue('45')
      expect(terms()).toHaveValue('Pago contado')
      await user.click(retry)
      await screen.findByText('Guardamos las condiciones.')
      expect(defaults.writes).toEqual([
        { validity_days: 45, terms: 'Pago contado' },
      ])
    })

    it('says "Guardando…" while the answer is on its way', async () => {
      const { user, defaults } = await renderDefaults()
      const held = gate()
      server.use(
        http.put(`${base}/settings/quote-defaults`, async ({ request }) => {
          const body = (await request.json()) as QuoteDefaults
          defaults.writes.push(body)
          await held.opened
          return HttpResponse.json(body)
        }),
      )
      await replaceText(user, days(), '20')
      await user.click(save())
      try {
        expect(
          await screen.findByRole('button', { name: 'Guardando…' }),
        ).toBeDisabled()
      } finally {
        held.open()
      }
      await screen.findByText('Guardamos las condiciones.')
      expect(defaults.writes).toHaveLength(1)
    })

    it('asks before leaving with changes and leaves on "Salir" (BR-F13)', async () => {
      const { user, router } = await renderDefaults()
      await replaceText(user, days(), '20')
      await user.click(screen.getByRole('link', { name: '← Ajustes' }))
      const prompt = await unsavedPrompt()
      await user.click(within(prompt).getByRole('button', { name: 'Quedarme' }))
      expect(router.state.location.pathname).toBe('/settings/quote-defaults')
      expect(days()).toHaveValue('20')
      await user.click(screen.getByRole('link', { name: '← Ajustes' }))
      await user.click(
        within(await unsavedPrompt()).getByRole('button', { name: 'Salir' }),
      )
      await screen.findByRole('heading', { level: 1, name: 'Ajustes' })
    })

    it('does not ask after saving', async () => {
      const { user } = await renderDefaults()
      await replaceText(user, days(), '20')
      await user.click(save())
      await screen.findByText('Guardamos las condiciones.')
      await user.click(screen.getByRole('link', { name: '← Ajustes' }))
      await screen.findByRole('heading', { level: 1, name: 'Ajustes' })
    })
  })

  describe('with the quote renamed', () => {
    it('names the quote with the words of the company in the title and the lead', async () => {
      serveLabels({ labels: buildRenamedLabels() })
      serveQuoteDefaults()
      renderApp(['/settings/quote-defaults'])
      expect(
        await screen.findByRole('heading', {
          level: 1,
          name: 'Condiciones de las cotizaciones',
        }),
      ).toBeVisible()
      expect(
        screen.getByText(
          'Se proponen al crear una cotización. Cambiarlas no toca las que ya creaste.',
        ),
      ).toBeVisible()
    })
  })

  describe('operator', () => {
    it('reads the validity and says there are no terms, with the notice and no controls (INV-F8)', async () => {
      await renderDefaults({ session: operatorSession() })
      expect(screen.getByText('Validez: 15 días')).toBeVisible()
      expect(screen.getByText('Sin condiciones por defecto.')).toBeVisible()
      expect(
        screen.getByText(
          'Solo un administrador puede cambiar las condiciones.',
        ),
      ).toBeVisible()
      expect(screen.queryByRole('textbox')).toBeNull()
      expect(
        screen.queryByRole('button', { name: 'Guardar condiciones' }),
      ).toBeNull()
    })

    it('shows the terms with their line breaks', async () => {
      await renderDefaults({
        session: operatorSession(),
        defaults: buildQuoteDefaults({
          validity_days: 7,
          terms: 'Anticipo 50%\nSaldo contra entrega',
        }),
      })
      expect(screen.getByText('Validez: 7 días')).toBeVisible()
      const text = screen.getByText(/Anticipo 50%/)
      expect(text.textContent).toBe('Anticipo 50%\nSaldo contra entrega')
      expect(screen.queryByText('Sin condiciones por defecto.')).toBeNull()
    })

    it('says "1 día" for a single day', async () => {
      await renderDefaults({
        session: operatorSession(),
        defaults: buildQuoteDefaults({ validity_days: 1 }),
      })
      expect(screen.getByText('Validez: 1 día')).toBeVisible()
    })
  })

  describe('reading', () => {
    it('shows a busy region while the conditions load', async () => {
      serveQuoteDefaults()
      // Held, then released (also when an assertion fails): an aborted mocked response still in flight at
      // cleanup lets the next test's request to the same origin skip MSW (MSW 3 intercepts at the socket).
      const held = gate()
      server.use(
        http.get(`${base}/settings/quote-defaults`, async () => {
          await held.opened // falls through to the served values
        }),
      )
      renderApp(['/settings/quote-defaults'])
      const region = { name: 'Cargando las condiciones' }
      try {
        expect(await screen.findByRole('region', region)).toHaveAttribute(
          'aria-busy',
          'true',
        )
      } finally {
        held.open()
      }
      await waitFor(() =>
        expect(screen.queryByRole('region', region)).not.toBeInTheDocument(),
      )
      expect(
        await screen.findByRole('textbox', { name: /^Validez/ }),
      ).toHaveValue('15')
    })

    it('offers to retry when the conditions cannot be read, and shows the form once they can', async () => {
      const state = serveQuoteDefaults()
      let failing = true
      server.use(
        http.get(`${base}/settings/quote-defaults`, () =>
          failing
            ? problemResponse('service_unavailable', 503)
            : HttpResponse.json(state.defaults),
        ),
      )
      renderApp(['/settings/quote-defaults'])
      const user = userEvent.setup()
      expect(
        await screen.findByText('No pudimos cargar las condiciones.'),
      ).toBeVisible()
      expect(screen.queryByRole('textbox')).toBeNull()
      failing = false
      await user.click(screen.getByRole('button', { name: 'Reintentar' }))
      await waitFor(() => expect(days()).toHaveValue('15'))
    })
  })
})
