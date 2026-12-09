import { fileURLToPath, URL } from 'node:url'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [react()],
  resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } },
  test: {
    environment: 'jsdom',
    environmentOptions: { jsdom: { url: 'https://localhost:5173/' } },
    setupFiles: ['./src/test/setup.ts'],
    // Measured with 16 workers on a loaded machine: screen tests with the real router and MSW took
    // 4-8s, and the tests that start ESLint cold (sessionLifecycleBoundary, colorTokens) passed 5s.
    // Cost: a genuinely hung test takes up to 15s to fail. A test that needs more sets its own,
    // larger budget (importBoundaries.test.ts).
    testTimeout: 15_000,
    include: ['src/**/*.test.{ts,tsx}', 'scripts/**/*.test.mjs'],
    typecheck: {
      tsconfig: 'tsconfig.app.json',
      include: ['src/**/*.test-d.ts'],
    },
    clearMocks: true,
    restoreMocks: true,
  },
})
