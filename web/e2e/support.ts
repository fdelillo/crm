import AxeBuilder from '@axe-core/playwright'
import { expect } from '@playwright/test'
import type { ConsoleMessage, Page, Response } from '@playwright/test'

const mailpitURL = process.env.MAILPIT_URL ?? 'http://localhost:8025'

type MailpitSummary = {
  ID: string
  Subject: string
  To?: { Address: string }[]
}

type MailpitMessage = MailpitSummary & {
  Text: string
  HTML: string
}

export type BrowserDiagnostics = {
  consoleErrors: string[]
  pageErrors: string[]
  policyViolations: string[]
  // Every same-origin API 4xx as "METHOD /path -> status", ids replaced by {id}. The spec
  // compares them against the rejections its journey expects.
  apiRejections: string[]
}

// T-F702 (NFR-F10): the browser itself logs "Failed to load resource" for every 4xx, including the
// ones the contract expects (anonymous /me, wrong password, duplicate email, reused link). That log
// is left out only for same-origin API calls, because each of those responses is recorded in
// `apiRejections` and checked there; 5xx and anything the application logs still count.
const apiRejectionLog =
  /^Failed to load resource: the server responded with a status of 4\d\d\b/

const isSameOriginAPI = (page: Page, url: string): boolean => {
  try {
    const resource = new URL(url)
    return (
      resource.origin === new URL(page.url()).origin &&
      resource.pathname.startsWith('/api/v1/')
    )
  } catch {
    return false
  }
}

function isRecordedAPIRejection(page: Page, message: ConsoleMessage): boolean {
  return (
    apiRejectionLog.test(message.text()) &&
    isSameOriginAPI(page, message.location().url)
  )
}

const resourceID =
  /\/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}(?=\/|$)/gi

// Method, path and status only: reading the body can fail once the page has moved on.
function describeAPIRejection(response: Response): string {
  const path = new URL(response.url()).pathname.replace(resourceID, '/{id}')
  return `${response.request().method()} ${path} -> ${response.status()}`
}

export async function captureBrowserDiagnostics(
  page: Page,
): Promise<BrowserDiagnostics> {
  const diagnostics: BrowserDiagnostics = {
    consoleErrors: [],
    pageErrors: [],
    policyViolations: [],
    apiRejections: [],
  }

  page.on('response', (response) => {
    const status = response.status()
    if (status < 400 || status >= 500 || !isSameOriginAPI(page, response.url()))
      return
    diagnostics.apiRejections.push(describeAPIRejection(response))
  })
  page.on('console', (message) => {
    if (message.type() !== 'error' || isRecordedAPIRejection(page, message))
      return
    diagnostics.consoleErrors.push(message.text())
  })
  page.on('pageerror', (error) => diagnostics.pageErrors.push(error.message))
  await page.exposeFunction('__crmReportCSPViolation', (detail: string) => {
    diagnostics.policyViolations.push(detail)
  })
  await page.addInitScript(() => {
    document.addEventListener('securitypolicyviolation', (event) => {
      const target = window as Window & {
        __crmReportCSPViolation?: (detail: string) => void
      }
      void target.__crmReportCSPViolation?.(
        `${event.violatedDirective}: ${event.blockedURI}`,
      )
    })
  })
  return diagnostics
}

export async function expectNoAccessibilityViolations(
  page: Page,
): Promise<void> {
  // Axe measures contrast mid-transition, so wait until UI animations have settled, no toast is
  // leaving, and every visible toast is opaque. One polled check avoids a race between inspecting
  // toast state and starting the scan.
  await expect
    .poll(
      () =>
        page.evaluate(
          () =>
            document.documentElement
              .getAnimations({ subtree: true })
              .every((animation) => animation.playState !== 'running') &&
            !document.querySelector(
              '[data-sonner-toast][data-removed="true"]',
            ) &&
            Array.from(
              document.querySelectorAll<HTMLElement>(
                '[data-sonner-toast][data-mounted="true"][data-visible="true"]',
              ),
            ).every((toast) => getComputedStyle(toast).opacity === '1'),
        ),
      {
        message:
          'UI animations and toasts settled before the accessibility scan',
      },
    )
    .toBe(true)

  const result = await new AxeBuilder({ page })
    .withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'])
    .analyze()

  if (result.violations.length > 0) {
    const details = result.violations
      .map(
        (violation) =>
          `${violation.id} (${violation.impact ?? 'sin impacto'}): ${violation.help}\n${violation.nodes
            .map(
              (node) =>
                `  ${node.target.join(' ')} (${node.html}) — ${node.failureSummary ?? node.any.map((check) => check.message).join('; ')}`,
            )
            .join('\n')}`,
      )
      .join('\n')
    throw new Error(
      `Se encontraron violaciones de accesibilidad WCAG 2.x AA:\n${details}`,
    )
  }
}

export async function readLatestEmail(
  subject?: string,
  recipient?: string,
  excludedID?: string,
): Promise<MailpitMessage> {
  const response = await fetch(`${mailpitURL}/api/v1/messages?limit=50`)
  if (!response.ok)
    throw new Error(`Mailpit respondió ${response.status} al listar mensajes`)

  const result = (await response.json()) as { messages?: MailpitSummary[] }
  const message = result.messages?.find(
    (candidate) =>
      candidate.ID !== excludedID &&
      (!subject || candidate.Subject === subject) &&
      (!recipient ||
        candidate.To?.some(
          ({ Address }) => Address.toLowerCase() === recipient.toLowerCase(),
        )),
  )
  if (!message)
    throw new Error(
      `No se encontró un email${subject ? ` con asunto "${subject}"` : ''}${recipient ? ` para ${recipient}` : ''}`,
    )

  const detailResponse = await fetch(
    `${mailpitURL}/api/v1/message/${encodeURIComponent(message.ID)}`,
  )
  if (!detailResponse.ok)
    throw new Error(
      `Mailpit respondió ${detailResponse.status} al leer el mensaje`,
    )
  return (await detailResponse.json()) as MailpitMessage
}

export async function waitForEmail(
  subject: string,
  recipient: string,
  excludedID?: string,
): Promise<MailpitMessage> {
  let latest: MailpitMessage | null = null
  await expect
    .poll(
      async () => {
        try {
          latest = await readLatestEmail(subject, recipient, excludedID)
          return latest.ID
        } catch {
          return null
        }
      },
      {
        timeout: 20_000,
        message: `esperando el email ${subject} para ${recipient}`,
      },
    )
    .not.toBeNull()
  if (!latest) throw new Error(`No llegó el email ${subject} para ${recipient}`)
  return latest
}

export function extractEmailLink(message: MailpitMessage): URL {
  const content = `${message.HTML}\n${message.Text}`
  const candidate = content.match(
    /https:\/\/localhost:8443\/[\w/?#=&.%+-]+/,
  )?.[0]
  if (!candidate)
    throw new Error('El email no contiene un enlace HTTPS a localhost:8443')
  return new URL(candidate)
}

// "Tab" as a person who moves by keyboard has it. WebKit on macOS skips buttons and links with Tab and
// reaches them with Option+Tab, as Safari does by default. From the last control of a dialog the next
// stop is the first one, and the focus loop that does it (Radix) answers only to a plain Tab. The key is
// chosen before it is pressed and is never replaced: if it does not move the focus, the spec sees it.
export async function pressTab(page: Page) {
  const browser = page.context().browser()?.browserType().name()
  if (process.platform !== 'darwin' || browser !== 'webkit') {
    await page.keyboard.press('Tab')
    return
  }
  const closesTheLoop = await page.evaluate(() => {
    const layer = document.activeElement?.closest(
      '[role="dialog"], [role="alertdialog"]',
    )
    if (!layer) return false
    const stops = Array.from(
      layer.querySelectorAll<HTMLElement>(
        'a[href], button, input, select, textarea, [tabindex]',
      ),
    ).filter(
      (element) =>
        element.tabIndex >= 0 &&
        !element.matches(':disabled') &&
        element.checkVisibility({ visibilityProperty: true }),
    )
    return stops.at(-1) === document.activeElement
  })
  await page.keyboard.press(closesTheLoop ? 'Tab' : 'Alt+Tab')
}
