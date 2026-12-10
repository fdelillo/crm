import '@testing-library/jest-dom/vitest'
import { cleanup, configure } from '@testing-library/react'
import { toast } from 'sonner'
import { beforeAll, afterEach, afterAll, vi } from 'vitest'
import { resetErrorScreenExit } from '@/app/errorScreenExit'
import { server } from './msw/server'
import { clearTestQueryClients } from './queryClient'
import { restoreViewport } from './viewport'
import {
  assertNoUnhandledRequests,
  recordUnhandledRequest,
} from './unhandledRequests'

// T-002-F604: the script tests (scripts/**/*.test.mjs) run in Node, without a DOM or a network
// mock; everything below is for the jsdom tests.
if (typeof window !== 'undefined') {
  // Under 16 Vitest workers, default 1s findBy queries expired while pages were still rendering.
  // Missing UI now costs up to 5s before a query fails. Keep it below testTimeout
  // (vitest.config.ts): otherwise a failed query ends as "Test timed out" without the DOM dump.
  configure({ asyncUtilTimeout: 5_000 })
  // MSW 3 renames the unhandled-request policy to onUnhandledFrame (ADR-022: 'error').
  // The event records the request so afterEach can fail the test.
  beforeAll(() => {
    server.events.on('request:unhandled', ({ request }) =>
      recordUnhandledRequest(request),
    )
    server.listen({ onUnhandledFrame: 'error' })
  })
  Object.defineProperty(window, 'scrollTo', {
    configurable: true,
    value: vi.fn(),
  })

  // Radix RadioGroup measures its hidden form input; jsdom has no layout observer.
  class ResizeObserverStub implements ResizeObserver {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
  Object.defineProperty(globalThis, 'ResizeObserver', {
    configurable: true,
    value: ResizeObserverStub,
  })
  // Radix Select (the time zone picker) calls these pointer and scroll APIs, which jsdom lacks.
  Object.assign(Element.prototype, {
    hasPointerCapture: () => false,
    setPointerCapture: () => undefined,
    releasePointerCapture: () => undefined,
    scrollIntoView: () => undefined,
  })
  afterEach(() => {
    // Checked first so a failure while cleaning up cannot leave the pending list
    // for the next test; the finally block cleans up even when the check throws.
    try {
      assertNoUnhandledRequests()
    } finally {
      cleanup()
      // sonner keeps its toasts in a module-level store: a toast must not leak into the next test.
      toast.dismiss()
      clearTestQueryClients()
      server.resetHandlers()
      sessionStorage.clear()
      resetErrorScreenExit()
      restoreViewport()
    }
  })
  afterAll(() => server.close())
}
