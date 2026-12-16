import { defineConfig, devices } from '@playwright/test'

const baseURL = process.env.E2E_BASE_URL ?? 'https://localhost:8443'

export default defineConfig({
  testDir: './e2e',
  globalSetup: './e2e/globalSetup.ts',
  use: {
    baseURL,
    ignoreHTTPSErrors: false,
  },
  projects: [
    { name: 'chromium', use: { ...devices['Desktop Chrome'] } },
    {
      name: 'webkit',
      use: {
        ...devices['Desktop Safari'],
        // In WebKit the requests of a page with a service worker never reach page.on('request') nor
        // page.route(): a spec would read nothing and simulate no failure. The worker only serves the
        // offline page, and pwa-lifecycle.spec.ts, which is about it, allows it again.
        serviceWorkers: 'block',
      },
    },
  ],
})
